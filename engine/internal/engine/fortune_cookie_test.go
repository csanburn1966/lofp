package engine

import (
	"context"
	"strings"
	"testing"
)

// TestFortuneCookie eats item 790 with its fortune (ITEMADJ3 685). The script
// removes the cookie itself without a CLEARVERB, so the eat command must not
// remove another item (or index past the end when the cookie is the last one),
// and each fortune goes to the GMs as well.
func TestFortuneCookie(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Cookie", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	cookie := InventoryItem{Archetype: 790, Adj3: 685}
	other := InventoryItem{Archetype: 1680, Adj1: 1236}

	for n := 0; n < 30; n++ {
		// Cookie last: used to panic (slice bounds out of range).
		p.Inventory = []InventoryItem{other, cookie}
		res := e.doEat(ctx, p, []string{"cookie"})
		if len(p.Inventory) != 1 || p.Inventory[0].Archetype != other.Archetype {
			t.Fatalf("cookie last: inventory after eating %+v", p.Inventory)
		}
		out := strings.Join(res.Messages, "\n")
		if !strings.Contains(out, "read the fortune inside") {
			t.Fatalf("no fortune: %q", out)
		}
		if len(res.GMBroadcast) != 1 || !strings.Contains(res.GMBroadcast[0], "Cookie's fortune is, \"") {
			t.Fatalf("GM messages %q for %q", res.GMBroadcast, out)
		}
		fortune := res.Messages[len(res.Messages)-1]
		if !strings.HasSuffix(res.GMBroadcast[0], fortune) {
			t.Errorf("GM message %q doesn't match fortune %q", res.GMBroadcast[0], fortune)
		}

		// Cookie first: used to delete the item after it as well.
		p.Inventory = []InventoryItem{cookie, other}
		e.doEat(ctx, p, []string{"cookie"})
		if len(p.Inventory) != 1 || p.Inventory[0].Archetype != other.Archetype {
			t.Fatalf("cookie first: inventory after eating %+v", p.Inventory)
		}
	}

	// A plain cookie (no fortune) still takes bites through its CLEARVERB branch.
	p.Inventory = []InventoryItem{{Archetype: 790, Val2: 3}}
	out := strings.Join(e.doEat(ctx, p, []string{"cookie"}).Messages, "\n")
	if !strings.Contains(out, "wonderful taste sensation") || len(p.Inventory) != 1 || p.Inventory[0].Val2 != 2 {
		t.Errorf("plain cookie: %q, inventory %+v", out, p.Inventory)
	}
	// A fresh one counts down from PARAMETER1 (6) and is gone after the last bite.
	p.Inventory = []InventoryItem{{Archetype: 790}}
	for n := 1; n <= 6; n++ {
		if len(p.Inventory) != 1 {
			t.Fatalf("cookie gone after %d bites", n-1)
		}
		out = strings.Join(e.doEat(ctx, p, []string{"cookie"}).Messages, "\n")
	}
	if len(p.Inventory) != 0 || !strings.Contains(out, "last crumb") {
		t.Errorf("after 6 bites: %q, inventory %+v", out, p.Inventory)
	}
}
