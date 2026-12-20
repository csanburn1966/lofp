package engine

import (
	"context"
	"strings"
	"testing"
)

// TestThesniaLeafFirstBite eats a fresh thesnia leaf (278, ADJ3 397). Its
// root-level IFVAR stamps ITEMVAL3 = 403 on the carried leaf, which EAT mistook
// for the script having eaten it: the first EAT said nothing and did nothing.
func TestThesniaLeafFirstBite(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Leaf", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	p.Inventory = []InventoryItem{{Archetype: 278, Adj3: 397}, {Archetype: 278, Adj3: 397}}
	for n, want := range []string{"(3 bites remaining)", "(2 bites remaining)", "(1 bites remaining)", "You finish eating"} {
		out := strings.Join(e.doEat(ctx, p, []string{"thesnia", "leaf"}).Messages, "\n")
		if !strings.Contains(out, want) || !strings.Contains(out, "thoughts of others") {
			t.Errorf("bite %d: got %q, want %q and the mindlink line", n+1, out, want)
		}
	}
	if len(p.Inventory) != 1 || p.Inventory[0].Val2 != 0 {
		t.Errorf("inventory after one leaf: %+v", p.Inventory)
	}
}
