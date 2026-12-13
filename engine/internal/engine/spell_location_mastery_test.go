package engine

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMasteryDamageBonusIsTwoPercentPerRankRoundedUp(t *testing.T) {
	p := &Player{}
	for _, tc := range []struct{ rolled, rank, want int }{
		{7, 0, 0},   // no mastery
		{5, 1, 1},   // level 1 spell, 1 rank: 0.1 rounds up to 1
		{9, 2, 1},   // level 1 spell fully mastered (2 ranks): 0.36 -> 1
		{9, 3, 1},   // level 2 spell fully mastered (3 ranks): 0.54 -> 1
		{20, 10, 4}, // Freezing Sphere avg roll at full mastery: +20%
		{30, 10, 6},
		{35, 24, 17}, // Chain Lightning avg roll at full mastery: +48%
		{0, 5, 0},    // nothing to add to
	} {
		if got := masteryDamageBonus(tc.rolled, tc.rank, p); got != tc.want {
			t.Errorf("masteryDamageBonus(%d, rank %d) = %d, want %d", tc.rolled, tc.rank, got, tc.want)
		}
	}
	p.HasteExpiry = time.Now().Add(time.Minute)
	if got := masteryDamageBonus(20, 10, p); got != 0 {
		t.Errorf("hasted caster got mastery bonus %d", got)
	}
	p.HasteExpiry = time.Time{}
	p.SlowExpiry = time.Now().Add(time.Minute)
	if got := masteryDamageBonus(20, 10, p); got != 0 {
		t.Errorf("slowed caster got mastery bonus %d", got)
	}
}

// TestSlowCancelsMastery: LEGENDS.DOC says mastery's mana and effectiveness
// advantages are lost under "any time-altering spell (such as Haste or Slow)".
func TestSlowCancelsMastery(t *testing.T) {
	p := &Player{SlowExpiry: time.Now().Add(time.Minute)}
	if !masteryNegated(p) {
		t.Fatal("slowed player's mastery not negated")
	}
	if got := effectiveCastTime(&spellRegistry[0], 5, p); got != 6 {
		t.Errorf("slowed mastered prep = %d, want 6 (mastery cancelled, then doubled)", got)
	}
	if msg := hasteNegatesMasteryMsg(p); !strings.Contains(msg, "slow") {
		t.Errorf("slowed caster told %q", msg)
	}
	disc := &PsiDiscipline{PsiCost: 10}
	if got := playerPsiCost(p, disc); got != 10 {
		t.Errorf("slowed psi cost = %d, want full 10", got)
	}
	if got := psiMasteryDamageBonus(4, p); got != 0 {
		t.Errorf("slowed psi mastery bonus = %d, want 0", got)
	}
}

func TestSpellLocationScale(t *testing.T) {
	want := map[string]int{"head": 40, "body": 40, "back": 40, "right arm": 20, "left leg": 20, "right hand": 10, "left hand": 10,
		"right foreleg": 20, "left foreleg": 20, "right hind leg": 20, "left hind leg": 20, "right leg": 20, "left arm": 20, "left paw": 10, "tail": 10, "right paw": 10}
	seen := map[string]bool{}
	for i := 0; i < 5000; i++ {
		for _, bt := range []string{"HUMAN", "ANIMAL"} {
			part, dmg := rollSpellHit(bt, 20)
			w, ok := want[part]
			if !ok {
				t.Fatalf("unexpected part %q", part)
			}
			if dmg != w {
				t.Fatalf("%s hit for 20 scaled to %d, want %d", part, dmg, w)
			}
			seen[part] = true
		}
	}
	if len(seen) < 10 {
		t.Errorf("only saw parts %v", seen)
	}
	if _, d := rollSpellHit("HUMAN", 1); d < 1 {
		t.Errorf("a 1-damage spell scaled to %d; must stay at least 1", d)
	}
	if _, d := rollSpellHit("HUMAN", 0); d != 0 {
		t.Errorf("0 damage scaled to %d", d)
	}
}

func TestSpellPrepIsThreeSecondsForEverySpell(t *testing.T) {
	p := &Player{}
	for i := range spellRegistry {
		sp := &spellRegistry[i]
		if got := effectiveCastTime(sp, 0, p); got != 3 {
			t.Fatalf("%s unmastered prep = %d, want 3", sp.Name, got)
		}
		if got := effectiveCastTime(sp, 1, p); got != 2 {
			t.Fatalf("%s mastered prep = %d, want 2", sp.Name, got)
		}
	}
	p.HasteExpiry = time.Now().Add(time.Minute)
	if got := effectiveCastTime(&spellRegistry[0], 5, p); got != 1 {
		t.Errorf("hasted prep = %d, want 1", got)
	}
	p.HasteExpiry = time.Time{}
	p.SlowExpiry = time.Now().Add(time.Minute)
	if got := effectiveCastTime(&spellRegistry[0], 0, p); got != 6 {
		t.Errorf("slowed prep = %d, want 6", got)
	}
}

// TestSpellDamageFollowsHitLocation casts Freezing Sphere and Call Meteor at a
// creature and checks every damage line: the number fits the location shown
// (head/body/back double, limbs as rolled, hands/paws/tail half) and is exactly
// what the creature lost.
func TestSpellDamageFollowsHitLocation(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Chandra")
	def := 0
	for num, d := range b.e.monsters {
		if d.MagicResist == 0 && len(d.Immunities) == 0 && d.Body > 0 && (def == 0 || num < def) {
			def = num
		}
	}
	if def == 0 {
		t.Fatal("no plain monster to target")
	}
	name := strings.ToLower(b.e.monsters[def].Name)
	scale := func(part string) int {
		switch part {
		case "head", "body", "back":
			return 200
		case "right hand", "left hand", "right paw", "left paw", "tail":
			return 50
		}
		return 100
	}
	dmgLine := regexp.MustCompile(`(?:burn|blast|blow|shock|strike) to ([a-z ]+)\. \[(\d+) Damage\]`)
	for _, tc := range []struct {
		spell, mastery int
	}{{121, 0}, {121, 10}, {112, 0}} {
		sp := FindSpellByID(tc.spell)
		p.SpellMastery = map[int]int{tc.spell: tc.mastery}
		hits := 0
		for i := 0; i < 300 && hits < 60; i++ {
			b.e.monsterMgr.instances = nil
			m := b.monster(def, p.RoomNumber)
			m.CurrentHP, m.MaxHP = 100000, 100000
			o := out(b.cast(p, tc.spell, name))
			if strings.Contains(o, "Spectacular") {
				continue
			}
			lines := dmgLine.FindAllStringSubmatch(o, -1)
			if len(lines) == 0 {
				continue
			}
			total := 0
			for _, l := range lines {
				n, _ := strconv.Atoi(l[2])
				lo := sp.DmgMin
				hi := sp.DmgMax + masteryDamageBonus(sp.DmgMax, tc.mastery, p)
				lo, hi = max(1, lo*scale(l[1])/100), hi*scale(l[1])/100
				if n < lo || n > hi {
					t.Errorf("%s (mastery %d) hit %s for %d, want %d-%d", sp.Name, tc.mastery, l[1], n, lo, hi)
				}
				total += n
			}
			if lost := 100000 - m.CurrentHP; lost != total {
				t.Errorf("%s: lines say %d damage, creature lost %d\n%s", sp.Name, total, lost, o)
			}
			hits++
		}
		if hits < 30 {
			t.Errorf("%s: only %d damaging casts out of 300", sp.Name, hits)
		}
	}
}
