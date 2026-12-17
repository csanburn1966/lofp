package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// EMBERFROST.SCR: Emberfrost Vale, reached by concentrating on the feast tree.

func efRunCEvent(t *testing.T, e *GameEngine, id int) {
	t.Helper()
	for _, ce := range e.cevents {
		if ce.ID == id {
			e.runCEvent(ce)
			return
		}
	}
	t.Fatalf("no CEVENT %d", id)
}

func efRoomItem(e *GameEngine, room, ref int) *gameworld.RoomItem {
	for i := range e.rooms[room].Items {
		if it := &e.rooms[room].Items[i]; it.Ref == ref && !it.IsPut {
			return it
		}
	}
	return nil
}

func TestEmberfrostWorldLoads(t *testing.T) {
	e := loadFullEngine(t)
	for n := 9800; n <= 9857; n++ {
		switch {
		case n <= 9801, n >= 9810 && n <= 9815, n >= 9820 && n <= 9825, n >= 9830 && n <= 9837,
			n >= 9840 && n <= 9845, n >= 9850 && n <= 9857:
			r := e.rooms[n]
			if r == nil {
				t.Errorf("room %d missing", n)
				continue
			}
			for dir, dest := range r.Exits {
				if e.rooms[dest] == nil {
					t.Errorf("room %d exit %s -> missing room %d", n, dir, dest)
				}
			}
		}
	}
	for n := 9800; n <= 9826; n++ {
		if e.monsters[n] == nil {
			t.Errorf("monster %d missing", n)
		}
	}
	names := map[int]string{9801: "ash troll hide", 9802: "snow-white yeti pelt", 9803: "fiery drake hide",
		9804: "icy wyrm hide", 9805: "fire lizard scale", 9806: "ice newt skin", 9807: "cinder hound fang",
		9808: "winter worg pelt"}
	skinAdj := map[int]int{9801: 9813, 9802: 9816, 9803: 9819, 9804: 9823, 9805: 9801, 9806: 9804, 9807: 9806, 9808: 9809}
	for arch, want := range names {
		m := e.monsters[skinAdj[arch]]
		if got := e.formatItemNameNoArticle(e.items[arch], 0, m.SkinAdj, 0); got != want {
			t.Errorf("skin %d from monster %d: %q, want %q", arch, m.Number, got, want)
		}
	}
	if got := FormatMonsterName(e.monsters[9809], e.monAdjs); got != "greater winter worg" {
		t.Errorf("worg name %q", got)
	}
	if got := e.formatItemNameNoArticle(e.items[9815], 25, 0, 0); got != "black iron scimitar" {
		t.Errorf("scimitar %q", got)
	}
	// The Feastmother stays put (only STRATEGY < 301 wanders) and never
	// attacks players on sight (GUARDIAN), or CEVENT 9800 would spawn another
	// every time she walked out of the camp.
	if fm := e.monsters[9826]; fm.Strategy < 301 || !fm.Guardian || !fm.Unique {
		t.Errorf("Feastmother: strategy %d, guardian %v, unique %v", fm.Strategy, fm.Guardian, fm.Unique)
	}
	if r := e.regions[9806]; r == nil || regionMineMetals(r) != "elkyri" {
		t.Errorf("region 9806: %+v", r)
	}
}

func TestEmberfrostPortalAndQuests(t *testing.T) {
	e := loadFeastEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Holly", "Test", RaceHuman, GenderFemale, nil)

	// The tree (FEASTSHOPS CEVENT 9651) is in Bazaar Center.
	efRunCEvent(t, e, 9651)
	p.RoomNumber = 206
	out := feastCmd(e, p, "concentrate on tree")
	if !strings.Contains(out, "ring of light") {
		t.Fatalf("concentrate: %q", out)
	}
	portal := efRoomItem(e, 206, 97)
	if portal == nil || portal.Archetype != 9800 || portal.Val2 != 9800 {
		t.Fatalf("portal: %+v", portal)
	}
	if out := feastCmd(e, p, "concentrate on tree"); !strings.Contains(out, "already open") {
		t.Errorf("second concentrate: %q", out)
	}
	feastCmd(e, p, "go portal")
	if p.RoomNumber != 9800 {
		t.Fatalf("go portal left the player in %d", p.RoomNumber)
	}

	// The Feastmother is put in the camp by CEVENT 9800.
	efRunCEvent(t, e, 9800)
	if n := len(e.monsterMgr.MonstersInRoom(9800)); n != 1 {
		t.Fatalf("%d monsters in the camp", n)
	}
	efRunCEvent(t, e, 9800)
	if n := len(e.monsterMgr.MonstersInRoom(9800)); n != 1 {
		t.Fatalf("second tick: %d monsters in the camp", n)
	}

	// Quest 1, in two halves.
	p.Inventory = []InventoryItem{{Archetype: 9805, Adj2: 126}, {Archetype: 9806, Adj2: 165}}
	xp := p.Experience
	out = feastCmd(e, p, "give scale to feastmother")
	if !strings.Contains(out, "Thank you") || !strings.Contains(out, "ice newt skin") || len(p.Inventory) != 1 {
		t.Errorf("first half: %q, inventory %d", out, len(p.Inventory))
	}
	out = feastCmd(e, p, "give skin to feastmother")
	if !strings.Contains(out, "fine warrior") || p.Experience != xp+2500 || p.IntNums[9801] != 2026 {
		t.Errorf("second half: %q, xp +%d, INTNUM9801 %d", out, p.Experience-xp, p.IntNums[9801])
	}
	p.Inventory = []InventoryItem{{Archetype: 9805, Adj2: 126}}
	if out := feastCmd(e, p, "give scale to feastmother"); !strings.Contains(out, "already done") || len(p.Inventory) != 1 {
		t.Errorf("repeat: %q", out)
	}

	// The crowns are shown and handed back.
	p.Inventory = []InventoryItem{{Archetype: 9811, Val2: 10, Val3: 136}, {Archetype: 9812, Val2: 10, Val3: 137}}
	xp = p.Experience
	feastCmd(e, p, "give ember crown to feastmother")
	out = feastCmd(e, p, "give frozen crown to feastmother")
	if len(p.Inventory) != 2 || p.Experience != xp+150000 || !strings.Contains(out, "come to dinner") {
		t.Errorf("crowns: %q, inventory %d, xp +%d", out, len(p.Inventory), p.Experience-xp)
	}

	// Ore: fiery and icy, any metal.
	p.Inventory = []InventoryItem{{Archetype: 1369, Adj1: 125, Adj2: 310}, {Archetype: 1369, Adj1: 166, Adj2: 147}}
	xp = p.Experience
	feastCmd(e, p, "give fiery ore to feastmother")
	feastCmd(e, p, "give ore to feastmother")
	if len(p.Inventory) != 0 || p.Experience != xp+250*p.Level {
		t.Errorf("ore: inventory %d, xp +%d (level %d)", len(p.Inventory), p.Experience-xp, p.Level)
	}

	// Something she doesn't want.
	p.Inventory = []InventoryItem{{Archetype: 9809}}
	p.IntNums[9805], p.IntNums[9815] = 0, 0
	if out := feastCmd(e, p, "say hello"); !strings.Contains(out, "Welcome to Emberfrost") {
		t.Errorf("say hello: %q", out)
	}

	// The portal closes after 15 minutes.
	for i := 0; i < 15; i++ {
		efRunCEvent(t, e, 9800)
	}
	if efRoomItem(e, 206, 97) != nil {
		t.Error("portal still open after 15 minutes")
	}
	// The camp's portal always leads home.
	p.RoomNumber = 9800
	feastCmd(e, p, "go portal")
	if p.RoomNumber != 206 {
		t.Errorf("camp portal led to %d", p.RoomNumber)
	}
}

// efCount counts living monsters of one kind in a room.
func efCount(e *GameEngine, room, def int) int {
	n := 0
	for _, m := range e.monsterMgr.MonstersInRoom(room) {
		if m.DefNumber == def {
			n++
		}
	}
	return n
}

func TestEmberfrostBaronCycle(t *testing.T) {
	e := loadFullEngine(t)
	// Without sessions PLRSINROOM reads 1, so the baron also summons spirits here.
	for i := 0; i < 20; i++ {
		efRunCEvent(t, e, 9801)
	}
	if efCount(e, 9837, 9821) != 1 || e.PVals[9800] != 1 {
		t.Fatalf("baron: %d, PVAL %d", efCount(e, 9837, 9821), e.PVals[9800])
	}
	if n := len(e.monsterMgr.MonstersInRoom(9837)); n > 4 {
		t.Errorf("%d monsters in the throne room", n)
	}
	// Killed: the death PVAL, then the crown.
	e.PVals[9800] = 2
	efRunCEvent(t, e, 9801)
	crown := efRoomItem(e, 9837, 20)
	if crown == nil || crown.Archetype != 9811 || crown.Val3 != 136 || e.PVals[9800] != 3 {
		t.Fatalf("crown: %+v, PVAL %d", crown, e.PVals[9800])
	}
	if n := len(e.monsterMgr.MonstersInRoom(9837)); n != 0 {
		t.Errorf("%d monsters left after the baron's death", n)
	}
	for i := 0; i < 121; i++ {
		efRunCEvent(t, e, 9801)
	}
	if efCount(e, 9837, 9821) != 1 {
		t.Errorf("baron didn't return")
	}

	// The captain: a GENMON per life, his sword when he dies.
	efRunCEvent(t, e, 9803)
	efRunCEvent(t, e, 9803)
	if mons := e.monsterMgr.MonstersInRoom(9836); len(mons) != 1 || mons[0].DefNumber != 9820 {
		t.Fatalf("captain: %+v", mons)
	}
	e.PVals[9802] = 2
	efRunCEvent(t, e, 9803)
	if s := efRoomItem(e, 9836, 21); s == nil || s.Archetype != 9813 || s.Val3 != 10 || s.Val2 != 8 {
		t.Errorf("sword: %+v", s)
	}
}

func TestEmberfrostForageAndMine(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Forager", "Test", RaceHuman, GenderMale, nil)
	p.Skills[18] = 100 // a certain find
	p.RoomNumber = 9821
	out := feastCmd(e, p, "forage")
	if !strings.Contains(out, "emberbloom") || len(p.Inventory) != 1 || p.Inventory[0].Archetype != 9809 {
		t.Fatalf("heat forage: %q %+v", out, p.Inventory)
	}
	if !p.RoundTimeExpiry.After(time.Now()) {
		t.Error("no round time")
	}
	// Still in round time: the room's find waits, and FORAGE refuses as usual.
	if out := e.ProcessCommand(ctx, p, "forage"); len(p.Inventory) != 1 {
		t.Errorf("forage in round time: %q", strings.Join(out.Messages, " "))
	}
	p.RoomNumber = 9844
	if out := feastCmd(e, p, "forage"); !strings.Contains(out, "rimefrost lily") {
		t.Errorf("cold forage: %q", out)
	}
	// Without Wood Lore the room adds nothing.
	p.Skills[18] = 0
	if out := feastCmd(e, p, "forage"); !strings.Contains(out, "no training in Wood Lore") {
		t.Errorf("forage without Wood Lore: %q", out)
	}

	// Each tier mines only its own metals.
	p.Skills[35] = 50
	p.Inventory = []InventoryItem{{Archetype: e.findMiningToolArch(t)}}
	for room, allowed := range map[int][]string{9812: {"copper", "iron"}, 9823: {"steel", "silver"},
		9852: {"gold", "randar"}, 9836: {"elkyri"}} {
		p.RoomNumber = room
		for i := 0; i < 40; i++ {
			p.Fatigue, p.RoundTimeExpiry = 100, time.Time{}
			e.doMineReal(ctx, p, nil)
		}
		for _, it := range p.Inventory[1:] {
			if it.Archetype != 1369 {
				continue // a gem
			}
			metal := it.Adj1
			if it.Adj2 != 0 {
				metal = it.Adj2
			}
			name := e.adjectives[metal]
			ok := false
			for _, a := range allowed {
				ok = ok || name == a
			}
			if !ok {
				t.Errorf("room %d mined %s ore", room, name)
			}
		}
		p.Inventory = p.Inventory[:1]
	}
}

func (e *GameEngine) findMiningToolArch(t *testing.T) int {
	t.Helper()
	for n, d := range e.items {
		if e.isMiningTool(d) {
			return n
		}
	}
	t.Fatal("no mining tool")
	return 0
}

func TestParseMineMetals(t *testing.T) {
	got := parseMineMetals("copper:60 Iron:40 elkyri bad:x")
	want := []mineMetal{{"copper", 60}, {"iron", 40}, {"elkyri", 1}, {"bad", 1}}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: %+v, want %+v", i, got[i], want[i])
		}
	}
}

// A worn crown's RUB imbues the wielded weapon, one charge at a time, and keeps
// its charge when there is no weapon that can take the spell.
func TestEmberfrostCrownRub(t *testing.T) {
	e := loadFullEngine(t)
	for _, c := range []struct{ arch, spell, crit int }{{9811, 136, 13}, {9812, 137, 14}} {
		p := e.CreateNewPlayer(context.Background(), "Crowned", "Test", RaceHuman, GenderMale, nil)
		p.RoomNumber = 9837
		p.Worn = []InventoryItem{{Archetype: c.arch, Val2: 10, Val3: c.spell, WornSlot: e.items[c.arch].WornSlot}}

		p.Wielded = nil
		if out := feastCmd(e, p, "rub crown"); !strings.Contains(out, "aren't wielding") || p.Worn[0].Val2 != 10 {
			t.Errorf("crown %d, no weapon: %d charges, %q", c.arch, p.Worn[0].Val2, out)
		}
		p.Wielded = &InventoryItem{Archetype: 501, Val3: 10} // forged-in heat
		if out := feastCmd(e, p, "rub crown"); !strings.Contains(out, "power of its own") || p.Worn[0].Val2 != 10 || p.Wielded.Val3 != 10 {
			t.Errorf("crown %d, flaring weapon: %d charges, %q", c.arch, p.Worn[0].Val2, out)
		}

		p.Wielded = &InventoryItem{Archetype: 501} // papenheimer
		out := feastCmd(e, p, "rub crown")
		if p.Wielded.Val3 != c.crit || p.Wielded.Val5 != bladeSpellCritMax || p.Wielded.BladeSpellExpiry.IsZero() {
			t.Errorf("crown %d: weapon not imbued: %+v, %q", c.arch, *p.Wielded, out)
		}
		if p.Worn[0].Val2 != 9 {
			t.Errorf("crown %d: %d charges after one rub", c.arch, p.Worn[0].Val2)
		}
		if !strings.Contains(out, "Your fiery papenheimer") && !strings.Contains(out, "Your icy papenheimer") {
			t.Errorf("crown %d: message: %q", c.arch, out)
		}
		expiry := p.Wielded.BladeSpellExpiry
		out = feastCmd(e, p, "rub crown")
		if !p.Wielded.BladeSpellExpiry.After(expiry) || p.Worn[0].Val2 != 8 {
			t.Errorf("crown %d: second rub didn't extend: %q", c.arch, out)
		}
	}
}

// GET COCOA by the camp fire: one cup at a time; drinking it works.
func TestEmberfrostCocoa(t *testing.T) {
	e := loadFullEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Cocoa", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 9800
	if out := feastCmd(e, p, "look cocoa"); !strings.Contains(out, "GET COCOA") {
		t.Errorf("look cocoa: %q", out)
	}
	out := feastCmd(e, p, "get cocoa")
	if !strings.Contains(out, "tin cup") || len(p.Inventory) != 1 || p.Inventory[0].Archetype != 9606 {
		t.Fatalf("get cocoa: %q %+v", out, p.Inventory)
	}
	if out := feastCmd(e, p, "take cocoa"); !strings.Contains(out, "already have") || len(p.Inventory) != 1 {
		t.Errorf("second cup: %q", out)
	}
	if out := feastCmd(e, p, "drink cocoa"); !strings.Contains(out, "rich and dark") {
		t.Errorf("drink cocoa: %q", out)
	}
	for i := 0; i < 10 && len(p.Inventory) > 0; i++ {
		feastCmd(e, p, "drink cocoa")
	}
	if out := feastCmd(e, p, "get cocoa"); !strings.Contains(out, "tin cup") {
		t.Errorf("cup after finishing the first: %q (inventory %+v)", out, p.Inventory)
	}
}

// The Feastmother marks the crowns she accepts: passed to a second character,
// they earn nothing. "give 2 crown" names the second crown, not two gold crowns.
func TestEmberfrostCrownsMarked(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	efRunCEvent(t, e, 9800) // the Feastmother
	a := e.CreateNewPlayer(ctx, "Victor", "Test", RaceHuman, GenderMale, nil)
	b := e.CreateNewPlayer(ctx, "Borrower", "Test", RaceHuman, GenderFemale, nil)
	a.RoomNumber, b.RoomNumber = 9800, 9800
	a.Inventory = []InventoryItem{{Archetype: 9811, Val2: 10, Val3: 136}, {Archetype: 9812, Val2: 10, Val3: 137}}
	gold, xp := a.Gold, a.Experience
	feastCmd(e, a, "give crown to feastmother")
	out := feastCmd(e, a, "give 2 crown to feastmother")
	if a.Experience != xp+150000 || a.Gold != gold || !strings.Contains(out, "come to dinner") {
		t.Fatalf("give 2 crown: %q, xp +%d, gold %d -> %d", out, a.Experience-xp, gold, a.Gold)
	}
	if len(a.Inventory) != 2 || a.Inventory[0].Val4 != 1 || a.Inventory[1].Val4 != 1 || a.Inventory[0].Val2 != 10 {
		t.Fatalf("crowns after: %+v", a.Inventory)
	}
	if out := feastCmd(e, a, "look crown"); !strings.Contains(out, "sprig of holly") {
		t.Errorf("look crown: %q", out)
	}
	b.Inventory, a.Inventory = a.Inventory, nil
	xp = b.Experience
	out = feastCmd(e, b, "give ember crown to feastmother")
	out += feastCmd(e, b, "give frozen crown to feastmother")
	if b.Experience != xp || b.IntNums[9807] != 0 || b.IntNums[9817] != 0 || !strings.Contains(out, "Win me one of your own") || len(b.Inventory) != 2 {
		t.Errorf("borrowed crowns: %q, xp +%d, INTNUMs %v", out, b.Experience-xp, b.IntNums)
	}
}

// Players attack the barons as BARON (or BARON EMBER / BARON ICE).
func TestEmberfrostBaronTarget(t *testing.T) {
	e := loadFullEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Hunter", "Test", RaceHuman, GenderMale, nil)
	for _, c := range []struct{ cevent, room, def int }{{9801, 9837, 9821}, {9802, 9857, 9825}} {
		efRunCEvent(t, e, c.cevent)
		p.RoomNumber = c.room
		for _, target := range []string{"baron", "baron " + map[int]string{9821: "ember", 9825: "ice"}[c.def]} {
			if inst, def := e.findMonsterInRoom(p, target); inst == nil || def.Number != c.def {
				t.Errorf("room %d: %q found %+v", c.room, target, def)
			}
		}
	}
}
