package engine

import (
	"strings"
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// TestWitherLimbSparesUndead: the undead have no living flesh to wither.
func TestWitherLimbSparesUndead(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Witherer")
	v := b.player("Victim")
	v.Race = RaceUndead
	b.cast(p, 351, "victim")
	if len(v.WitheredLimbs) != 0 {
		t.Errorf("undead player withered: %v", v.WitheredLimbs)
	}
	const skeleton = 1
	b.e.monsterMgr.instances = nil
	m := b.monster(skeleton, p.RoomNumber)
	o := out(b.cast(p, 351, strings.ToLower(b.e.monsters[skeleton].Name)))
	if m.WitheredArm || m.WitheredLeg || !strings.Contains(o, "unaffected") {
		t.Errorf("skeleton withered: arm=%v leg=%v\n%s", m.WitheredArm, m.WitheredLeg, o)
	}
}

// TestIdentifyNamesItem: Identify gives an item holding a spell the tail "of <spell>",
// carried or lying in the room, and leaves an existing tail alone.
func TestIdentifyNamesItem(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Identifier")
	p.Inventory = []InventoryItem{{Archetype: 168, Val2: 1, Val3: 301}}
	b.cast(p, 228, "scroll")
	if p.Inventory[0].Tail != "of Turn Undead I" {
		t.Errorf("carried tail %q", p.Inventory[0].Tail)
	}

	p.Inventory = nil
	room := b.e.rooms[p.RoomNumber]
	room.Items = []gameworld.RoomItem{{Ref: 1, Archetype: 168, Val2: 1, Val3: 302}}
	b.cast(p, 228, "scroll")
	if room.Items[0].Extend != "of Turn Undead II" {
		t.Errorf("room tail %q", room.Items[0].Extend)
	}

	p.Inventory = []InventoryItem{{Archetype: 168, Val2: 1, Val3: 301, Tail: "of old"}}
	room.Items = nil
	b.cast(p, 228, "scroll")
	if p.Inventory[0].Tail != "of old" {
		t.Errorf("existing tail replaced: %q", p.Inventory[0].Tail)
	}
}
