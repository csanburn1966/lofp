package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestRaiseUndead casts Raise Undead (352) on a dead player: they rise as an
// undead ghoul with their race unchanged, rasp when they speak, and Breath of
// Life later returns them to life.
func TestRaiseUndead(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	necro := e.CreateNewPlayer(ctx, "Necro", "Test", RaceHuman, GenderMale, nil)
	victim := e.CreateNewPlayer(ctx, "Victim", "Test", RaceAelfen, GenderFemale, nil)
	for _, p := range []*Player{necro, victim} {
		p.RoomNumber = 201
	}
	necro.IsGM = true
	necro.Mana, necro.MaxMana = 500, 500
	e.SetSessionProvider(portalTestSessions{necro, victim})
	cast := func(spell int, target string) *CommandResult {
		necro.PreparedSpell = spell
		necro.RoundTimeExpiry = time.Time{}
		return e.doCastSpell(ctx, necro, []string{target})
	}

	if FindSpellByID(raiseUndeadSpellID) == nil {
		t.Fatal("Raise Undead not in the spell list")
	}
	out := strings.Join(cast(raiseUndeadSpellID, "victim").Messages, "\n")
	if !strings.Contains(out, "is not dead") || victim.Undead {
		t.Fatalf("Raise Undead on the living: %q", out)
	}

	victim.Dead, victim.BodyPoints = true, -5
	align := necro.Alignment
	res := cast(raiseUndeadSpellID, "victim")
	if victim.Dead || !victim.Undead || !victim.IsUndead() || victim.Race != RaceAelfen {
		t.Fatalf("after Raise Undead: dead %v undead %v race %d; %q", victim.Dead, victim.Undead, victim.Race, res.Messages)
	}
	if necro.Alignment != align-2 {
		t.Errorf("caster alignment %d, want %d", necro.Alignment, align-2)
	}
	if !strings.Contains(strings.Join(res.TargetMsg, " "), "You are undead") {
		t.Errorf("victim message: %q", res.TargetMsg)
	}

	// Speech rasps; questions still ask.
	victim.RoundTimeExpiry = time.Time{}
	said := e.ProcessCommand(ctx, victim, "say Hello")
	if !strings.Contains(strings.Join(said.RoomBroadcast, " "), "Victim rasps, \"Hello\"") {
		t.Errorf("ghoul says: %q / %q", said.Messages, said.RoomBroadcast)
	}
	if !strings.Contains(strings.Join(said.Messages, " "), "You rasp, \"Hello\"") {
		t.Errorf("ghoul's own line: %q", said.Messages)
	}

	// Killed again and raised with Breath of Life: alive, no longer undead.
	victim.Dead = true
	res = cast(305, "victim")
	if victim.Dead || victim.Undead || victim.Race != RaceAelfen {
		t.Fatalf("after Breath of Life: dead %v undead %v race %d", victim.Dead, victim.Undead, victim.Race)
	}
	if !strings.Contains(strings.Join(res.TargetMsg, " "), "no longer undead") {
		t.Errorf("Breath of Life message: %q", res.TargetMsg)
	}
	said = e.ProcessCommand(ctx, victim, "say Hello")
	if !strings.Contains(strings.Join(said.RoomBroadcast, " "), "Victim says, \"Hello\"") {
		t.Errorf("living speech: %q", said.RoomBroadcast)
	}
}

// TestRaiseUndeadNeedsNightshade: like Breath of Life's mandrake root, Raise
// Undead takes a reagent at PREPARE: nightshade, used up then.
func TestRaiseUndeadNeedsNightshade(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	necro := e.CreateNewPlayer(ctx, "Necro", "Test", RaceHuman, GenderMale, nil)
	victim := e.CreateNewPlayer(ctx, "Victim", "Test", RaceHuman, GenderFemale, nil)
	necro.RoomNumber, victim.RoomNumber = 201, 201
	necro.IsGM = true
	necro.Mana, necro.MaxMana = 500, 500
	e.SetSessionProvider(portalTestSessions{necro, victim})

	out := strings.Join(e.doPrepareSpell(necro, []string{"352"}).Messages, " ")
	if !strings.Contains(out, "PREPARE 352 WITH some deadly nightshade") {
		t.Errorf("prepare without a reagent: %q", out)
	}
	out = strings.Join(e.doPrepareSpell(necro, []string{"352", "with", "nightshade"}).Messages, " ")
	if !strings.Contains(out, "which you don't have") {
		t.Errorf("prepare without nightshade carried: %q", out)
	}
	necro.Inventory = []InventoryItem{{Archetype: nightshadeReagentArch, Adj3: 554}}
	out = strings.Join(e.doPrepareSpell(necro, []string{"352", "with", "nightshade"}).Messages, " ")
	if necro.PreparedSpell != raiseUndeadSpellID || len(necro.Inventory) != 0 || !strings.Contains(out, "deadly nightshade turns to dust") {
		t.Fatalf("prepare with nightshade: prepared %d inventory %+v, %q", necro.PreparedSpell, necro.Inventory, out)
	}
	victim.Dead = true
	necro.RoundTimeExpiry = time.Time{}
	e.doCastSpell(ctx, necro, []string{"victim"})
	if victim.Dead || !victim.Undead {
		t.Errorf("cast after preparing: dead %v undead %v", victim.Dead, victim.Undead)
	}
}
