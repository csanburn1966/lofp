package engine

import (
	"strings"
	"testing"
)

// TestTrapCommand: TRAP <container> WITH <trap> arms a closed container from a
// TYPE TRAP item (poison needle 190: PARAMETER1 1, PARAMETER2 1), which then
// springs when opened, and DISARM pays nothing for a player-set trap.
func TestTrapCommand(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Setter")
	p.Perception = 100
	needle := func() { p.Inventory = append(p.Inventory, InventoryItem{Archetype: 190}) }
	chest := func() *InventoryItem {
		for i := range p.Inventory {
			if p.Inventory[i].Archetype == 88 {
				return &p.Inventory[i]
			}
		}
		return nil
	}
	p.Inventory = append(p.Inventory, InventoryItem{Archetype: 88, State: "CLOSED"})
	needle()

	b.want(b.do(p, "trap chest with needle"), "no training in Trap & Poison Lore")
	p.Skills[12] = 40
	b.want(b.do(p, "trap chest"), "Trap what with what?")
	chest().State = "OPEN"
	b.want(b.do(p, "trap chest with needle"), "close")
	chest().State = "CLOSED"

	var got string
	for i := 0; i < 20 && chest().Val4 == 0; i++ {
		if len(p.Inventory) < 2 {
			needle()
		}
		got = b.do(p, "trap chest with needle")
	}
	if chest().Val4 != 1 || chest().TrapLevel != playerTrapLevel {
		t.Fatalf("chest not armed (val4 %d): %s", chest().Val4, got)
	}
	b.want(got, "You carefully set the needle on")
	for _, ii := range p.Inventory {
		if ii.Archetype == 190 {
			t.Error("the needle wasn't used up")
		}
	}
	needle()
	b.want(b.do(p, "trap chest with needle"), "already something rigged")

	// DISARM finds it, then removes it for no experience.
	b.want(b.do(p, "disarm chest"), "You find")
	xp := p.Experience
	for i := 0; i < 30 && chest().Val4 != 0; i++ {
		b.do(p, "disarm chest")
		p.BodyPoints, p.Dead, p.Unconscious = 400, false, false
	}
	if chest().Val4 != 0 {
		t.Fatal("never disarmed")
	}
	if p.Experience != xp {
		t.Errorf("disarming your own trap paid %d XP", p.Experience-xp)
	}

	// Armed again, opening it springs the trap.
	chest().Val4, chest().TrapLevel = 1, playerTrapLevel
	got = b.do(p, "open chest")
	if chest().Val4 != 0 || !strings.Contains(strings.ToLower(got), "needle") {
		t.Errorf("open didn't spring it: %s", got)
	}

	// The gas vent (PARAMETER1 5) needs rank 5.
	p.Skills[12] = 2
	chest().State, chest().Val4 = "CLOSED", 0
	p.Inventory = append(p.Inventory, InventoryItem{Archetype: 245})
	b.want(b.do(p, "trap chest with vent"), "too complex")
}

// TestPoisonCommand: POISON (synonym ANOINT) <weapon> WITH <potion> uses a
// sip of Body Destruction I/II/III as a level 1/2/3 poison, no stronger than
// the Trap & Poison Lore rank.
func TestPoisonCommand(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Venom")
	p.Skills[12] = 2
	p.Wielded = &InventoryItem{Archetype: 503} // poniard
	p.Inventory = []InventoryItem{
		{Archetype: 158, Val2: 2, Val3: 314, Val4: 260}, // Body Destruction II
		{Archetype: 159, Val2: 1, Val3: 315, Val4: 42},  // Body Destruction III
		{Archetype: 167, Val2: 1, Val3: 316, Val4: 42},  // not a poison
	}
	// A second poniard in the pack, listed first, must not shadow the wielded one.
	p.Inventory = append([]InventoryItem{{Archetype: 503}}, p.Inventory...)
	b.want(b.do(p, "poison poniard with bottle"), "a level 2 poison, good for 7 swings")
	if weaponPoisonLevel(p.Wielded) != 2 || p.Inventory[0].Val4 != 0 {
		t.Fatalf("anointed the wrong poniard: wielded %d, packed %d", weaponPoisonLevel(p.Wielded), p.Inventory[0].Val4)
	}
	p.Inventory = p.Inventory[1:]
	p.Inventory[0].Val2 = 2
	p.Wielded.Val4, p.Wielded.PoisonSwings = 0, 0
	b.want(b.do(p, "poison poniard"), "Anoint what with what?")
	b.want(b.do(p, "poison poniard with flask"), "don't know enough about poisons")
	b.want(b.do(p, "poison poniard with vial"), "isn't a poison")
	b.want(b.do(p, "poison poniard with bottle"), "a level 2 poison, good for 7 swings")
	if weaponPoisonLevel(p.Wielded) != 2 || p.Inventory[0].Val2 != 1 || p.Wielded.PoisonSwings != 7 {
		t.Errorf("poison %d, sips left %d, swings %d", weaponPoisonLevel(p.Wielded), p.Inventory[0].Val2, p.Wielded.PoisonSwings)
	}

	// Each swing, hit or miss, uses one; the seventh clears it.
	m := b.monster(19, batchForest)
	b.do(p, "advance thug")
	for i := 1; i <= 7; i++ {
		b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(m.ID)].CurrentHP = 1000
		got := b.do(p, "attack thug")
		if p.Wielded == nil { // a weapon clash sheathed it; the swing still counted
			for j := range p.Inventory {
				if p.Inventory[j].Archetype == 503 {
					w := p.Inventory[j]
					w.State = ""
					p.Inventory = append(p.Inventory[:j], p.Inventory[j+1:]...)
					p.Wielded = &w
					break
				}
			}
		}
		if i < 7 && (p.Wielded.PoisonSwings != 7-i || weaponPoisonLevel(p.Wielded) != 2) {
			t.Fatalf("after swing %d: %d swings, level %d", i, p.Wielded.PoisonSwings, weaponPoisonLevel(p.Wielded))
		}
		if i == 7 {
			b.want(got, "The poison on your weapon is used up.")
		}
	}
	if weaponPoisonLevel(p.Wielded) != 0 || p.Wielded.PoisonSwings != 0 {
		t.Error("poison outlasted its swings")
	}
	// A coat from before swings were counted lasts one more swing.
	p.Wielded.Val4 = 52
	if lvl, spent := spendPoisonSwing(p.Wielded); lvl != 2 || !spent || p.Wielded.Val4 != 0 {
		t.Error("old uncounted coat didn't wear off")
	}
	p.Inventory[0].Val2, p.Inventory[0].Val3 = 1, 314
	got := b.do(p, "anoint poniard with bottle")
	b.want(got, "That was the last of it.")
	if p.Inventory[0].Val3 != 0 {
		t.Error("empty bottle still holds the potion")
	}
	p.Wielded = nil
	b.want(b.do(p, "poison poniard with bottle"), "must be wielding")
}

// TestCommandAliasesAndMoves: COMMAND KILL = ATTACK, ECHO = SAY, and a
// direction sends the creature out of the room.
func TestCommandAliasesAndMoves(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Master")
	m := b.monster(19, batchForest)
	m.IsSummoned, m.SummonerName, m.FollowTarget = true, "Master", "Master"
	p.SummonedCreatureID = m.ID
	id := m.ID
	mon := func() *MonsterInstance { return &b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)] }

	b.want(b.do(p, "command echo Hello there"), `says, "Hello there"`)
	got := b.do(p, "command kill nobody")
	if strings.Contains(got, "Unknown command") {
		t.Errorf("COMMAND KILL not understood: %s", got)
	}

	b.want(b.do(p, "command west"), "can't go west")
	got = b.do(p, "command north")
	b.want(got, "goes north")
	if mon().RoomNumber != batchIndoor || mon().FollowTarget != "" {
		t.Errorf("creature in %d following %q", mon().RoomNumber, mon().FollowTarget)
	}
	b.want(b.room[batchIndoor], "arrives.")
	mon().Target = "Someone"
	b.want(b.do(p, "command n"), "too busy fighting")
}

// TestFrenzy: Murg-only; a frenzied Murg stays up at 0 body points and dies
// from the next damage instead of being knocked out.
func TestFrenzy(t *testing.T) {
	b := newBatchEnv(t)
	h := b.player("Human")
	b.want(b.do(h, "frenzy"), "Only the Murg")
	if h.Stance == StanceBerserk {
		t.Error("a human went berserk from FRENZY")
	}
	b.want(b.do(h, "offensive"), "You adopt an offensive combat stance.")

	m := b.player("Grosh")
	m.Race = RaceMurg
	b.want(b.do(m, "frenzy"), "battle frenzy")
	if !m.Frenzied || m.Stance != StanceBerserk {
		t.Fatal("not frenzied")
	}
	msgs, died := b.e.resolveDirectHitOutcome(m, 0, "a thug")
	if died || m.Unconscious || !strings.Contains(strings.Join(msgs, ""), "frenzy") {
		t.Errorf("frenzied murg went down at 0: %v", msgs)
	}
	if !downAtZero(m) {
		t.Error("a frenzied murg at 0 isn't one blow from death")
	}
	// Dropping the frenzy at 0 drops them.
	b.want(b.do(m, "normal"), "collapse, unconscious")
	if !m.Unconscious || m.Frenzied {
		t.Error("murg still standing after the frenzy ended")
	}
}
