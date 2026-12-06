package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// plainArch finds an unscripted item archetype of the given type, lighter
// than maxWeight (0 = any), so tests don't trip over item scripts.
func plainArch(t *testing.T, e *GameEngine, typ string, maxWeight int) int {
	t.Helper()
	best := 0
	for n, d := range e.items {
		if d.Type != typ || len(d.Scripts) > 0 || d.Weight <= 0 || (maxWeight > 0 && d.Weight >= maxWeight) {
			continue
		}
		if containsFlag(d.Flags, "SHIELDGRIP") {
			continue
		}
		if best == 0 || n < best {
			best = n
		}
	}
	if best == 0 {
		t.Fatalf("no plain %s item", typ)
	}
	return best
}

func TestCantNeedsLegerdemainSix(t *testing.T) {
	p := &Player{Skills: map[int]int{5: 10}}
	if CanCant(p) {
		t.Error("Climbing gave cant")
	}
	p.Skills = map[int]int{21: 5, 33: 10}
	if CanCant(p) {
		t.Error("Legerdemain 5 gave cant")
	}
	p.Skills[21] = 6
	if !CanCant(p) {
		t.Error("Legerdemain 6 didn't give cant")
	}
	if checkPrerequisite(&Player{Skills: map[int]int{5: 3}}, 21) {
		t.Error("Legerdemain trainable without Stealth")
	}
	if !checkPrerequisite(&Player{Skills: map[int]int{33: 1}}, 21) {
		t.Error("Legerdemain not trainable with Stealth")
	}
}

func TestTwoWeaponAndTwoHandedRules(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	sword := 1
	swordW := e.items[sword].Weight
	dagger := plainArch(t, e, "PUNCTURE_WEAPON", swordW)
	mace := plainArch(t, e, "CRUSH_WEAPON", 0)
	bow := plainArch(t, e, "BOW_WEAPON", 0)
	pole := plainArch(t, e, "POLE_WEAPON", 0)
	shield := 1060
	newP := func(items ...int) *Player {
		p := e.CreateNewPlayer(ctx, "Hands", "Test", RaceHuman, GenderMale, nil)
		p.Skills[1] = 10
		for _, a := range items {
			p.Inventory = append(p.Inventory, InventoryItem{Archetype: a})
		}
		return p
	}
	wield := func(p *Player, arch int) string {
		p.RoundTimeExpiry = time.Time{}
		return strings.Join(e.doWield(ctx, p, []string{e.itemNoun(arch)}).Messages, "\n")
	}

	// Edged pair works.
	p := newP(sword, dagger)
	wield(p, sword)
	wield(p, dagger)
	if p.OffHand == nil || p.OffHand.Archetype != dagger {
		t.Fatalf("sword + dagger: off hand %+v", p.OffHand)
	}

	// A mace can't be paired: it replaces the main-hand weapon instead.
	p = newP(sword, mace)
	wield(p, sword)
	out := wield(p, mace)
	if p.Wielded.Archetype != mace || p.OffHand != nil || !strings.Contains(out, "Crushing weapons can't be used with the Two Weapons skill") {
		t.Errorf("sword then mace: main %d off %+v, %q", p.Wielded.Archetype, p.OffHand, out)
	}
	// Mace in the main hand: a dagger doesn't go to the off hand either.
	p = newP(mace, dagger)
	wield(p, mace)
	wield(p, dagger)
	if p.OffHand != nil {
		t.Errorf("mace then dagger went to the off hand")
	}
	// An old crushing pair gets no off-hand attack.
	if twoWeaponPairAllowed(e.items[mace], e.items[dagger]) || !twoWeaponPairAllowed(e.items[sword], e.items[dagger]) {
		t.Error("twoWeaponPairAllowed wrong")
	}

	// Bow and polearm: nothing in the off hand, either order.
	for _, two := range []int{bow, pole} {
		p = newP(shield, two)
		wield(p, shield)
		out = wield(p, two)
		if p.Wielded != nil || !strings.Contains(out, "both hands free") {
			t.Errorf("%s with a shield held: %q", e.itemNoun(two), out)
		}
		p = newP(two, shield)
		wield(p, two)
		out = wield(p, shield)
		if p.OffHand != nil || !strings.Contains(out, "both hands") {
			t.Errorf("shield with %s wielded: %q", e.itemNoun(two), out)
		}
		// A shield already held beside one (from before) gives no defense.
		p.OffHand = &InventoryItem{Archetype: shield}
		if b := shieldDefenseBonus(p, e.items); b != 0 {
			t.Errorf("shield beside %s gives %d", e.itemNoun(two), b)
		}
	}
}

func TestCombatManeuveringCarryAndOverloadedMoves(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Mule", "Test", RaceHuman, GenderMale, nil)
	base := carryCapacity(p)
	p.Skills[10] = 4
	if got := carryCapacity(p); got != base+20 {
		t.Errorf("CM 4 capacity %d, want %d", got, base+20)
	}

	// Overloaded: each move costs 1 fatigue; none left, no move.
	room := e.rooms[p.RoomNumber]
	var dir string
	for d := range room.Exits {
		dir = d
		break
	}
	if dir == "" {
		t.Skip("start room has no exits")
	}
	anvil := plainArch(t, e, "MISC", 0)
	for _, d := range e.items {
		if len(d.Scripts) == 0 && d.Weight > e.items[anvil].Weight {
			anvil = d.Number
		}
	}
	for e.playerLoad(p) <= carryCapacity(p) {
		p.Inventory = append(p.Inventory, InventoryItem{Archetype: anvil})
	}
	p.Fatigue = 1
	start := p.RoomNumber
	e.doMove(ctx, p, dir)
	if p.RoomNumber == start || p.Fatigue != 0 {
		t.Fatalf("overloaded move: room %d fatigue %d", p.RoomNumber, p.Fatigue)
	}
	back := p.RoomNumber
	var dir2 string
	for d := range e.rooms[back].Exits {
		dir2 = d
		break
	}
	out := strings.Join(e.doMove(ctx, p, dir2).Messages, "\n")
	if p.RoomNumber != back || !strings.Contains(out, "too exhausted") {
		t.Errorf("no fatigue left: moved to %d, %q", p.RoomNumber, out)
	}
	// Under the limit, moving is free.
	p.Inventory = nil
	p.Fatigue = 5
	e.doMove(ctx, p, dir2)
	if p.Fatigue != 5 {
		t.Errorf("unloaded move cost fatigue: %d", p.Fatigue)
	}
}

func TestJewelerEssenceCharges(t *testing.T) {
	sawExceptional := false
	for i := 0; i < 2000; i++ {
		c, ex := jewelerEssenceCharges(20) // 4 steps of 5 ranks
		lo, hi := 9, 14
		if ex {
			lo, hi = 13, 18
			sawExceptional = true
		}
		if c < lo || c > hi {
			t.Fatalf("skill 20 charges %d (exceptional %v)", c, ex)
		}
	}
	if !sawExceptional {
		t.Error("no exceptional roll in 2000 tries")
	}
	if c, _ := jewelerEssenceCharges(0); c < 5 || c > 10 {
		t.Errorf("skill 0 charges %d", c)
	}
}

func TestWandsAndRodsNeedSpellcraft(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Waver", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	// Wand (156) holding Mystic Armor with charges; amulet (183) likewise.
	p.Inventory = []InventoryItem{{Archetype: 156, Val2: 5, Val3: 102}}
	out := strings.Join(e.doItemInteraction(ctx, p, "WAVE", []string{"wand"}).Messages, "\n")
	if !strings.Contains(out, "Without training in Spellcraft") || p.Inventory[0].Val2 != 5 {
		t.Errorf("wand without Spellcraft: %q, charges %d", out, p.Inventory[0].Val2)
	}
	p.Skills[23] = 1
	out = strings.Join(e.doItemInteraction(ctx, p, "WAVE", []string{"wand"}).Messages, "\n")
	if strings.Contains(out, "Without training in Spellcraft") || p.Inventory[0].Val2 != 4 {
		t.Errorf("wand with Spellcraft: %q, charges %d", out, p.Inventory[0].Val2)
	}
	// Magic jewelry doesn't need it.
	p.Skills[23] = 0
	p.Worn = []InventoryItem{{Archetype: 183, Val2: 5, Val3: 102, WornSlot: "neck"}}
	out = strings.Join(e.doItemInteraction(ctx, p, "RUB", []string{"amulet"}).Messages, "\n")
	if strings.Contains(out, "Spellcraft") {
		t.Errorf("amulet asked for Spellcraft: %q", out)
	}
}
