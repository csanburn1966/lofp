package engine

import (
	"strings"
	"testing"
	"time"
)

// WORK finds a metal by any of the ways a player names it, including two
// adjectives plus "metal" as INVENTORY shows it.
func TestWorkElementalMetal(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Smith")
	b.e.rooms[batchForest].Modifiers = append(b.e.rooms[batchForest].Modifiers, "FORGE")
	icy, randar, iron := b.e.adjByName("icy"), b.e.adjByName("randar"), b.e.adjByName("iron")
	if icy == 0 || randar == 0 || iron == 0 {
		t.Fatal("adjectives missing")
	}
	work := func(metalAdj int, typed string) string {
		p.Inventory = []InventoryItem{{Archetype: 1370, Adj1: icy, Adj2: metalAdj, Val3: 5}}
		p.CraftingStep, p.CraftingItem, p.CraftingSkill = 1, "dagger", ""
		p.RoundTimeExpiry = time.Time{}
		return b.do(p, "work "+typed)
	}
	for _, typed := range []string{"icy randar metal", "icy randar", "randar metal", "randar", "icy"} {
		got := work(randar, typed)
		if !strings.Contains(got, "some icy randar metal into a mold") || len(p.Inventory) != 0 ||
			p.CraftingAdj1 != icy || p.CraftingAdj2 != randar || p.CraftingVal3 != 5 {
			t.Errorf("work %s: %q (adjs %d %d, val3 %d)", typed, got, p.CraftingAdj1, p.CraftingAdj2, p.CraftingVal3)
		}
	}
	for _, typed := range []string{"icy iron metal", "randar icy", "fiery randar metal"} {
		if got := work(randar, typed); !strings.Contains(got, "You don't have any") || len(p.Inventory) != 1 {
			t.Errorf("work %s matched icy randar: %q", typed, got)
		}
	}

	// An elemental metal is as hard to work as the metal it's made of.
	work(iron, "icy")
	if got := metalDifficulty(baseMetalName(p.CraftingMetal)); got != metalDifficulty("iron") {
		t.Errorf("icy iron difficulty %d", got)
	}
	if baseMetalName("icy randar") != "icy randar" {
		t.Error("randar should rate as exotic")
	}
}
