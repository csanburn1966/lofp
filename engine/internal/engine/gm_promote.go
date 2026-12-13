package engine

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// ScriptsConfigFile is the path of LEGENDS.CFG (set from config at startup). The
// disk scripts live in its directory. Empty disables the disk-script features.
var ScriptsConfigFile string

// diskScriptName matches the script files GMs may import: *.SCR, *.SC1 and the like.
var diskScriptName = regexp.MustCompile(`(?i)^[A-Za-z0-9_\-]+\.sc[a-z0-9]$`)

// IsDiskScriptName reports whether name looks like a script file name (no paths).
func IsDiskScriptName(name string) bool { return diskScriptName.MatchString(name) }

// DiskScript describes one script file in the scripts directory.
type DiskScript struct {
	Filename    string `json:"filename"`
	Size        int64  `json:"size"`
	InConfig    bool   `json:"inConfig"`    // listed in LEGENDS.CFG (loads at startup)
	InWorkspace bool   `json:"inWorkspace"` // a GM script with this name exists
}

// NormalizeScriptBody reduces script content to what the parser sees: line
// endings unified, trailing spaces, blank lines and ; comments dropped. Two
// scripts with equal bodies define the same world, so a promoted script (which
// may gain a header comment and CRLF endings on the way to disk) still matches
// its workspace copy.
func NormalizeScriptBody(content string) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if t := strings.TrimSpace(line); t == "" || strings.HasPrefix(t, ";") {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// ScriptHash is the sha256 (hex) of a script file's raw bytes.
func ScriptHash(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// ConfigScriptNames returns the upper-cased names of every script LEGENDS.CFG
// loads (SCRIPT and the seasonal ASCRIPT/WSCRIPT/SSCRIPT/PSCRIPT lines).
func ConfigScriptNames(cfgPath string) (map[string]bool, error) {
	f, err := os.Open(cfgPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	names := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 || strings.HasPrefix(fields[0], ";") {
			continue
		}
		switch strings.ToUpper(fields[0]) {
		case "SCRIPT", "ASCRIPT", "WSCRIPT", "SSCRIPT", "PSCRIPT":
			names[strings.ToUpper(fields[1])] = true
		}
	}
	return names, sc.Err()
}

// ListDiskScripts lists the script files in the scripts directory.
func (e *GameEngine) ListDiskScripts(ctx context.Context) ([]DiskScript, error) {
	if ScriptsConfigFile == "" {
		return nil, fmt.Errorf("scripts directory not configured")
	}
	entries, err := os.ReadDir(filepath.Dir(ScriptsConfigFile))
	if err != nil {
		return nil, err
	}
	inCfg, err := ConfigScriptNames(ScriptsConfigFile)
	if err != nil {
		return nil, err
	}
	inWS := map[string]bool{}
	if ws, err := e.ListGMScripts(ctx); err == nil {
		for _, s := range ws {
			inWS[strings.ToUpper(s.Filename)] = true
		}
	}
	var out []DiskScript
	for _, ent := range entries {
		if ent.IsDir() || !IsDiskScriptName(ent.Name()) {
			continue
		}
		info, err := ent.Info()
		if err != nil {
			continue
		}
		up := strings.ToUpper(ent.Name())
		out = append(out, DiskScript{Filename: ent.Name(), Size: info.Size(), InConfig: inCfg[up], InWorkspace: inWS[up]})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToUpper(out[i].Filename) < strings.ToUpper(out[j].Filename) })
	return out, nil
}

// ReadDiskScript reads a script file by name, matched case-insensitively against
// the directory listing (never joined from user input, so no path tricks).
// Returns the file's real name and its bytes.
func ReadDiskScript(name string) (string, []byte, error) {
	if ScriptsConfigFile == "" {
		return "", nil, fmt.Errorf("scripts directory not configured")
	}
	if !IsDiskScriptName(name) {
		return "", nil, fmt.Errorf("not a script file name: %q", name)
	}
	dir := filepath.Dir(ScriptsConfigFile)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	for _, ent := range entries {
		if !ent.IsDir() && strings.EqualFold(ent.Name(), name) {
			data, err := os.ReadFile(filepath.Join(dir, ent.Name()))
			return ent.Name(), data, err
		}
	}
	return "", nil, os.ErrNotExist
}

// ScriptFileContent turns a disk file's bytes into editor text: CRLF becomes LF.
// The files are ASCII or UTF-8.
func ScriptFileContent(data []byte) string {
	return string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
}

// diskScriptBodies maps each LEGENDS.CFG script (upper-cased name) to its
// normalized body, for retiring promoted GM scripts at startup.
func diskScriptBodies() map[string]string {
	out := map[string]string{}
	if ScriptsConfigFile == "" {
		return out
	}
	names, err := ConfigScriptNames(ScriptsConfigFile)
	if err != nil {
		log.Printf("Warning: could not read %s: %v", ScriptsConfigFile, err)
		return out
	}
	for up := range names {
		if _, data, err := ReadDiskScript(up); err == nil {
			out[up] = NormalizeScriptBody(string(data))
		}
	}
	return out
}

// markGMScriptPromoted switches a GM script to draft and flags it promoted.
func (e *GameEngine) markGMScriptPromoted(ctx context.Context, filename string) error {
	now := time.Now()
	_, err := e.db.Collection(gmScriptsCollection).UpdateOne(ctx, bson.M{"_id": filename},
		bson.M{"$set": bson.M{"draft": true, "promoted": true, "promotedAt": now},
			"$unset": bson.M{"ready": "", "readyBy": "", "readyAt": ""}})
	return err
}

// SetGMScriptReady marks a script ready (or not) for promotion to a disk file.
func (e *GameEngine) SetGMScriptReady(ctx context.Context, filename string, ready bool, by string) error {
	if e.db == nil {
		return fmt.Errorf("database not available")
	}
	update := bson.M{"$unset": bson.M{"ready": "", "readyBy": "", "readyAt": ""}}
	if ready {
		update = bson.M{"$set": bson.M{"ready": true, "readyBy": by, "readyAt": time.Now()}}
	}
	res, err := e.db.Collection(gmScriptsCollection).UpdateOne(ctx, bson.M{"_id": filename}, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("script %q not found", filename)
	}
	return nil
}
