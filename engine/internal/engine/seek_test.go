package engine

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/jonradoff/lofp/internal/scriptparser"
)

// runTestScript parses body as a macro and runs it in sc, as CALL would.
func runTestScript(t *testing.T, sc *ScriptContext, body string) {
	t.Helper()
	r, err := scriptparser.ParseScriptContent("MACRO 9999\n"+body+"\n", "test.scr")
	if err != nil || len(r.Macros) == 0 {
		t.Fatalf("parse: %v", err)
	}
	for _, block := range r.Macros[0].Scripts {
		if block.Type == "ACTION" {
			for _, a := range block.Actions {
				sc.execAction(a)
			}
			continue
		}
		sc.execBlock(block)
	}
}

type capturedOutput struct {
	mu   sync.Mutex
	msgs map[string][]string
	room map[int][]string
}

func captureOutput(e *GameEngine) *capturedOutput {
	c := &capturedOutput{msgs: map[string][]string{}, room: map[int][]string{}}
	e.SetSendToPlayer(func(name string, m []string) {
		c.mu.Lock()
		c.msgs[name] = append(c.msgs[name], m...)
		c.mu.Unlock()
	})
	bc := func(room int, m []string) {
		c.mu.Lock()
		c.room[room] = append(c.room[room], m...)
		c.mu.Unlock()
	}
	e.roomBroadcast = bc
	e.roomBroadcastExclude = func(room int, _ string, m []string) { bc(room, m) }
	return c
}

func (c *capturedOutput) to(name string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.msgs[name], "\n")
}

// TestIfSeek: IFSEEK finds the item by Seek ID, makes it the current item and
// its holder the current player, wherever the script was set off.
func TestIfSeek(t *testing.T) {
	e := newRoomXTestEngine(t)
	ctx := context.Background()
	out := captureOutput(e)
	actor := e.CreateNewPlayer(ctx, "Seeker", "T", RaceHuman, GenderMale, nil)
	wearer := e.CreateNewPlayer(ctx, "Wearer", "T", RaceHuman, GenderFemale, nil)
	actor.RoomNumber, wearer.RoomNumber = e.startRoom, 281
	wearer.Worn = append(wearer.Worn, InventoryItem{Archetype: 1458, Seek: 734})
	e.SetSessionProvider(portalTestSessions{actor, wearer})

	script := `IFSEEK 734
  IFITEM -1 WORN
    ECHO PLAYER Someone just attempted to use magic on the gate!
    EQUAL ITEMVAL2 5
  ENDIF
ELSE
  ECHO PLAYER Nobody to warn.
ENDIF`

	// Set off by another player: the wearer is told, the actor is not.
	sc := &ScriptContext{Player: actor, Room: e.rooms[actor.RoomNumber], Engine: e}
	runTestScript(t, sc, script)
	if !strings.Contains(out.to("Wearer"), "attempted to use magic") {
		t.Errorf("wearer not told: %q", out.to("Wearer"))
	}
	if strings.Contains(strings.Join(sc.Messages, "\n"), "attempted") {
		t.Errorf("actor got the wearer's line: %q", sc.Messages)
	}
	if wearer.Worn[len(wearer.Worn)-1].Val2 != 5 {
		t.Error("ITEMVAL2 was not written back to the sought item")
	}

	// From a CEVENT (no player): same.
	out.msgs = map[string][]string{}
	runTestScript(t, &ScriptContext{Player: &Player{}, Room: e.rooms[281], Engine: e}, script)
	if !strings.Contains(out.to("Wearer"), "attempted to use magic") {
		t.Errorf("CEVENT: wearer not told: %q", out.to("Wearer"))
	}

	// The holder sets it off themselves: output stays in their command.
	out.msgs = map[string][]string{}
	sc = &ScriptContext{Player: wearer, Room: e.rooms[wearer.RoomNumber], Engine: e}
	runTestScript(t, sc, script)
	if !strings.Contains(strings.Join(sc.Messages, "\n"), "attempted to use magic") || out.to("Wearer") != "" {
		t.Errorf("holder's own run: messages %q, sent %q", sc.Messages, out.to("Wearer"))
	}

	// Nobody holds it: ELSE.
	wearer.Worn = wearer.Worn[:len(wearer.Worn)-1]
	sc = &ScriptContext{Player: actor, Room: e.rooms[actor.RoomNumber], Engine: e}
	runTestScript(t, sc, script)
	if !strings.Contains(strings.Join(sc.Messages, "\n"), "Nobody to warn") {
		t.Errorf("no ELSE: %q", sc.Messages)
	}

	// Lying in a room: that room and item are current.
	room := e.rooms[281]
	room.Items = append(room.Items, roomItemFromInventory(&InventoryItem{Archetype: 1458, Seek: 777}))
	room.Items[len(room.Items)-1].Ref = 9
	runTestScript(t, &ScriptContext{Player: actor, Room: e.rooms[actor.RoomNumber], Engine: e}, `IFSEEK 777
  EQUAL ITEMVAL3 42
ENDIF`)
	if room.Items[len(room.Items)-1].Val3 != 42 {
		t.Error("floor item was not the current item")
	}
}

// TestScriptDamage: DAMAGEPLR shows a hit like the original's and follows the
// direct-hit rule; variable amounts work.
func TestScriptDamage(t *testing.T) {
	e := newRoomXTestEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Faller", "T", RaceHuman, GenderMale, nil)
	p.RoomNumber = e.startRoom
	run := func(body string) *ScriptContext {
		sc := &ScriptContext{Player: p, Room: e.rooms[p.RoomNumber], Engine: e}
		runTestScript(t, sc, body)
		return sc
	}

	p.BodyPoints, p.MaxBodyPoints = 100, 100
	sc := run("DAMAGEPLR CRUSH 15 You make it about halfway, but then slip and tumble down!")
	got := strings.Join(sc.Messages, "\n")
	if !strings.HasPrefix(got, "You make it about halfway") || !strings.Contains(got, "blow to") || !strings.Contains(got, "[15 Damage]") {
		t.Errorf("hit line: %q", got)
	}
	if p.BodyPoints != 85 || p.Dead {
		t.Errorf("BP %d dead %v", p.BodyPoints, p.Dead)
	}

	sc = run("EQUAL DUMMY1 5\nDAMAGEPLR BODYONLY DUMMY1 The sanctity of this place causes you to writhe in agony!")
	if p.BodyPoints != 80 || strings.Contains(strings.Join(sc.Messages, "\n"), "Damage]") {
		t.Errorf("BODYONLY with variable: BP %d, %q", p.BodyPoints, sc.Messages)
	}

	p.BodyPoints = 10
	run("DAMAGEPLR BURN 10 Flames!")
	if !p.Unconscious || p.Dead {
		t.Errorf("exactly 0 should knock out: unconscious %v dead %v", p.Unconscious, p.Dead)
	}

	p.Unconscious, p.Position = false, 0
	p.BodyPoints = 1
	sc = run("DAMAGEPLR ELECTRIC 75 You feel as if you are being ripped apart!")
	if !p.Dead {
		t.Error("below 0 should kill")
	}
	if strings.Contains(strings.Join(sc.Messages, "\n"), "misfortune slays") {
		t.Errorf("killer line leaked: %q", sc.Messages)
	}
}

func TestScriptDeadAndRaiseUndead(t *testing.T) {
	e := newRoomXTestEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Corpse", "T", RaceHuman, GenderMale, nil)
	p.RoomNumber = e.startRoom
	run := func(body string) {
		runTestScript(t, &ScriptContext{Player: p, Room: e.rooms[p.RoomNumber], Engine: e}, body)
	}
	run("EQUAL DEAD 1")
	if !p.Dead || p.BodyPoints != 0 {
		t.Fatalf("EQUAL DEAD 1: dead %v BP %d", p.Dead, p.BodyPoints)
	}
	run("EQUAL DEAD 0")
	if p.Dead || p.BodyPoints < 1 {
		t.Fatalf("EQUAL DEAD 0: dead %v BP %d", p.Dead, p.BodyPoints)
	}
	run("EQUAL DEAD 1\nSPELL 352 99")
	if p.Dead || !p.IsUndead() || p.BodyPoints < 1 {
		t.Errorf("Raise Undead: dead %v undead %v BP %d", p.Dead, p.IsUndead(), p.BodyPoints)
	}
}
