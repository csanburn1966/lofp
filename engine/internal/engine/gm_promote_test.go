package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeScriptBodyIgnoresCommentsAndLineEndings(t *testing.T) {
	workspace := "NUMBER 9990\nNAME Test room  \n\n*DESCRIPTION_START\nA room.\n*DESCRIPTION_END\n"
	disk := "; NEW.SCR\r\n; Author: someone. Promoted 2026-12-13.\r\n;\r\nNUMBER 9990\r\nNAME Test room\r\n*DESCRIPTION_START\r\n  ; an indented comment\r\nA room.\r\n*DESCRIPTION_END\r\n\r\n"
	if NormalizeScriptBody(workspace) != NormalizeScriptBody(disk) {
		t.Fatalf("bodies differ:\n%q\n%q", NormalizeScriptBody(workspace), NormalizeScriptBody(disk))
	}
	if NormalizeScriptBody(workspace) == NormalizeScriptBody(workspace+"EXIT N 1\n") {
		t.Fatal("a real change must not normalize away")
	}
}

func TestDiskScriptsListReadAndBodies(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("LEGENDS.CFG", ";\r\nSTARTROOM 1\r\nSCRIPT ROOMS.SCR\r\nASCRIPT nyraut.scr\nSCRIPT MISSING.SCR\n")
	write("Rooms.scr", "NUMBER 1\r\nNAME One\r\n")
	write("NYRAUT.SCR", "NUMBER 2\nNAME Two\n")
	write("EVENT.SC1", "NUMBER 3\nNAME Three\n")
	write("notes.txt", "not a script")
	old := ScriptsConfigFile
	ScriptsConfigFile = filepath.Join(dir, "LEGENDS.CFG")
	defer func() { ScriptsConfigFile = old }()

	names, err := ConfigScriptNames(ScriptsConfigFile)
	if err != nil || !names["ROOMS.SCR"] || !names["NYRAUT.SCR"] || names["EVENT.SC1"] {
		t.Fatalf("config names = %v, %v", names, err)
	}

	e := &GameEngine{} // no database: the workspace column stays false
	list, err := e.ListDiskScripts(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, d := range list {
		got[d.Filename] = d.InConfig
	}
	if len(got) != 3 || !got["Rooms.scr"] || !got["NYRAUT.SCR"] || got["EVENT.SC1"] {
		t.Fatalf("list = %+v", list)
	}

	// Case-insensitive lookup returns the real name; paths are refused.
	if name, _, err := ReadDiskScript("ROOMS.SCR"); err != nil || name != "Rooms.scr" {
		t.Fatalf("ReadDiskScript = %q, %v", name, err)
	}
	for _, bad := range []string{"../LEGENDS.CFG", "LEGENDS.CFG", "sub/ROOMS.SCR", "notes.txt"} {
		if _, _, err := ReadDiskScript(bad); err == nil {
			t.Errorf("ReadDiskScript(%q) should fail", bad)
		}
	}

	bodies := diskScriptBodies()
	if bodies["ROOMS.SCR"] != NormalizeScriptBody("NUMBER 1\nNAME One\n") {
		t.Fatalf("ROOMS.SCR body = %q", bodies["ROOMS.SCR"])
	}
	if _, ok := bodies["EVENT.SC1"]; ok {
		t.Fatal("a file outside LEGENDS.CFG must not count as promoted")
	}
	if _, ok := bodies["MISSING.SCR"]; ok {
		t.Fatal("a missing file has no body")
	}
}
