package engine

import (
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// TestRoomFlagsResetOnEntry checks MANUAL.DOC's rule for FLAG1-4: "each is set to
// 0 when a player enters a room". Leaving and coming back clears them (so a
// FLAG3-gated step like the creod staff can't carry over), and a move that skips
// entry scripts still clears them before the next script reads one.
func TestRoomFlagsResetOnEntry(t *testing.T) {
	e := &GameEngine{}
	roomA := &gameworld.Room{Number: 100}
	roomB := &gameworld.Room{Number: 200}
	p := &Player{RoomNumber: 100}
	sc := &ScriptContext{Player: p, Room: roomA, Engine: e}

	sc.setVar("FLAG3", 884)
	sc.setVar("FLAG1", 7)
	if got := sc.getVar("FLAG3"); got != 884 {
		t.Fatalf("FLAG3 in the same room = %d, want 884", got)
	}

	// Walk out and back in: entry scripts run each time.
	p.RoomNumber = 200
	e.RunEntryScripts(p, roomB)
	p.RoomNumber = 100
	e.RunEntryScripts(p, roomA)
	if got := sc.getVar("FLAG3"); got != 0 {
		t.Errorf("FLAG3 after re-entering = %d, want 0", got)
	}

	// Moved without entry scripts (teleport, summon): cleared on next access.
	sc.setVar("FLAG2", 5)
	p.RoomNumber = 300
	if got := sc.getVar("FLAG2"); got != 0 {
		t.Errorf("FLAG2 after a move without entry scripts = %d, want 0", got)
	}
	if p.Flag1 != 0 || p.Flag3 != 0 {
		t.Errorf("flags not all cleared: %d %d", p.Flag1, p.Flag3)
	}

	// An IFENTRY script that sets a flag keeps it.
	roomC := &gameworld.Room{Number: 400, Scripts: []gameworld.ScriptBlock{{
		Type: "IFENTRY",
		Body: []gameworld.ScriptStep{{Action: &gameworld.ScriptAction{Command: "EQUAL", Args: []string{"FLAG4", "9"}}}},
	}}}
	p.RoomNumber = 400
	e.RunEntryScripts(p, roomC)
	if got := (&ScriptContext{Player: p, Room: roomC, Engine: e}).getVar("FLAG4"); got != 9 {
		t.Errorf("FLAG4 set by IFENTRY = %d, want 9", got)
	}
}
