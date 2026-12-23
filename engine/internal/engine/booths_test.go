package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

const boothTestScript = `INUMBER 10050
NAME 682
WEIGHT 1000
PORTAL
NUMBER 9020
NAME Vendors' Row
FIXED_LIGHT
ITEM 0 10050 ADJ1=259 VAL2=9021 OPEN
ITEM 1 10050 ADJ1=29 VAL2=9022 OPEN
NUMBER 9021
NAME Red Booth
FIXED_LIGHT
BOOTH
EXIT O 9020
NUMBER 9022
NAME Blue Booth
FIXED_LIGHT
BOOTH
EXIT O 9020
`

func loadBoothEngine(t *testing.T) (*GameEngine, func(name string, items ...InventoryItem) *Player) {
	t.Helper()
	e := loadFeastEngine(t)
	r, err := scriptparser.ParseScriptContent(boothTestScript, "BOOTHTEST.SCR")
	if err != nil {
		t.Fatal(err)
	}
	e.ApplyParsedData(&gameworld.ParsedData{Rooms: r.Rooms, Items: r.Items})
	return e, func(name string, items ...InventoryItem) *Player {
		p := e.CreateNewPlayer(context.Background(), name, "Test", RaceHuman, GenderFemale, nil)
		p.RoomNumber = 9020
		p.Worn, p.Wielded, p.OffHand = nil, nil, nil
		p.Inventory = items
		p.Gold, p.Silver, p.Copper = 0, 0, 0
		return p
	}
}

func boothExpect(t *testing.T, e *GameEngine, p *Player, cmd, want string) {
	t.Helper()
	if got := feastCmd(e, p, cmd); !strings.Contains(got, want) {
		t.Errorf("%s: %q\n got: %s\nwant: %s", p.FirstName, cmd, got, want)
	}
}

func boothLook(e *GameEngine, p *Player) string {
	r := e.doLookFull(p)
	return r.RoomName + " " + r.RoomDesc
}

func TestBoothSale(t *testing.T) {
	const dagger = 12
	e, person := loadBoothEngine(t)
	piece := InventoryItem{Archetype: dagger, Adj1: 259, Sharpness: 18, CraftedValue: 90, Tail: "engraved for Delight", ExamineText: "A witch's hat is stamped on the pommel."}
	seller := person("Delight", piece, InventoryItem{Archetype: dagger, NoSell: true, Adj1: 29}, InventoryItem{Archetype: dagger, CraftedValue: -1, Adj1: 152})
	buyer := person("Lisanne")
	buyer.Gold = 6
	var told []string
	e.SetSendToPlayer(func(name string, msgs []string) { told = append(told, name+": "+strings.Join(msgs, " ")) })

	boothExpect(t, e, seller, "booth claim", "no booth here")
	boothExpect(t, e, seller, "go red booth", "")
	if seller.RoomNumber != 9021 {
		t.Fatalf("GO RED BOOTH left the player in %d", seller.RoomNumber)
	}
	boothExpect(t, e, seller, "booth stock red dagger for 5 gold", "don't have a booth")
	boothExpect(t, e, seller, "booth claim", "is yours")
	boothExpect(t, e, seller, "booth name Delight's Oddments", "Your sign now reads: Delight's Oddments")
	boothExpect(t, e, seller, "booth describe Bunches of dried lavender hang from the Awning.", "LOOK to see")
	boothExpect(t, e, seller, "booth stock red dagger", "Usage")
	boothExpect(t, e, seller, "booth stock red dagger for 5", "Give the price")
	boothExpect(t, e, seller, "booth stock red dagger for 0 gold", "can be anything from")
	boothExpect(t, e, seller, "booth stock blue dagger for 5 gold", "NOSELL")
	boothExpect(t, e, seller, "booth stock green dagger for 5 gold", "Crafters Guild")
	boothExpect(t, e, seller, "booth stock red dagger for 5 gold crowns and 3 silver", "5 gold crowns")
	if len(seller.Inventory) != 2 {
		t.Fatalf("seller still carries %d items, want 2", len(seller.Inventory))
	}
	if got := boothLook(e, seller); !strings.Contains(got, "[Delight's Oddments]") || !strings.Contains(got, "lavender hang from the Awning.") || !strings.Contains(got, "1 piece is out for sale") {
		t.Errorf("booth look = %s", got)
	}
	boothExpect(t, e, seller, "buy 1", "already yours")

	if got := boothLook(e, buyer); !strings.Contains(got, "Open for business: Delight's Oddments (red booth).") {
		t.Errorf("row look = %s", got)
	}
	boothExpect(t, e, buyer, "browse", "Red booth: Delight's Oddments, kept by Delight (1 piece for sale)")
	boothExpect(t, e, buyer, "browse", "Blue booth: empty")
	buyer.RoomNumber = 9021
	boothExpect(t, e, buyer, "browse", "1. a red dagger engraved for Delight - 5 gold crowns")
	boothExpect(t, e, buyer, "browse dagger", "witch's hat")
	boothExpect(t, e, buyer, "booth claim", "belongs to Delight")
	boothExpect(t, e, buyer, "booth collect", "don't have a booth")
	boothExpect(t, e, buyer, "booth remove 1", "don't have a booth")
	boothExpect(t, e, buyer, "booth evict", "Shopping at a booth")
	boothExpect(t, e, buyer, "get dagger", "")
	if len(buyer.Inventory) != 0 {
		t.Fatal("a shopper picked up a ware without paying")
	}
	boothExpect(t, e, buyer, "buy sword", "don't see that")
	boothExpect(t, e, seller, "booth price dagger to 7 gold", "now 7 gold crowns")
	boothExpect(t, e, buyer, "buy red dagger", "can't afford")
	boothExpect(t, e, seller, "booth price 1 5 gold", "now 5 gold crowns")
	boothExpect(t, e, buyer, "buy red dagger", "take a red dagger engraved for Delight")
	if len(buyer.Inventory) != 1 || playerFunds(buyer, nil) != 100 {
		t.Fatalf("buyer has %d items and %d copper, want 1 and 100", len(buyer.Inventory), playerFunds(buyer, nil))
	}
	if got := buyer.Inventory[0]; got.Sharpness != 18 || got.ExamineText != piece.ExamineText || got.Tail != piece.Tail {
		t.Errorf("the piece changed in the sale: %+v", got)
	}
	if len(told) != 1 || !strings.HasPrefix(told[0], "Delight: [Booth] Lisanne bought a red dagger") {
		t.Errorf("seller was told %q", told)
	}
	boothExpect(t, e, buyer, "buy red dagger", "don't see that")
	boothExpect(t, e, seller, "booth status", "In the till: 5 gold crowns")
	boothExpect(t, e, seller, "booth collect", "Lisanne bought")
	if playerFunds(seller, nil) != 500 {
		t.Errorf("seller has %d copper, want 500", playerFunds(seller, nil))
	}
	boothExpect(t, e, seller, "booth collect", "till is empty")
}

// Goods and money follow the owner when the booth is packed up, taken over or closed.
func TestBoothKeepsGoods(t *testing.T) {
	e, person := loadBoothEngine(t)
	seller := person("Delight", InventoryItem{Archetype: 12}, InventoryItem{Archetype: 12})
	seller.RoomNumber = 9021
	boothExpect(t, e, seller, "booth claim", "is yours")
	boothExpect(t, e, seller, "booth stock dagger for 1 silver", "You put out")
	boothExpect(t, e, seller, "booth stock dagger for 2 silver", "You put out")
	buyer := person("Lisanne")
	buyer.Gold, buyer.RoomNumber = 1, 9021
	boothExpect(t, e, buyer, "buy 1", "1 silver")

	back := func(room int) {
		t.Helper()
		seller.RoomNumber = room
		boothExpect(t, e, seller, "booth claim", "1 piece and 1 silver shilling in the till")
	}
	seller.RoomNumber = 9022
	boothExpect(t, e, seller, "booth claim", "already have a booth")
	seller.RoomNumber = 9021
	boothExpect(t, e, seller, "booth pack", "will be there")
	back(9022)

	e.booths["delight"].LastTended = time.Now().Add(-29 * 24 * time.Hour)
	buyer.RoomNumber = 9022
	boothExpect(t, e, buyer, "booth claim", "belongs to Delight")
	e.booths["delight"].LastTended = time.Now().Add(-31 * 24 * time.Hour)
	boothExpect(t, e, buyer, "booth claim", "is yours")
	if len(e.booths["lisanne"].Wares) != 0 {
		t.Error("the new owner got the old owner's goods")
	}
	back(9021)

	gm := person("Witchlet")
	gm.IsGM, gm.RoomNumber = true, 9021
	boothExpect(t, e, gm, "booth evict", "goods and money are kept")
	back(9021)
	boothExpect(t, e, seller, "booth remove 1", "You take back")
	if len(seller.Inventory) != 1 {
		t.Errorf("seller carries %d items, want 1", len(seller.Inventory))
	}
}

// A loot chest is a mystery box: shoppers can't see in while it has never been opened.
func TestBoothMysteryChest(t *testing.T) {
	e, person := loadBoothEngine(t)
	chest := e.randomChestDrop(50)
	ii := InventoryItem{Archetype: chest.Archetype, State: "LOCKED", Val1: chest.Val1, Val4: chest.Val4, TrapLevel: chest.TrapLevel, Contents: []InventoryItem{{Archetype: 12}}}
	noun := e.getItemNounName(e.items[chest.Archetype])
	hunter := person("Hunter", ii)
	hunter.RoomNumber = 9021
	boothExpect(t, e, hunter, "booth claim", "is yours")
	boothExpect(t, e, hunter, "booth stock "+noun+" for 10 gold", "You put out")
	buyer := person("Lisanne")
	buyer.Gold, buyer.RoomNumber = 10, 9021
	if got := feastCmd(e, buyer, "browse 1"); !strings.Contains(got, "has not been opened") || strings.Contains(got, "dagger") {
		t.Errorf("sealed chest: %s", got)
	}
	boothExpect(t, e, buyer, "buy 1", "take")
	if len(buyer.Inventory) != 1 || len(buyer.Inventory[0].Contents) != 1 || buyer.Inventory[0].Val4 != chest.Val4 {
		t.Errorf("the chest arrived changed: %+v", buyer.Inventory)
	}
	// Once opened, it can't be locked again to pass for new.
	buyer.Inventory[0].State = "CLOSED"
	feastCmd(e, buyer, "lock "+noun)
	if buyer.Inventory[0].State == "LOCKED" {
		t.Error("an opened loot chest was locked again")
	}
}

func TestParseBoothPrice(t *testing.T) {
	for in, want := range map[string]int{"5 gold": 500, "5 gold crowns, 3 silver": 530, "1 crown 2 shillings and 4 pennies": 124, "40 copper": 40,
		"5": -1, "gold": -1, "five gold": -1, "5 gold 3": -1, "-5 gold": -1, "": -1} {
		got, ok := parseBoothPrice(in)
		if !ok {
			got = -1
		}
		if got != want {
			t.Errorf("parseBoothPrice(%q) = %d, want %d", in, got, want)
		}
	}
}
