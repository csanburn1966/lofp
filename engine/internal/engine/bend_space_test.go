package engine

import (
	"context"
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

// Bend Space II takes the caster's whole group along, whether the caster
// leads the group or is only a member of it.
func TestBendSpaceIIMovesWholeGroup(t *testing.T) {
	r, err := scriptparser.ParseConfig("../../../original/scripts/LEGENDS.CFG")
	if err != nil {
		t.Fatalf("parse scripts: %v", err)
	}
	e := NewGameEngine(nil, &gameworld.ParsedData{
		Rooms: r.Rooms, Items: r.Items, Monsters: r.Monsters, Nouns: r.Nouns,
		Adjectives: r.Adjectives, MonsterAdjs: r.MonsterAdjs, Variables: r.Variables,
		Regions: r.Regions, Macros: r.Macros, OrgDefs: r.OrgDefs,
		StartRoom: r.StartRoom, BumpRoom: r.BumpRoom,
	})
	ctx := context.Background()
	mk := func(name string) *Player {
		return e.CreateNewPlayer(ctx, name, "Bender", RaceHuman, GenderMale, nil)
	}
	leader, a, b, away := mk("Leda"), mk("Ash"), mk("Bram"), mk("Faraway")
	e.SetSessionProvider(portalTestSessions{leader, a, b, away})
	leader.IsGroupLeader, leader.GroupMembers = true, []string{a.FirstName, b.FirstName, away.FirstName}
	a.Following, b.Following, away.Following = leader.FirstName, leader.FirstName, leader.FirstName

	const from, to, elsewhere = 1322, 1321, 1320
	for _, caster := range []*Player{leader, a} {
		for _, p := range []*Player{leader, a, b} {
			p.RoomNumber = from
		}
		away.RoomNumber = elsewhere
		caster.Marks = map[int]int{1: to}
		e.castBendSpaceII(ctx, caster, []string{"1"})
		for _, p := range []*Player{leader, a, b} {
			if p.RoomNumber != to {
				t.Errorf("%s cast: %s stayed in room %d", caster.FirstName, p.FirstName, p.RoomNumber)
			}
		}
		if away.RoomNumber != elsewhere {
			t.Errorf("%s cast: member in another room was moved", caster.FirstName)
		}
	}
}
