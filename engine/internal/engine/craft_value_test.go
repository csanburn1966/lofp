package engine

import (
	"context"
	"strings"
	"testing"
)

// TestCraftedGoodsValue: a woven item sells for its material cost plus a little
// for the work, the same whether the material was bought or foraged.
func TestCraftedGoodsValue(t *testing.T) {
	e := loadFeastEngine(t)
	room := e.rooms[201]
	room.Modifiers = append(room.Modifiers, "LOOM")
	const cotton, leather, fur, lace = 1375, 1376, 1384, 1380
	for _, tc := range []struct {
		name string
		mat  InventoryItem
		work string
		want int // what SELL pays for a level-5 tie
	}{
		{"bought cotton", InventoryItem{Archetype: cotton, Val1: 10}, "cotton", 15},
		{"foraged cotton", InventoryItem{Archetype: cotton, CraftedValue: e.forageItemValue(cotton, -1)}, "cotton", 15},
		{"unstamped cotton", InventoryItem{Archetype: cotton}, "cotton", 15},
		{"bought lace", InventoryItem{Archetype: lace, Val1: 1000}, "lace", 1005},
		// Already bought by the Crafters Guild: free, but the work still counts.
		{"guild cotton", InventoryItem{Archetype: cotton, CraftedValue: -1}, "cotton", 15},
		{"guild leather", InventoryItem{Archetype: leather, CraftedValue: -1}, "leather", 25},
		{"guild fur", InventoryItem{Archetype: fur, CraftedValue: -1}, "fur", 75},
		{"guild lace", InventoryItem{Archetype: lace, CraftedValue: -1}, "lace", 75},
	} {
		p := e.CreateNewPlayer(context.Background(), "Weaver", "Test", RaceHuman, GenderFemale, nil)
		p.RoomNumber = 201
		p.Skills[15] = 15
		p.Worn = nil
		p.Inventory = []InventoryItem{tc.mat}
		for _, cmd := range []string{"craft tie", "work " + tc.work, "work tie", "work tie"} {
			feastCmd(e, p, cmd)
		}
		if len(p.Inventory) != 1 || e.getItemNounName(e.items[p.Inventory[0].Archetype]) != "tie" {
			t.Errorf("%s: no tie made: %+v", tc.name, p.Inventory)
			continue
		}
		if got := e.computeSellValue(e.items[p.Inventory[0].Archetype], &p.Inventory[0]); got != tc.want {
			t.Errorf("%s: tie sells for %d, want %d", tc.name, got, tc.want)
		}
	}
}

// TestBuyStampsMaterialPrice: cloth and leather (MATERIAL2) keep their purchase
// price like metals (MATERIAL), so crafting can price what's made from them.
func TestBuyStampsMaterialPrice(t *testing.T) {
	e := loadFeastEngine(t)
	for noun, want := range map[string]int{"cotton": 10, "leather": 20, "lace": 1000} {
		p := e.CreateNewPlayer(context.Background(), "Buyer", "Test", RaceHuman, GenderFemale, nil)
		p.RoomNumber = 17
		p.Inventory = nil
		p.Gold = 100
		feastCmd(e, p, "buy "+noun)
		if len(p.Inventory) != 1 || p.Inventory[0].Val1 != want {
			t.Errorf("%s: got %+v, want Val1 %d", noun, p.Inventory, want)
		}
	}
}

// TestGuildMetalJewelry: jewelry from metal the Crafters Guild has bought sells for
// the same as jewelry from metal the jeweler mined.
func TestGuildMetalJewelry(t *testing.T) {
	e := loadFeastEngine(t)
	gold := e.adjByName("gold")
	mined := e.craftMaterialCost(InventoryItem{Archetype: 1370, Adj1: gold})
	guild := e.craftMaterialCost(InventoryItem{Archetype: 1370, Adj1: gold, CraftedValue: -1})
	if mined != 0 || guild != 0 {
		t.Errorf("cost of mined gold %d, guild gold %d; want 0 (priced by skill)", mined, guild)
	}
	if got := craftedGoodsValue(guild, 13) / 2; got != 195 {
		t.Errorf("ring from guild gold sells for %d, want 195", got)
	}
}

// TestForgedGoodsValue: a forged weapon is priced by its level, and quality raises
// the price.
func TestForgedGoodsValue(t *testing.T) {
	e := loadFeastEngine(t)
	e.rooms[201].Modifiers = append(e.rooms[201].Modifiers, "FORGE")
	const steel, dagger = 1372, 12
	forge := func(mat InventoryItem) *InventoryItem {
		for try := 0; try < 60; try++ { // the quench can fail and spoil the piece
			p := e.CreateNewPlayer(context.Background(), "Smith", "Test", RaceHuman, GenderFemale, nil)
			p.RoomNumber = 201
			p.Skills[8] = 40
			p.Worn, p.Wielded = nil, nil
			p.Inventory = []InventoryItem{mat}
			feastCmd(e, p, "craft dagger")
			feastCmd(e, p, "work steel")
			for i := 0; i < 14; i++ {
				p.Fatigue = p.MaxFatigue
				if strings.Contains(feastCmd(e, p, "work dagger"), "aren't crafting") {
					break
				}
			}
			for i := range p.Inventory {
				if p.Inventory[i].Archetype == dagger {
					return &p.Inventory[i]
				}
			}
		}
		t.Fatal("never finished a dagger")
		return nil
	}
	price := func(ii *InventoryItem) int { return e.computeSellValue(e.items[dagger], ii) }

	bought := forge(InventoryItem{Archetype: steel, Val1: 500})
	if got := price(bought); bought.Sharpness != 0 || got != 45 {
		t.Errorf("bought steel: +%d sells for %d, want +0 for 45", bought.Sharpness, got)
	}
	// Guild steel: free, with the ore's color still in it.
	for i := 0; i < 5; i++ {
		guild := forge(InventoryItem{Archetype: steel, Val2: 3, CraftedValue: -1})
		if got, want := price(guild), (90+90*guild.Sharpness/20)/2; got != want {
			t.Errorf("guild steel +%d sells for %d, want %d", guild.Sharpness, got, want)
		}
	}
	if got := forgedGoodsValue(40, 3, 0); got != 40 {
		t.Errorf("value from 40-copper metal = %d, want it capped at 40", got)
	}
	if dull, keen := forgedGoodsValue(0, 3, 0), forgedGoodsValue(0, 3, 18); keen <= dull {
		t.Errorf("a +18 dagger (%d) is worth no more than a dull one (%d)", keen, dull)
	}
}
