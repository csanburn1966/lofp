// Command promote-gm-script copies a finished GM workspace script into the
// repo's script files (original/scripts), so it ships with the game through the
// normal commit -> push -> deploy route.
//
// Run it on a workstation with a repo clone, never on a game server:
//
//	cd engine && go run ./cmd/promote-gm-script                 # pick from scripts marked Ready on prod
//	go run ./cmd/promote-gm-script -all                          # pick from every workspace script
//	go run ./cmd/promote-gm-script NEWAREA.SCR                   # promote one by name
//	go run ./cmd/promote-gm-script -file ~/Downloads/NEWAREA.SCR # from a file downloaded in the GM panel
//
// It asks for your LoFP admin email and password and keeps nothing. Then it
// checks the script, warns about room/item/monster numbers other scripts already
// define, backs up an existing file (X.SCR -> X.SCR.bak, .ba2, .ba3, ...), writes
// the new file, optionally adds it to LEGENDS.CFG, and re-parses the whole
// world. It never commits: review with git diff, commit, push and deploy.
//
// After the deploy restarts the engine, a live workspace script whose content
// matches its LEGENDS.CFG disk file is switched to draft and shown as Promoted,
// so the world isn't defined twice.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/engine"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

type workspaceScript struct {
	Filename   string    `json:"filename"`
	Name       string    `json:"name"`
	Content    string    `json:"content"`
	Draft      bool      `json:"draft"`
	UploadedBy string    `json:"uploadedBy"`
	UploadedAt time.Time `json:"uploadedAt"`
	Ready      bool      `json:"ready"`
	ReadyBy    string    `json:"readyBy"`
	Promoted   bool      `json:"promoted"`
	SourceFile string    `json:"sourceFile"`
	SourceHash string    `json:"sourceHash"`
}

var stdin = bufio.NewReader(os.Stdin)

func main() {
	server := flag.String("server", "https://lofp.sanburnlab.com", "game server to fetch the workspace script from")
	email := flag.String("email", "", "admin account email (asked for if empty)")
	file := flag.String("file", "", "promote this local file instead of fetching from the server")
	as := flag.String("as", "", "file name to write in the scripts directory (default: the script's own or imported-from name)")
	all := flag.Bool("all", false, "offer every workspace script, not just those marked Ready")
	cfgPath := flag.String("config", "", "path to LEGENDS.CFG (default: found from the current directory)")
	after := flag.String("after", "", "add to LEGENDS.CFG right after this SCRIPT entry (default: at the end)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: promote-gm-script [flags] [WORKSPACE-NAME]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	cfg := *cfgPath
	if cfg == "" {
		cfg = findConfig()
	}
	scriptsDir := filepath.Dir(cfg)

	var sc workspaceScript
	if *file != "" {
		data, err := os.ReadFile(*file)
		check(err)
		sc = workspaceScript{Filename: filepath.Base(*file), Content: string(data)}
	} else {
		sc = fetchFromServer(strings.TrimRight(*server, "/"), *email, flag.Arg(0), *all)
	}

	target := *as
	if target == "" {
		target = sc.Filename
		if sc.SourceFile != "" && !strings.EqualFold(sc.SourceFile, sc.Filename) {
			fmt.Printf("%s was imported from %s.\n", sc.Filename, sc.SourceFile)
			if ask(fmt.Sprintf("Write it back over %s instead of creating %s?", sc.SourceFile, sc.Filename), false) {
				target = sc.SourceFile
			}
		}
	}
	if !engine.IsDiskScriptName(target) {
		die("%q is not a script file name like NAME.SCR (use -as)", target)
	}
	// Keep the casing of an existing file (the originals are DOS names).
	existingName, existingData, existErr := findFile(scriptsDir, target)
	exists := existErr == nil
	if exists {
		target = existingName
	}
	targetPath := filepath.Join(scriptsDir, target)

	// 1. Does it parse to anything?
	parsed, _ := scriptparser.ParseScriptContent(normalizeLF(sc.Content), target)
	fmt.Printf("\n%s: %d rooms, %d items, %d monsters, %d nouns, %d variables, %d macros\n",
		target, len(parsed.Rooms), len(parsed.Items), len(parsed.Monsters), len(parsed.Nouns), len(parsed.Variables), len(parsed.Macros))
	if len(parsed.Rooms)+len(parsed.Items)+len(parsed.Monsters)+len(parsed.Nouns)+len(parsed.Variables)+len(parsed.Macros) == 0 {
		die("the script defines nothing the parser recognizes; not promoting it")
	}

	// 2. Same file already there?
	if exists && engine.NormalizeScriptBody(string(existingData)) == engine.NormalizeScriptBody(sc.Content) {
		fmt.Printf("%s already has this content (ignoring comments and whitespace). Nothing to write.\n", targetPath)
		ensureInConfig(cfg, target, *after)
		return
	}

	// 3. Changed on disk since it was imported?
	if exists && sc.SourceHash != "" && strings.EqualFold(sc.SourceFile, target) {
		if engine.ScriptHash(existingData) != sc.SourceHash {
			fmt.Printf("\nWARNING: %s has changed in this repo since the GM imported it.\n", target)
			fmt.Println("Promoting replaces those changes with the GM's version (the .bak keeps them).")
			if !ask("Continue anyway?", false) {
				die("stopped")
			}
		}
	}

	// 4. Numbers other scripts already define.
	if collisions := findCollisions(cfg, target, parsed); len(collisions) > 0 {
		fmt.Println("\nNumbers this script defines that other LEGENDS.CFG scripts also define:")
		for _, c := range collisions {
			fmt.Println("  " + c)
		}
		fmt.Println("Later scripts in LEGENDS.CFG win. Overriding is fine if intended (e.g. HAVARTH.SCR overrides room 394).")
		if !ask("Continue?", false) {
			die("stopped")
		}
	}

	// 5. Build the file content.
	content := normalizeLF(sc.Content)
	if !exists && !hasAuthorHeader(content) {
		author := sc.UploadedBy
		if author == "" {
			author = firstNonEmpty(prompt("Author for the file header (the GM who wrote it): "), "unknown")
		}
		header := fmt.Sprintf("; %s\n; Author: %s. Promoted from the GM workspace %s. New content, not part of the 1996 game.\n;\n",
			target, author, time.Now().Format("2006-01-02"))
		content = header + content
		fmt.Println("Added an author header (new files need one; see Script Rules in CLAUDE.md).")
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if exists && bytes.Contains(existingData, []byte("\r\n")) {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}

	if !ask(fmt.Sprintf("\nWrite %s?", targetPath), true) {
		die("stopped")
	}

	// 6. Back up, then write (temp file + rename).
	if exists {
		bak := nextBackup(targetPath)
		check(os.Rename(targetPath, bak))
		fmt.Printf("Backed up the old file to %s\n", bak)
	}
	tmp := targetPath + ".promote-tmp"
	check(os.WriteFile(tmp, []byte(content), 0o644))
	check(os.Rename(tmp, targetPath))
	fmt.Printf("Wrote %s\n", targetPath)

	// 7. LEGENDS.CFG.
	ensureInConfig(cfg, target, *after)

	// 8. Does the whole world still load?
	fmt.Println("\nParsing the full world...")
	res, err := scriptparser.ParseConfig(cfg)
	if err != nil {
		die("full parse failed: %v", err)
	}
	fmt.Printf("OK: %d rooms, %d items, %d monsters.\n", len(res.Rooms), len(res.Items), len(res.Monsters))

	fmt.Println("\nNext:")
	fmt.Println("  git diff            # review; for an edited original file, mark changed sections with a comment")
	fmt.Println("  git add/commit/push, then deploy as usual")
	fmt.Println("After the restart, the workspace copy retires itself (draft, shown as Promoted) if the file is in LEGENDS.CFG.")
}

// --- server ---

func fetchFromServer(server, email, name string, all bool) workspaceScript {
	if email == "" {
		email = prompt("Admin email: ")
	}
	password := readPassword("Password: ")
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	resp, err := http.Post(server+"/api/auth/login", "application/json", bytes.NewReader(body))
	check(err)
	var login struct {
		Token string `json:"token"`
		Error string `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&login)
	resp.Body.Close()
	if login.Token == "" {
		die("login failed: %s", firstNonEmpty(login.Error, resp.Status))
	}
	get := func(path string, v interface{}) {
		req, _ := http.NewRequest("GET", server+path, nil)
		req.Header.Set("Authorization", "Bearer "+login.Token)
		r, err := http.DefaultClient.Do(req)
		check(err)
		defer r.Body.Close()
		if r.StatusCode != 200 {
			msg, _ := io.ReadAll(r.Body)
			die("%s: %s %s (this needs an admin account)", path, r.Status, strings.TrimSpace(string(msg)))
		}
		check(json.NewDecoder(r.Body).Decode(v))
	}

	if name == "" {
		var list []workspaceScript
		get("/api/gm/scripts", &list)
		var pick []workspaceScript
		for _, s := range list {
			if all || s.Ready {
				pick = append(pick, s)
			}
		}
		if len(pick) == 0 {
			die("no workspace scripts are marked Ready (use -all to see every script)")
		}
		sort.Slice(pick, func(i, j int) bool { return pick[i].Filename < pick[j].Filename })
		fmt.Println()
		for i, s := range pick {
			state := "live"
			switch {
			case s.Promoted:
				state = "promoted"
			case s.Draft:
				state = "draft"
			}
			extra := ""
			if s.Ready {
				extra = ", ready (" + s.ReadyBy + ")"
			}
			fmt.Printf("%3d. %-20s %s, by %s %s%s\n", i+1, s.Filename, state, s.UploadedBy, s.UploadedAt.Local().Format("2006-01-02"), extra)
		}
		n, err := strconv.Atoi(prompt("Promote which? "))
		if err != nil || n < 1 || n > len(pick) {
			die("no such entry")
		}
		name = pick[n-1].Filename
	}
	var sc workspaceScript
	get("/api/gm/scripts/"+url.PathEscape(name), &sc)
	if !sc.Ready {
		fmt.Printf("Note: %s is not marked Ready in the GM panel.\n", sc.Filename)
	}
	return sc
}

// --- files ---

// findConfig walks up from the current directory to original/scripts/LEGENDS.CFG.
func findConfig() string {
	dir, _ := os.Getwd()
	for {
		p := filepath.Join(dir, "original", "scripts", "LEGENDS.CFG")
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			die("can't find original/scripts/LEGENDS.CFG from here; run inside the repo or pass -config")
		}
		dir = parent
	}
}

func findFile(dir, name string) (string, []byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(e.Name(), name) {
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			return e.Name(), data, err
		}
	}
	return "", nil, os.ErrNotExist
}

// nextBackup returns the first free of X.bak, X.ba2 ... X.ba9, X.b10 ... X.b99.
func nextBackup(path string) string {
	for n := 1; n < 100; n++ {
		var ext string
		switch {
		case n == 1:
			ext = ".bak"
		case n < 10:
			ext = fmt.Sprintf(".ba%d", n)
		default:
			ext = fmt.Sprintf(".b%d", n)
		}
		if _, err := os.Stat(path + ext); os.IsNotExist(err) {
			return path + ext
		}
	}
	die("%s already has 99 backups; clear some out first", path)
	return ""
}

func normalizeLF(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// hasAuthorHeader reports whether the leading comment block names an author.
func hasAuthorHeader(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if !strings.HasPrefix(t, ";") {
			return false
		}
		if strings.Contains(strings.ToLower(t), "author:") {
			return true
		}
	}
	return false
}

// ensureInConfig offers to add the script to LEGENDS.CFG if it isn't listed.
func ensureInConfig(cfg, name, after string) {
	names, err := engine.ConfigScriptNames(cfg)
	check(err)
	if names[strings.ToUpper(name)] {
		fmt.Printf("%s is already in LEGENDS.CFG.\n", name)
		return
	}
	fmt.Printf("\n%s is not in LEGENDS.CFG. Add it if it should load at every startup.\n", name)
	fmt.Println("Leave it out for event files a GM activates from the workspace (like FEASTSHOPS.SCR).")
	if !ask("Add it to LEGENDS.CFG?", true) {
		fmt.Println("Not added. Note: the workspace copy only retires itself for files in LEGENDS.CFG.")
		return
	}
	data, err := os.ReadFile(cfg)
	check(err)
	// New lines take the file's last line ending (the 1996 part of LEGENDS.CFG
	// is CRLF, later additions LF); every other byte stays as it was.
	nl := "\n"
	if bytes.HasSuffix(data, []byte("\r\n")) {
		nl = "\r\n"
	}
	lines := strings.Split(strings.TrimRight(normalizeLF(string(data)), "\n"), "\n")
	entry := []string{"; " + name + ": promoted from the GM workspace " + time.Now().Format("2006-01-02"), "SCRIPT " + name}
	at := len(lines)
	if after != "" {
		at = -1
		for i, l := range lines {
			f := strings.Fields(l)
			if len(f) >= 2 && strings.EqualFold(f[0], "SCRIPT") && strings.EqualFold(f[1], after) {
				at = i + 1
			}
		}
		if at < 0 {
			die("LEGENDS.CFG has no SCRIPT %s line (for -after)", after)
		}
	} else {
		entry = append([]string{""}, entry...)
	}
	check(os.WriteFile(cfg, spliceLines(data, at, entry, nl), 0o644))
	fmt.Printf("Added SCRIPT %s to LEGENDS.CFG.\n", name)
}

// spliceLines inserts lines, ended with nl, before line index at, leaving every
// other byte of data as it was.
func spliceLines(data []byte, at int, lines []string, nl string) []byte {
	offset, line := 0, 0
	for line < at && offset < len(data) {
		i := bytes.IndexByte(data[offset:], '\n')
		if i < 0 {
			offset = len(data)
			break
		}
		offset += i + 1
		line++
	}
	var b bytes.Buffer
	b.Write(data[:offset])
	if offset > 0 && data[offset-1] != '\n' {
		b.WriteString(nl)
	}
	for _, l := range lines {
		b.WriteString(l + nl)
	}
	b.Write(data[offset:])
	return b.Bytes()
}

// findCollisions lists rooms/items/monsters the script defines that another
// LEGENDS.CFG script also defines.
func findCollisions(cfg, target string, p *scriptparser.ParseResult) []string {
	data, err := os.ReadFile(cfg)
	check(err)
	owners := map[string][]string{} // "room 123" -> files
	for _, line := range strings.Split(normalizeLF(string(data)), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || strings.HasPrefix(f[0], ";") {
			continue
		}
		switch strings.ToUpper(f[0]) {
		case "SCRIPT", "ASCRIPT", "WSCRIPT", "SSCRIPT", "PSCRIPT":
		default:
			continue
		}
		if strings.EqualFold(f[1], target) {
			continue
		}
		name, content, err := findFile(filepath.Dir(cfg), f[1])
		if err != nil {
			continue
		}
		other, _ := scriptparser.ParseScriptContent(normalizeLF(string(content)), name)
		for _, r := range other.Rooms {
			owners[fmt.Sprintf("room %d", r.Number)] = appendOnce(owners[fmt.Sprintf("room %d", r.Number)], name)
		}
		for _, it := range other.Items {
			owners[fmt.Sprintf("item %d", it.Number)] = appendOnce(owners[fmt.Sprintf("item %d", it.Number)], name)
		}
		for _, m := range other.Monsters {
			owners[fmt.Sprintf("monster %d", m.Number)] = appendOnce(owners[fmt.Sprintf("monster %d", m.Number)], name)
		}
	}
	var out []string
	seen := map[string]bool{}
	add := func(key string) {
		if files := owners[key]; len(files) > 0 && !seen[key] {
			seen[key] = true
			out = append(out, fmt.Sprintf("%-14s also in %s", key, strings.Join(files, ", ")))
		}
	}
	for _, r := range p.Rooms {
		add(fmt.Sprintf("room %d", r.Number))
	}
	for _, it := range p.Items {
		add(fmt.Sprintf("item %d", it.Number))
	}
	for _, m := range p.Monsters {
		add(fmt.Sprintf("monster %d", m.Number))
	}
	return out
}

func appendOnce(list []string, s string) []string {
	for _, x := range list {
		if x == s {
			return list
		}
	}
	return append(list, s)
}

// --- terminal ---

func prompt(q string) string {
	fmt.Print(q)
	s, _ := stdin.ReadString('\n')
	return strings.TrimSpace(s)
}

func ask(q string, def bool) bool {
	hint := " [y/N] "
	if def {
		hint = " [Y/n] "
	}
	a := strings.ToLower(prompt(q + hint))
	if a == "" {
		return def
	}
	return a == "y" || a == "yes"
}

// readPassword reads a line with terminal echo off (via stty, so no extra
// module). The password is only sent to the login endpoint, never stored.
func readPassword(q string) string {
	fmt.Print(q)
	off := exec.Command("stty", "-echo")
	off.Stdin = os.Stdin
	echoOff := off.Run() == nil
	s, _ := stdin.ReadString('\n')
	if echoOff {
		on := exec.Command("stty", "echo")
		on.Stdin = os.Stdin
		on.Run()
	}
	fmt.Println()
	return strings.TrimRight(s, "\r\n")
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func check(err error) {
	if err != nil {
		die("%v", err)
	}
}

func die(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "promote-gm-script: "+format+"\n", args...)
	os.Exit(1)
}
