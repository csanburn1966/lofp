package engine

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestMagicResistUncapped: RESIST weighs against the caster's Spellcraft rating
// with no cap on the penalty, as DEFENSE does against a weapon. Baron Ember
// (RESIST 250) is out of reach of an 18-Spellcraft caster and needs about 40.
func TestMagicResistUncapped(t *testing.T) {
	chance := func(spellcraft, resist int) int {
		p := &Player{Skills: map[int]int{23: spellcraft}, Empathy: 70}
		magicResisted(p, 1, 95, resist)
		return p.castResistChance
	}
	for _, c := range []struct{ sc, resist, want int }{
		{18, 250, 5},  // rating 154: gap 96
		{25, 250, 34}, // rating 189
		{30, 250, 59}, // rating 214
		{40, 250, 95}, // rating 264 out-rates the baron: no help past 95
		{18, 154, 95}, // matched rating costs nothing
		{18, 1000, 5}, // floor
	} {
		if got := chance(c.sc, c.resist); got != c.want {
			t.Errorf("Spellcraft %d vs RESIST %d: chance %d, want %d", c.sc, c.resist, got, c.want)
		}
	}

	// Tally across targets: same chance kept, differing chances give -1.
	p := &Player{Skills: map[int]int{23: 18}, Empathy: 70}
	magicResisted(p, 50, 95, 250)
	magicResisted(p, 50, 95, 100)
	if p.castResistChecks != 2 || p.castResistFails != 1 || p.castResistChance != -1 {
		t.Errorf("tally = %d checks, %d fails, chance %d", p.castResistChecks, p.castResistFails, p.castResistChance)
	}
}

// TestCastReadoutShowsChanceVsTarget: casting at Baron Ember shows the chance
// against him, and the readout's Success/Failure agrees with the roll and with
// whether he resisted.
func TestCastReadoutShowsChanceVsTarget(t *testing.T) {
	b := newBatchEnv(t)
	baron := b.monster(9821, batchForest)
	baron.MaxHP, baron.CurrentHP = 1<<30, 1<<30
	p := b.player("Mage")
	p.Skills[23] = 25 // Spellcraft: base chance 95, 34% against RESIST 250
	p.Skills[7] = 50  // Conjuration
	p.Empathy = 70
	p.KnownSpells = map[int]bool{131: true}
	re := regexp.MustCompile(`\[Success: (\d+)%, Roll (\d+)\] (\w+)`)
	seen := map[string]bool{}
	for i := 0; i < 300; i++ {
		p.Mana, p.PreparedSpell, p.RoundTimeExpiry = 1000, 131, p.RoundTimeExpiry.AddDate(-1, 0, 0)
		res := b.e.doCastSpell(b.ctx, p, []string{"baron"})
		out := strings.Join(res.Messages, "\n")
		m := re.FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("no readout:\n%s", out)
		}
		chance, _ := strconv.Atoi(m[1])
		roll, _ := strconv.Atoi(m[2])
		if roll >= 100 || roll > 95 {
			continue // fumble or plain Spellcraft failure
		}
		if chance != 34 {
			t.Fatalf("readout chance %d, want 34 vs Baron Ember:\n%s", chance, out)
		}
		resisted := strings.Contains(out, "resists")
		if (roll > chance) != resisted || resisted != (m[3] == "Failure") {
			t.Fatalf("roll %d vs %d%%, resisted=%v, readout %q:\n%s", roll, chance, resisted, m[3], out)
		}
		seen[m[3]] = true
	}
	if !seen["Success"] || !seen["Failure"] {
		t.Errorf("outcomes seen: %v", seen)
	}
}

// TestMultiTargetAllResistedIsFailure: Chain Lightning through a TARGET list
// that every creature resists lands nothing, so the readout says Failure, not
// Success followed by "but it resists!".
func TestMultiTargetAllResistedIsFailure(t *testing.T) {
	b := newBatchEnv(t)
	baron := b.monster(9821, batchForest)
	p := b.player("Mage")
	p.Skills[23], p.Skills[7], p.Empathy = 18, 50, 70 // 5% against RESIST 250
	p.KnownSpells = map[int]bool{132: true}
	for i := 0; i < 200; i++ {
		p.Targets = []int{baron.ID}
		p.Mana, p.PreparedSpell, p.RoundTimeExpiry = 1000, 132, p.RoundTimeExpiry.AddDate(-1, 0, 0)
		out := strings.Join(b.e.doCastSpell(b.ctx, p, nil).Messages, "\n")
		if strings.Contains(out, "but it resists!") {
			if !strings.Contains(out, "[Success: 5%,") || !strings.Contains(out, "] Failure.") {
				t.Fatalf("all targets resisted but readout isn't a 5%% failure:\n%s", out)
			}
			return
		}
	}
	t.Fatal("baron never resisted in 200 casts")
}
