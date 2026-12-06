package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestMandrakeNotBabich: Breath of Life and Charge Wand take mandrake root
// (item 494, adj 542), not babich root (item 494, adj 531).
func TestMandrakeNotBabich(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Healer", "Test", RaceHuman, GenderMale, nil)
	p.IsGM = true
	p.Mana, p.MaxMana = 500, 500
	babich := InventoryItem{Archetype: 494, Adj3: 531}
	mandrake := InventoryItem{Archetype: 494, Adj3: mandrakeAdj}

	for _, spell := range []string{"305", "243"} {
		p.Inventory = []InventoryItem{babich}
		p.PreparedSpell = 0
		p.RoundTimeExpiry = time.Time{}
		out := strings.Join(e.doPrepareSpell(p, []string{spell, "with", "babich", "root"}).Messages, " ")
		if p.PreparedSpell != 0 || len(p.Inventory) != 1 {
			t.Errorf("spell %s prepared with babich root: %q", spell, out)
		}
		out = strings.Join(e.doPrepareSpell(p, []string{spell, "with", "root"}).Messages, " ")
		if p.PreparedSpell != 0 || !strings.Contains(out, "mandrake root, which you don't have") {
			t.Errorf("spell %s with only babich root: %q", spell, out)
		}
		// With both carried, "root" picks the mandrake root and leaves the babich.
		p.Inventory = []InventoryItem{babich, mandrake}
		p.RoundTimeExpiry = time.Time{}
		e.doPrepareSpell(p, []string{spell, "with", "root"})
		if p.PreparedSpell == 0 {
			t.Errorf("spell %s didn't prepare with mandrake root", spell)
		}
		if spell == "305" && (len(p.Inventory) != 1 || p.Inventory[0].Adj3 != 531) {
			t.Errorf("Breath of Life used the wrong root: %+v", p.Inventory)
		}
	}
	if !isSpellReagent(305, InventoryItem{Archetype: 494, Adj2: mandrakeAdj}) {
		t.Error("mandrake adjective in Adj2 not accepted")
	}
}

// TestNightshadeForage: deadly nightshade is a swamp forage find exactly as
// rare as mandrake root on the plains.
func TestNightshadeForage(t *testing.T) {
	e := loadFullEngine(t)
	var mandrake, nightshade []int
	for _, fd := range e.forageDefs {
		if fd.ItemNum == 494 && fd.AdjNum == mandrakeAdj {
			mandrake = append(mandrake, fd.Ratio)
		}
		if fd.ItemNum == nightshadeReagentArch {
			if fd.Terrain != "SWAMP" || fd.AdjNum != 554 {
				t.Errorf("nightshade forage %+v", fd)
			}
			nightshade = append(nightshade, fd.Ratio)
		}
	}
	if len(nightshade) == 0 || len(nightshade) != len(mandrake) {
		t.Fatalf("mandrake entries %v, nightshade entries %v", mandrake, nightshade)
	}
	for i := range nightshade {
		if nightshade[i] != mandrake[i] {
			t.Errorf("ratios differ: mandrake %v nightshade %v", mandrake, nightshade)
		}
	}
	e.applyNightshadeForagePatch()
	n := 0
	for _, fd := range e.forageDefs {
		if fd == nightshadeForage {
			n++
		}
	}
	if n != len(nightshade) {
		t.Errorf("patch not idempotent: %d entries", n)
	}
	name := e.formatItemName(e.items[nightshadeReagentArch], 0, 0, 554)
	if name != "some deadly nightshade" {
		t.Errorf("foraged name %q", name)
	}
}
