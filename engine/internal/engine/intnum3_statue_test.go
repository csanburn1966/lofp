package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/scriptparser"
)

// TestIntNum3StatueMentionsCommand checks that CLIMB on room 917's GM statue
// points GMs at @intnum3, since the P3player/P3check script it describes is lost.
func TestIntNum3StatueMentionsCommand(t *testing.T) {
	r, err := scriptparser.ParseConfig("../../../original/scripts/LEGENDS.CFG")
	if err != nil {
		t.Fatalf("parse scripts: %v", err)
	}
	e := NewGameEngine(nil, &gameworld.ParsedData{
		Rooms: r.Rooms, Items: r.Items, Monsters: r.Monsters, Nouns: r.Nouns,
		Adjectives: r.Adjectives, MonsterAdjs: r.MonsterAdjs, Variables: r.Variables,
		StartRoom: r.StartRoom, BumpRoom: r.BumpRoom,
	})
	e.applyIntNum3StatuePatch() // a second run must not add the note twice
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Statue", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 917
	if p.IntNums == nil {
		p.IntNums = map[int]int{}
	}
	p.IntNums[3] = 1
	out := strings.Join(e.doItemInteraction(ctx, p, "CLIMB", []string{"statue"}).Messages, "\n")
	if !strings.Contains(out, "P3player") || strings.Count(out, "Use @intnum3 instead") != 1 {
		t.Errorf("CLIMB statue output:\n%s", out)
	}
}
