package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

func loadFullEngine(t *testing.T) *GameEngine {
	t.Helper()
	r, err := scriptparser.ParseConfig("../../../original/scripts/LEGENDS.CFG")
	if err != nil {
		t.Fatalf("parse scripts: %v", err)
	}
	return NewGameEngine(nil, &gameworld.ParsedData{
		Rooms: r.Rooms, Items: r.Items, Monsters: r.Monsters, Nouns: r.Nouns,
		Adjectives: r.Adjectives, MonsterAdjs: r.MonsterAdjs, Variables: r.Variables,
		CEvents: r.CEvents, Macros: r.Macros, Regions: r.Regions, ForageDefs: r.ForageDefs, SeasonalForageDefs: r.SeasonalForageDefs,
		StartRoom: r.StartRoom, BumpRoom: r.BumpRoom,
	})
}

// unscriptedFlask finds a plain flask archetype (LIQCONTAINER, no scripts).
func unscriptedFlask(t *testing.T, e *GameEngine) int {
	t.Helper()
	for n, d := range e.items {
		if d.Type == "LIQCONTAINER" && len(d.Scripts) == 0 && e.getItemNounName(d) == "flask" {
			return n
		}
	}
	t.Fatal("no flask archetype")
	return 0
}

// TestPsiPotionRitual walks ROOM 917's psi ritual with a poison potion in a
// flask: Mind over Matter 30+ transmutes it (CONCENTRATE), another player
// imprints it (PROJECT), and only that player can drink it safely.
func TestPsiPotionRitual(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	flask := unscriptedFlask(t, e)
	azure := potionLiquidAdjIDs[0]
	color := e.getAdjName(azure)

	psion := e.CreateNewPlayer(ctx, "Psion", "Test", RaceHuman, GenderMale, nil)
	psion.RoomNumber = 201
	psion.IntNums = map[int]int{3: 500}
	psion.Skills[28] = 30
	psion.Inventory = []InventoryItem{{Archetype: flask, State: "OPEN", Val1: 100, Val2: 5, Val3: 321, Val4: azure}}

	// By the potion's look, as the player tried it.
	out := strings.Join(e.doItemInteraction(ctx, psion, "CONCENTRATE", []string{color, "potion"}).Messages, "\n")
	if !strings.Contains(out, "transmute it on the molecular level") {
		t.Fatalf("concentrate %s potion: %q", color, out)
	}
	f := &psion.Inventory[0]
	if f.PotionVal1 != 1 || e.getAdjName(f.Val4) != "fizzing" || f.Val1 != 100 || f.Val2 != 5 {
		t.Fatalf("after transmuting: %+v", *f)
	}
	// Again, by the vessel: already transmuted.
	out = strings.Join(e.doItemInteraction(ctx, psion, "CONCENTRATE", []string{"flask"}).Messages, "\n")
	if !strings.Contains(out, "nothing happens") {
		t.Errorf("concentrate flask a second time: %q", out)
	}

	// Another player imprints it.
	imprinter := e.CreateNewPlayer(ctx, "Imprinter", "Test", RaceHuman, GenderMale, nil)
	imprinter.RoomNumber = 201
	imprinter.IntNums = map[int]int{3: 600}
	imprinter.Inventory = []InventoryItem{*f}
	psion.Inventory = nil
	out = strings.Join(e.doProjectPsi(ctx, imprinter, []string{"fizzing", "potion"}).Messages, "\n")
	if !strings.Contains(out, "project your brainpattern into the fizzing potion") {
		t.Fatalf("project: %q", out)
	}
	f = &imprinter.Inventory[0]
	if f.PotionVal5 != 600 || e.getAdjName(f.Val4) != "oily" {
		t.Fatalf("after imprinting: %+v", *f)
	}

	// Dropping the flask and picking it up again keeps the ritual state.
	e.doDrop(ctx, imprinter, []string{"flask"})
	if len(imprinter.Inventory) != 0 {
		t.Fatalf("flask not dropped: %+v", imprinter.Inventory)
	}
	e.doGet(ctx, imprinter, "GET", []string{"flask"})
	if len(imprinter.Inventory) != 1 {
		t.Fatalf("flask not picked up: %+v", imprinter.Inventory)
	}
	f = &imprinter.Inventory[0]
	if f.PotionVal1 != 1 || f.PotionVal5 != 600 {
		t.Fatalf("ritual state lost on drop and get: %+v", *f)
	}

	// Someone else drinking it is hurt.
	other := e.CreateNewPlayer(ctx, "Other", "Test", RaceHuman, GenderMale, nil)
	other.RoomNumber = 201
	other.IntNums = map[int]int{3: 700}
	other.Inventory = []InventoryItem{*f}
	out = strings.Join(e.doDrink(ctx, other, []string{"flask"}).Messages, "\n")
	if !strings.Contains(out, "another person's brainpattern") {
		t.Errorf("stranger drinks: %q", out)
	}

	// The imprinter drinks it: the brain fizz starts (PPOISON1 = their INTNUM3).
	out = strings.Join(e.doDrink(ctx, imprinter, []string{"oily", "potion"}).Messages, "\n")
	if !strings.Contains(out, "Your temples throb") {
		t.Errorf("imprinter drinks: %q", out)
	}
	sc := &ScriptContext{Player: imprinter, Room: e.rooms[201], Engine: e}
	if got := sc.getVar("PPOISON1"); got != 600 {
		t.Errorf("PPOISON1 = %d, want 600", got)
	}

	// Room X's per-player pulse then trades mana for psi (moved there from
	// CEVENT 94, which runs with no player) until mana runs out.
	imprinter.Mana, imprinter.MaxMana = 25, 100
	imprinter.Psi, imprinter.MaxPsi = 0, 100
	imprinter.Fatigue, imprinter.MaxFatigue = 50, 50
	e.runRoomX(imprinter)
	if imprinter.Psi != 5 || imprinter.Mana != 15 {
		t.Errorf("after one pulse: psi %d mana %d, want 5 and 15", imprinter.Psi, imprinter.Mana)
	}
	e.runRoomX(imprinter)
	e.runRoomX(imprinter) // mana goes below 0: the fizz ends
	if got := sc.getVar("PPOISON1"); got != 0 {
		t.Errorf("PPOISON1 after mana ran out = %d, want 0", got)
	}
	psi := imprinter.Psi
	e.runRoomX(imprinter)
	if imprinter.Psi != psi {
		t.Errorf("psi still rising after the fizz ended: %d -> %d", psi, imprinter.Psi)
	}
	for _, ce := range e.cevents {
		if ce.ID == 94 && ce.Room == 44 {
			if len(ce.Scripts) == 0 {
				t.Error("CEVENT 94 lost its other blocks")
			}
			for _, b := range ce.Scripts {
				if b.Type == "IFVAR" && len(b.Args) > 0 && strings.HasPrefix(strings.ToUpper(b.Args[0]), "PPOISON") {
					t.Error("PPOISON block still in CEVENT 94")
				}
			}
		}
	}
}

// TestManangoBerryRitual walks the manango berry: Rite of Preparation silvers
// the pit, Commune with Nature grows it into a berry, the berry absorbs a spell
// from its list, and eating it casts that spell.
func TestManangoBerryRitual(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Druid", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	p.IsGM = true // skips spell-knowledge checks; the scripts are what's tested
	p.Mana, p.MaxMana = 500, 500
	p.Inventory = []InventoryItem{{Archetype: 1680, Adj1: 1236, Val5: 10}}

	cast := func(spell int, target string) string {
		p.PreparedSpell = spell
		p.RoundTimeExpiry = time.Time{}
		return strings.Join(e.doCastSpell(ctx, p, []string{target}).Messages, "\n")
	}
	if out := cast(412, "pit"); !strings.Contains(out, "shiny silver") {
		t.Fatalf("rite of preparation on the pit: %q", out)
	}
	if p.Inventory[0].Adj1 != 658 {
		t.Fatalf("pit not silvered: %+v", p.Inventory[0])
	}
	mana := p.Mana
	if out := cast(533, "pit"); !strings.Contains(out, "grows into a tiny berry") {
		t.Fatalf("commune with nature on the pit: %q", out)
	}
	if p.Mana >= mana {
		t.Errorf("commune with nature cost no mana (%d -> %d)", mana, p.Mana)
	}
	var berry *InventoryItem
	for i := range p.Inventory {
		if p.Inventory[i].Archetype == 1229 {
			berry = &p.Inventory[i]
		}
	}
	if berry == nil {
		t.Fatalf("no berry: %+v", p.Inventory)
	}
	if out := cast(102, "berry"); !strings.Contains(out, "absorbs your spell") {
		t.Fatalf("mystic armor into the berry: %q", out)
	}
	if berry.ItemBits&(1<<10) == 0 {
		t.Errorf("berry itembit10 not set: %b", berry.ItemBits)
	}
	// Eating it casts the absorbed spell (Mystic Armor) on the eater.
	out := strings.Join(e.doEat(ctx, p, []string{"berry"}).Messages, "\n")
	t.Logf("eat berry: %q", out)
	if !strings.Contains(strings.ToLower(out), "armor") {
		t.Errorf("eating the berry didn't cast Mystic Armor: %q", out)
	}
}
