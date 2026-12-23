package engine

import (
	"context"
	"testing"
)

// TestCraftedGoodsValue: a woven item sells for its material cost plus a little
// for the work, the same whether the material was bought or foraged.
func TestCraftedGoodsValue(t *testing.T) {
	e := loadFeastEngine(t)
	room := e.rooms[201]
	room.Modifiers = append(room.Modifiers, "LOOM")
	const cotton, lace = 1375, 1380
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
		{"guild-bought cotton", InventoryItem{Archetype: cotton, CraftedValue: -1}, "cotton", 5},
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
