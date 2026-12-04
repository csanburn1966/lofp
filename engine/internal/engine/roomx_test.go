package engine

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

func newRoomXTestEngine(t *testing.T) *GameEngine {
	t.Helper()
	r, err := scriptparser.ParseConfig("../../../original/scripts/LEGENDS.CFG")
	if err != nil {
		t.Fatalf("parse scripts: %v", err)
	}
	return NewGameEngine(nil, &gameworld.ParsedData{
		Rooms: r.Rooms, Items: r.Items, Monsters: r.Monsters, Nouns: r.Nouns,
		Adjectives: r.Adjectives, MonsterAdjs: r.MonsterAdjs, Variables: r.Variables,
		Regions: r.Regions, Macros: r.Macros, OrgDefs: r.OrgDefs, MoneyDefs: r.MoneyDefs,
		StartRoom: r.StartRoom, BumpRoom: r.BumpRoom,
	})
}

func roomXHasBlock(steps []gameworld.ScriptStep, match func(*gameworld.ScriptBlock) bool) bool {
	for _, s := range steps {
		if s.Block != nil && (match(s.Block) || roomXHasBlock(s.Block.Body, match) || roomXHasBlock(s.Block.ElseBody, match)) {
			return true
		}
	}
	return false
}

// TestRoomXScriptShape: room 2 keeps its STOMP-gated main body, minus the
// dollar wipe that applyRoomXPatch removes.
func TestRoomXScriptShape(t *testing.T) {
	e := newRoomXTestEngine(t)
	room := e.rooms[roomXNumber]
	if room == nil {
		t.Fatal("room 2 not loaded")
	}
	stomp := false
	for _, b := range room.Scripts {
		if b.Type == "IFPREVERB" && len(b.Args) > 0 && strings.EqualFold(b.Args[0], roomXVerb) {
			stomp = true
			if !roomXHasBlock(b.Body, func(x *gameworld.ScriptBlock) bool {
				return x.Type == "IFVAR" && len(x.Args) > 0 && strings.EqualFold(x.Args[0], "DRUIDROOMX")
			}) {
				t.Error("STOMP body lost the DRUIDROOMX / CALL 15 hook")
			}
		}
	}
	if !stomp {
		t.Error("room 2 has no top-level IFPREVERB STOMP block")
	}
	wipe := func(x *gameworld.ScriptBlock) bool {
		return x.Type == "IFVAR" && len(x.Args) > 0 && strings.EqualFold(x.Args[0], "WEALTH1")
	}
	for _, b := range room.Scripts {
		if wipe(&b) || roomXHasBlock(b.Body, wipe) {
			t.Error("the WEALTH1 dollar wipe is still in Room X")
		}
	}
}

func TestPlayerNumSlots(t *testing.T) {
	e := &GameEngine{}
	a, b, c := &Player{FirstName: "A"}, &Player{FirstName: "B"}, &Player{FirstName: "C"}
	if e.playerNum(&Player{}) != -1 {
		t.Error("no active player should be -1")
	}
	if e.playerNum(a) != 1 || e.playerNum(b) != 2 || e.playerNum(a) != 1 {
		t.Error("slots should count from 1 and stay put")
	}
	e.releasePlayerNum("A")
	if e.playerNum(c) != 1 {
		t.Error("a freed slot should be reused first")
	}
	e.prunePlayerNums([]*Player{c})
	if e.playerNum(b) != 2 {
		// B was pruned, so it takes the lowest free slot again.
		t.Error("pruned player should get the lowest free slot")
	}
}

// TestRoomXPass runs real passes: the Druid macro's daily creod roll happens
// once, zero-initialized globals no longer match every player, a targeted
// hook fires for its player only, and dollars survive.
func TestRoomXPass(t *testing.T) {
	e := newRoomXTestEngine(t)
	ctx := context.Background()
	var mu sync.Mutex
	got := map[string][]string{}
	e.SetSendToPlayer(func(name string, msgs []string) {
		mu.Lock()
		got[name] = append(got[name], msgs...)
		mu.Unlock()
	})
	p1 := e.CreateNewPlayer(ctx, "Roomxone", "Test", RaceHuman, GenderMale, nil)
	p2 := e.CreateNewPlayer(ctx, "Roomxtwo", "Test", RaceHuman, GenderFemale, nil)
	for _, p := range []*Player{p1, p2} {
		p.RoomNumber = e.startRoom
		if e.rooms[p.RoomNumber] == nil {
			t.Fatalf("start room %d missing", p.RoomNumber)
		}
		if p.Currencies == nil {
			p.Currencies = map[int]int{}
		}
		p.Currencies[1] = 50
	}
	e.SetSessionProvider(portalTestSessions{p1, p2})

	for _, v := range []string{"CREODTODAY", "PATCREODFIND", "SLIMEPLAYER"} {
		if !e.namedVarNames[v] {
			t.Fatalf("%s is not a declared script variable", v)
		}
	}

	e.roomXTick()
	if e.NamedVars["CREODTODAY"] != 1234 {
		t.Fatalf("Druid macro did not run: CREODTODAY = %d", e.NamedVars["CREODTODAY"])
	}
	if f := e.NamedVars["PATCREODFIND"]; f != 0 && f != 1 {
		t.Errorf("PATCREODFIND = %d", f)
	}
	for _, p := range []*Player{p1, p2} {
		for _, m := range got[p.FirstName] {
			if strings.Contains(m, "pool of slime") {
				t.Errorf("%s slimed with SLIMEPLAYER unset", p.FirstName)
			}
		}
		if p.Currencies[1] != 50 {
			t.Errorf("%s dollars = %d, want 50", p.FirstName, p.Currencies[1])
		}
	}

	// The roll happens once: CREODTODAY now blocks it.
	e.NamedVars["PATCREODFIND"] = 0
	for i := 0; i < 50; i++ {
		e.roomXTick()
	}
	if e.NamedVars["PATCREODFIND"] != 0 {
		t.Error("creod roll ran again after CREODTODAY was set")
	}

	got = map[string][]string{}
	e.NamedVars["SLIMEPLAYER"] = e.playerNum(p2)
	e.roomXTick()
	slimed := func(name string) bool {
		return strings.Contains(strings.Join(got[name], "\n"), "dissolves into a pool of slime")
	}
	if !slimed(p2.FirstName) || slimed(p1.FirstName) {
		t.Errorf("SLIMEPLAYER hook: p1=%v p2=%v (%q)", slimed(p1.FirstName), slimed(p2.FirstName), got)
	}
	if e.NamedVars["SLIMEPLAYER"] != 0 {
		t.Error("SLIMEPLAYER was not reset")
	}
}

// TestLichBecoming follows a new lich through Room X and the Web: blasted
// dead for not being undead, turned to dust and taken to room 3460, raised
// undead there and returned to where they fell, and then left alone.
func TestLichBecoming(t *testing.T) {
	e := newRoomXTestEngine(t)
	ctx := context.Background()
	out := captureOutput(e)
	p := e.CreateNewPlayer(ctx, "Kharuman", "T", RaceHuman, GenderMale, nil)
	start := e.startRoom
	p.RoomNumber = start
	p.MaxBodyPoints, p.BodyPoints = 200, 200
	p.MaxMana, p.Mana = 400, 100
	if p.IntNums == nil {
		p.IntNums = map[int]int{}
	}
	p.IntNums[57] = -47 // the ritual's mark (EDDIE1.SCR)
	e.SetSessionProvider(portalTestSessions{p})

	e.roomXTick()
	if !p.Dead {
		t.Fatalf("not killed by the lich check: BP %d\n%s", p.BodyPoints, out.to(p.FirstName))
	}
	if !strings.Contains(out.to(p.FirstName), "black magical energy erupts") {
		t.Errorf("no blast message: %q", out.to(p.FirstName))
	}

	e.roomXTick()
	if p.RoomNumber != 3460 {
		t.Fatalf("corpse not taken to the Web: room %d\n%s", p.RoomNumber, out.to(p.FirstName))
	}
	if e.NamedVars["LICHROOM"] != start {
		t.Errorf("LICHROOM = %d, want %d", e.NamedVars["LICHROOM"], start)
	}
	// EDDIE1.SCR also leaves a pile of dust (NEWITEM 9 512) after its MOVE,
	// but the engine skips nested blocks after a MOVE (execSteps), so none
	// appears. Cosmetic: nothing in the chain needs it.

	// The Web's IFENTRY, run now instead of over 70 seconds of PLREVENTs.
	sc := e.RunEntryScripts(p, e.rooms[3460])
	segs := sc.DeferredSegments
	for len(segs) > 0 {
		seg := segs[0]
		segs = segs[1:]
		ssc := &ScriptContext{Player: p, Room: e.rooms[seg.RoomNumber], Engine: e}
		ssc.execSteps(seg.Steps)
		segs = append(segs, ssc.DeferredSegments...)
	}
	if p.Dead || !p.IsUndead() || p.RoomNumber != start || p.BodyPoints < 2 {
		t.Fatalf("rebirth: dead %v undead %v room %d BP %d", p.Dead, p.IsUndead(), p.RoomNumber, p.BodyPoints)
	}

	before := out.to(p.FirstName)
	e.roomXTick()
	if after := strings.TrimPrefix(out.to(p.FirstName), before); strings.Contains(after, "erupts") || p.Dead {
		t.Errorf("lich blasted again after becoming undead: %q", after)
	}
}
