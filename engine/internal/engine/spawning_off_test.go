package engine

import (
	"strings"
	"testing"
	"time"
)

// TestSpawningOffExpires checks that @spawning room/world off lasts 30 minutes
// and then ends by itself, and that ON ends it early.
func TestSpawningOffExpires(t *testing.T) {
	mm := newMonsterManager()
	e := &GameEngine{monsterMgr: mm}
	gm := &Player{FirstName: "Gm", IsGM: true, RoomNumber: 201}
	run := func(args ...string) string {
		return strings.Join(e.gmSpawning(gm, args).Messages, "\n")
	}
	check := func(when string, room201, room202 bool) {
		t.Helper()
		if a, b := mm.spawningDisabled(201), mm.spawningDisabled(202); a != room201 || b != room202 {
			t.Errorf("%s: disabled 201=%v 202=%v, want %v %v", when, a, b, room201, room202)
		}
	}

	check("start", false, false)
	if out := run("ROOM", "OFF"); !strings.Contains(out, "for 30 minutes") {
		t.Errorf("room off: %q", out)
	}
	check("room off", true, false)
	if d := time.Until(mm.spawningOffRoomsUntil[201]); d < 29*time.Minute || d > 30*time.Minute {
		t.Errorf("room off lasts %v", d)
	}
	if out := run(); !strings.Contains(out, "201 (30 minutes left)") || !strings.Contains(out, "World spawning: on") {
		t.Errorf("status: %q", out)
	}
	mm.spawningOffRoomsUntil[201] = time.Now().Add(-time.Second)
	check("room expired", false, false)
	if out := run(); !strings.Contains(out, "No individual rooms") {
		t.Errorf("status after expiry: %q", out)
	}

	if out := run("WORLD", "OFF"); !strings.Contains(out, "for 30 minutes") {
		t.Errorf("world off: %q", out)
	}
	check("world off", true, true)
	if d := time.Until(mm.spawningOffWorldUntil); d < 29*time.Minute || d > 30*time.Minute {
		t.Errorf("world off lasts %v", d)
	}
	if out := run(); !strings.Contains(out, "World spawning: off (30 minutes left)") {
		t.Errorf("status: %q", out)
	}
	mm.spawningOffWorldUntil = time.Now().Add(-time.Second)
	check("world expired", false, false)

	run("WORLD", "OFF")
	run("ROOM", "OFF")
	run("WORLD", "ON")
	check("world on, room still off", true, false)
	run("ROOM", "ON")
	check("room on", false, false)
}
