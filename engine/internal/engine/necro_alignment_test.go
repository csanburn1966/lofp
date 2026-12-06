package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestNecromancyAlignment casts spells from the alignment table with the roll
// forced to land: a cure that cures raises alignment, one with nothing to cure
// doesn't, Animate Skeleton lowers it, and the neutral spells aren't listed.
func TestNecromancyAlignment(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	defer func(f func(int) int) { alignmentRoll = f }(alignmentRoll)
	alignmentRoll = func(int) int { return 0 }

	p := e.CreateNewPlayer(ctx, "Necro", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	p.IsGM = true
	p.Mana, p.MaxMana = 500, 500
	cast := func(spell int, args ...string) string {
		p.PreparedSpell = spell
		p.RoundTimeExpiry = time.Time{}
		return strings.Join(e.doCastSpell(ctx, p, args).Messages, "\n")
	}

	p.Poisoned, p.PoisonLevel = true, 5
	out := cast(303)
	if p.Alignment != 1 || !strings.Contains(out, "pleasure of the gods") {
		t.Errorf("Cure Poison on a poisoned caster: alignment %d, %q", p.Alignment, out)
	}
	out = cast(303) // nothing left to cure
	if p.Alignment != 1 {
		t.Errorf("Cure Poison with nothing to cure shifted alignment to %d: %q", p.Alignment, out)
	}

	out = cast(306)
	if p.Alignment != 0 || !strings.Contains(out, "displeasure of the gods") {
		t.Errorf("Animate Skeleton: alignment %d, %q", p.Alignment, out)
	}
	out = cast(306) // already has a summoned creature: no effect
	if p.Alignment != 0 {
		t.Errorf("failed Animate Skeleton shifted alignment to %d: %q", p.Alignment, out)
	}

	for _, id := range []int{353, 311} {
		if _, ok := necromancyAlignment[id]; ok {
			t.Errorf("spell %d should be neutral", id)
		}
	}
	for id, a := range necromancyAlignment {
		want := 50
		if id == 306 || id == 307 {
			want = 100
		}
		if a.odds != want {
			t.Errorf("spell %d odds 1 in %d, want %d", id, a.odds, want)
		}
	}
}
