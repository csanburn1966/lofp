package engine

import (
	"context"
	"strings"
	"testing"
)

// TestWearSlotConflictNamesItems: a full slot names what's worn there.
func TestWearSlotConflictNamesItems(t *testing.T) {
	e := loadFeastEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Wearer", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	// One-item slot: head.
	p.Worn = []InventoryItem{{Archetype: 9611, Adj3: 259, WornSlot: "WORN_HEAD"}}
	p.Inventory = []InventoryItem{{Archetype: 9611, Adj3: 152}}
	if out := feastCmd(e, p, "wear green cap"); out != "You already have a red stocking cap worn on your head." {
		t.Errorf("head: %q", out)
	}
	// Two-item slot (WORN_DON) with no slot phrase: lists both.
	p.Worn = []InventoryItem{{Archetype: 9613, Adj3: 594, WornSlot: "WORN_DON"}, {Archetype: 9621, Adj3: 448, WornSlot: "WORN_DON"}}
	p.Inventory = []InventoryItem{{Archetype: 9620, Adj3: 292}}
	if out := feastCmd(e, p, "wear pendant"); out != "You already have a plaid woolen scarf and an enamelled holly pin worn there." {
		t.Errorf("don: %q", out)
	}
	// Room left: wearing still works.
	p.Worn = p.Worn[:1]
	if out := feastCmd(e, p, "wear pendant"); !strings.Contains(strings.ToLower(out), "pendant") || len(p.Worn) != 2 {
		t.Errorf("wear with room: %q, worn %d", out, len(p.Worn))
	}
}
