package engine

import (
	"testing"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Container contents count half (rounded down) toward a carrier's load, halved
// once however deeply nested; physical weight stays whole.
func TestContainerContentsHalfLoad(t *testing.T) {
	e := &GameEngine{items: map[int]*gameworld.ItemDef{
		1: {Number: 1, Weight: 3}, // backpack
		2: {Number: 2, Weight: 1}, // pouch
		3: {Number: 3, Weight: 5}, // stone
	}}
	pack := InventoryItem{Archetype: 1, Contents: []InventoryItem{
		{Archetype: 3},
		{Archetype: 2, Contents: []InventoryItem{{Archetype: 3}, {Archetype: 3}}},
	}}
	// Contents: 5 + 1 + 10 = 16, halved to 8, plus the pack's own 3.
	if got := e.loadWeight(&pack); got != 11 {
		t.Errorf("loadWeight = %d, want 11", got)
	}
	if got := e.inventoryItemWeight(&pack); got != 19 {
		t.Errorf("inventoryItemWeight = %d, want 19", got)
	}
	odd := InventoryItem{Archetype: 1, Contents: []InventoryItem{{Archetype: 3}}}
	if got := e.loadWeight(&odd); got != 5 { // 3 + 5/2
		t.Errorf("odd loadWeight = %d, want 5", got)
	}
	p := &Player{Inventory: []InventoryItem{pack, {Archetype: 3}}}
	if got := e.playerLoad(p); got != 16 {
		t.Errorf("playerLoad = %d, want 16", got)
	}
}
