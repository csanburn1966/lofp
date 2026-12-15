package engine

import (
	"strings"
	"testing"
)

// TestTurnPageSparesCreodStaff: the creod staff (ITEM6.SCR 1302) stores its
// owner's INTNUM3 in Val1 and its mana charge in Val2. TURN PAGE used to treat
// any item with Val2 > 0 as a book, bump Val1 as the page and wrap it to 1,
// locking the owner out of the staff.
func TestTurnPageSparesCreodStaff(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Chandra")
	p.IntNums = map[int]int{3: 118}
	p.Inventory = append(p.Inventory, InventoryItem{Archetype: 1302, Val1: 118, Val2: 87, Val3: 8, ItemBits: 3})
	staff := func() InventoryItem {
		for _, it := range p.Inventory {
			if it.Archetype == 1302 {
				return it
			}
		}
		t.Fatal("staff gone")
		return InventoryItem{}
	}
	for _, cmd := range []string{"turn page", "turn staff", "turn page"} {
		out := b.do(p, cmd)
		if strings.Contains(out, "turn the page") {
			t.Errorf("%q paged the staff: %s", cmd, out)
		}
		if s := staff(); s.Val1 != 118 || s.Val2 != 87 {
			t.Fatalf("after %q staff Val1=%d Val2=%d, want 118/87", cmd, s.Val1, s.Val2)
		}
	}

	// A real book noun still pages.
	var bookArch int
	for n, d := range b.e.items {
		if b.e.getItemNounName(d) == "book" && !itemTurnScriptExists(d) {
			bookArch = n
			break
		}
	}
	if bookArch == 0 {
		t.Skip("no unscripted book item")
	}
	p.Inventory = append(p.Inventory, InventoryItem{Archetype: bookArch, Val1: 1, Val2: 3})
	b.want(b.do(p, "turn page"), "You carefully turn the page.")
	if s := staff(); s.Val1 != 118 {
		t.Errorf("staff Val1=%d after paging the book", s.Val1)
	}
}
