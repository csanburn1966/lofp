package engine

import (
	"strings"
	"testing"
)

// TestBackstabBypassesGuard: a guard monster (GUARD <mnumber>) steps in front of
// an ordinary attack on its charge, but a backstab from hiding is a surprise the
// guard never sees, so it lands on the intended target.
func TestBackstabBypassesGuard(t *testing.T) {
	b := newBatchEnv(t)
	if b.e.monsters[241].GuardItem != 242 {
		t.Fatalf("warrior darakoth 241 GUARD = %d, want 242", b.e.monsters[241].GuardItem)
	}
	// Take the magic-weapon requirement off both: not what's under test.
	b.e.monsters[241].MagicWeapon, b.e.monsters[242].MagicWeapon = 0, 0
	p := b.player("Vex")
	guard := b.monster(241, batchForest)
	flag := b.monster(242, batchForest)
	guardID, flagID := guard.ID, flag.ID
	p.Skills[2] = 10                          // Backstab
	p.Wielded = &InventoryItem{Archetype: 12} // puncture weapon

	// Backstab from hiding: no guard intervention, the karanik is engaged.
	p.Hidden = true
	got := b.do(p, "backstab karanik")
	if strings.Contains(b.sent["Vex"]+got, "is now guarding") {
		t.Errorf("guard intercepted a hidden backstab:\n%s", got)
	}
	if !containsInt(p.AdvancedOnMonsters, flagID) || containsInt(p.AdvancedOnMonsters, guardID) {
		t.Errorf("backstab engaged %v, want karanik %d only:\n%s", p.AdvancedOnMonsters, flagID, got)
	}

	// An open attack is still redirected to the guard.
	p.Hidden = false
	b.sent["Vex"] = ""
	b.do(p, "attack karanik")
	b.want(b.sent["Vex"], "is now guarding")
}
