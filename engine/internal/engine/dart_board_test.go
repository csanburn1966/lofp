package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// TestSaloonDartBoard plays darts in the Saloon (SALOON.SCR room 3176) by the
// board's own RECALL instructions: take a dart, USE it, aim with PULL/WAVE and
// GAZE, CAST it, POINT at the board for the score, THUMP for fresh darts.
func TestSaloonDartBoard(t *testing.T) {
	e := loadFullEngine(t)
	p := e.CreateNewPlayer(context.Background(), "Darter", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 3176
	room := e.rooms[3176]
	board := func() (boards, darts int) {
		for _, ri := range room.Items {
			if ri.Archetype == 1127 {
				boards++
			}
			if ri.Archetype == 13 && ri.IsPut && ri.PutIn == 2 {
				darts++
			}
		}
		return boards, darts + len(e.roomContainerGet(3176, 2))
	}
	step := func(cmd, want string) string {
		t.Helper()
		out := feastCmd(e, p, cmd)
		if !strings.Contains(out, want) {
			t.Errorf("%s: want %q in %q", cmd, want, out)
		}
		return out
	}

	step("look on board", "a dart")
	// Taking a dart used to delete the board, which shares the darts' ref.
	step("get dart", "You pick up a dart.")
	if b, d := board(); b != 1 || d != 4 {
		t.Fatalf("after get dart: %d boards, %d darts", b, d)
	}
	step("use dart", "good grip")
	step("gaze board", "outer circle")
	step("pull dart", "tad more altitude")
	step("wave dart", "waggle the dart")
	step("cast dart at board", "You cast the dart at the board.")
	if b, d := board(); b != 1 || (d != 5 && d != 4) { // a miss lands on the sign, not the board
		t.Fatalf("after the throw: %d boards, %d darts", b, d)
	}
	p.Flag3 = 35
	step("point at board", "you have 35 points")
	step("point board", "you have 35 points")

	// A dart from the board, gripped from the hand with no darts left on the board.
	for i := 0; i < 6; i++ {
		feastCmd(e, p, "get dart from board")
	}
	if _, d := board(); d != 0 {
		t.Fatalf("board should be empty, has %d", d)
	}
	step("use dart", "good grip")
	step("cast dart", "You cast the dart at the board.")

	// THUMP: one board with five fresh darts, not the old ones plus five.
	step("thump board", "new round of five darts")
	if b, d := board(); b != 1 || d != 5 {
		t.Errorf("after thump: %d boards, %d darts", b, d)
	}
	step("thump board", "new round of five darts")
	if b, d := board(); b != 1 || d != 5 {
		t.Errorf("after a second thump: %d boards, %d darts", b, d)
	}

	// CAST still casts spells when no script takes it.
	if out := feastCmd(e, p, "cast fireball"); strings.Contains(out, "You cast the dart") {
		t.Errorf("cast fireball: %q", out)
	}
}

// TestHubItemRemovePut checks that another machine's item_remove for a dart
// taken off the board removes that dart, not the board under it.
func TestHubItemRemovePut(t *testing.T) {
	e := loadFullEngine(t)
	room := e.rooms[3176]
	count := func(arch int) (n int) {
		for _, ri := range room.Items {
			if ri.Archetype == arch && ri.Ref == 2 {
				n++
			}
		}
		return
	}
	dart := dartRoomItem(2, 13, true)
	e.ApplyRoomChange(RoomChange{RoomNumber: 3176, Type: "item_remove", ItemRef: 2, Item: &dart})
	if count(1127) != 1 || count(13) != 4 {
		t.Errorf("after removing a dart: boards %d darts %d", count(1127), count(13))
	}
	board := dartRoomItem(2, 1127, false)
	e.ApplyRoomChange(RoomChange{RoomNumber: 3176, Type: "item_remove", ItemRef: 2, Item: &board})
	if count(1127) != 0 || count(13) != 0 {
		t.Errorf("after removing the board: boards %d darts %d", count(1127), count(13))
	}
}

func dartRoomItem(ref, arch int, put bool) gameworld.RoomItem {
	ri := gameworld.RoomItem{Ref: ref, Archetype: arch, IsPut: put}
	if put {
		ri.PutIn = ref
	}
	return ri
}
