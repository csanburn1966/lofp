package engine

import "testing"

// TestScriptWritesHitTheRightCarriedItem: a script's changes to a carried item
// (ITEMVAL/ITEMBIT writes on the Ref -1 copy) went to the FIRST carried item of
// the same archetype, so tapping your own creod staff rewrote another staff you
// carried with your staff's values. They must land on the item actually used.
func TestScriptWritesHitTheRightCarriedItem(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Chandra")
	p.IntNums = map[int]int{3: 55}
	p.Organization, p.OrgRank = 2, 60
	p.OrgMemberships = map[int]int{2: 60}
	p.Level = 30
	other := InventoryItem{Archetype: 1302, Val1: 118, Val2: 87, Val3: 8, ItemBits: 3}
	mine := InventoryItem{Archetype: 1302, Val1: 55, Val2: 40, Val3: 6, ItemBits: 3}
	p.Inventory = append(p.Inventory, other, mine)

	b.want(b.do(p, "concentrate second staff"), "You tap into a power pocket")

	var staffs []InventoryItem
	for _, it := range p.Inventory {
		if it.Archetype == 1302 {
			staffs = append(staffs, it)
		}
	}
	if len(staffs) != 2 {
		t.Fatalf("%d staffs", len(staffs))
	}
	if o := staffs[0]; o.Val1 != 118 || o.Val2 != 87 || o.Val3 != 8 || o.ItemBits != 3 {
		t.Errorf("other owner's staff changed: Val1=%d Val2=%d Val3=%d bits=%d, want 118/87/8/3", o.Val1, o.Val2, o.Val3, o.ItemBits)
	}
	if staffs[1].Val1 != 55 || staffs[1].Val3 != 5 {
		t.Errorf("used staff Val1=%d Val3=%d, want 55 and 5 (one charge spent)", staffs[1].Val1, staffs[1].Val3)
	}
}

// TestCreodStaffConcentrateAddsMana: CONCENTRATE on a charged creod staff adds its
// stored mana (Val2). The script caps the result at LEV*5, which in 1996 sat
// above a caster's max mana; here max mana can exceed it, and the cap drained
// mana (308 -> 225 at level 45, max 530). The cap is now the higher of the two.
func TestCreodStaffConcentrateAddsMana(t *testing.T) {
	for _, c := range []struct {
		level, maxMana, mana, want int
	}{
		{45, 530, 308, 395}, // 308 + 87, under max mana
		{45, 530, 500, 530}, // capped at max mana, not LEV*5 (225)
		{80, 317, 300, 387}, // 1996 scale: may overcharge past max, up to LEV*5 (400)
	} {
		b := newBatchEnv(t)
		p := b.player("Chandra")
		p.IntNums = map[int]int{3: 118}
		p.Level, p.MaxMana, p.Mana = c.level, c.maxMana, c.mana
		p.Inventory = append(p.Inventory, InventoryItem{Archetype: 1302, Val1: 118, Val2: 87, Val3: 8, ItemBits: 3})
		out := b.do(p, "conc staff")
		if p.Mana != c.want {
			t.Errorf("level %d, %d/%d mana: after concentrate %d, want %d\n%s", c.level, c.mana, c.maxMana, p.Mana, c.want, out)
		}
	}
}
