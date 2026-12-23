package engine

import (
	"strings"
	"testing"
)

// TestMakersMark forges a dagger and follows its mark through everything that can
// happen to it: dropped, picked up, bagged, sold at a booth and examined by a stranger.
func TestMakersMark(t *testing.T) {
	const steel, dagger = 1372, 12
	e, person := loadBoothEngine(t)
	e.rooms[201].Modifiers = append(e.rooms[201].Modifiers, "FORGE")
	smith := person("Delight")
	forge := func() InventoryItem {
		t.Helper()
		for try := 0; try < 60; try++ { // the quench can fail and spoil the piece
			smith.RoomNumber, smith.Skills[8] = 201, 40
			smith.Inventory = []InventoryItem{{Archetype: steel}}
			feastCmd(e, smith, "craft dagger")
			feastCmd(e, smith, "work steel")
			for i := 0; i < 14; i++ {
				smith.Fatigue = smith.MaxFatigue
				if strings.Contains(feastCmd(e, smith, "work dagger"), "aren't crafting") {
					break
				}
			}
			for _, ii := range smith.Inventory {
				if ii.Archetype == dagger {
					return ii
				}
			}
		}
		t.Fatal("never finished a dagger")
		return InventoryItem{}
	}

	plain := forge()
	if got := makersMarkLine(e.items[dagger], plain.Maker, plain.MakersMark); got != "Stamped into the metal: the mark of Delight." {
		t.Errorf("unmarked work reads %q", got)
	}

	boothExpect(t, e, smith, "makersmark", "just your name")
	boothExpect(t, e, smith, "makersmark a hat, the mark of Lisanne", "Describe only the design")
	boothExpect(t, e, smith, "makersmark "+strings.Repeat("x", 81), "too long")
	boothExpect(t, e, smith, "makersmark a tiny witch's hat.", "now a tiny witch's hat. It goes")
	piece := forge()
	boothExpect(t, e, smith, "makersmark a Moon", "now a Moon")
	if plain.MakersMark != "" || piece.MakersMark != "a tiny witch's hat" {
		t.Errorf("marks are %q and %q", plain.MakersMark, piece.MakersMark)
	}

	const want = "Stamped into the metal: a tiny witch's hat, the mark of Delight."
	smith.Inventory = []InventoryItem{piece}
	boothExpect(t, e, smith, "examine dagger", want)
	feastCmd(e, smith, "drop dagger")
	boothExpect(t, e, smith, "examine dagger", want)
	feastCmd(e, smith, "get dagger")
	boothExpect(t, e, smith, "examine dagger", want)
	feastCmd(e, smith, "wield dagger")
	boothExpect(t, e, smith, "examine dagger", want)
	feastCmd(e, smith, "unwield dagger")

	smith.RoomNumber = 9021
	boothExpect(t, e, smith, "booth claim", "is yours")
	boothExpect(t, e, smith, "booth stock dagger for 1 gold", "You put out")
	buyer := person("Lisanne")
	buyer.Gold, buyer.RoomNumber = 1, 9021
	boothExpect(t, e, buyer, "browse 1", want)
	boothExpect(t, e, buyer, "buy 1", "take")
	boothExpect(t, e, buyer, "examine dagger", want)

	boothExpect(t, e, smith, "makersmark clear", "just your name")
	if smith.MakersMark != "" {
		t.Error("MAKERSMARK CLEAR left the design")
	}
}

// Jewelry, weaving and wood all finish in completeCraft.
func TestMakersMarkOtherCrafts(t *testing.T) {
	e, person := loadBoothEngine(t)
	p := person("Lisanne")
	p.MakersMark = "crossed needles"
	for num, def := range e.items {
		if !containsFlag(def.Flags, "CRAFTABLE") || def.Substance != "CLOTH" {
			continue
		}
		p.CraftingItem = e.getItemNounName(def)
		e.completeCraft(t.Context(), p, "Done.", "Lisanne")
		if len(p.Inventory) != 1 || p.Inventory[0].Maker != "Lisanne" || p.Inventory[0].MakersMark != "crossed needles" {
			t.Fatalf("item %d: %+v", num, p.Inventory)
		}
		break
	}
	if got := makersMarkLine(e.items[p.Inventory[0].Archetype], "Lisanne", "crossed needles"); !strings.HasSuffix(got, ": crossed needles, the mark of Lisanne.") {
		t.Errorf("mark reads %q", got)
	}
}
