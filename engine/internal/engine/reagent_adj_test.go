package engine

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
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
// rare as mandrake root on the plains, in the same seasons.
func TestNightshadeForage(t *testing.T) {
	e := loadFullEngine(t)
	count := func(defs []gameworld.ForageDef) (mandrake, nightshade []int) {
		for _, fd := range defs {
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
		return
	}
	inSeason := 0
	for _, season := range []string{"PSCRIPT", "SSCRIPT", "ASCRIPT", "WSCRIPT"} {
		m, n := count(e.seasonalForageDefs[season])
		if fmt.Sprint(m) != fmt.Sprint(n) {
			t.Errorf("%s: mandrake %v, nightshade %v", season, m, n)
		}
		if len(n) > 0 {
			inSeason++
		}
	}
	if inSeason != 2 {
		t.Errorf("nightshade in %d seasons, want 2 (spring, summer)", inSeason)
	}
	e.applyNightshadeForagePatch()
	if _, n := count(e.seasonalForageDefs["PSCRIPT"]); len(n) != 1 {
		t.Errorf("patch not idempotent: %d spring entries", len(n))
	}
	name := e.formatItemName(e.items[nightshadeReagentArch], 0, 0, 554)
	if name != "some deadly nightshade" {
		t.Errorf("foraged name %q", name)
	}
}

// TestSeasonalForage: FORAGE draws on the current season's list only, but an
// herb's price doesn't change with the season.
func TestSeasonalForage(t *testing.T) {
	e := loadFullEngine(t)
	has := func(defs []gameworld.ForageDef, item, adj int) bool {
		for _, fd := range defs {
			if fd.ItemNum == item && fd.AdjNum == adj {
				return true
			}
		}
		return false
	}
	for season, want := range map[string]bool{"PSCRIPT": true, "SSCRIPT": true, "ASCRIPT": false, "WSCRIPT": false} {
		e.currentSeason = season
		if got := has(e.activeForageDefs(), 494, mandrakeAdj); got != want {
			t.Errorf("%s: mandrake root foragable %v, want %v", season, got, want)
		}
	}
	// Year-round lists (ISLAND.SCR etc.) stay in every season.
	if len(e.forageDefs) == 0 {
		t.Fatal("no year-round forage defs")
	}
	e.currentSeason = "WSCRIPT"
	if !has(e.activeForageDefs(), e.forageDefs[0].ItemNum, e.forageDefs[0].AdjNum) {
		t.Error("year-round forage missing in winter")
	}
	winterPrice := e.forageItemValue(494, mandrakeAdj)
	e.currentSeason = "PSCRIPT"
	if winterPrice == 0 || winterPrice != e.forageItemValue(494, mandrakeAdj) {
		t.Errorf("mandrake value winter %d spring %d", winterPrice, e.forageItemValue(494, mandrakeAdj))
	}
}
