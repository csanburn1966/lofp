package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// runFeastCEvent fires one of FEASTSHOPS.SCR's cyclic events once.
func runFeastCEvent(t *testing.T, e *GameEngine, id int) {
	t.Helper()
	for _, ce := range e.cevents {
		if ce.ID == id {
			e.runCEvent(ce)
			return
		}
	}
	t.Fatalf("CEVENT %d not loaded", id)
}

// TestFeastSaloonDrinks buys the three feast drinks at the Saloon and checks
// each sip's effect.
func TestFeastSaloonDrinks(t *testing.T) {
	e := loadFeastEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Toper", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 3176

	if out := feastCmd(e, p, "read sign"); !strings.Contains(out, "Order one before the Yule") || !strings.Contains(out, "can't decide") {
		t.Errorf("drinks sign: %q", out)
	}
	for buy, want := range map[string]string{
		"hot buttered rum": "hot buttered rum", "cordial": "sugarplum cordial", "emberfrost mead": "emberfrost mead", "honey mead": "honey mead",
	} {
		p.Gold, p.Inventory = 100, nil
		if out := feastCmd(e, p, "buy "+buy); !strings.Contains(out, "retrieve your "+want) {
			t.Errorf("buy %q: %q", buy, out)
		}
	}

	// Rum: +5 fatigue, mana and psi a sip, capped at the maximum.
	p.Gold, p.Inventory = 100, nil
	feastCmd(e, p, "buy rum")
	p.MaxFatigue, p.MaxMana, p.MaxPsi = 50, 50, 50
	p.Fatigue, p.Mana, p.Psi = 10, 48, 0
	out := feastCmd(e, p, "drink rum")
	if !strings.Contains(out, "warming sensation") || p.Fatigue != 15 || p.Mana != 50 || p.Psi != 5 {
		t.Errorf("rum: fat %d mana %d psi %d, %q", p.Fatigue, p.Mana, p.Psi, out)
	}
	for i := 0; i < 3; i++ {
		feastCmd(e, p, "drink rum")
	}
	if len(p.Inventory) != 0 {
		t.Errorf("rum should be gone after four sips: %+v", p.Inventory)
	}

	// Cordial: Haste on every sip.
	p.Gold, p.Inventory = 100, nil
	feastCmd(e, p, "buy cordial")
	out = feastCmd(e, p, "drink cordial")
	if !strings.Contains(out, "sugar rush") || !strings.Contains(out, "Haste") || !p.HasteExpiry.After(time.Now()) {
		t.Errorf("cordial: haste %v, %q", p.HasteExpiry, out)
	}

	// Mead: +10 BP, cures poison and disease, and doesn't flash when you're well.
	p.Gold, p.Inventory = 100, nil
	feastCmd(e, p, "buy emberfrost mead")
	p.MaxBodyPoints, p.BodyPoints = 100, 50
	p.Poisoned, p.PoisonLevel, p.Diseased, p.DiseaseLevel = true, 3, true, 3
	out = feastCmd(e, p, "drink emberfrost mead")
	if !strings.Contains(out, "Vitality flows") || p.BodyPoints != 60 || p.Poisoned || p.Diseased {
		t.Errorf("mead: bp %d poisoned %v diseased %v, %q", p.BodyPoints, p.Poisoned, p.Diseased, out)
	}
	p.BodyPoints = 95
	out = feastCmd(e, p, "drink emberfrost mead")
	if p.BodyPoints != 100 || strings.Contains(out, "light flashes") {
		t.Errorf("mead when well: bp %d, %q", p.BodyPoints, out)
	}

	// The saloon's own games still work.
	if out := feastCmd(e, p, "recall board"); !strings.Contains(out, "dart") {
		t.Errorf("dart board: %q", out)
	}
}

// TestFeastTree decorates the tree in Bazaar Center and checks its description.
func TestFeastTree(t *testing.T) {
	e := loadFeastEngine(t)
	runFeastCEvent(t, e, 9651)
	p := e.CreateNewPlayer(context.Background(), "Decorator", "Test", RaceHuman, GenderFemale, nil)
	p.RoomNumber = 206

	if out := feastCmd(e, p, "look tree"); out != "You see a pine tree with no decorations." {
		t.Fatalf("bare tree: %q", out)
	}
	if out := feastCmd(e, p, "get tree"); !strings.Contains(out, "It stays") {
		t.Errorf("get tree: %q", out)
	}

	// Bought (shop adjective in ADJ3) and unwrapped (ADJ1) decorations both name right.
	p.RoomNumber, p.Gold = 199, 100
	for _, b := range []string{"red ornament", "gold tinsel", "lights", "gold star"} {
		feastCmd(e, p, "buy "+b)
	}
	p.Inventory = append(p.Inventory, InventoryItem{Archetype: 9646, Adj1: 292}, InventoryItem{Archetype: 9601}, InventoryItem{Archetype: 9640, Adj1: 510})
	p.RoomNumber = 206

	if out := feastCmd(e, p, "put star on top of tree"); !strings.Contains(out, "very top of the pine tree") {
		t.Errorf("star: %q", out)
	}
	if out := feastCmd(e, p, "look tree"); out != "You see a pine tree with a gold star on the very top." {
		t.Errorf("star only: %q", out)
	}
	for _, d := range []string{"ornament", "tinsel", "bell", "candy cane", "lights"} {
		if out := feastCmd(e, p, "put "+d+" on tree"); !strings.Contains(out, "You hang") {
			t.Errorf("put %s on tree: %q", d, out)
		}
	}
	if out := feastCmd(e, p, "put globe on tree"); !strings.Contains(out, "doesn't belong") {
		t.Errorf("globe: %q", out)
	}
	want := "You see a pine tree with a red christmas ornament, some gold tinsel, a silver jingling bell, a candy cane, some twinkling lights and a gold star on the very top."
	if out := feastCmd(e, p, "examine tree"); out != want {
		t.Errorf("decorated tree:\n got %q\nwant %q", out, want)
	}
	if len(p.Inventory) != 1 {
		t.Errorf("decorations should have left the inventory: %+v", p.Inventory)
	}

	// Twelve at most.
	for i := 0; i < 8; i++ {
		p.Inventory = append(p.Inventory, InventoryItem{Archetype: 9645, Adj1: 152})
		feastCmd(e, p, "put ornament on tree")
	}
	if e.PVals[9600] != 12 {
		t.Errorf("count %d, want 12", e.PVals[9600])
	}
	if out := feastCmd(e, p, "put ornament on tree"); !strings.Contains(out, "bare branch") {
		t.Errorf("thirteenth: %q", out)
	}
	p.Inventory = append(p.Inventory, InventoryItem{Archetype: 9662, Adj1: 292})
	if out := feastCmd(e, p, "put silver star on top of tree"); !strings.Contains(out, "already a star") {
		t.Errorf("second star: %q", out)
	}
	// "on top" alone still means an item called a top.
	if out := feastCmd(e, p, "put star on top"); strings.Contains(out, "already a star") {
		t.Errorf("put star on top (the toy): %q", out)
	}

	// TREERESET strips it; FEASTEND takes the tree away.
	e.setNamedVar("TREERESET", 1)
	runFeastCEvent(t, e, 9651)
	if out := feastCmd(e, p, "look tree"); out != "You see a pine tree with no decorations." {
		t.Errorf("after TREERESET: %q", out)
	}
	e.setNamedVar("FEASTEND", 1)
	runFeastCEvent(t, e, 9651)
	for _, ri := range e.rooms[206].Items {
		if ri.Archetype == 9660 {
			t.Errorf("tree still in 206 after FEASTEND")
		}
	}
}

// TestFeastAelfen finds the aelfen, once per character per hiding place.
func TestFeastAelfen(t *testing.T) {
	e := loadFeastEngine(t)
	runFeastCEvent(t, e, 9651)
	room := e.PVals[9640]
	if room == 0 || e.PVals[9641] != 1 {
		t.Fatalf("aelfen not placed: room %d moves %d", room, e.PVals[9641])
	}
	found := false
	for _, ri := range e.rooms[room].Items {
		if ri.Ref == 95 && ri.Archetype == 9663 {
			found = ri.Extend != ""
		}
	}
	if !found {
		t.Fatalf("no aelfen (with a hiding place) in room %d", room)
	}

	p := e.CreateNewPlayer(context.Background(), "Seeker", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber, p.Level, p.Experience = room, 4, 5000
	if out := feastCmd(e, p, "look"); !strings.Contains(out, "felt aelfen") {
		t.Errorf("room listing: %q", out)
	}
	out := feastCmd(e, p, "look aelfen")
	if !strings.Contains(out, "You found the aelfen") || !strings.Contains(out, "awarded 100 experience") || p.Experience != 5100 {
		t.Errorf("first find: xp %d, %q", p.Experience, out)
	}
	out = feastCmd(e, p, "get aelfen")
	if !strings.Contains(out, "already found it") || p.Experience != 5100 || len(p.Inventory) != 0 {
		t.Errorf("second find: xp %d inv %+v, %q", p.Experience, p.Inventory, out)
	}

	// After a day it moves, and can be found again.
	e.setNamedVar("AELFTICK", 1439)
	runFeastCEvent(t, e, 9651)
	if e.PVals[9641] != 2 {
		t.Fatalf("moves %d, want 2", e.PVals[9641])
	}
	if room != e.PVals[9640] {
		for _, ri := range e.rooms[room].Items {
			if ri.Ref == 95 {
				t.Errorf("old room %d still has the aelfen", room)
			}
		}
	}
	p.RoomNumber = e.PVals[9640]
	want := p.Experience + 25*p.Level
	if out := feastCmd(e, p, "touch aelfen"); !strings.Contains(out, "You found the aelfen") || p.Experience != want {
		t.Errorf("after the move: xp %d, %q", p.Experience, out)
	}

	// A restart loses script-made room items; the next minute puts it back.
	e.rooms[p.RoomNumber].Items = nil
	runFeastCEvent(t, e, 9651)
	if out := feastCmd(e, p, "look aelfen"); !strings.Contains(out, "already found it") {
		t.Errorf("after the aelfen was lost: %q", out)
	}
}
