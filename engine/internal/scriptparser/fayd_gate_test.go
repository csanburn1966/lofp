package scriptparser

import (
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// TestFaydGateLeadsThroughGatehouse: in every season, the gate at Fayd Gate,
// exterior (501) and the inner gate at Main Street, Gatehouse (201) both lead
// to Under the Gatehouse (3620), whose inner gate goes to 201 and outer gate to
// 501. WINOUT/SUMOUT/SPRIOUT.SCR used to carry a second, pre-1998 room 501
// whose gate went straight to 201, and seasonal overrides apply last-wins.
func TestFaydGateLeadsThroughGatehouse(t *testing.T) {
	r, err := ParseConfig("../../../original/scripts/LEGENDS.CFG")
	if err != nil {
		t.Fatalf("parse scripts: %v", err)
	}
	base := map[int][]gameworld.RoomItem{}
	for _, room := range r.Rooms {
		base[room.Number] = room.Items
	}
	// effective mirrors applySeasonalRooms: each seasonal definition, in
	// order, replaces the room's items when it has any.
	effective := func(season string, num int) []gameworld.RoomItem {
		items := base[num]
		for _, room := range r.SeasonalRooms[season] {
			if room.Number == num && len(room.Items) > 0 {
				items = room.Items
			}
		}
		return items
	}
	target := func(items []gameworld.RoomItem, ref int) int {
		for _, it := range items {
			if it.Ref == ref {
				return it.Val2
			}
		}
		return -1
	}
	for _, season := range []string{"PSCRIPT", "SSCRIPT", "ASCRIPT", "WSCRIPT"} {
		checks := []struct{ room, ref, want int }{
			{501, 0, 3620}, // outside: gate -> under the gatehouse
			{201, 0, 3620}, // inside: gate -> under the gatehouse
			{3620, 0, 201}, // inner gate -> Main Street, Gatehouse
			{3620, 1, 501}, // outer gate -> Fayd Gate, exterior
		}
		for _, c := range checks {
			if got := target(effective(season, c.room), c.ref); got != c.want {
				t.Errorf("%s: room %d item %d leads to %d, want %d", season, c.room, c.ref, got, c.want)
			}
		}
	}
}
