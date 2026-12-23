package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// newWeaver puts a level-15 weaver at a loom with a needle, five threads and a
// cloth item (scarf 9613).
func newWeaver(t *testing.T) (*GameEngine, *Player) {
	t.Helper()
	e := loadFeastEngine(t)
	if e.items[embroiderThreadArch] == nil {
		e.items[embroiderThreadArch] = &gameworld.ItemDef{Number: embroiderThreadArch, NameID: 858, Type: "MISC", Substance: "CLOTH", Weight: 1}
	}
	if e.items[9613].Substance != "CLOTH" {
		t.Fatalf("scarf 9613 is %q, not CLOTH", e.items[9613].Substance)
	}
	p := e.CreateNewPlayer(context.Background(), "Weaver", "Test", RaceHuman, GenderFemale, nil)
	p.RoomNumber = 201
	room := e.rooms[201]
	room.Modifiers = append(room.Modifiers, "LOOM")
	p.Skills[embroiderSkillIdx] = 15
	p.Worn, p.Wielded, p.OffHand = nil, nil, nil
	p.Inventory = []InventoryItem{{Archetype: 9613}, {Archetype: embroiderNeedleArch}}
	for i := 0; i < 5; i++ {
		p.Inventory = append(p.Inventory, InventoryItem{Archetype: embroiderThreadArch})
	}
	return e, p
}

func countArch(p *Player, arch int) int {
	n := 0
	for _, ii := range p.Inventory {
		if ii.Archetype == arch {
			n++
		}
	}
	return n
}

func findArch(p *Player, arch int) *InventoryItem {
	for i := range p.Inventory {
		if p.Inventory[i].Archetype == arch {
			return &p.Inventory[i]
		}
	}
	return nil
}

func wantIn(t *testing.T, label, out, want string) {
	t.Helper()
	if !strings.Contains(out, want) {
		t.Errorf("%s: %q does not contain %q", label, out, want)
	}
}

func TestEmbroiderEmbellish(t *testing.T) {
	e, p := newWeaver(t)
	wantIn(t, "embroider", feastCmd(e, p, "embroider scarf with embroidered with Silver Stars"), "embroidered with Silver Stars")
	if got := findArch(p, 9613).Tail; got != "embroidered with Silver Stars" {
		t.Errorf("tail = %q", got)
	}
	if n := countArch(p, embroiderThreadArch); n != 4 {
		t.Errorf("threads left = %d, want 4", n)
	}
	p.RoundTimeExpiry = time.Time{}
	feastCmd(e, p, "embellish scarf as Tiny Moons drift along the hem.")
	wantIn(t, "examine", feastCmd(e, p, "examine scarf"), "Tiny Moons drift along the hem.")
	p.RoundTimeExpiry = time.Time{}
	wantIn(t, "quota", feastCmd(e, p, "embroider scarf with roses"), "already used all 2")

	// The text belongs to the item: it survives DROP and GET.
	feastCmd(e, p, "drop scarf")
	if findArch(p, 9613) != nil {
		t.Fatal("scarf not dropped")
	}
	feastCmd(e, p, "get scarf")
	if ii := findArch(p, 9613); ii == nil || ii.ExamineText != "Tiny Moons drift along the hem." || ii.Tail != "embroidered with Silver Stars" {
		t.Errorf("after drop/get: %+v", ii)
	}
	p.EmbroiderUses, p.EmbroiderWindowStart = 0, time.Time{}
	// Another scarf does not show it.
	p.Inventory = []InventoryItem{{Archetype: 9613}}
	if out := feastCmd(e, p, "examine scarf"); strings.Contains(out, "Tiny Moons") {
		t.Errorf("text leaked to a second scarf: %q", out)
	}
}

func TestEmbroiderReplaceNeedsYes(t *testing.T) {
	e, p := newWeaver(t)
	p.Inventory[0].Tail = "embroidered with vines"
	wantIn(t, "ask", feastCmd(e, p, "embroider scarf with roses"), "Type YES")
	wantIn(t, "no", feastCmd(e, p, "no"), "leave it as it is")
	if p.Inventory[0].Tail != "embroidered with vines" || countArch(p, embroiderThreadArch) != 5 || p.EmbroiderUses != 0 {
		t.Error("NO changed or spent something")
	}
	feastCmd(e, p, "embroider scarf with roses")
	feastCmd(e, p, "yes")
	if p.Inventory[0].Tail != "embroidered with roses" || countArch(p, embroiderThreadArch) != 4 || p.EmbroiderUses != 1 {
		t.Errorf("YES: tail %q, uses %d", p.Inventory[0].Tail, p.EmbroiderUses)
	}
	// Any other command closes the question.
	p.RoundTimeExpiry = time.Time{}
	feastCmd(e, p, "embroider scarf with thorns")
	feastCmd(e, p, "look")
	feastCmd(e, p, "yes")
	if p.Inventory[0].Tail != "embroidered with roses" {
		t.Error("a stale YES was accepted")
	}
}

func TestEmbroiderRefusals(t *testing.T) {
	e, p := newWeaver(t)
	p.Skills[embroiderSkillIdx] = 14
	wantIn(t, "skill", feastCmd(e, p, "embroider scarf with roses"), "skill level 15")
	p.Skills[embroiderSkillIdx] = 15
	p.Inventory = []InventoryItem{{Archetype: 9613}, {Archetype: embroiderThreadArch}}
	wantIn(t, "needle", feastCmd(e, p, "embroider scarf with roses"), "need a needle")
	p.Inventory = []InventoryItem{{Archetype: 9613}, {Archetype: embroiderNeedleArch}}
	wantIn(t, "thread", feastCmd(e, p, "embellish scarf as roses"), "length of thread")
}

func TestEditemExamineText(t *testing.T) {
	e, p := newWeaver(t)
	p.IsGM = true
	feastCmd(e, p, "@editem scarf examinetext A Red rose.")
	if p.Inventory[0].ExamineText != "A Red rose." || e.items[9613].ExamineDesc == "A Red rose." {
		t.Errorf("set: %q", p.Inventory[0].ExamineText)
	}
	feastCmd(e, p, "@editem scarf examinetext -")
	if p.Inventory[0].ExamineText != "" {
		t.Errorf("clear: %q", p.Inventory[0].ExamineText)
	}
}

// TestEmbellishedItemOnTheGround: once dropped, an embellished item shows its
// description to everyone in the room, and a plain one beside it does not.
func TestEmbellishedItemOnTheGround(t *testing.T) {
	e, p := newWeaver(t)
	other := e.CreateNewPlayer(context.Background(), "Admirer", "Test", RaceHuman, GenderMale, nil)
	other.RoomNumber = p.RoomNumber
	other.Inventory, other.Worn = nil, nil
	const text = "Tiny Moons drift along the hem."
	p.Inventory = []InventoryItem{{Archetype: 9613, ExamineText: text}}
	feastCmd(e, p, "drop scarf")
	for _, looker := range []*Player{p, other} {
		wantIn(t, looker.FirstName+" examine", feastCmd(e, looker, "examine scarf"), text)
		wantIn(t, looker.FirstName+" look", feastCmd(e, looker, "look scarf"), text)
	}
	p.Inventory = []InventoryItem{{Archetype: 9613}}
	feastCmd(e, p, "drop scarf")
	if out := feastCmd(e, other, "examine second scarf"); strings.Contains(out, text) || !strings.Contains(out, "nondescript") {
		t.Errorf("plain scarf: %q", out)
	}
	feastCmd(e, other, "get scarf")
	if ii := findArch(other, 9613); ii == nil || ii.ExamineText != text {
		t.Errorf("text lost when someone else picked it up: %+v", ii)
	}
}
