package engine

import (
	"testing"
	"time"
)

// TestDisarmGrantsExperience: a successful disarm earns 25 XP per trap level,
// whatever the kind of trap (level 0 counts as 1, levels cap at 50); finding the
// trap earns nothing.
func TestDisarmGrantsExperience(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Rogue")
	p.Skills[12] = 20
	p.BodyPoints, p.MaxBodyPoints = 100000, 100000
	var arch int
	for n, d := range b.e.items {
		if d.Type != "LIQCONTAINER" && d.Container == "IN" && containsFlag(d.Flags, "OPENABLE") && b.e.getItemNounName(d) == "chest" {
			arch = n
			break
		}
	}
	if arch == 0 {
		t.Fatal("no chest archetype")
	}
	for _, tc := range []struct{ code, level, want int }{
		{1, 1, 25}, {13, 1, 25}, {1, 0, 25}, {4, 10, 250}, {9001, 20, 500}, {9, 9350, 1250},
	} {
		code := tc.code
		for tries := 0; ; tries++ {
			if tries > 50 {
				t.Fatalf("trap %d level %d never disarmed", code, tc.level)
			}
			p.Inventory = []InventoryItem{{Archetype: arch, Val4: code, TrapLevel: tc.level, State: "CLOSED"}}
			p.RoundTimeExpiry = time.Time{}
			before := p.Experience
			b.e.doDisarm(b.ctx, p, []string{"chest"}) // find
			if !p.Inventory[0].TrapFound {
				t.Fatalf("trap %d not found", code)
			}
			if xp := p.Experience - before; xp != 0 {
				t.Fatalf("finding trap %d gave %d XP", code, xp)
			}
			p.RoundTimeExpiry = time.Time{}
			b.e.doDisarm(b.ctx, p, []string{"chest"})
			if len(p.Inventory) == 1 && p.Inventory[0].Val4 == 0 && p.Experience > before {
				if got := p.Experience - before; got != tc.want {
					t.Errorf("trap %d level %d: got %d XP, want %d", code, tc.level, got, tc.want)
				}
				break
			}
		}
	}
}

// TestChestTrapLevel: a trapped chest carries its monster's treasure level, and
// keeps it when picked up and dropped.
func TestChestTrapLevel(t *testing.T) {
	b := newBatchEnv(t)
	for i := 0; i < 500; i++ {
		ri := b.e.randomChestDrop(17)
		if ri == nil {
			t.Fatal("no chest")
		}
		if ri.Val4 == 0 {
			if ri.TrapLevel != 0 {
				t.Fatalf("untrapped chest has trap level %d", ri.TrapLevel)
			}
			continue
		}
		if ri.TrapLevel != 17 {
			t.Fatalf("trap level %d, want 17", ri.TrapLevel)
		}
		ii := inventoryFromRoomItem(ri)
		if back := roomItemFromInventory(&ii); ii.TrapLevel != 17 || back.TrapLevel != 17 {
			t.Fatalf("trap level lost: carried %d, dropped %d", ii.TrapLevel, back.TrapLevel)
		}
		return
	}
	t.Fatal("no trapped chest in 500 drops")
}
