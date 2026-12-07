package engine

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

// loadFeastEngine loads the full world (FEASTITEMS.SCR is in LEGENDS.CFG) and
// hot-applies FEASTSHOPS.SCR the way the GM panel does.
func loadFeastEngine(t *testing.T) *GameEngine {
	t.Helper()
	e := loadFullEngine(t)
	content, err := os.ReadFile("../../../original/scripts/FEASTSHOPS.SCR")
	if err != nil {
		t.Fatal(err)
	}
	r, err := scriptparser.ParseScriptContent(string(content), "FEASTSHOPS.SCR")
	if err != nil {
		t.Fatal(err)
	}
	e.ApplyParsedData(&gameworld.ParsedData{Rooms: r.Rooms, Items: r.Items, Monsters: r.Monsters,
		Nouns: r.Nouns, Adjectives: r.Adjectives, MonsterAdjs: r.MonsterAdjs, Variables: r.Variables,
		CEvents: r.CEvents, Macros: r.Macros})
	return e
}

func feastCmd(e *GameEngine, p *Player, cmd string) string {
	p.RoundTimeExpiry = time.Time{}
	r := e.ProcessCommand(context.Background(), p, cmd)
	if r == nil {
		return ""
	}
	return strings.Join(r.Messages, "\n")
}

// TestFeastShops buys every advertised feast item by the name a player would
// type and checks the name it gets.
func TestFeastShops(t *testing.T) {
	e := loadFeastEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Feaster", "Test", RaceHuman, GenderMale, nil)
	cases := []struct {
		room      int
		buy, want string
	}{
		{199, "red present", "red gift-wrapped present"},
		{199, "silver gift-wrapped present", "silver gift-wrapped present"},
		{199, "green ornament", "green christmas ornament"},
		{199, "gold bell", "gold jingling bell"},
		{199, "holly pin", "enamelled holly pin"},
		{199, "gold snowflake pendant", "gold snowflake pendant"},
		{199, "silver brooch", "silver reindeer brooch"},
		{359, "ugly sweater", "ugly holiday sweater"},
		{359, "striped cap", "striped stocking cap"},
		{359, "white mittens", "white knitted mittens"},
		{359, "plaid scarf", "plaid woolen scarf"},
		{359, "brown earmuffs", "brown fuzzy earmuffs"},
		{359, "red stocking", "red holiday stocking"},
		{398, "gingerbread man", "gingerbread man"},
		{398, "candy cane", "candy cane"},
		{398, "peppermint stick", "peppermint stick"},
		{398, "fruitcake", "fruitcake"},
		{398, "chestnuts", "roasted chestnuts"},
		{398, "eggnog", "eggnog"},
		{398, "cocoa", "hot cocoa"},
	}
	for _, c := range cases {
		p.RoomNumber = c.room
		p.Gold, p.Inventory = 100, nil
		out := feastCmd(e, p, "buy "+c.buy)
		if !strings.Contains(out, "retrieve your "+c.want) {
			t.Errorf("room %d, buy %q: %q", c.room, c.buy, out)
		}
	}
	// The original stock is still there.
	p.RoomNumber, p.Gold = 359, 100
	if out := feastCmd(e, p, "buy red cloak"); !strings.Contains(out, "retrieve your red cloak") {
		t.Errorf("tailor's original stock: %q", out)
	}
}

// TestFeastPresent opens many presents: every prize is a real item with a
// name, all 20 outcomes come up, and the present itself is consumed.
func TestFeastPresent(t *testing.T) {
	e := loadFeastEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Opener", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	seen := map[int]bool{}
	verbs := []string{"open present", "unwrap present", "rip present", "open red present", "unwrap gift-wrapped present"}
	for n := 0; n < 400; n++ {
		p.Inventory = []InventoryItem{{Archetype: 9630, Adj3: 259}}
		out := feastCmd(e, p, verbs[n%len(verbs)])
		if !strings.Contains(out, "tear away the paper") {
			t.Fatalf("%s: %q", verbs[n%len(verbs)], out)
		}
		if len(p.Inventory) != 1 || p.Inventory[0].Archetype == 9630 {
			t.Fatalf("after %q inventory %+v (%q)", verbs[n%len(verbs)], p.Inventory, out)
		}
		prize := p.Inventory[0]
		def := e.items[prize.Archetype]
		if def == nil || e.getItemNounName(def) == "" {
			t.Fatalf("prize %+v has no definition or noun", prize)
		}
		seen[prize.Archetype*1000+prize.Adj1] = true
	}
	if len(seen) != 19 { // 20 outcomes; 1-2 are both the snow globe
		t.Errorf("saw %d distinct prizes in 400 presents, want 19: %v", len(seen), seen)
	}
	p.Inventory = []InventoryItem{{Archetype: 9630, Adj3: 152}}
	if out := feastCmd(e, p, "shake present"); !strings.Contains(out, "shake the present") || len(p.Inventory) != 1 {
		t.Errorf("shake present: %q, inventory %+v", out, p.Inventory)
	}
}

// TestFeastTrinkets checks each trinket's verb, and the food and drink.
func TestFeastTrinkets(t *testing.T) {
	e := loadFeastEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Player", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	cases := []struct {
		item      InventoryItem
		cmd, want string
	}{
		{InventoryItem{Archetype: 9640}, "shake globe", "blizzard swirls"},
		{InventoryItem{Archetype: 9641}, "play soldier", "marches a few stiff steps"},
		{InventoryItem{Archetype: 9642}, "pull nutcracker", "CLACK"},
		{InventoryItem{Archetype: 9643}, "play top", "set it spinning"},
		{InventoryItem{Archetype: 9644}, "hug reindeer", "hug the plush reindeer"},
		{InventoryItem{Archetype: 9646, Adj1: 292}, "shake bell", "Jingle"},
		{InventoryItem{Archetype: 9647}, "open music box", "dancer"},
		{InventoryItem{Archetype: 9647}, "play box", "dancer"},
		{InventoryItem{Archetype: 9648}, "play drum", "Rat-a-tat-tat"},
		{InventoryItem{Archetype: 9622, Adj3: 147}, "rub brooch", "garnet nose"},
		{InventoryItem{Archetype: 9611, Adj3: 259}, "tap cap", "pom-pom"},
		{InventoryItem{Archetype: 9601}, "lick cane", "lick the candy cane"},
		{InventoryItem{Archetype: 9600}, "eat gingerbread man", "bite the head off"},
		{InventoryItem{Archetype: 9605}, "drink eggnog", "pale moustache"},
		{InventoryItem{Archetype: 9606}, "drink cocoa", "hot cocoa is rich"},
	}
	for _, c := range cases {
		p.Inventory = []InventoryItem{c.item}
		if out := feastCmd(e, p, c.cmd); !strings.Contains(out, c.want) {
			t.Errorf("%q: %q", c.cmd, out)
		}
	}
	// The holiday stocking holds small gifts.
	p.Inventory = []InventoryItem{{Archetype: 9615, Adj3: 259}, {Archetype: 9601}}
	if out := feastCmd(e, p, "put cane in stocking"); len(p.Inventory) != 1 || len(p.Inventory[0].Contents) != 1 {
		t.Errorf("put cane in stocking: %q, inventory %+v", out, p.Inventory)
	}
	// UNWRAP doesn't steal UNWIELD's short form.
	if got := resolveVerb("UNW"); got != "UNWIELD" {
		t.Errorf("UNW resolves to %q", got)
	}
	if got := resolveVerb("UNWR"); got != "UNWRAP" {
		t.Errorf("UNWR resolves to %q", got)
	}
}

// TestFeastSnowmanPin builds a snowman (the overridden snowball must still
// work end to end) and checks the pin is given once per character.
func TestFeastSnowmanPin(t *testing.T) {
	if testing.Short() {
		t.Skip("waits ~40s for the snowball's 2-second PLREVENT timers")
	}
	e := loadFeastEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Builder", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 853 // Xerkataal (ICE.SCR): snow on the ground all year
	build := func() string {
		feastCmd(e, p, "get snow")
		var out string
		for n := 0; n < 18; n++ {
			out = feastCmd(e, p, "push snowball")
			time.Sleep(2100 * time.Millisecond)
		}
		return out
	}
	out := build()
	if !strings.Contains(out, "into a snowman") || !strings.Contains(out, "glistening snowman pin") {
		t.Fatalf("first snowman: %q", out)
	}
	pins := 0
	for _, ii := range p.Inventory {
		if ii.Archetype == 9624 {
			pins++
			if name := e.formatItemName(e.items[9624], ii.Adj1, ii.Adj2, ii.Adj3); name != "a glistening snowman pin" {
				t.Errorf("pin is %q", name)
			}
		}
	}
	if pins != 1 || p.IntNums[1225] != 2026 {
		t.Fatalf("pins %d, INTNUM1225 %d", pins, p.IntNums[1225])
	}
	// Second snowman: built, but no second pin. (Room slot 9 holds the first
	// snowman, so build in the next room over.)
	p.RoomNumber = 854
	if out := build(); !strings.Contains(out, "into a snowman") || strings.Contains(out, "snowman pin") {
		t.Errorf("second snowman: %q", out)
	}
}
