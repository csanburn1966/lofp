package engine

import (
	"strings"
	"testing"
	"time"
)

func TestBoothNotes(t *testing.T) {
	e, person := loadBoothEngine(t)
	var told []string
	e.SetSendToPlayer(func(name string, msgs []string) { told = append(told, name+": "+strings.Join(msgs, " ")) })
	seller, buyer, other := person("Delight"), person("Cypress"), person("Lisanne")

	boothExpect(t, e, buyer, "booth note hello", "need to be at a booth")
	seller.RoomNumber, buyer.RoomNumber, other.RoomNumber = 9021, 9021, 9021
	boothExpect(t, e, buyer, "booth note hello", "Nobody has claimed")
	boothExpect(t, e, seller, "booth claim", "is yours")
	boothExpect(t, e, seller, "booth note hello", "your own booth")
	boothExpect(t, e, seller, "booth notes", "Nobody has left you a note")
	boothExpect(t, e, buyer, "booth notes", "You have no notes here")
	boothExpect(t, e, buyer, "booth note", "Usage")
	boothExpect(t, e, buyer, "booth note "+strings.Repeat("x", 301), "too long")
	boothExpect(t, e, other, "booth note Do you buy pelts?", "leave a note for Delight")
	boothExpect(t, e, buyer, "booth note Could you make a green Cloak with silver Leaves?", "leave a note for Delight")
	if len(told) != 2 || !strings.HasPrefix(told[1], "Delight: [Booth] Cypress left a note") {
		t.Errorf("owner was told %q", told)
	}
	if got := boothLook(e, buyer); !strings.Contains(got, "2 folded notes are tucked under") {
		t.Errorf("look = %s", got)
	}

	// The owner reads them all; a customer reads only their own, capitals intact.
	boothExpect(t, e, seller, "booth status", "Notes: 2 (2 not answered yet)")
	boothExpect(t, e, seller, "booth notes", "2. Cypress wrote, today: Could you make a green Cloak with silver Leaves?")
	if got := feastCmd(e, buyer, "booth notes"); !strings.Contains(got, "1. You wrote, today: Could you") || !strings.Contains(got, "No answer yet") || strings.Contains(got, "pelts") {
		t.Errorf("customer reads: %s", got)
	}

	boothExpect(t, e, buyer, "booth answer 1 yes", "Only Delight can answer")
	boothExpect(t, e, seller, "booth answer yes", "Usage")
	boothExpect(t, e, seller, "booth answer 3 yes", "no note with that number")
	boothExpect(t, e, seller, "booth answer 2", "Usage")
	boothExpect(t, e, seller, "booth answer 2 Gladly! Five crowns, ready by Friday.", "answer for Cypress")
	if last := told[len(told)-1]; !strings.HasPrefix(last, "Cypress: [Booth] Delight answered") {
		t.Errorf("customer was told %q", last)
	}
	boothExpect(t, e, buyer, "booth notes", "Delight answered: Gladly! Five crowns, ready by Friday.")
	boothExpect(t, e, seller, "booth status", "Notes: 2 (1 not answered yet)")

	// Three notes each, and a customer can only discard their own.
	boothExpect(t, e, buyer, "booth note two", "leave a note")
	boothExpect(t, e, buyer, "booth note three", "leave a note")
	boothExpect(t, e, buyer, "booth note four", "already have 3 notes")
	boothExpect(t, e, other, "booth discard 2", "no note with that number")
	boothExpect(t, e, buyer, "booth discard 2", "take back your note")
	boothExpect(t, e, buyer, "booth discard all", "throw away 2 notes")
	if n := e.booths["delight"].Notes; len(n) != 1 || n[0].From != "Lisanne" {
		t.Errorf("notes left: %+v", n)
	}

	// Notes go with the owner to another booth.
	boothExpect(t, e, seller, "booth pack", "pack up")
	seller.RoomNumber = 9022
	boothExpect(t, e, seller, "booth claim", "is yours")
	boothExpect(t, e, seller, "booth notes", "Do you buy pelts?")
	boothExpect(t, e, seller, "booth discard 1", "note from Lisanne")

	for i := 0; i < boothMaxNotes; i++ {
		e.booths["delight"].Notes = append(e.booths["delight"].Notes, boothNote{FromID: "x", From: "X", Text: "x", Left: time.Now().Add(-49 * time.Hour)})
	}
	buyer.RoomNumber = 9022
	boothExpect(t, e, buyer, "booth note hello", "no room for another note")
	boothExpect(t, e, seller, "booth notes", "2 days ago")
	boothExpect(t, e, seller, "booth discard all", "throw away 30 notes")
}
