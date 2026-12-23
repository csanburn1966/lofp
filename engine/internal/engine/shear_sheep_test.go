package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestShearSheepWhereSheepLive: GET SHEEP yields wool in every grassland room
// (monster group 12). The wool used to need item slot 9, which nearly all of
// those rooms fill with the GMs' hidden area marker (item 693).
func TestShearSheepWhereSheepLive(t *testing.T) {
	e := loadFullEngine(t)
	rooms := 0
	for num, r := range e.rooms {
		if r.MonsterGroup != 12 {
			continue
		}
		rooms++
		p := e.CreateNewPlayer(context.Background(), "Shearer", "Test", RaceHuman, GenderFemale, nil)
		p.RoomNumber = num
		p.Skills[15] = 10 // the most the skill check allows: 95%
		p.Inventory = nil
		e.spawnMonster(e.monsters[200], num, 5)
		before := len(r.Items)
		var out string
		for try := 0; try < 60 && len(p.Inventory) == 0; try++ {
			out = feastCmd(e, p, "get sheep")
			p.BodyPoints = p.MaxBodyPoints
		}
		if len(p.Inventory) != 1 || p.Inventory[0].Archetype != 1374 || p.Inventory[0].Val1 != 10 {
			t.Errorf("room %d: no wool: %q %+v", num, strings.TrimSpace(out), p.Inventory)
		}
		if len(r.Items) != before {
			t.Errorf("room %d: shearing changed the room's items", num)
		}
	}
	if rooms == 0 {
		t.Fatal("no grassland rooms found")
	}
}

// TestShearSheepWaitsForRoundTime: shearing can't be repeated during its own
// round time, but picking something up off the floor still can.
func TestShearSheepWaitsForRoundTime(t *testing.T) {
	e := loadFullEngine(t)
	const room = 201
	p := e.CreateNewPlayer(context.Background(), "Shearer", "Test", RaceHuman, GenderFemale, nil)
	p.RoomNumber = room
	p.Inventory = nil
	e.spawnMonster(e.monsters[200], room, 5)
	mm := e.monsterMgr
	mm.mu.Lock()
	mm.instances[len(mm.instances)-1].Sleeping = true
	mm.mu.Unlock()
	get := func(cmd string) string {
		return strings.Join(e.ProcessCommand(context.Background(), p, cmd).Messages, " ")
	}
	get("get sheep")
	if len(p.Inventory) != 1 || !p.RoundTimeExpiry.After(time.Now()) {
		t.Fatalf("first clip: inventory %+v, round time until %v", p.Inventory, p.RoundTimeExpiry)
	}
	if out := get("get sheep"); len(p.Inventory) != 1 || !strings.Contains(out, "still busy") {
		t.Errorf("clipped again during round time: %q", out)
	}
	get("drop wool")
	if get("get wool"); len(p.Inventory) != 1 {
		t.Error("couldn't pick wool up during round time")
	}
	p.RoundTimeExpiry = time.Time{}
	if get("get sheep"); len(p.Inventory) != 2 {
		t.Error("couldn't clip again after round time")
	}
}
