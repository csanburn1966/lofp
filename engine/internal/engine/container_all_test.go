package engine

import (
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
)

func archCount(items []InventoryItem, arch int) int {
	n := 0
	for _, ii := range items {
		if ii.Archetype == arch {
			n++
		}
	}
	return n
}

// Items used: 95 sack (interior 30), 466 torch (volume 2), 107 diamond
// (volume 0), 484 shovel (volume 10, too big for a sack).

// PUT ALL <noun> IN and GET ALL <noun> FROM move every match and nothing else.
func TestPutAllAndGetAllFrom(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Packer")
	p.Inventory = []InventoryItem{
		{Archetype: 466}, {Archetype: 107}, {Archetype: 95, State: "OPEN"}, {Archetype: 466}, {Archetype: 466},
	}
	sack := func() *InventoryItem {
		for i := range p.Inventory {
			if p.Inventory[i].Archetype == 95 {
				return &p.Inventory[i]
			}
		}
		t.Fatal("sack lost")
		return nil
	}

	b.want(b.do(p, "put all torches in sack"), "You put")
	if archCount(sack().Contents, 466) != 3 || len(p.Inventory) != 2 {
		t.Fatalf("after put all torches: sack %+v, carrying %d", sack().Contents, len(p.Inventory))
	}
	b.want(b.do(p, "put all torch in sack"), "You aren't carrying any torch.")
	b.do(p, "put diamond in sack")
	sack().Contents = append(sack().Contents, InventoryItem{State: "MONEY", Val1: 5, Archetype: coinArchGold})

	b.want(b.do(p, "get all ruby from sack"), "You don't see any ruby in there.")
	b.want(b.do(p, "get all torch from my sack"), "You take")
	if archCount(p.Inventory, 466) != 3 || len(sack().Contents) != 2 {
		t.Fatalf("after get all torch: sack %+v", sack().Contents)
	}
	gold := p.Gold
	b.do(p, "get all coins from sack")
	if p.Gold != gold+5 || len(sack().Contents) != 1 {
		t.Errorf("after get all coins: gold +%d, sack %+v", p.Gold-gold, sack().Contents)
	}

	// Without a noun: everything loose, then everything back.
	b.do(p, "put all in sack")
	if len(p.Inventory) != 1 || len(sack().Contents) != 4 {
		t.Errorf("put all in sack: carrying %d, sack holds %d", len(p.Inventory), len(sack().Contents))
	}
	b.do(p, "get all from sack")
	if len(p.Inventory) != 5 || len(sack().Contents) != 0 {
		t.Errorf("get all from sack: carrying %d, sack holds %d", len(p.Inventory), len(sack().Contents))
	}

	sack().State = "CLOSED"
	b.want(b.do(p, "put all torch in sack"), "closed")
	b.want(b.do(p, "get all torch from sack"), "closed")
}

func TestNounMatchesPlurals(t *testing.T) {
	for _, c := range []struct {
		noun, typed string
		want        bool
	}{{"torch", "torches", true}, {"ruby", "rubies", true}, {"gem", "gems", true}, {"tor", "torches", false}, {"rub", "rubies", false}} {
		if got := nounMatches(c.noun, c.typed); got != c.want {
			t.Errorf("%q for %q: %v", c.typed, c.noun, got)
		}
	}
}

// What doesn't fit stays in hand; worn and wielded things are left alone.
func TestPutAllLimits(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Stuffer")
	p.Inventory = []InventoryItem{{Archetype: 95, State: "OPEN"}, {Archetype: 484}}
	for i := 0; i < 17; i++ {
		p.Inventory = append(p.Inventory, InventoryItem{Archetype: 466})
	}
	p.Wielded = &InventoryItem{Archetype: 466}
	b.want(b.do(p, "put all torch in sack"), "2 more items won't fit.")
	if archCount(p.Inventory[0].Contents, 466) != 15 || archCount(p.Inventory, 466) != 2 || p.Wielded == nil {
		t.Errorf("sack holds %d, carrying %d", len(p.Inventory[0].Contents), archCount(p.Inventory, 466))
	}
	b.want(b.do(p, "put all shovel in sack"), "won't fit in there")
}

// Ordinals pick the container, which never goes into itself.
func TestPutAllSecondContainer(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Sorter")
	p.Inventory = []InventoryItem{{Archetype: 107}, {Archetype: 95, State: "OPEN"}, {Archetype: 107}, {Archetype: 95, State: "OPEN", Adj1: 355}}
	b.do(p, "put all diamond in 2 sack")
	if len(p.Inventory) != 2 || len(p.Inventory[0].Contents) != 0 || len(p.Inventory[1].Contents) != 2 {
		t.Fatalf("put all diamond in 2 sack: %+v", p.Inventory)
	}
	b.do(p, "get all diamond from 2 sack")
	if archCount(p.Inventory, 107) != 2 {
		t.Fatalf("get all diamond from 2 sack: %+v", p.Inventory)
	}
	p.Inventory = []InventoryItem{{Archetype: 107}, {Archetype: 95, State: "OPEN"}}
	b.do(p, "put all in sack")
	if len(p.Inventory) != 1 || len(p.Inventory[0].Contents) != 1 {
		t.Errorf("put all in sack: %+v", p.Inventory)
	}
}

// Room containers work the same; a scripted one that answers an item ends the run.
func TestPutAllRoomContainer(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Clerk")
	room := b.e.rooms[p.RoomNumber]
	room.Items = []gameworld.RoomItem{{Ref: 3, Archetype: 201}} // desk
	three := []InventoryItem{{Archetype: 107}, {Archetype: 466}, {Archetype: 107}}
	p.Inventory = append([]InventoryItem(nil), three...)
	b.do(p, "put all diamond on desk")
	if archCount(b.e.roomContainerGet(room.Number, 3), 107) != 2 || len(p.Inventory) != 1 {
		t.Fatalf("put all diamond on desk: %+v", p.Inventory)
	}
	b.do(p, "get all diamond from desk")
	if archCount(p.Inventory, 107) != 2 || len(b.e.roomContainerGet(room.Number, 3)) != 0 {
		t.Fatalf("get all diamond from desk: %+v", p.Inventory)
	}

	room.Scripts = []gameworld.ScriptBlock{{Type: "IFPREVERB2", Args: []string{"PUT", "3"},
		Body: []gameworld.ScriptStep{
			{Action: &gameworld.ScriptAction{Command: "CLEARVERB"}},
			{Action: &gameworld.ScriptAction{Command: "ECHO", Args: []string{"PLAYER", "The", "desk", "refuses."}}},
		}}}
	out := b.do(p, "put all diamond on desk")
	b.want(out, "The desk refuses.")
	if archCount(p.Inventory, 107) != 2 {
		t.Errorf("scripted desk took items: %+v", p.Inventory)
	}
}
