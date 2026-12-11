package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestScribeScroll walks the whole scribing flow: buy a blank scroll and ink at
// the Scrivener's, Rite of Preparation, cast a spell at the scroll, enchant the
// ink, WRITE, then CHANT the finished scroll.
func TestScribeScroll(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Scribe", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = 3526
	p.IsGM = true // casting always succeeds; costs and checks still apply
	p.Gold, p.Silver, p.Copper = 200, 0, 0
	if p.Skills == nil {
		p.Skills = map[int]int{}
	}
	p.Skills[23] = 10
	if p.KnownSpells == nil {
		p.KnownSpells = map[int]bool{}
	}
	p.KnownSpells[ritePreparationSpellID] = true
	p.KnownSpells[202] = true
	p.KnownSpells[219] = true // Silence, level 7: needs enchanted ink
	p.MaxMana, p.Mana = 200, 200
	p.MaxFatigue, p.Fatigue = 100, 100

	run := func(cmd string) string {
		p.RoundTimeExpiry = time.Time{}
		return strings.Join(e.ProcessCommand(ctx, p, cmd).Messages, "\n")
	}
	find := func(arch int) *InventoryItem {
		for i := range p.Inventory {
			if p.Inventory[i].Archetype == arch {
				return &p.Inventory[i]
			}
		}
		return nil
	}

	run("buy blank scroll")
	run("buy ink")
	if find(scrollArch) == nil || find(inkArch) == nil {
		t.Fatalf("buying failed: %+v gold=%d", p.Inventory, p.Gold)
	}
	if p.Gold != 200-52 {
		t.Errorf("gold after buying = %d, want %d", p.Gold, 200-52)
	}
	if out := run("chant scroll"); !strings.Contains(out, "blank") {
		t.Errorf("chant blank scroll: %q", out)
	}

	run("prepare 412")
	out := run("cast blank scroll")
	if s := find(scrollArch); s.Val3 != itemPrimedVal3 || !strings.Contains(out, "prepared scroll") {
		t.Fatalf("rite: %q %+v", out, *s)
	}

	run("prepare 219")
	out = run("cast prepared scroll")
	s := find(scrollArch)
	if s.Val3 != 219 || s.Val2 != itemBoundVal2 || s.Tail != "of Silence" {
		t.Fatalf("imprint: %q %+v", out, *s)
	}
	if out := run("chant scroll"); !strings.Contains(out, "waiting to be written") {
		t.Errorf("chant unwritten scroll: %q", out)
	}

	// Plain ink is too weak for a level 7 spell.
	if out := run("write scroll with ink"); !strings.Contains(out, "enchanted ink or stronger") {
		t.Fatalf("write with plain ink: %q", out)
	}

	run("prepare 202")
	if out := run("cast ink"); !strings.Contains(out, "enchanted ink") {
		t.Fatalf("enchant ink: %q", out)
	}

	// Too tired: nothing consumed.
	p.Fatigue = 5
	manaBefore := p.Mana
	if out := run("write scroll with ink"); !strings.Contains(out, "too tired") || p.Mana != manaBefore || find(inkArch) == nil {
		t.Fatalf("write while tired: %q", out)
	}

	p.Fatigue = 100
	out = run("write scroll with enchanted ink")
	s = find(scrollArch)
	if s == nil || s.Val2 != 0 || s.Val3 != 219 || find(inkArch) != nil {
		t.Fatalf("write: %q %+v", out, p.Inventory)
	}
	if p.Fatigue != 100-9 {
		t.Errorf("fatigue after writing = %d, want %d", p.Fatigue, 91)
	}
	if name := e.formatItemName(e.items[scrollArch], s.Adj1, s.Adj2, s.Adj3, s.Tail); name != "a scroll of Silence" {
		t.Errorf("finished scroll name = %q", name)
	}
	if out := run("chant scroll"); !strings.Contains(out, "The power of Silence flows into you") {
		t.Errorf("chant finished scroll: %q", out)
	}
}
