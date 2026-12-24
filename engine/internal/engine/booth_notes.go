package engine

// booth_notes.go — notes left at a player's booth (booths.go), for custom orders and
// questions. A customer leaves one, the owner can answer it, and the customer reads the
// answer when they come back. Only those two can read it.

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	boothMaxNotes       = 30 // per booth
	boothNotesPerPerson = 3  // from one customer at one booth
	boothMaxNoteLen     = 300
)

type boothNote struct {
	FromID string    `bson:"fromId"`
	From   string    `bson:"from"`
	Text   string    `bson:"text"`
	Answer string    `bson:"answer,omitempty"`
	Left   time.Time `bson:"left"`
}

// notesFor lists the indexes of the notes readerID may read: all of them for the
// owner, and only their own for anyone else.
func (b *boothDoc) notesFor(readerID string) []int {
	var out []int
	for i := range b.Notes {
		if readerID == b.ID || readerID == b.Notes[i].FromID {
			out = append(out, i)
		}
	}
	return out
}

// unanswered counts the notes still waiting for the owner.
func (b *boothDoc) unanswered() int {
	n := 0
	for i := range b.Notes {
		if b.Notes[i].Answer == "" {
			n++
		}
	}
	return n
}

func daysAgo(t time.Time) string {
	switch d := int(time.Since(t).Hours() / 24); {
	case d < 1:
		return "today"
	case d == 1:
		return "yesterday"
	default:
		return fmt.Sprintf("%d days ago", d)
	}
}

// doBoothNotes handles BOOTH NOTE, NOTES, ANSWER and DISCARD. text is what follows the
// subcommand, with the player's own capitals.
func (e *GameEngine) doBoothNotes(ctx context.Context, player *Player, sub, text string) *CommandResult {
	result, to, notice := e.boothNotesCommand(ctx, player, sub, text)
	if notice != "" && e.sendToPlayer != nil {
		e.sendToPlayer(to, []string{"[Booth] " + notice})
	}
	return result
}

// boothNotesCommand does the work. If someone should hear about it, it also returns
// whom to tell and what.
func (e *GameEngine) boothNotesCommand(ctx context.Context, player *Player, sub, text string) (result *CommandResult, to, notice string) {
	e.boothMu.Lock()
	defer e.boothMu.Unlock()
	say := func(format string, args ...any) (*CommandResult, string, string) {
		return boothMsg(format, args...), "", ""
	}
	if !isBoothRoom(e.rooms[player.RoomNumber]) {
		return say("You need to be at a booth to do that.")
	}
	b := e.boothIn(player.RoomNumber)
	if b == nil {
		return say("Nobody has claimed this booth.")
	}
	me := boothOwnerID(player)
	owner := me == b.ID
	mine := b.notesFor(me)
	next := copyBooth(b)
	if owner {
		next.LastTended = time.Now()
	}

	switch sub {
	case "NOTE":
		if owner {
			return say("This is your own booth. BOOTH NOTES reads what others have left you.")
		}
		if text == "" {
			return say("Usage: BOOTH NOTE <text>. Only %s will be able to read it.", b.OwnerName)
		}
		if len(text) > boothMaxNoteLen {
			return say("That is too long (maximum %d characters).", boothMaxNoteLen)
		}
		if len(mine) >= boothNotesPerPerson {
			return say("You already have %d notes here. BOOTH NOTES shows them, and BOOTH DISCARD <number> takes one back.", len(mine))
		}
		if len(b.Notes) >= boothMaxNotes {
			return say("There is no room for another note until %s clears some away.", b.OwnerName)
		}
		next.Notes = append(next.Notes, boothNote{FromID: me, From: player.FirstName, Text: text, Left: time.Now()})
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}, "", ""
		}
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You leave a note for %s. Come back and use BOOTH NOTES to see if it has been answered.", b.OwnerName)},
			RoomBroadcast: []string{fmt.Sprintf("%s writes a note and tucks it under the edge of the counter.", player.DisplayNameCap())},
		}, b.OwnerName, fmt.Sprintf("%s left a note at %s. BOOTH NOTES at your booth reads it.", player.FirstName, b.title())

	case "NOTES":
		if len(mine) == 0 {
			if owner {
				return say("Nobody has left you a note.")
			}
			return say("You have no notes here. BOOTH NOTE <text> leaves one for %s.", b.OwnerName)
		}
		msgs := []string{"Notes left for you:"}
		if !owner {
			msgs[0] = fmt.Sprintf("Your notes to %s:", b.OwnerName)
		}
		for n, i := range mine {
			note := &b.Notes[i]
			who := "You"
			if owner {
				who = note.From
			}
			msgs = append(msgs, fmt.Sprintf("  %d. %s wrote, %s: %s", n+1, who, daysAgo(note.Left), note.Text))
			switch {
			case note.Answer != "" && owner:
				msgs = append(msgs, "     You answered: "+note.Answer)
			case note.Answer != "":
				msgs = append(msgs, fmt.Sprintf("     %s answered: %s", b.OwnerName, note.Answer))
			case !owner:
				msgs = append(msgs, "     No answer yet.")
			}
		}
		if owner {
			msgs = append(msgs, "BOOTH ANSWER <number> <text> replies, and BOOTH DISCARD <number> throws one away.")
		} else {
			msgs = append(msgs, "BOOTH DISCARD <number> takes one back.")
		}
		return &CommandResult{Messages: msgs}, "", ""
	}

	// ANSWER and DISCARD both start with a note's number in the BOOTH NOTES list.
	number, answer, _ := strings.Cut(text, " ")
	if sub == "DISCARD" && strings.EqualFold(number, "all") && len(mine) > 0 {
		keep := []boothNote{}
		for i := range b.Notes {
			if !owner && b.Notes[i].FromID != me {
				keep = append(keep, b.Notes[i])
			}
		}
		next.Notes = keep
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}, "", ""
		}
		return say("You throw away %s.", plural(len(mine), "note", "notes"))
	}
	n, err := strconv.Atoi(strings.Trim(number, "#.,:"))
	if err != nil {
		if sub == "ANSWER" {
			return say("Usage: BOOTH ANSWER <number> <text>. BOOTH NOTES shows the numbers.")
		}
		return say("Usage: BOOTH DISCARD <number>, or BOOTH DISCARD ALL. BOOTH NOTES shows the numbers.")
	}
	if sub == "ANSWER" && !owner {
		return say("Only %s can answer notes here. BOOTH NOTE <text> leaves another.", b.OwnerName)
	}
	if n < 1 || n > len(mine) {
		return say("There is no note with that number. BOOTH NOTES shows them.")
	}
	i := mine[n-1]

	if sub == "DISCARD" {
		next.Notes = append(next.Notes[:i], next.Notes[i+1:]...)
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}, "", ""
		}
		if owner {
			return say("You throw away the note from %s.", b.Notes[i].From)
		}
		return say("You take back your note.")
	}

	answer = strings.TrimSpace(answer)
	if answer == "" {
		return say("Usage: BOOTH ANSWER <number> <text>")
	}
	if len(answer) > boothMaxNoteLen {
		return say("That is too long (maximum %d characters).", boothMaxNoteLen)
	}
	next.Notes[i].Answer = answer
	if !e.saveBooth(ctx, next) {
		return &CommandResult{Messages: boothSaveFailed}, "", ""
	}
	return boothMsg("You write an answer for %s, who will see it on their next visit.", b.Notes[i].From),
		b.Notes[i].From, fmt.Sprintf("%s answered your note at %s. BOOTH NOTES there reads it.", b.OwnerName, b.title())
}
