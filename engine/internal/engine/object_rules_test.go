package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

// TestObjectRulesShownOnce checks that item 925 ("the object", DRUID.SC9) stops
// showing its rules once they've been read through: the mark is ITEMVAL3 on the
// item, which survives logout, not FLAG3, which is zeroed on every room entry.
func TestObjectRulesShownOnce(t *testing.T) {
	r, err := scriptparser.ParseConfig("../../../original/scripts/LEGENDS.CFG")
	if err != nil {
		t.Fatalf("parse scripts: %v", err)
	}
	e := NewGameEngine(nil, &gameworld.ParsedData{
		Rooms: r.Rooms, Items: r.Items, Monsters: r.Monsters, Nouns: r.Nouns,
		Adjectives: r.Adjectives, Variables: r.Variables, Macros: r.Macros,
		StartRoom: r.StartRoom, BumpRoom: r.BumpRoom,
	})
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Testy", "Newcomer", 1, 0, nil)
	p.RoomNumber = 917
	p.Inventory = []InventoryItem{{Archetype: 925, Val1: -1, Val2: -1, Val3: -1, Val4: -1, Val5: -1}}
	const rules = "You listen to the object intently."
	tap := func() string {
		return strings.Join(e.ProcessCommand(ctx, p, "tap object").Messages, "\n")
	}

	if out := tap(); !strings.Contains(out, rules) {
		t.Fatalf("first use should show the rules:\n%s", out)
	}
	for i := 0; i < 7 && p.Inventory[0].Val3 != 7; i++ {
		tap()
	}
	if p.Inventory[0].Val3 != 7 {
		t.Fatalf("finishing the rules should set ITEMVAL3 to 7, got %d", p.Inventory[0].Val3)
	}

	// Logging in or changing rooms zeroes FLAG1-4; the rules must stay gone.
	e.RunEntryScripts(p, e.rooms[p.RoomNumber])
	if out := tap(); strings.Contains(out, rules) || !strings.Contains(out, "You puff your cheeks out!") {
		t.Errorf("rules shown again after re-entry:\n%s", out)
	}
}
