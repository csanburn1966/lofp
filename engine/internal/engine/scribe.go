package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Scribing a scroll — new design, not part of the original 1990s data (no
// original document describes players making scrolls). It reuses the Enchant an
// Item ritual's first two steps (enchant_item.go) on a blank scroll, then
// finishes with WRITE instead of a storm:
//
//  1. Buy a blank scroll (40 gp) and ink (12 gp) at the Scrivener's (room 3526,
//     modern_fixes.scr). Enchantment I/II/III cast at plain ink makes enchanted,
//     ensorcelled or eldritch ink; II and III already need a spider eye / imp toe.
//  2. Rite of Preparation cast at the blank scroll: "blank" becomes "prepared",
//     Val3 = itemPrimedVal3.
//  3. Any spell cast at the prepared scroll is bound into it: Val3 = spell ID,
//     Val2 = itemBoundVal2 (unwritten), Tail = "of <spell>".
//  4. WRITE SCROLL WITH <ink> spends the spell's mana again and 2 + spell level
//     fatigue, uses up the ink, and leaves an ordinary scroll of that spell
//     (CHANT, LEARN). Ink must be strong enough for the spell's level: plain
//     1-5, enchanted 6-10, ensorcelled 11-20, eldritch 21+. Stronger ink also
//     works on lower-level spells.
const (
	scrollArch        = 168  // ITEM1.SCR INUMBER 168, "scroll"
	inkArch           = 9700 // modern_fixes.scr, "ink"
	blankScrollAdj    = 9700 // "blank"
	preparedScrollAdj = 9701 // "prepared"
)

// inkTierAdj maps an ink tier to its adjective, shared with Enchantment I/II/III
// on weapons (523 enchanted, 524 ensorcelled, 525 eldritch).
var inkTierAdj = map[int]int{1: 523, 2: 524, 3: 525}

var inkTierName = map[int]string{0: "plain ink", 1: "enchanted ink", 2: "ensorcelled ink", 3: "eldritch ink"}

// inkTier returns 0 for plain ink, 1-3 for enchanted/ensorcelled/eldritch.
func inkTier(ii *InventoryItem) int {
	for tier, adj := range inkTierAdj {
		if ii.Adj1 == adj || ii.Adj2 == adj || ii.Adj3 == adj {
			return tier
		}
	}
	return 0
}

// inkTierForSpellLevel is the weakest ink that can hold a spell of this level.
func inkTierForSpellLevel(level int) int {
	switch {
	case level <= 5:
		return 0
	case level <= 10:
		return 1
	case level <= 20:
		return 2
	}
	return 3
}

func scribeFatigueCost(spell *SpellDef) int { return 2 + spell.Level }

// scrollUnfinished reports whether a scroll is blank, prepared, or holds a spell
// not yet written — none of which can be chanted or learned from.
func scrollUnfinished(ii *InventoryItem) bool {
	return ii.Archetype == scrollArch && (ii.Val3 <= 0 || ii.Val2 == itemBoundVal2)
}

// scrollUnfinishedMsg describes an unfinished scroll for CHANT, LEARN and EXAMINE.
func scrollUnfinishedMsg(ii *InventoryItem) string {
	switch {
	case ii.Val3 == itemPrimedVal3:
		return "The scroll has been prepared to receive a spell, but none has been cast into it yet."
	case ii.Val3 <= 0:
		return "The scroll is blank."
	}
	name := "a spell"
	if sp := FindSpellByID(ii.Val3); sp != nil {
		name = sp.Name
	}
	return fmt.Sprintf("The magic of %s clings to the scroll, waiting to be written down. (WRITE SCROLL WITH INK)", name)
}

// replaceAdj swaps one adjective for another in whichever slot holds it,
// reporting whether it was found.
func replaceAdj(ii *InventoryItem, from, to int) bool {
	for _, slot := range []*int{&ii.Adj1, &ii.Adj2, &ii.Adj3} {
		if *slot == from {
			*slot = to
			return true
		}
	}
	return false
}

// prepareBlankScroll is step 2: Rite of Preparation cast at a blank scroll.
func (e *GameEngine) prepareBlankScroll(player *Player, item *InventoryItem, def *gameworld.ItemDef) *CommandResult {
	itemName := e.formatItemName(def, item.Adj1, item.Adj2, item.Adj3, item.Tail)
	switch {
	case item.Val3 == itemPrimedVal3:
		return &CommandResult{Messages: []string{fmt.Sprintf("%s has already been prepared to receive a spell.", capitalize(itemName))}, TargetNotFound: true}
	case item.Val3 != 0:
		return &CommandResult{Messages: []string{fmt.Sprintf("%s already holds the magic of a spell.", capitalize(itemName))}, TargetNotFound: true}
	}
	item.Val3 = itemPrimedVal3
	item.Val2 = 0
	if !replaceAdj(item, blankScrollAdj, preparedScrollAdj) && !replaceAdj(item, 0, preparedScrollAdj) {
		item.Adj1 = preparedScrollAdj
	}
	newName := e.formatItemName(def, item.Adj1, item.Adj2, item.Adj3, item.Tail)
	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("You gesture at %s.", itemName),
			fmt.Sprintf("Faint silver lines shimmer across the parchment and fade. It is now %s, ready to receive a spell.", newName),
		},
		RoomBroadcast: []string{fmt.Sprintf("%s gestures at %s, and faint silver lines shimmer across it.", player.DisplayNameCap(), itemName)},
	}
}

// imprintSpellIntoScroll is step 3: a spell cast at a prepared scroll. Reagent
// handling matches tryImprintSpellIntoItem, which calls this.
func (e *GameEngine) imprintSpellIntoScroll(player *Player, spell *SpellDef, item *InventoryItem, def *gameworld.ItemDef) *CommandResult {
	itemName := e.formatItemName(def, item.Adj1, item.Adj2, item.Adj3, item.Tail)
	// Written before the reagent below is removed — see removeInventoryArch.
	item.Val3 = spell.ID
	item.Val2 = itemBoundVal2
	item.Tail = "of " + spell.Name

	msgs := []string{fmt.Sprintf("You gesture at %s.", itemName)}
	roomMsgs := []string{fmt.Sprintf("%s gestures at %s.", player.DisplayNameCap(), itemName)}
	if reqArch := player.PreparedSpellReagentArch; reqArch != 0 {
		player.PreparedSpellReagentArch = 0
		if !spellConsumesReagentAtPrepare(spell.ID) && removeInventoryArch(player, reqArch) {
			msgs = append(msgs, spellReagentConsumeMessage(spell.ID))
			roomMsgs = append(roomMsgs, spellReagentConsumeMessageRoom(spell.ID, player.DisplayName()))
		}
	}
	need := inkTierName[inkTierForSpellLevel(spell.Level)]
	msgs = append(msgs, fmt.Sprintf("The magic of %s settles over the parchment, waiting to be written down with %s or stronger.", spell.Name, need))
	roomMsgs = append(roomMsgs, fmt.Sprintf("Swirling magic settles over %s.", itemName))
	return &CommandResult{Messages: msgs, RoomBroadcast: roomMsgs}
}

// findCarriedInk finds a carried ink item by name (pack, then hands).
func (e *GameEngine) findCarriedInk(player *Player, target string, skip int) *InventoryItem {
	var cands []*InventoryItem
	if player.Wielded != nil {
		cands = append(cands, player.Wielded)
	}
	if player.OffHand != nil {
		cands = append(cands, player.OffHand)
	}
	for i := range player.Inventory {
		cands = append(cands, &player.Inventory[i])
	}
	def := e.items[inkArch]
	if def == nil {
		return nil
	}
	for _, ii := range cands {
		if ii.Archetype != inkArch {
			continue
		}
		if !matchesTarget(e.getItemNounName(def), target, e.getAdjName(ii.Adj1), e.getAdjName(ii.Adj2), e.getAdjName(ii.Adj3)) {
			continue
		}
		if skip > 0 {
			skip--
			continue
		}
		return ii
	}
	return nil
}

// enchantInk handles Enchantment I/II/III cast at carried ink. Called from
// castEnchantmentSpell after its reagent check; returns nil when the target
// isn't ink.
func (e *GameEngine) enchantInk(player *Player, spell *SpellDef, target string, skip int, reagentMsg, reagentRoomMsg string) *CommandResult {
	ink := e.findCarriedInk(player, target, skip)
	if ink == nil {
		return nil
	}
	def := e.items[inkArch]
	if inkTier(ink) > 0 {
		return &CommandResult{Messages: []string{"That ink already bears an enchantment."}}
	}
	tier := map[int]int{202: 1, 203: 2, 204: 3}[spell.ID]
	oldName := e.formatItemName(def, ink.Adj1, ink.Adj2, ink.Adj3, ink.Tail)
	if !replaceAdj(ink, 0, inkTierAdj[tier]) {
		ink.Adj1 = inkTierAdj[tier]
	}
	newName := e.formatItemName(def, ink.Adj1, ink.Adj2, ink.Adj3, ink.Tail)
	msgs := []string{fmt.Sprintf("A soft glow surrounds %s and sinks into it.", oldName)}
	roomMsgs := []string{fmt.Sprintf("A soft glow surrounds an item %s is holding.", player.DisplayName())}
	if reagentMsg != "" {
		msgs = append(msgs, reagentMsg)
		roomMsgs = append(roomMsgs, reagentRoomMsg)
	}
	msgs = append(msgs, fmt.Sprintf("It is now %s!", newName))
	return &CommandResult{Messages: msgs, RoomBroadcast: roomMsgs}
}

// removeCarriedItem removes the item ptr points at from the player's hands or pack.
func removeCarriedItem(player *Player, ptr *InventoryItem) {
	if player.Wielded == ptr {
		player.Wielded = nil
		return
	}
	if player.OffHand == ptr {
		player.OffHand = nil
		return
	}
	for i := range player.Inventory {
		if &player.Inventory[i] == ptr {
			player.Inventory = append(player.Inventory[:i], player.Inventory[i+1:]...)
			return
		}
	}
}

// doWriteScroll handles step 4: WRITE <scroll> WITH <ink>. Returns nil when the
// target isn't a carried scroll, so WRITE falls through to notes and the emote.
func (e *GameEngine) doWriteScroll(ctx context.Context, player *Player, args []string) *CommandResult {
	scrollTarget, inkTarget := parseWithClause(strings.ToLower(strings.Join(args, " ")))
	scrollTarget = strings.TrimPrefix(scrollTarget, "my ")
	scroll, def := e.findMagicItemTarget(player, scrollTarget, false)
	if scroll == nil || def == nil || def.Number != scrollArch {
		return nil
	}
	scrollName := e.formatItemName(def, scroll.Adj1, scroll.Adj2, scroll.Adj3, scroll.Tail)
	switch {
	case scroll.Val3 == 0:
		return &CommandResult{Messages: []string{fmt.Sprintf("%s must first be prepared with Rite of Preparation, then have a spell cast into it.", capitalize(scrollName))}}
	case scroll.Val3 == itemPrimedVal3:
		return &CommandResult{Messages: []string{fmt.Sprintf("No spell has been cast into %s yet.", scrollName)}}
	case scroll.Val2 != itemBoundVal2:
		return &CommandResult{Messages: []string{fmt.Sprintf("%s has already been written.", capitalize(scrollName))}}
	}
	spell := FindSpellByID(scroll.Val3)
	if spell == nil {
		return &CommandResult{Messages: []string{"The magic on the scroll is indecipherable."}}
	}
	if inkTarget == "" {
		return &CommandResult{Messages: []string{fmt.Sprintf("Write %s with what? (WRITE SCROLL WITH INK)", scrollName)}}
	}
	if player.Dead {
		return &CommandResult{Messages: []string{"You can't do that while dead."}}
	}
	if player.Skills[23] < 1 && !player.IsGM {
		return &CommandResult{Messages: []string{"You lack the training in Spellcraft to set a spell down in writing."}}
	}
	if player.RoundTimeExpiry.After(time.Now()) {
		remaining := time.Until(player.RoundTimeExpiry).Seconds()
		return &CommandResult{Messages: []string{fmt.Sprintf("You are still busy... %.0f seconds remaining.", remaining+0.5)}}
	}
	inkTarget, inkSkip := parseOrdinal(strings.TrimPrefix(inkTarget, "my "))
	ink := e.findCarriedInk(player, inkTarget, inkSkip)
	if ink == nil {
		return &CommandResult{Messages: []string{"You need some ink to write the scroll with."}}
	}
	inkDef := e.items[inkArch]
	inkName := e.formatItemName(inkDef, ink.Adj1, ink.Adj2, ink.Adj3, ink.Tail)
	if need := inkTierForSpellLevel(spell.Level); inkTier(ink) < need {
		return &CommandResult{Messages: []string{fmt.Sprintf("%s can't hold magic as strong as %s. A level %d spell needs %s or stronger.", capitalize(inkName), spell.Name, spell.Level, inkTierName[need])}}
	}

	manaCost := effectiveManaCost(spell, spellMasteryLevel(player, spell))
	fatCost := scribeFatigueCost(spell)
	lowMana, lowFat := player.Mana < manaCost, player.Fatigue < fatCost
	switch {
	case lowMana && lowFat:
		return &CommandResult{Messages: []string{fmt.Sprintf("You are too tired and too low on mana to complete the writing. (Needs %d mana and %d fatigue.)", manaCost, fatCost)}}
	case lowMana:
		return &CommandResult{Messages: []string{fmt.Sprintf("You are too low on mana to complete the writing. (Needs %d mana, you have %d.)", manaCost, player.Mana)}}
	case lowFat:
		return &CommandResult{Messages: []string{fmt.Sprintf("You are too tired to complete the writing. (Needs %d fatigue, you have %d.)", fatCost, player.Fatigue)}}
	}

	player.Mana -= manaCost
	player.Fatigue -= fatCost
	// Finish the scroll before removing the ink: removal can shift pack slots
	// under the scroll pointer.
	scroll.Val2 = 0
	scroll.Val1 = spell.Level * 50 // same copper value as a treasure scroll (randomScrollDrop)
	replaceAdj(scroll, preparedScrollAdj, 0)
	scroll.Tail = "of " + spell.Name
	finished := e.formatItemName(def, scroll.Adj1, scroll.Adj2, scroll.Adj3, scroll.Tail)
	removeCarriedItem(player, ink)

	rt := applyRoundTime(player, 5)
	player.RoundTimeExpiry = time.Now().Add(time.Duration(rt) * time.Second)
	e.SavePlayer(ctx, player)
	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("You dip into %s and carefully trace the runes of %s across the scroll.", inkName, spell.Name),
			fmt.Sprintf("The ink flares as the waiting magic sinks into it, then dries. You now have %s.", finished),
			fmt.Sprintf("[Mana -%d, Fatigue -%d, Round: %d sec]", manaCost, fatCost, rt),
		},
		RoomBroadcast: []string{fmt.Sprintf("%s carefully inscribes runes on a scroll, and the ink flares briefly.", player.DisplayNameCap())},
		PlayerState:   player,
	}
}
