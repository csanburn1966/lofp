package engine

// makers_mark.go — crafters sign their work.
//
// Every finished craft item (weapons, armor, jewelry, weaving and wood) records who made
// it. MAKERSMARK <design> lets a crafter choose a design to go with their name. Both are
// copied onto the item when it is finished and stay with it from then on, so changing
// the design later only affects new work. EXAMINE shows them, as does BROWSE at a booth.

import (
	"context"
	"fmt"
	"strings"

	"github.com/jonradoff/lofp/internal/gameworld"
)

const makersMarkMaxLen = 80

// signWork marks a freshly finished item as player's.
func signWork(player *Player, item *InventoryItem) {
	item.Maker, item.MakersMark = player.FirstName, player.MakersMark
}

// makersMarkLine is what examining a signed item adds, or "" for an unsigned one.
func makersMarkLine(def *gameworld.ItemDef, maker, mark string) string {
	if maker == "" || def == nil {
		return ""
	}
	how := "Marked on it"
	switch strings.ToUpper(def.Substance) {
	case "HARDMETAL", "SOFTMETAL":
		how = "Stamped into the metal"
	case "CLOTH":
		how = "Stitched into it"
	case "HIDE":
		how = "Tooled into the leather"
	case "WOOD":
		how = "Carved into the wood"
	case "STONE":
		how = "Engraved in the stone"
	case "PAPER":
		how = "Inked in one corner"
	}
	if mark == "" {
		return fmt.Sprintf("%s: the mark of %s.", how, maker)
	}
	return fmt.Sprintf("%s: %s, the mark of %s.", how, mark, maker)
}

// doMakersMark is MAKERSMARK: show, set or clear the design a crafter signs with.
// rawInput keeps the player's capitals.
func (e *GameEngine) doMakersMark(ctx context.Context, player *Player, rawInput string) *CommandResult {
	mark := ""
	if f := strings.SplitN(strings.Join(strings.Fields(rawInput), " "), " ", 2); len(f) == 2 {
		mark = strings.TrimRight(sanitizeItemText(f[1]), " .,;:!")
	}
	say := func(format string, args ...any) *CommandResult {
		return &CommandResult{Messages: []string{fmt.Sprintf(format, args...)}}
	}
	const usage = "Usage: MAKERSMARK <design>, such as MAKERSMARK a tiny witch's hat. MAKERSMARK CLEAR goes back to just your name."
	switch {
	case mark == "" && player.MakersMark == "":
		return &CommandResult{Messages: []string{"You sign your work with just your name.", usage}}
	case mark == "":
		return &CommandResult{Messages: []string{fmt.Sprintf("Your maker's mark is %s.", player.MakersMark), usage}}
	case strings.EqualFold(mark, "clear"):
		player.MakersMark = ""
		e.SavePlayer(ctx, player)
		return say("You will sign new work with just your name.")
	case len(mark) > makersMarkMaxLen:
		return say("That is too long (maximum %d characters).", makersMarkMaxLen)
	case strings.Contains(strings.ToLower(mark), "mark of"):
		return say("Describe only the design. Your name is added to it.")
	}
	player.MakersMark = mark
	e.SavePlayer(ctx, player)
	return say("Your maker's mark is now %s. It goes on everything you craft from now on, along with your name.", mark)
}
