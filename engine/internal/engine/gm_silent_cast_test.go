package engine

import (
	"testing"
	"time"
)

// Casting under @invis marks the result GM-only, keeps the GM hidden, and spells
// that message players directly skip everyone but GMs.
func TestInvisibleGMCast(t *testing.T) {
	b := newBatchEnv(t)
	gm, bob, other := b.player("Gmcaster"), b.player("Bob"), b.player("Othergm")
	gm.IsGM, other.IsGM = true, true
	b.do(gm, "@invis")
	cast := func(spell int, target string) *CommandResult {
		gm.PreparedSpell, gm.RoundTimeExpiry = spell, time.Time{}
		b.sent = map[string]string{}
		return b.e.ProcessCommand(b.ctx, gm, "cast "+target)
	}

	bob.BodyPoints = 10
	if res := cast(316, "bob"); !res.GMOnlyEcho || len(res.TargetMsg) == 0 || bob.BodyPoints <= 10 {
		t.Errorf("heal: GMOnlyEcho %v, target msg %q, BP %d", res.GMOnlyEcho, res.TargetMsg, bob.BodyPoints)
	}
	if !gm.Hidden || !gm.GMInvis {
		t.Error("casting revealed the GM")
	}
	if res := b.e.ProcessCommand(b.ctx, gm, "prepare 316"); !res.GMOnlyEcho {
		t.Error("prepare isn't GM-only")
	}

	for _, spell := range []int{230, 406, 138} { // Disjunction, Dispel Invisibility, Energy Maelstrom
		bob.Invisible = true
		cast(spell, "")
		if b.sent["Bob"] != "" || b.sent["Othergm"] == "" {
			t.Errorf("spell %d: Bob got %q, the other GM %q", spell, b.sent["Bob"], b.sent["Othergm"])
		}
	}

	b.do(gm, "@vis")
	if res := cast(230, ""); res.GMOnlyEcho || b.sent["Bob"] == "" {
		t.Error("a visible GM's cast was silenced")
	}
}
