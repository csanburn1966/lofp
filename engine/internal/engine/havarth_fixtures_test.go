package engine

import (
	"context"
	"strings"
	"testing"
)

// The mining company's fixtures are the things its room descriptions mention
// (they were once listed by noun number: the desk was an entrance, the sign an
// orb, the map a shield), they show their own text, and they stay put.
func TestHavarthFixtures(t *testing.T) {
	e := loadFullEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Surveyor", "Test", RaceHuman, GenderMale, nil)
	for _, c := range []struct {
		room      int
		cmd, want string
	}{
		{9400, "look map", "Fayd at its center"},
		{9400, "look desk", "buried in ledgers"},
		{9400, "look strongbox", ""},
		{9401, "look desk", "rock samples"},
		{9401, "read sign", "LOST INSTRUMENTS"},
		{9402, "look rack", "Pickaxes, shovels"},
		{9402, "look workbench", "scarred from years"},
	} {
		p.RoomNumber = c.room
		noun := strings.Fields(c.cmd)[1]
		out := feastCmd(e, p, c.cmd)
		if strings.Contains(out, "don't see") || !strings.Contains(out, c.want) {
			t.Errorf("room %d %q: %q", c.room, c.cmd, out)
		}
		t.Logf("%d %s: %s", c.room, c.cmd, out)
		if out := feastCmd(e, p, "get "+noun); len(p.Inventory) != 0 || p.Wielded != nil {
			t.Errorf("room %d: %s can be taken: %q", c.room, noun, out)
		}
	}
	p.RoomNumber = 9401
	p.Inventory = []InventoryItem{{Archetype: 9400}}
	if out := feastCmd(e, p, "put instrument on desk"); len(p.Inventory) != 0 {
		t.Errorf("put on desk: %q", out)
	}
}
