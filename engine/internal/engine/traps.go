package engine

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Container traps live in VAL4 (GMSCRIPT.DOC "Item Value Fields"): 1-13 are
// mechanical traps, x001 codes are glyphs/runes. randomChestDrop arms treasure
// chests; checkTrap springs a trap and consumes it. A trap springs when its
// container is opened or its lock is picked, wherever the container is — on the
// floor, carried, or worn. DISARM finds it first (TrapFound) and then removes it.

const (
	trapExplosive       = 8 // "Explosive, destroys objects and contents"
	disarmRoundTime     = 5
	disarmFumbleRoll    = 90 // a failed disarm rolling above this springs the trap
	disarmBaseChance    = 20
	disarmChancePerRank = 10
	// A successful disarm earns experience the way picking a lock does
	// (skills.go): disarmXPPerLevel per level of the trap, whatever its kind.
	// Levels above disarmXPMaxLevel (a few monsters have TREASURE in the hundreds
	// or thousands) are paid as that level.
	disarmXPPerLevel = 25
	disarmXPMaxLevel = 50
)

// disarmXP is the experience for disarming a trap of the given level (0 = 1).
func disarmXP(level int) int {
	return disarmXPPerLevel * max(1, min(level, disarmXPMaxLevel))
}

// trapCodeOf returns the trap armed on an item, or 0. Only things with a lid or
// door can hold a trap; LIQCONTAINERs use VAL4 for their potion's appearance
// adjective, and a BREW in progress packs its ingredient codes into VAL4 with the
// step count in VAL5 (see doBrew), so neither is ever read as a trap.
func trapCodeOf(def *gameworld.ItemDef, val4, val5 int) int {
	if def == nil || val4 <= 0 || def.Type == "LIQCONTAINER" {
		return 0
	}
	if !containsFlag(def.Flags, "OPENABLE") && !isPortal(def.Type) {
		return 0
	}
	if val5 > 0 && val5 <= 3 && def.Container == "IN" {
		return 0
	}
	return val4
}

// trapKind names a trap for DISARM's "You find..." message.
func trapKind(code int) string {
	switch {
	case code >= 1000:
		switch (code / 1000) % 10 {
		case 7, 8:
			return "rune"
		case 9:
			return "glyph of death"
		default:
			return "glyph"
		}
	case code == 1 || code == 5 || code == 7 || code == 13:
		return "needle trap"
	case code == 2 || code == 12:
		return "gas trap"
	case code == 3 || code == 9:
		return "acid trap"
	case code == 4:
		return "blade trap"
	case code == trapExplosive:
		return "explosive trap"
	}
	return "trap"
}

// trapComplexity rates how hard a trap is to disarm (1 = simplest). LEGENDS.DOC:
// "Success when disarming is a percentage based on the complexity of the trap
// versus a character's trap lore skill level."
func trapComplexity(code int) int {
	switch {
	case code >= 1000:
		return 4
	case code == 1 || code == 2:
		return 1
	case code == 3 || code == 4 || code == 5:
		return 2
	case code == 13:
		return 4
	default: // 7, 8, 9, 12
		return 3
	}
}

// disarmChance calibrates to the rori0627 capture: rank 1, Perception 62 → 36%
// on simple chest traps. Each complexity step past the first costs 10%.
func disarmChance(player *Player, code int) int {
	chance := disarmBaseChance + player.Skills[12]*disarmChancePerRank + player.Perception/10 -
		(trapComplexity(code)-1)*10 + unemoteSkillBonus(player)
	return max(5, min(95, chance))
}

// springTrap fires the trap held in val4 and clears it. The messages are checkTrap's.
func (e *GameEngine) springTrap(player *Player, val4 *int, found *bool) []string {
	tmp := gameworld.RoomItem{Val4: *val4}
	msgs := e.checkTrap(player, &tmp)
	*val4 = 0
	*found = false
	return msgs
}

// takeRoomItemWithContents removes room.Items[idx] and everything inside it
// (both the roomContainerContents map and script-placed IsPut items) from the
// room, notifying other machines, and returns them.
func (e *GameEngine) takeRoomItemWithContents(room *gameworld.Room, idx int) (InventoryItem, []InventoryItem) {
	ri := room.Items[idx]
	item := inventoryFromRoomItem(&ri)
	contents := e.roomContainerFullContents(room.Number, ri.Ref)
	e.roomContainerDelete(room.Number, ri.Ref)
	kept := room.Items[:0]
	for _, r2 := range room.Items {
		switch {
		case r2.Ref == ri.Ref:
		case r2.IsPut && r2.PutIn == ri.Ref: // script-placed contents, already in contents
			e.notifyRoomChange(RoomChange{RoomNumber: room.Number, Type: "item_remove", ItemRef: r2.Ref})
		default:
			kept = append(kept, r2)
		}
	}
	room.Items = kept
	e.notifyRoomChange(RoomChange{RoomNumber: room.Number, Type: "item_remove", ItemRef: ri.Ref})
	return item, contents
}

// explodedMessage is appended when an explosive trap destroys its container.
func explodedMessage(name string) string {
	return fmt.Sprintf("%s and everything in it are destroyed!", capitalize(name))
}

// springRoomTrap springs the trap on room.Items[idx]. An explosive trap destroys
// the item and its contents (destroyed reports this, and idx is then invalid).
func (e *GameEngine) springRoomTrap(player *Player, room *gameworld.Room, idx int, name string) (msgs []string, destroyed bool) {
	code := room.Items[idx].Val4
	msgs = e.springTrap(player, &room.Items[idx].Val4, &room.Items[idx].TrapFound)
	if code == trapExplosive {
		e.takeRoomItemWithContents(room, idx)
		return append(msgs, explodedMessage(name)), true
	}
	itemCopy := room.Items[idx]
	e.notifyRoomChange(RoomChange{RoomNumber: room.Number, Type: "item_update", ItemRef: itemCopy.Ref, Item: &itemCopy})
	return msgs, false
}

// springCarriedTrap springs the trap on (*items)[idx] — the player's Inventory
// or Worn slice. An explosive trap destroys the item and its contents.
func (e *GameEngine) springCarriedTrap(player *Player, items *[]InventoryItem, idx int, name string) (msgs []string, destroyed bool) {
	code := (*items)[idx].Val4
	msgs = e.springTrap(player, &(*items)[idx].Val4, &(*items)[idx].TrapFound)
	if code == trapExplosive {
		*items = append((*items)[:idx], (*items)[idx+1:]...)
		return append(msgs, explodedMessage(name)), true
	}
	return msgs, false
}

// doDisarm implements DISARM <object>. LEGENDS.DOC: "The first use of this command
// on an object attempts to locate a trap on it. If there is a trap, it can then be
// disarmed by using this command again." Finding needs Trap & Poison Lore (skill
// 12); an untrapped object, or a trap you can't recognize, gets the capture's "You
// don't see a trap." with no round time.
func (e *GameEngine) doDisarm(ctx context.Context, player *Player, args []string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: []string{"Disarm what?"}}
	}
	if player.RoundTimeExpiry.After(time.Now()) {
		remaining := int(time.Until(player.RoundTimeExpiry).Seconds()) + 1
		return &CommandResult{Messages: []string{fmt.Sprintf("[Wait %d seconds...]", remaining)}}
	}
	room := e.rooms[player.RoomNumber]
	if room == nil {
		return &CommandResult{Messages: []string{"You can't do that here."}}
	}
	tt, ok := e.findTrapTarget(player, room, strings.Join(args, " "))
	if !ok {
		return &CommandResult{Messages: []string{"You don't see that here."}}
	}
	items, idx, roomIdx := tt.items, tt.idx, tt.roomIdx

	var def *gameworld.ItemDef
	var name string
	var val4, val5, trapLevel int
	var found *bool
	switch {
	case items != nil:
		ii := &(*items)[idx]
		def = e.items[ii.Archetype]
		name = e.formatItemName(def, ii.Adj1, ii.Adj2, ii.Adj3, ii.Tail)
		val4, val5, trapLevel, found = ii.Val4, ii.Val5, ii.TrapLevel, &ii.TrapFound
	case roomIdx >= 0:
		ri := &room.Items[roomIdx]
		def = e.items[ri.Archetype]
		name = e.formatItemName(def, ri.Adj1, ri.Adj2, ri.Adj3, ri.Extend)
		val4, val5, trapLevel, found = ri.Val4, ri.Val5, ri.TrapLevel, &ri.TrapFound
	default:
		return &CommandResult{Messages: []string{"You don't see that here."}}
	}

	code := trapCodeOf(def, val4, val5)
	if code == 0 || player.Skills[12] < 1 {
		return &CommandResult{Messages: []string{"You don't see a trap."}}
	}
	notifyRoom := func() {
		if roomIdx >= 0 && roomIdx < len(room.Items) {
			itemCopy := room.Items[roomIdx]
			e.notifyRoomChange(RoomChange{RoomNumber: room.Number, Type: "item_update", ItemRef: itemCopy.Ref, Item: &itemCopy})
		}
	}

	if !*found {
		*found = true
		notifyRoom()
		e.SavePlayer(ctx, player)
		return &CommandResult{Messages: []string{fmt.Sprintf("You find a %s on %s!", trapKind(code), name)}}
	}

	chance := disarmChance(player, code)
	roll := rand.Intn(100) + 1
	rt := applyRoundTime(player, disarmRoundTime)
	player.RoundTime = rt
	player.RoundTimeExpiry = time.Now().Add(time.Duration(rt) * time.Second)
	rtMsg := fmt.Sprintf(" [Round: %d sec]", rt)

	if roll <= chance {
		if items != nil {
			(*items)[idx].Val4, (*items)[idx].TrapFound, (*items)[idx].TrapLevel = 0, false, 0
		} else {
			room.Items[roomIdx].Val4, room.Items[roomIdx].TrapFound, room.Items[roomIdx].TrapLevel = 0, false, 0
			notifyRoom()
		}
		if trapLevel != playerTrapLevel { // no experience for a player-set trap
			player.Experience += disarmXP(trapLevel)
		}
		e.SavePlayer(ctx, player)
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("[Success: %d%%, Roll: %d] Success!", chance, roll), fmt.Sprintf("You disarm %s.", name), rtMsg},
			RoomBroadcast: []string{fmt.Sprintf("%s disarms %s.", player.DisplayNameCap(), name)},
			PlayerState:   player,
		}
	}

	msgs := []string{fmt.Sprintf("[Success: %d%%, Roll: %d] Failure.", chance, roll), fmt.Sprintf("You are unable to disarm %s.", name)}
	broadcast := []string{fmt.Sprintf("%s fiddles with %s.", player.DisplayNameCap(), name)}
	if roll > disarmFumbleRoll {
		var trapMsgs []string
		if items != nil {
			trapMsgs, _ = e.springCarriedTrap(player, items, idx, name)
		} else {
			trapMsgs, _ = e.springRoomTrap(player, room, roomIdx, name)
		}
		msgs = append(msgs, trapMsgs...)
		broadcast = append(broadcast, fmt.Sprintf("%s sets off a trap!", player.DisplayNameCap()))
	}
	msgs = append(msgs, rtMsg)
	e.SavePlayer(ctx, player)
	return &CommandResult{Messages: msgs, RoomBroadcast: broadcast, PlayerState: player}
}

// ---- TRAP <container> WITH <trap> ----
//
// LEGENDS.DOC: "TRAP <object> WITH <object>: Place a trap on a container."
// Trap & Poison Lore is "knowledge in the finding, setting, and disarming of
// traps. The higher the skill rank, the more complex the traps a character can
// set." The trap items (TYPE TRAP, sold beside the chests in the Fayd and
// Addams chest shops) carry the VAL4 trap code in PARAMETER2 — poison needle
// 190 = 1, black needle 244 = 13, gas vent 245 = 12 — and PARAMETER1, read
// here as the skill rank needed to set it (1, 2, 5). Setting it arms the
// closed container's VAL4; opening or picking it springs the trap on whoever
// does it, and DISARM finds and removes it, exactly as for a treasure chest.

const (
	setTrapRoundTime = 5
	// playerTrapLevel marks a trap a player set (TrapLevel), so disarming one
	// pays no experience: otherwise buying needles to set and disarm on your
	// own chest would be an experience farm.
	playerTrapLevel = -1
)

// trapTarget is a container found for TRAP or DISARM: a carried or worn item
// (items/idx) or a top-level room item (roomIdx).
type trapTarget struct {
	items   *[]InventoryItem
	idx     int
	roomIdx int
}

// findTrapTarget finds the named container — carried, then worn, then
// (unless "my") on the floor, the same order as doOpen.
func (e *GameEngine) findTrapTarget(player *Player, room *gameworld.Room, raw string) (trapTarget, bool) {
	target, mine := stripMyPrefix(strings.ToLower(raw))
	target, skip := parseOrdinal(target)
	for _, list := range []*[]InventoryItem{&player.Inventory, &player.Worn} {
		for i, ii := range *list {
			if d := e.items[ii.Archetype]; d != nil && matchesTargetOrdinal(e.getItemNounName(d), target, &skip, e.getAdjName(ii.Adj1), e.getAdjName(ii.Adj2), e.getAdjName(ii.Adj3)) {
				return trapTarget{items: list, idx: i, roomIdx: -1}, true
			}
		}
	}
	if !mine && room != nil {
		for i, ri := range room.Items {
			if d := e.items[ri.Archetype]; d != nil && matchesTargetOrdinal(e.getItemNounName(d), target, &skip, e.getAdjName(ri.Adj1), e.getAdjName(ri.Adj2), e.getAdjName(ri.Adj3)) {
				return trapTarget{idx: -1, roomIdx: i}, true
			}
		}
	}
	return trapTarget{idx: -1, roomIdx: -1}, false
}

// findCarriedTrapItem finds a TRAP-type item in the player's hands or pack by
// name and returns a function that removes it.
func (e *GameEngine) findCarriedTrapItem(player *Player, raw string) (*InventoryItem, *gameworld.ItemDef, func()) {
	target, skip := parseOrdinal(strings.ToLower(raw))
	match := func(ii *InventoryItem) *gameworld.ItemDef {
		d := e.items[ii.Archetype]
		if d == nil || !matchesTargetOrdinal(e.getItemNounName(d), target, &skip, e.getAdjName(ii.Adj1), e.getAdjName(ii.Adj2), e.getAdjName(ii.Adj3)) {
			return nil
		}
		return d
	}
	if player.Wielded != nil {
		if d := match(player.Wielded); d != nil {
			return player.Wielded, d, func() { player.Wielded = nil }
		}
	}
	if player.OffHand != nil {
		if d := match(player.OffHand); d != nil {
			return player.OffHand, d, func() { player.OffHand = nil }
		}
	}
	for i := range player.Inventory {
		if d := match(&player.Inventory[i]); d != nil {
			i := i
			return &player.Inventory[i], d, func() {
				player.Inventory = append(player.Inventory[:i], player.Inventory[i+1:]...)
			}
		}
	}
	return nil, nil, nil
}

func (e *GameEngine) doSetTrap(ctx context.Context, player *Player, args []string) *CommandResult {
	if player.Skills[12] < 1 {
		return &CommandResult{Messages: []string{"You have no training in Trap & Poison Lore."}}
	}
	containerName, trapName := parseWithClause(strings.ToLower(strings.Join(args, " ")))
	if containerName == "" || trapName == "" {
		return &CommandResult{Messages: []string{"Trap what with what? (TRAP <container> WITH <trap>)"}}
	}
	if player.RoundTimeExpiry.After(time.Now()) {
		remaining := int(time.Until(player.RoundTimeExpiry).Seconds()) + 1
		return &CommandResult{Messages: []string{fmt.Sprintf("[Wait %d seconds...]", remaining)}}
	}
	room := e.rooms[player.RoomNumber]
	if room == nil {
		return &CommandResult{Messages: []string{"You can't do that here."}}
	}

	trapItem, trapDef, removeTrap := e.findCarriedTrapItem(player, trapName)
	if trapItem == nil {
		return &CommandResult{Messages: []string{"You don't have that."}}
	}
	if trapDef.Type != "TRAP" {
		return &CommandResult{Messages: []string{"That isn't a trap."}}
	}
	code := trapDef.Parameter2
	if code <= 0 {
		return &CommandResult{Messages: []string{"That trap seems to be missing something."}}
	}

	tt, ok := e.findTrapTarget(player, room, containerName)
	if !ok {
		return &CommandResult{Messages: []string{"You don't see that here."}}
	}
	var def *gameworld.ItemDef
	var name, state string
	var val4, val5 int
	var tgtVal4 *int
	var tgtLevel *int
	var tgtFound *bool
	if tt.items != nil {
		ii := &(*tt.items)[tt.idx]
		if ii == trapItem {
			return &CommandResult{Messages: []string{"You can't trap that."}}
		}
		def = e.items[ii.Archetype]
		name = e.formatItemName(def, ii.Adj1, ii.Adj2, ii.Adj3, ii.Tail)
		state, val4, val5 = ii.State, ii.Val4, ii.Val5
		tgtVal4, tgtLevel, tgtFound = &ii.Val4, &ii.TrapLevel, &ii.TrapFound
	} else {
		ri := &room.Items[tt.roomIdx]
		def = e.items[ri.Archetype]
		name = e.formatItemName(def, ri.Adj1, ri.Adj2, ri.Adj3, ri.Extend)
		state, val4, val5 = ri.State, ri.Val4, ri.Val5
		tgtVal4, tgtLevel, tgtFound = &ri.Val4, &ri.TrapLevel, &ri.TrapFound
	}
	// Only a closed container with a lid can hold a trap (trapCodeOf decides
	// what can, so an armed trap is certain to spring when it's opened).
	if def == nil || def.Container == "" || isPortal(def.Type) || trapCodeOf(def, code, val5) == 0 {
		return &CommandResult{Messages: []string{"You can only trap a container that opens and closes."}}
	}
	if state == "OPEN" {
		return &CommandResult{Messages: []string{fmt.Sprintf("You need to close %s first.", name)}}
	}
	if trapCodeOf(def, val4, val5) != 0 || val4 != 0 {
		return &CommandResult{Messages: []string{fmt.Sprintf("There is already something rigged on %s.", name)}}
	}
	if need := max(1, trapDef.Parameter1); player.Skills[12] < need {
		return &CommandResult{Messages: []string{"That trap is too complex for you to set."}}
	}

	notifyRoom := func() {
		if tt.roomIdx >= 0 && tt.roomIdx < len(room.Items) {
			itemCopy := room.Items[tt.roomIdx]
			e.notifyRoomChange(RoomChange{RoomNumber: room.Number, Type: "item_update", ItemRef: itemCopy.Ref, Item: &itemCopy})
		}
	}
	trapNoun := e.getItemNounName(trapDef)
	chance := disarmChance(player, code)
	roll := rand.Intn(100) + 1
	rt := applyRoundTime(player, setTrapRoundTime)
	player.RoundTime = rt
	player.RoundTimeExpiry = time.Now().Add(time.Duration(rt) * time.Second)
	rtMsg := fmt.Sprintf(" [Round: %d sec]", rt)

	if roll <= chance {
		// Arm first, then use up the trap item: removing it can shift the
		// inventory slice the container pointer was taken from.
		*tgtVal4, *tgtLevel, *tgtFound = code, playerTrapLevel, false
		notifyRoom()
		removeTrap()
		e.SavePlayer(ctx, player)
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("[Success: %d%%, Roll: %d] Success!", chance, roll), fmt.Sprintf("You carefully set the %s on %s.", trapNoun, name), rtMsg},
			RoomBroadcast: []string{fmt.Sprintf("%s fiddles with %s.", player.DisplayNameCap(), name)},
			PlayerState:   player,
		}
	}

	msgs := []string{fmt.Sprintf("[Success: %d%%, Roll: %d] Failure.", chance, roll), fmt.Sprintf("You are unable to set the %s on %s.", trapNoun, name)}
	broadcast := []string{fmt.Sprintf("%s fiddles with %s.", player.DisplayNameCap(), name)}
	if roll > disarmFumbleRoll {
		// A fumble sets it off in your hands, and the trap is spent.
		*tgtVal4, *tgtLevel = code, playerTrapLevel
		var trapMsgs []string
		if tt.items != nil {
			trapMsgs, _ = e.springCarriedTrap(player, tt.items, tt.idx, name)
		} else {
			trapMsgs, _ = e.springRoomTrap(player, room, tt.roomIdx, name)
			notifyRoom()
		}
		msgs = append(msgs, trapMsgs...)
		broadcast = append(broadcast, fmt.Sprintf("%s sets off a trap!", player.DisplayNameCap()))
		if again, againDef, removeAgain := e.findCarriedTrapItem(player, trapName); again != nil && againDef.Type == "TRAP" {
			removeAgain()
		}
	}
	msgs = append(msgs, rtMsg)
	e.SavePlayer(ctx, player)
	return &CommandResult{Messages: msgs, RoomBroadcast: broadcast, PlayerState: player}
}
