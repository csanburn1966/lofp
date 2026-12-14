package engine

import (
	"context"
	"strings"
	"testing"
)

// Tapping a carried item that no script handles tells the room who tapped what,
// without the actor's "Nothing happens."
func TestTapUnscriptedItemEchoesToRoom(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Moordread", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	for num, def := range e.items {
		if strings.ToLower(e.getItemNounName(def)) != "ring" {
			continue
		}
		p.Inventory = []InventoryItem{{Archetype: num}}
		r := e.doItemInteraction(ctx, p, "TAP", []string{"ring"})
		out := strings.Join(r.Messages, "\n")
		if !strings.Contains(out, "Nothing happens.") {
			continue // scripted ring; try another
		}
		name := e.formatItemName(def, 0, 0, 0)
		want := "Moordread taps " + name + "."
		if len(r.RoomBroadcast) != 1 || r.RoomBroadcast[0] != want {
			t.Fatalf("room broadcast = %q, want %q", r.RoomBroadcast, want)
		}
		return
	}
	t.Skip("no unscripted ring in the world")
}

func TestConcentrateUnscriptedItemEcho(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Moordread", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 201
	for num, def := range e.items {
		if strings.ToLower(e.getItemNounName(def)) != "ring" {
			continue
		}
		p.Inventory = []InventoryItem{{Archetype: num}}
		r := e.doItemInteraction(ctx, p, "CONCENTRATE", []string{"ring"})
		out := strings.Join(r.Messages, "\n")
		if !strings.Contains(out, "Nothing happens.") {
			continue
		}
		name := e.formatItemName(def, 0, 0, 0)
		if out != "You concentrate on "+name+". Nothing happens." {
			t.Fatalf("actor message = %q", out)
		}
		want := "Moordread concentrates on " + name + "."
		if len(r.RoomBroadcast) != 1 || r.RoomBroadcast[0] != want {
			t.Fatalf("room broadcast = %q, want %q", r.RoomBroadcast, want)
		}
		return
	}
	t.Skip("no unscripted ring in the world")
}
