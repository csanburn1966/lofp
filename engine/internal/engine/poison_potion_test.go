package engine

import (
	"context"
	"strings"
	"testing"
)

func TestRandomPoisonPotionLevel(t *testing.T) {
	for _, tc := range []struct{ treasure, lo, hi int }{
		{0, 1, 1}, {1, 1, 1}, {10, 2, 5}, {40, 10, 20}, {127, 31, 50}, {600, 50, 50},
	} {
		for i := 0; i < 200; i++ {
			if l := randomPoisonPotionLevel(tc.treasure); l < tc.lo || l > tc.hi {
				t.Fatalf("treasure %d: level %d, want %d-%d", tc.treasure, l, tc.lo, tc.hi)
			}
		}
	}
}

// Potion drops include poison potions, and their poison level follows the
// treasure level.
func TestPotionDropsIncludePoison(t *testing.T) {
	e := loadFullEngine(t)
	seen := false
	for i := 0; i < 2000; i++ {
		it := e.randomPotionDrop(40)
		if it == nil || it.Val3 != poisonAffliction.spellID {
			if it != nil && it.PotionPoison != 0 {
				t.Fatalf("non-poison potion %d has poison level %d", it.Val3, it.PotionPoison)
			}
			continue
		}
		seen = true
		if it.PotionPoison < 10 || it.PotionPoison > 20 {
			t.Fatalf("treasure 40 poison level %d", it.PotionPoison)
		}
	}
	if !seen {
		t.Fatal("no poison potion in 2000 drops")
	}
}

// Drinking, analyzing and anointing with a poison potion use its own level.
func TestPoisonPotionLevelUsed(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	flask := unscriptedFlask(t, e)
	azure := potionLiquidAdjIDs[0]
	p := e.CreateNewPlayer(ctx, "Venom", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	p.Inventory = []InventoryItem{{Archetype: flask, State: "OPEN", Val2: 3, Val3: 321, Val4: azure, PotionPoison: 7}}

	p.Skills[31] = 1
	if out := strings.Join(e.analyzeItem(p, &p.Inventory[0], e.items[flask]).Messages, "\n"); !strings.Contains(out, "a level 7 poison") {
		t.Errorf("analyze: %q", out)
	}

	out := strings.Join(e.doDrink(ctx, p, []string{"flask"}).Messages, "\n")
	if !strings.Contains(out, "You are poisoned!") || !p.Poisoned || p.PoisonLevel != 7 {
		t.Fatalf("drink: %q, poisoned %v level %d", out, p.Poisoned, p.PoisonLevel)
	}

	// ANOINT: the level must not exceed the Trap & Poison Lore rank.
	for n, d := range e.items {
		if isWeaponItemType(d.Type) && strings.EqualFold(e.getItemNounName(d), "dagger") {
			p.Wielded = &InventoryItem{Archetype: n}
			break
		}
	}
	if p.Wielded == nil {
		t.Fatal("no dagger archetype")
	}
	p.Skills[12] = 6
	if out := strings.Join(e.doAnoint(ctx, p, []string{"dagger", "with", "flask"}).Messages, "\n"); !strings.Contains(out, "that potent") {
		t.Fatalf("anoint at rank 6: %q", out)
	}
	p.Skills[12] = 7
	p.Inventory[0].Val2 = 1
	out = strings.Join(e.doAnoint(ctx, p, []string{"dagger", "with", "flask"}).Messages, "\n")
	if weaponPoisonLevel(p.Wielded) != 7 {
		t.Fatalf("anoint at rank 7: %q, weapon level %d", out, weaponPoisonLevel(p.Wielded))
	}
	// That was the last sip: the level goes with the potion.
	if f := p.Inventory[0]; f.Val2 != 0 || f.Val3 != 0 || f.PotionPoison != 0 {
		t.Errorf("emptied flask kept %+v", f)
	}
}

// Pouring one poison potion into another averages their levels by sips.
func TestMixPoisonPotions(t *testing.T) {
	src := &InventoryItem{Val2: 1, Val3: 321, Val4: 1, PotionPoison: 4}
	dst := &InventoryItem{Val2: 3, Val3: 321, Val4: 2, PotionPoison: 12}
	mixLiquids(src, dst)
	if dst.PotionPoison != 10 || src.PotionPoison != 0 {
		t.Errorf("mixed level %d, src %d", dst.PotionPoison, src.PotionPoison)
	}
	// Diluted with plain liquid it's no longer a poison.
	plain := &InventoryItem{Val2: 2}
	mixLiquids(plain, dst)
	if dst.Val3 != 0 || dst.PotionPoison != 0 {
		t.Errorf("diluted poison: spell %d level %d", dst.Val3, dst.PotionPoison)
	}
}
