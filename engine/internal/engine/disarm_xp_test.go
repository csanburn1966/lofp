package engine

import (
	"testing"
	"time"
)

// TestDisarmGrantsExperience: a successful disarm earns 250 XP per step of trap
// complexity; finding the trap earns nothing.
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
	for _, code := range []int{1, 4, 9, 13} {
		for tries := 0; ; tries++ {
			if tries > 50 {
				t.Fatalf("trap %d never disarmed", code)
			}
			p.Inventory = []InventoryItem{{Archetype: arch, Val4: code, State: "CLOSED"}}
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
				if want := 250 * trapComplexity(code); p.Experience-before != want {
					t.Errorf("trap %d: got %d XP, want %d", code, p.Experience-before, want)
				}
				break
			}
		}
	}
}
