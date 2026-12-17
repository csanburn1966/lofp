package engine

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// scriptEventCycleSeconds is the real-time duration of one SETEVENT cycle.
// SETEVENT N cycles ALWAYS delays N × this many seconds.
const scriptEventCycleSeconds = 5

// ScriptSegment is a time-delayed group of script steps created by a SETEVENT/CONTEVENT
// or PLREVENT/CONTPLREVENT pair.
type ScriptSegment struct {
	RelativeSeconds int                    // seconds to wait after previous segment fires
	Steps           []gameworld.ScriptStep // remaining actions/nested blocks to run when segment fires, in original order
	RoomNumber      int                    // sc.Room.Number at time of scheduling
}

// ScriptContext holds state for script execution within a single trigger.
type ScriptContext struct {
	Player   *Player
	Room     *gameworld.Room
	Engine   *GameEngine
	Messages []string // ECHO PLAYER messages to send to the player
	RoomMsgs []string // ECHO ALL / ECHO OTHERS messages for the room
	GMMsgs   []string // GMMSG messages for gamemasters
	// castLevel is the cast level of the SPELL action being applied (0 = base
	// duration); see doScriptSpell.
	castLevel   int
	Blocked     bool     // CLEARVERB: block the triggering action
	MoveTo      int      // MOVE: destination room (0 = no move)
	MoveGroupTo int      // MOVEGROUP: move all players in room to destination
	PreMoveMsgs []string // RoomMsgs captured at the moment MOVE first fires (for old room)

	StrVars  map[int]string  // %0-%9 from STRCVT
	OrigRoom *gameworld.Room // saved room for AFFECT

	// OrigRoomNum is the player's room number before any MOVE fires during this script.
	// Set once by doMove so callers can use it for OldRoom tracking after the script runs.
	OrigRoomNum int

	// Item interaction context (set when running IFPREVERB/IFVERB on a room item)
	ItemRef *gameworld.RoomItem // the room item being interacted with
	ItemDef *gameworld.ItemDef  // its archetype definition

	// SecondItemName is the formatted name (with article) of the other item in a
	// two-item IFPREVERB2 interaction, expanded by %b/%B. In every original script
	// that uses it, %a is the item being acted with (e.g. what's being PUT) and %b is
	// the item that owns the script (the PUT target) — e.g. ITEMNWPN.SCR's mortar:
	// "You place %a into %b and begin crushing it." Set by runPutIntoTargetScripts.
	SecondItemName string

	// MonsterInst is set by RunMonsterPreverbScript when executing a monster's own
	// SCRIPTMACRO-attached IFVERB/IFPREVERB block, so DEAD/SLEEPING in getVar
	// resolve against this specific monster instance rather than the player —
	// per GMSCRIPT.DOC's monster-scripting section ("DEAD: equals one if the
	// monster is dead"). nil outside that context.
	MonsterInst *MonsterInstance

	DummyVars      map[int]int // DUMMY1-5 temporary variables
	lastOrgChecked int         // last org number evaluated in IFVAR ORG, used to resolve ORGRANK

	// Set during RunPreverbScripts so IFPREVERB/IFTOUCH blocks nested inside
	// IFVAR trees only fire for the triggering verb and item ref.
	activeVerb string
	activeRef  string

	// sayText holds the normalized (uppercased, trailing-punctuation-trimmed) text a
	// player just said, set by RunSayScripts. IFSAY blocks match against it wherever
	// they're encountered — including nested inside a top-level IFVAR tree gating a
	// multi-stage conversation — rather than only at the room's top level.
	sayText string

	// firedSayPatterns records the normalized pattern (see matchesSayText) of every
	// IFSAY block that has already fired during this RunSayScripts walk. Scripts
	// commonly define several IFSAY blocks for the same phrase to tolerate different
	// trailing punctuation or a misspelling (e.g. ISLAND.SCR's volcano sacrifice ritual:
	// "...sacrifice!", "...sacrifice", "...sacrifice.", plus a "sacrafice" typo, each
	// with its own copy of the response) — but matchesSayText trims trailing punctuation
	// from both sides, so "sacrifice!"/"sacrifice"/"sacrifice." all normalize to the same
	// pattern and, without this guard, a single utterance fires all three copies of the
	// response instead of one. Only blocks whose normalized pattern is identical are
	// deduplicated; two genuinely different phrases that both happen to match (via the
	// Contains fallback) still both fire.
	//
	// The map value is the raw (uppercased) arg of the block that fired. A later block
	// with the exact same raw arg is not a punctuation variant but a deliberate second
	// stage, and still runs: INDOOR.SCR room 3162 has two "IFSAY OM..." blocks, the
	// first casting on FLAG1 = 60 and the second advancing FLAG1 from 50 to 60.
	firedSayPatterns map[string]string

	// noTrace keeps GM script tracing quiet for the Room X pass (roomx.go),
	// which would otherwise trace a GM's whole room 2 walk every 3 seconds.
	noTrace bool

	KillPlayer        bool // KILL PLAYER: set when script kills the player
	NeedsSave         bool // set by ROUTINE and similar actions that modify player state
	routineChargePaid bool // true after first charge decrement this interaction (prevents double-spend across script phases)
	preverbOnly       bool // set by RunPreverbScripts; causes execBlock to skip IFVERB blocks
	verbOnly          bool // set by runNestedItemVerbScripts; causes execBlock to skip IFPREVERB blocks (mirror of preverbOnly)

	// moveGroupFired is set by doMoveGroup so that subsequent ECHO PLAYER/OTHERS in the same
	// script block are suppressed — the group has conceptually already left the source room.
	moveGroupFired bool

	// RoundTimeSet holds the value passed to EQUAL ROUNDTIME so callers can emit [Round: X sec].
	RoundTimeSet int

	// SETEVENT/CONTEVENT and PLREVENT/CONTPLREVENT deferred execution
	pendingEventDelay int             // delay set by SETEVENT (in cycles) or PLREVENT (in raw seconds)
	pendingEventIsRaw bool            // true when PLREVENT set the delay (seconds); false for SETEVENT (multiply by cycle)
	DeferredSegments  []ScriptSegment // segments to run after their respective delays
}

// RunEntryScripts executes all IFENTRY script blocks for a room.
func (e *GameEngine) RunEntryScripts(player *Player, room *gameworld.Room) *ScriptContext {
	sc := &ScriptContext{
		Player: player,
		Room:   room,
		Engine: e,
	}
	player.resetRoomFlags(room.Number)
	for _, block := range room.Scripts {
		if block.Type == "IFENTRY" {
			sc.execBlock(block)
		}
	}
	return sc
}

// RunSayScripts executes IFSAY blocks when a player says something. IFSAY blocks are
// matched wherever they're found — at the room's top level, or nested inside a
// top-level IFVAR tree that gates a multi-stage conversation (e.g. "has the player
// already paid tribute?" before listening for "passage"/"wisdom"). Only IFSAY and
// IFVAR are walked at the top level; IFVERB/IFPREVERB/IFENTRY etc. have their own
// dedicated runners and must not fire just because the player said something.
func (e *GameEngine) RunSayScripts(player *Player, room *gameworld.Room, text string) *ScriptContext {
	sc := &ScriptContext{
		Player:  player,
		Room:    room,
		Engine:  e,
		sayText: strings.ToUpper(strings.TrimRight(text, ".?!")),
	}
	for _, block := range room.Scripts {
		if block.Type == "IFSAY" || block.Type == "IFVAR" {
			sc.execBlock(block)
		}
	}
	e.runItemSayScripts(sc)
	return sc
}

// runItemSayScripts fires top-level IFSAY blocks on the items the speaker is wielding,
// wearing, or carrying (e.g. heel-clicking slippers answering "There's no place like
// home", or DRUID.SCR item 1173's toasts) — previously only the room's IFSAY blocks
// ever ran, so any item-level IFSAY was silently dead. Each item runs with itself as
// the script's item (Ref=-1), same as doItemInteraction, so ITEMVAL/ITEMBIT reads and
// writes and IFITEM -1 WORN apply to that item. Only top-level IFSAY is walked, not
// IFVAR trees as for rooms, so an item's unrelated IFVAR logic can't fire on speech.
func (e *GameEngine) runItemSayScripts(sc *ScriptContext) {
	player := sc.Player
	type carried struct {
		item  InventoryItem
		state string
	}
	var items []carried
	if player.Wielded != nil {
		items = append(items, carried{*player.Wielded, "WIELDED"})
	}
	if player.OffHand != nil {
		items = append(items, carried{*player.OffHand, "WIELDED"})
	}
	for _, w := range player.Worn {
		items = append(items, carried{w, "WORN"})
	}
	for _, ii := range player.Inventory {
		items = append(items, carried{ii, ii.State})
	}
	for _, c := range items {
		// A room script (or an earlier item) already moved the player — stop, the
		// rest would evaluate against the wrong room.
		if sc.MoveTo > 0 || sc.MoveGroupTo > 0 {
			return
		}
		def := e.items[c.item.Archetype]
		if def == nil {
			continue
		}
		hasSay := false
		for _, block := range def.Scripts {
			if block.Type == "IFSAY" {
				hasSay = true
				break
			}
		}
		if !hasSay {
			continue
		}
		ii := c.item
		tempRI := gameworld.RoomItem{Ref: -1, Archetype: ii.Archetype,
			Adj1: ii.Adj1, Adj2: ii.Adj2, Adj3: ii.Adj3,
			Val1: ii.Val1, Val2: ii.Val2, Val3: ii.Val3, Val4: ii.Val4, Val5: ii.Val5, CraftedValue: ii.CraftedValue,
			ItemBits: ii.ItemBits, State: c.state}
		sc.ItemRef, sc.ItemDef = &tempRI, def
		sc.firedSayPatterns = nil // dedupe is per item — two items may answer the same phrase
		// Start in the speaker's own room even if a room script (or an earlier item)
		// switched context with AFFECT.
		if r := e.rooms[player.RoomNumber]; r != nil {
			sc.Room = r
		}
		for _, block := range def.Scripts {
			if block.Type == "IFSAY" {
				sc.execBlock(block)
			}
		}
	}
	sc.ItemRef, sc.ItemDef = nil, nil
}

// sayPattern normalizes an IFSAY block's raw arg into the form it's matched against:
// underscores become spaces, uppercased, trailing punctuation trimmed.
func sayPattern(arg string) string {
	pattern := strings.ToUpper(strings.ReplaceAll(arg, "_", " "))
	return strings.TrimRight(pattern, ".?!")
}

// matchesSayText reports whether sc.sayText matches an IFSAY block's pattern.
// IFSAY args use underscores for spaces; trailing punctuation is trimmed so
// "computer, identify" matches the pattern "COMPUTER,_IDENTIFY."
func (sc *ScriptContext) matchesSayText(args []string) bool {
	if sc.sayText == "" || len(args) < 1 {
		return false
	}
	pattern := sayPattern(args[0])
	return sc.sayText == pattern || strings.Contains(sc.sayText, pattern)
}

// RunPreverbScripts executes IFPREVERB blocks for a specific verb and item ref.
// Returns the script context. Check sc.Blocked to see if the action should be cancelled.
func (e *GameEngine) RunPreverbScripts(player *Player, room *gameworld.Room, verb string, ri *gameworld.RoomItem, def *gameworld.ItemDef) *ScriptContext {
	return e.runPreverbScripts(player, room, verb, ri, def, false)
}

// RunCarriedPreverbScripts is RunPreverbScripts for something the player
// carries (Ref -1) used with an action verb, which also runs the room's
// catch-all IFPREVERB <verb> -1 blocks with that item as the script's item.
// Those blocks act on whatever is used in the room and filter by ARCHNUM:
// SALOON.SCR's darts are taken off the board, then USEd, PULLed and WAVEd in
// the player's hand. Used by doItemInteraction only, not by LOOK or other
// paths that merely show a carried item.
func (e *GameEngine) RunCarriedPreverbScripts(player *Player, room *gameworld.Room, verb string, ri *gameworld.RoomItem, def *gameworld.ItemDef) *ScriptContext {
	return e.runPreverbScripts(player, room, verb, ri, def, true)
}

func (e *GameEngine) runPreverbScripts(player *Player, room *gameworld.Room, verb string, ri *gameworld.RoomItem, def *gameworld.ItemDef, roomCatchAll bool) *ScriptContext {
	refStr := fmt.Sprintf("%d", ri.Ref)
	verb = strings.ToUpper(verb)

	sc := &ScriptContext{
		Player:      player,
		Room:        room,
		Engine:      e,
		ItemRef:     ri,
		ItemDef:     def,
		activeVerb:  verb,
		activeRef:   refStr,
		preverbOnly: true,
	}

	// Check room-level scripts (only for room items; inventory items have Ref=-1)
	if ri.Ref >= 0 {
		// Run bare top-level room actions (e.g. "EQUAL abflag 0") unconditionally, before
		// any IFVERB/IFPREVERB check. In the original scripts these reset a flag that a
		// later IFVERB block in the same room re-checks (see OUTDOOR.SCR room 706's
		// "jump boulder" flag abflag) — without re-running them on every interaction, a
		// flag set to 1 by one successful action would stay 1 forever and permanently
		// block the IFVERB branch that requires it to be 0.
		for _, block := range room.Scripts {
			if block.Type == "ACTION" {
				for _, action := range block.Actions {
					sc.execAction(action)
				}
			}
		}
		// Run scripts matching this specific item ref
		for _, block := range room.Scripts {
			if block.Type == "IFPREVERB" && len(block.Args) >= 2 {
				if verbsMatch(strings.ToUpper(block.Args[0]), verb) && block.Args[1] == refStr {
					sc.execBlock(block)
				}
			}
		}
		// Also run room catch-all scripts (IFPREVERB VERB -1) with this item as context.
		// These fire for any use of the verb in the room and use ARCHNUM/ITEMADJ internally
		// to filter which items they act on.
		for _, block := range room.Scripts {
			if block.Type == "IFPREVERB" && len(block.Args) >= 2 {
				if verbsMatch(strings.ToUpper(block.Args[0]), verb) && block.Args[1] == "-1" {
					sc.execBlock(block)
				}
			}
		}
		// Run room-level IFTOUCH blocks; execBlock filters by activeVerb and activeRef.
		for _, block := range room.Scripts {
			if block.Type == "IFTOUCH" {
				sc.execBlock(block)
			}
		}
	}

	if roomCatchAll && ri.Ref < 0 && room != nil {
		for _, block := range room.Scripts {
			if block.Type == "IFPREVERB" && len(block.Args) >= 2 &&
				verbsMatch(strings.ToUpper(block.Args[0]), verb) && block.Args[1] == "-1" {
				sc.execBlock(block)
			}
		}
	}

	// A room script that stopped GO (CLEARVERB) or already moved the player has the
	// last word: the door's own script must not then slip an Ephemeral past it.
	if verb == "GO" && isPortal(def.Type) && (sc.Blocked || sc.MoveTo > 0 || sc.MoveGroupTo > 0) {
		return sc
	}

	// Run bare top-level item actions (e.g. item 747's dice: "RANDOM dieone 1 6 0"
	// ahead of "IFPREVERB ROLL -1") unconditionally, before any IFVERB/IFPREVERB
	// check — same rationale as the room-level ACTION loop above. Without this the
	// values an IFVAR check downstream reads were never actually rolled/set.
	for _, block := range def.Scripts {
		if block.Type == "ACTION" {
			for _, action := range block.Actions {
				sc.execAction(action)
			}
		}
	}

	// Check item-level scripts (on the archetype definition).
	// Item scripts may have IFPREVERB blocks nested inside IFVAR trees (e.g., the alley
	// item checks IFVAR ITEMVAL5 then IFVAR ORG before exposing IFPREVERB GO).
	// We execute all block types here; execBlock uses activeVerb/activeRef to filter
	// IFPREVERB/IFTOUCH blocks that don't match the triggering verb.
	for _, block := range def.Scripts {
		switch block.Type {
		case "IFPREVERB", "IFVERB", "IFTOUCH", "IFVAR", "IFITEM", "IFNOITEM", "IFCARRY":
			sc.execBlock(block)
		}
	}

	return sc
}

// verbsMatch reports whether two script verb keywords refer to the same player action.
// LOOK and EXAMINE are written interchangeably across the original scripts for "look
// closely at this item", even though the engine only ever dispatches one of them
// (LOOK) when running scripts for the LOOK/EXAMINE/INSPECT commands.
func verbsMatch(a, b string) bool {
	if a == b {
		return true
	}
	isLookOrExamine := func(v string) bool { return v == "LOOK" || v == "EXAMINE" }
	if isLookOrExamine(a) && isLookOrExamine(b) {
		return true
	}
	// Directions: scripts write both IFPREVERB D -1 and IFPREVERB DOWN -1.
	da, okA := scriptDirections[a]
	db, okB := scriptDirections[b]
	return okA && okB && da == db
}

// scriptDirections maps every spelling of a direction verb to its short form,
// for verbsMatch.
var scriptDirections = map[string]string{
	"N": "N", "NORTH": "N", "S": "S", "SOUTH": "S",
	"E": "E", "EAST": "E", "W": "W", "WEST": "W",
	"NE": "NE", "NORTHEAST": "NE", "NW": "NW", "NORTHWEST": "NW",
	"SE": "SE", "SOUTHEAST": "SE", "SW": "SW", "SOUTHWEST": "SW",
	"U": "U", "UP": "U", "D": "D", "DOWN": "D",
	"O": "O", "OUT": "O",
}

// RunVerbScripts executes IFVERB blocks for a specific verb and item.
// RunItemScripts runs all root-level conditional blocks on an item definition
// (IFVAR blocks that aren't wrapped in IFVERB/IFPREVERB), plus any IFVERB/IFPREVERB
// blocks nested inside those IFVAR trees whose verb matches the triggering verb —
// RunVerbScripts/RunPreverbScripts only match verb blocks at the top level of
// def.Scripts, so a script like item 1669's "IFVAR ... IFVERB EXAMINE -1 ... ENDIF"
// relies on this walk to fire correctly (and only for that verb). Used for items
// that set values based on adjective checks, e.g., thesnia leaf sets ITEMVAL3=403.
//
// Deliberately scoped to IFVAR only — NOT IFITEM/IFNOITEM. Those wrappers are
// already reached by RunPreverbScripts (which includes them in its own item-level
// switch), and ~60 real scripts nest an IFPREVERB (not IFVERB) directly inside an
// IFITEM/IFNOITEM — e.g. SHANTA.SCR's own PUSH/PULL/TURN/THUMP siblings right next
// to the bedroll's GO block below. Since preverbOnly only skips IFVERB, not
// IFPREVERB, having this walk also enter IFITEM/IFNOITEM would double-fire every
// one of those. See runNestedGoVerbScripts for the narrower, verb-scoped fix that
// covers IFVERB nested under IFITEM/IFNOITEM instead (item 1290's bedroll).
func (e *GameEngine) RunItemScripts(player *Player, room *gameworld.Room, verb string, ri *gameworld.RoomItem, def *gameworld.ItemDef) *ScriptContext {
	sc := &ScriptContext{
		Player:     player,
		Room:       room,
		Engine:     e,
		ItemRef:    ri,
		ItemDef:    def,
		activeVerb: strings.ToUpper(verb),
		activeRef:  fmt.Sprintf("%d", ri.Ref),
	}
	for _, block := range def.Scripts {
		if block.Type == "IFVAR" {
			sc.execBlock(block)
		}
	}
	return sc
}

// runNestedItemVerbScripts walks an item's top-level IFITEM/IFNOITEM blocks and
// executes any nested IFVERB/IFVERB2 block matching verb — the counterpart to
// RunItemScripts' IFVAR-nesting support, but specifically for IFVERB nested inside
// an item-state gate (e.g. item 1290's bedroll: "IFITEM -1 OPEN ... IFVERB GO -1
// ... ENDIF", see SHANTA.SCR). Uses verbOnly (the mirror of RunPreverbScripts'
// preverbOnly) so a nested IFPREVERB is skipped here — RunPreverbScripts already
// fires those correctly on its own separate walk, and firing them again here
// would double them, exactly the risk that keeps this logic out of the shared
// RunItemScripts (see its doc comment).
func (e *GameEngine) runNestedItemVerbScripts(player *Player, room *gameworld.Room, verb string, ri *gameworld.RoomItem, def *gameworld.ItemDef) *ScriptContext {
	sc := &ScriptContext{
		Player:     player,
		Room:       room,
		Engine:     e,
		ItemRef:    ri,
		ItemDef:    def,
		activeVerb: strings.ToUpper(verb),
		activeRef:  fmt.Sprintf("%d", ri.Ref),
		verbOnly:   true,
	}
	for _, block := range def.Scripts {
		if block.Type == "IFITEM" || block.Type == "IFNOITEM" {
			sc.execBlock(block)
		}
	}
	return sc
}

func (e *GameEngine) RunVerbScripts(player *Player, room *gameworld.Room, verb string, ri *gameworld.RoomItem, def *gameworld.ItemDef) *ScriptContext {
	verb = strings.ToUpper(verb)
	refStr := fmt.Sprintf("%d", ri.Ref)
	sc := &ScriptContext{
		Player:     player,
		Room:       room,
		Engine:     e,
		ItemRef:    ri,
		ItemDef:    def,
		activeVerb: verb,
		activeRef:  refStr,
	}

	// Check room-level IFVERB scripts (only for room items; inventory items have Ref=-1)
	if room != nil && ri.Ref >= 0 {
		// Run scripts matching this specific item ref
		for _, block := range room.Scripts {
			if block.Type == "IFVERB" && len(block.Args) >= 2 {
				if verbsMatch(strings.ToUpper(block.Args[0]), verb) && block.Args[1] == refStr {
					sc.execBlock(block)
				}
			}
		}
		// Also run room catch-all scripts (IFVERB VERB -1) with this item as context
		for _, block := range room.Scripts {
			if block.Type == "IFVERB" && len(block.Args) >= 2 {
				if verbsMatch(strings.ToUpper(block.Args[0]), verb) && block.Args[1] == "-1" {
					sc.execBlock(block)
				}
			}
		}
	}

	// Check item-level scripts (on the archetype definition)
	for _, block := range def.Scripts {
		if block.Type == "IFVERB" && len(block.Args) >= 1 {
			if verbsMatch(strings.ToUpper(block.Args[0]), verb) {
				if len(block.Args) < 2 || block.Args[1] == "-1" {
					sc.execBlock(block)
				}
			}
		}
	}

	return sc
}

// RunMonsterPreverbScript executes a monster's IFVERB/IFPREVERB -1 blocks (attached via
// SCRIPTMACRO N — see resolveMonsterMacroCalls) for a specific verb, such as EXAMINE or
// GIVE directed at the monster. item/itemDef may be nil for verbs with no associated item
// (e.g. EXAMINE); when present, the item is exposed as the "current item" (Ref -1) so
// %a and ITEMADJ/ITEMVAL checks resolve, and a script's REMOVEITEM -1 removes it from the
// player's inventory (see doRemoveItem's Ref==-1 handling). inst may be nil for verbs that
// don't care about the monster's own state; when given, it's exposed as sc.MonsterInst so
// DEAD/SLEEPING checks resolve against this specific instance — e.g. the sheep's
// IFPREVERB GET wool-clipping script (MONSTERS.SCR MNUMBER 200 SCRIPTMACRO 99).
func (e *GameEngine) RunMonsterPreverbScript(player *Player, room *gameworld.Room, monDef *gameworld.MonsterDef, inst *MonsterInstance, verb string, item *InventoryItem, itemDef *gameworld.ItemDef) *ScriptContext {
	verb = strings.ToUpper(verb)
	sc := &ScriptContext{
		Player:      player,
		Room:        room,
		Engine:      e,
		MonsterInst: inst,
		activeVerb:  verb,
		activeRef:   "-1",
		preverbOnly: true,
	}
	if item != nil {
		sc.ItemRef = &gameworld.RoomItem{
			Ref: -1, Archetype: item.Archetype,
			Adj1: item.Adj1, Adj2: item.Adj2, Adj3: item.Adj3,
			Val1: item.Val1, Val2: item.Val2, Val3: item.Val3, Val4: item.Val4, Val5: item.Val5, CraftedValue: item.CraftedValue,
			ItemBits: item.ItemBits,
			State:    item.State,
		}
		sc.ItemDef = itemDef
	}
	for _, block := range monDef.Scripts {
		if (block.Type == "IFVERB" || block.Type == "IFPREVERB") && len(block.Args) >= 2 {
			if strings.ToUpper(block.Args[0]) == verb && block.Args[1] == "-1" {
				sc.execBlock(block)
			}
		}
	}
	return sc
}

// RunRoomVerbScripts checks room-level IFVERB and IFPREVERB blocks whose item ref is -1.
// These are "bare verb" room scripts that fire for any use of the verb in the room,
// regardless of whether a specific item was targeted. Used when no item target is given,
// or after item scripts have already run (e.g., LISTEN with no args, bare GAZE).
func (e *GameEngine) RunRoomVerbScripts(player *Player, room *gameworld.Room, verb string) *ScriptContext {
	verb = strings.ToUpper(verb)
	sc := &ScriptContext{Player: player, Room: room, Engine: e, activeVerb: verb, activeRef: "-1"}
	for _, block := range room.Scripts {
		if (block.Type == "IFVERB" || block.Type == "IFPREVERB") && len(block.Args) >= 2 {
			if strings.ToUpper(block.Args[0]) == verb && block.Args[1] == "-1" {
				sc.execBlock(block)
			}
		}
	}
	return sc
}

// execBlock executes a script block if its condition is met.
func (sc *ScriptContext) execBlock(block gameworld.ScriptBlock) {
	// GM trace output
	if sc.Player.GMTrace && !sc.noTrace {
		args := strings.Join(block.Args, " ")
		sc.Messages = append(sc.Messages, fmt.Sprintf("[TRACE] %s %s", block.Type, args))
	}

	switch block.Type {
	case "IFENTRY":
		sc.execChildren(block)

	case "IFPREVERB", "IFVERB", "IFPREVERB2", "IFVERB2":
		// In preverb mode, skip IFVERB blocks entirely — they are handled by RunVerbScripts.
		if sc.preverbOnly && (block.Type == "IFVERB" || block.Type == "IFVERB2") {
			return
		}
		// Mirror of the above for runNestedItemVerbScripts: skip IFPREVERB blocks,
		// since RunPreverbScripts already fires those on its own separate walk.
		if sc.verbOnly && (block.Type == "IFPREVERB" || block.Type == "IFPREVERB2") {
			return
		}
		// These blocks only make sense within a verb-triggered context (activeVerb set by
		// RunPreverbScripts/RunVerbScripts/RunMonsterPreverbScript/RunRoomVerbScripts/
		// RunItemScripts). Non-verb walks like RunSayScripts/RunEntryScripts can still
		// descend into these nodes when they're nested inside an unrelated IFVAR tree
		// sitting next to the block that actually matched (e.g. IFSAY WINE and an
		// IFVAR-gated IFPREVERB KILL block as room-level siblings) — without this guard
		// they'd execute unconditionally instead of being ignored.
		if sc.activeVerb == "" {
			return
		}
		// Filter by verb and ref so nested IFPREVERB/IFVERB blocks inside IFVAR trees only
		// fire for the verb that actually triggered this interaction, not for every verb
		// tried against the item (LOOK and EXAMINE are treated as synonyms — scripts use
		// both keywords interchangeably for "look closely at this").
		if len(block.Args) < 1 || !verbsMatch(strings.ToUpper(block.Args[0]), sc.activeVerb) {
			return
		}
		if sc.activeRef != "" && len(block.Args) >= 2 {
			ref := block.Args[1]
			if ref != "-1" && ref != sc.activeRef {
				return
			}
		}
		sc.execChildren(block)

	case "IFVAR":
		result := sc.evalIfVar(block.Args)
		if sc.Player.GMTrace && !sc.noTrace {
			sc.Messages = append(sc.Messages, fmt.Sprintf("[TRACE]   IFVAR %s → %v", strings.Join(block.Args, " "), result))
		}
		if result {
			sc.execChildren(block)
		} else {
			sc.execElse(block)
		}

	case "IFITEM":
		if sc.evalIfItem(block.Args) {
			sc.execChildren(block)
		} else {
			sc.execElse(block)
		}

	case "IFNOITEM":
		if !sc.evalIfItem(block.Args) {
			sc.execChildren(block)
		} else {
			sc.execElse(block)
		}

	case "IFSAY":
		if sc.matchesSayText(block.Args) {
			pattern := sayPattern(block.Args[0])
			raw := strings.ToUpper(block.Args[0])
			if firedRaw, ok := sc.firedSayPatterns[pattern]; ok && firedRaw != raw {
				return
			}
			if sc.firedSayPatterns == nil {
				sc.firedSayPatterns = make(map[string]string)
			}
			sc.firedSayPatterns[pattern] = raw
			sc.execChildren(block)
		}

	case "IFTOUCH":
		// When activeVerb is set, only execute for touch-type verbs.
		if sc.activeVerb != "" {
			touchVerbs := map[string]bool{
				"TOUCH": true, "PAT": true, "FEEL": true, "RUB": true, "PET": true,
			}
			if !touchVerbs[sc.activeVerb] {
				return
			}
			if sc.activeRef != "" && len(block.Args) >= 1 {
				ref := block.Args[0]
				if ref != "-1" && ref != sc.activeRef {
					return
				}
			}
		}
		sc.execChildren(block)

	case "IFCARRY":
		if sc.evalIfCarry(block.Args) {
			sc.execChildren(block)
		} else {
			sc.execElse(block)
		}

	case "IFLOGIN":
		sc.execChildren(block)

	case "IFSEEK":
		sc.execSeek(block)

	case "IFFULLDESC":
		if !sc.Player.BriefMode {
			sc.execChildren(block)
		} else {
			sc.execElse(block)
		}

	case "IFIN":
		if sc.evalIfIn(block.Args) {
			sc.execChildren(block)
		} else {
			sc.execElse(block)
		}
	}
}

// execElse runs the ELSE branch of a conditional block (if it has one).
func (sc *ScriptContext) execElse(block gameworld.ScriptBlock) {
	sc.execSteps(block.ElseBody)
}

// execChildren runs the main branch (actions and nested blocks, in original source
// order) of a script block. If a SETEVENT/CONTEVENT or PLREVENT/CONTPLREVENT pair is
// encountered, remaining work is deferred into DeferredSegments.
func (sc *ScriptContext) execChildren(block gameworld.ScriptBlock) {
	sc.execSteps(block.Body)
}

// execSteps runs a block's Body/ElseBody — actions and nested conditionals in original
// source order (e.g. "action1; IFVAR...ENDIF; action2" runs in exactly that order,
// rather than every flat action running before any nested block). If a SETEVENT/
// CONTEVENT or PLREVENT/CONTPLREVENT pair is found, the remaining steps from that point
// on are saved as a ScriptSegment for deferred execution and this returns true; callers
// must not proceed further synchronously. Returns false if all steps ran without a delay.
func (sc *ScriptContext) execSteps(steps []gameworld.ScriptStep) bool {
	for i, step := range steps {
		if step.Action != nil {
			action := *step.Action
			switch action.Command {
			case "SETEVENT":
				if len(action.Args) >= 2 {
					cycles, _ := strconv.Atoi(action.Args[1])
					sc.pendingEventDelay = cycles
					sc.pendingEventIsRaw = false
				}
				continue
			case "CONTEVENT":
				sc.DeferredSegments = append(sc.DeferredSegments, ScriptSegment{
					RelativeSeconds: sc.pendingEventDelay * scriptEventCycleSeconds,
					Steps:           steps[i+1:],
					RoomNumber:      sc.Room.Number,
				})
				return true
			case "PLREVENT":
				// PLREVENT <seconds> — player-scoped event timer; arg is raw seconds (not cycles).
				if len(action.Args) >= 1 {
					seconds, _ := strconv.Atoi(action.Args[0])
					sc.pendingEventDelay = seconds
					sc.pendingEventIsRaw = true
				}
				continue
			case "CONTPLREVENT":
				// Defer remaining steps; use raw seconds when paired with PLREVENT.
				relSecs := sc.pendingEventDelay
				if !sc.pendingEventIsRaw {
					relSecs *= scriptEventCycleSeconds
				}
				sc.pendingEventIsRaw = false
				sc.DeferredSegments = append(sc.DeferredSegments, ScriptSegment{
					RelativeSeconds: relSecs,
					Steps:           steps[i+1:],
					RoomNumber:      sc.Room.Number,
				})
				return true
			default:
				sc.execAction(action)
			}
		} else if step.Block != nil {
			// Skip nested conditional blocks once a MOVE has fired — they'd evaluate
			// against the new room instead of the original (e.g. a sibling IFVAR RNUM
			// check). Plain actions are NOT skipped: MOVE is routinely followed by
			// AFFECT <destRoom> + ECHO OTHERS in the same block to announce arrival in
			// the new room, and that idiom must keep running after MOVE fires.
			if sc.MoveTo > 0 || sc.moveGroupFired {
				continue
			}
			sc.execBlock(*step.Block)
		}
	}
	return false
}

// execAction executes a single script action.
func (sc *ScriptContext) execAction(action gameworld.ScriptAction) {
	switch action.Command {
	case "ECHO":
		sc.doEcho(action.Args)
	case "EQUAL":
		sc.doEqual(action.Args)
	case "NEWITEM":
		sc.doNewItem(action.Args)
	case "GMMSG":
		sc.doGMMsg(action.Args)
	case "CLEARVERB":
		sc.Blocked = true
	case "MOVE":
		sc.doMove(action.Args)
	case "MOVEGROUP":
		sc.doMoveGroup(action.Args)
	case "ROOMCOPY":
		sc.doRoomCopy(action.Args)
	case "SHOWROOM":
		sc.doShowRoom(action.Args)
	case "DISBAND":
		sc.doDisband()
	case "CALL":
		sc.doCallMacro(action.Args)
	case "SETEVENT":
		if len(action.Args) >= 2 {
			cycles, _ := strconv.Atoi(action.Args[1])
			sc.pendingEventDelay = cycles
		}
	case "CONTEVENT":
		// Deferred execution only works when called via execActionsUntilDelay.
		// A bare CONTEVENT outside that path is a no-op.
	case "PLREVENT", "CONTPLREVENT":
		// Legacy aliases — silently ignored.
	case "AFFECT":
		sc.doAffect(action.Args)
	case "RANDOM":
		sc.doRandom(action.Args)
	case "DAMAGEPLR":
		sc.doDamagePlr(action.Args)
	case "DAMAGEALL":
		sc.doDamageAll(action.Args)
	case "AWARD":
		sc.doAward(action.Args)
	case "ADDEXP":
		sc.doAddExp(action.Args)
	case "ITEMCVT":
		sc.doItemCvt(action.Args)
	case "STRCVT":
		sc.doStrCvt(action.Args)
	case "ADJCVT":
		sc.doAdjCvt(action.Args)
	case "STRCPY":
		sc.doStrCpy(action.Args)
	case "STRCAT":
		sc.doStrCat(action.Args)
	case "POSITION":
		sc.doPosition(action.Args)
	case "ADD":
		sc.doAdd(action.Args)
	case "SUB":
		sc.doSub(action.Args)
	case "SUBITEMVAL":
		sc.doAddItemVal(action.Args, -1)
	case "ADDITEMVAL":
		sc.doAddItemVal(action.Args, 1)
	case "SETITEMVAL":
		sc.doSetItemVal(action.Args)
	case "SETITEMADJ":
		sc.doSetItemAdj(action.Args)
	case "EXTEND":
		sc.doExtend(action.Args)
	case "APPLYROLL":
		sc.doApplyRoll()
	case "REMOVEITEM":
		sc.doRemoveItem(action.Args)
	case "LOCK":
		sc.doItemState(action.Args, "LOCKED")
	case "UNLOCK":
		sc.doItemState(action.Args, "UNLOCKED")
	case "OPEN":
		sc.doItemState(action.Args, "OPEN")
	case "CLOSE":
		sc.doItemState(action.Args, "CLOSED")
	case "GFLAG":
		sc.doGFlag(action.Args)
	case "RELOGIN":
		if len(action.Args) >= 1 {
			dest := sc.resolveNumericArg(action.Args[0])
			if dest > 0 {
				sc.Player.RoomNumber = dest
			}
		}
	case "MUL", "MULT":
		sc.doMul(action.Args)
	case "DIV":
		sc.doDiv(action.Args)
	case "MOD":
		sc.doMod(action.Args)
	case "GENMON":
		sc.doGenMon(action.Args)
	case "CALLPACK":
		sc.doCallPack()
	case "ZAPMON":
		// Remove all monsters from current room
		if sc.Engine.monsterMgr != nil {
			sc.Engine.monsterMgr.ClearRoom(sc.Room.Number)
			sc.Engine.Events.Publish("monster", fmt.Sprintf("ZAPMON: monsters cleared from room %d", sc.Room.Number))
		}
	case "NEWPUT":
		sc.doNewPut(action.Args)
	case "RECALC":
		// TODO: recalculate player offense/defense after stat changes
	case "DAMAGE":
		// TODO: deal damage to current target (monster or item)
		if len(action.Args) >= 1 {
			amount, _ := strconv.Atoi(action.Args[0])
			sc.Player.BodyPoints -= amount
			if sc.Player.BodyPoints < 0 {
				sc.Player.BodyPoints = 0
			}
		}
	case "DROPLOC":
		// TODO: set room where defeated players are moved
	case "CHANNEL":
		// TODO: set communication channel for room
	case "KILL":
		if len(action.Args) >= 1 && strings.ToUpper(action.Args[0]) == "PLAYER" {
			scriptKillPlayer(sc.Player)
			sc.KillPlayer = true
			sc.NeedsSave = true
		}
	case "ROUTINE":
		sc.doRoutine(action.Args)
	case "SPELL":
		sc.doScriptSpell(action.Args)
	case "SKILLCHECK":
		sc.doSkillCheck(action.Args)
	case "APPEAR":
		// Sets the player's custom appearance line (same slot as the player-facing
		// APPEARANCE command / GM @linex), shown to others on EXAMINE — not a room
		// broadcast. Scripts already ECHO the moment-of-change message separately;
		// APPEAR records the resulting persistent visual state (e.g. "pants are
		// down around your ankles") until the script sets it again.
		if len(action.Args) >= 1 {
			text := sc.expandScriptText(strings.Join(action.Args, " "))
			sc.Player.Appearance = text
		}
	}
}

// doEcho handles ECHO PLAYER, ECHO ALL, ECHO OTHERS.
func (sc *ScriptContext) doEcho(args []string) {
	if len(args) < 2 {
		return
	}
	target := strings.ToUpper(args[0])
	text := strings.Join(args[1:], " ")
	text = sc.expandScriptText(text)

	// affectRoom is true when AFFECT has switched sc.Room to a different room than the player.
	// In that case ECHO ALL / ECHO OTHERS should go directly to that room, not the player.
	affectRoom := sc.Room != nil && sc.Engine != nil && sc.Player.RoomNumber != sc.Room.Number

	// Concealed players (Invisible spell, @hide, @invis) act silently — script-driven
	// broadcasts triggered by their actions (e.g. the ECHO OTHERS "goes through the
	// hole" idiom used in place of the default move messages) must not leak to other
	// players, mirroring the concealment check already applied to hardcoded movement echoes.
	concealed := sc.Player != nil && sc.Player.IsConcealed()

	switch target {
	case "PLAYER":
		// Suppress if MOVEGROUP already fired — the player has left the source room and
		// subsequent echoes describe failure paths that no longer apply.
		if !sc.moveGroupFired {
			sc.Messages = append(sc.Messages, text)
		}
	case "ALL":
		if affectRoom {
			if !concealed && sc.Engine.roomBroadcast != nil {
				sc.Engine.roomBroadcast(sc.Room.Number, []string{text})
			}
		} else if !sc.moveGroupFired {
			sc.Messages = append(sc.Messages, text)
			if !concealed {
				sc.RoomMsgs = append(sc.RoomMsgs, text)
			}
		}
	case "OTHERS":
		if concealed {
			break
		}
		if affectRoom {
			if sc.Engine.roomBroadcast != nil {
				sc.Engine.roomBroadcast(sc.Room.Number, []string{text})
			}
		} else if !sc.moveGroupFired {
			sc.RoomMsgs = append(sc.RoomMsgs, text)
		}
	case "GROUP":
		// Send to the triggering player; group-only filtering requires
		// per-player delivery infrastructure not yet wired up.
		if !sc.moveGroupFired {
			sc.Messages = append(sc.Messages, text)
		}
	case "OTHGROUP":
		// "Others in the group" — when AFFECT has switched room context, broadcast
		// directly to that room (e.g. arrival message at destination after MOVEGROUP).
		// Otherwise treat like OTHERS in the current room.
		if concealed {
			break
		}
		if affectRoom {
			if sc.Engine.roomBroadcast != nil {
				sc.Engine.roomBroadcast(sc.Room.Number, []string{text})
			}
		} else {
			sc.RoomMsgs = append(sc.RoomMsgs, text)
		}
	}
}

// doEqual handles EQUAL <var> <value-or-var> — sets a variable.
func (sc *ScriptContext) doEqual(args []string) {
	if len(args) < 2 {
		return
	}
	sc.setVar(strings.ToUpper(args[0]), sc.resolveScriptArg(args[1]))
}

// doAdd handles ADD <var> <value-or-var> — increments a variable.
func (sc *ScriptContext) doAdd(args []string) {
	if len(args) < 2 {
		return
	}
	varName := strings.ToUpper(args[0])
	sc.setVar(varName, sc.getVar(varName)+sc.resolveScriptArg(args[1]))
}

// doSub handles SUB <var> <value-or-var> — decrements a variable.
func (sc *ScriptContext) doSub(args []string) {
	if len(args) < 2 {
		return
	}
	varName := strings.ToUpper(args[0])
	sc.setVar(varName, sc.getVar(varName)-sc.resolveScriptArg(args[1]))
}

// doNewItem handles NEWITEM ref archetype [ADJ1=n] [ADJ2=n] [VAL1=n] [CRAFTEDVALUE=n] ...
// ref -1 means add to player inventory.
func (sc *ScriptContext) doNewItem(args []string) {
	if len(args) < 2 {
		return
	}
	ref, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	archetype, err := strconv.Atoi(args[1])
	if err != nil {
		return
	}

	item := InventoryItem{Archetype: archetype}
	for _, arg := range args[2:] {
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToUpper(parts[0])
		val := sc.resolveScriptArg(parts[1])
		switch key {
		case "ADJ1":
			item.Adj1 = val
		case "ADJ2":
			item.Adj2 = val
		case "ADJ3":
			item.Adj3 = val
		case "VAL1":
			item.Val1 = val
		case "VAL2":
			item.Val2 = val
		case "VAL3":
			item.Val3 = val
		case "VAL4":
			item.Val4 = val
		case "VAL5":
			item.Val5 = val
		case "CRAFTEDVALUE":
			item.CraftedValue = val
		}
	}

	if ref == -1 {
		sc.Player.Inventory = append(sc.Player.Inventory, item)
		sc.NeedsSave = true
	} else if sc.Room != nil {
		ri := gameworld.RoomItem{
			Ref:       ref,
			Archetype: archetype,
			Adj1:      item.Adj1, Adj2: item.Adj2, Adj3: item.Adj3,
			Val1: item.Val1, Val2: item.Val2, Val3: item.Val3, Val4: item.Val4, Val5: item.Val5, CraftedValue: item.CraftedValue,
			ItemBits: item.ItemBits,
		}
		// A NEWITEM ref can collide with an item already occupying that ref slot
		// (e.g. FULLMENE.SCR's cottage reuses ref 8, which WINOUT.SCR's base room
		// definition already uses for ground snow) — replace in place rather than
		// appending a duplicate, or a later REMOVEITEM <ref> only removes the first
		// match and strands the other (reported as a stray cottage/duplicate door
		// left behind by the Menelian's-cottage CEVENT).
		changeType := "item_add"
		replaced := false
		for i := range sc.Room.Items {
			if sc.Room.Items[i].Ref == ref && !sc.Room.Items[i].IsPut {
				sc.Room.Items[i] = ri
				changeType = "item_update"
				replaced = true
				break
			}
		}
		if !replaced {
			sc.Room.Items = append(sc.Room.Items, ri)
		}
		sc.Engine.notifyRoomChange(RoomChange{
			RoomNumber: sc.Room.Number,
			Type:       changeType,
			ItemRef:    ref,
			Item:       &ri,
		})
	}
}

// doDisband removes the player from their current group (used in scripted
// portals like the carriage, or SALICAE.SCR's pay-to-enter forge arch, so each
// member has to get through on their own). Both sides of each link are cleared:
// a leader's members stop following them, and a follower comes off their
// leader's member list — otherwise the halves disagree and the follower is
// stuck "already following someone" with no group.
func (sc *ScriptContext) doDisband() {
	p := sc.Player
	if sc.Engine == nil {
		p.GroupMembers = nil
		p.IsGroupLeader = false
		p.Following = ""
		return
	}
	if len(p.GroupMembers) > 0 {
		sc.Engine.disbandGroup(p, fmt.Sprintf("You are no longer following %s.", p.DisplayName()))
		sc.Messages = append(sc.Messages, "Your group is disbanded.")
	}
	p.IsGroupLeader = false
	if p.Following != "" {
		leaderName := p.Following
		sc.Engine.removeFromGroup(p)
		sc.Messages = append(sc.Messages, fmt.Sprintf("You are no longer following %s.", sc.Engine.displayNameForOnlinePlayer(leaderName)))
		if sc.Engine.sendToPlayer != nil {
			sc.Engine.sendToPlayer(leaderName, []string{fmt.Sprintf("%s is no longer in your group.", p.DisplayName())})
		}
	}
}

// doGMMsg broadcasts a message to all online GMs.
func (sc *ScriptContext) doGMMsg(args []string) {
	if len(args) == 0 {
		return
	}
	text := strings.Join(args, " ")
	text = sc.expandScriptText(text)
	sc.GMMsgs = append(sc.GMMsgs, fmt.Sprintf("[GM] %s", text))
}

// doMove handles MOVE <room> or MOVE ITEMVAL2, etc.
func (sc *ScriptContext) doMove(args []string) {
	if len(args) == 0 {
		return
	}
	dest := sc.resolveNumericArg(args[0])
	// Ignore a destination that isn't a real room (e.g. a GM typo in an ITEMVAL used as
	// MOVE ITEMVAL3) — setting Player.RoomNumber to it would strand the player in a
	// room that doesn't exist, since callers bail out when the destination is missing.
	if dest > 0 && sc.Engine != nil && sc.Engine.rooms[dest] == nil {
		return
	}
	if dest > 0 {
		if sc.OrigRoomNum == 0 {
			sc.OrigRoomNum = sc.Player.RoomNumber
		}
		// Snapshot RoomMsgs accumulated before this MOVE so callers can send them to the old room.
		if sc.PreMoveMsgs == nil {
			sc.PreMoveMsgs = sc.RoomMsgs
			sc.RoomMsgs = nil
		}
		sc.MoveTo = dest
		sc.Player.RoomNumber = dest
	}
}

// doMoveGroup handles MOVEGROUP <room> — moves all players in the room to destination.
func (sc *ScriptContext) doMoveGroup(args []string) {
	if len(args) == 0 {
		return
	}
	dest := sc.resolveNumericArg(args[0])
	if dest > 0 {
		sc.MoveGroupTo = dest
		// Mark that the group has left the source room. Subsequent ECHO PLAYER/OTHERS in
		// the same script block are suppressed — they describe failure paths that no longer
		// apply to players who have been moved.
		sc.moveGroupFired = true
	}
}

// doShowRoom handles SHOWROOM <room> or SHOWROOM ITEMVAL2, etc.
func (sc *ScriptContext) doShowRoom(args []string) {
	if len(args) == 0 {
		return
	}
	roomNum := sc.resolveNumericArg(args[0])
	if roomNum > 0 && sc.Engine.rooms[roomNum] != nil {
		// GMSCRIPT.DOC: "as if they had typed look in that room" — so occupants,
		// monsters, items, weather and exits too, not just name + description
		// (e.g. FAYD.SCR's cafe fence, LOOK FENCE → SHOWROOM 3524, must show who's
		// out on the street). Same swap-and-restore as LOOK <direction> in doLookAt;
		// only Messages are used, so the client isn't told the player moved.
		// BriefMode is lifted too: SHOWROOM always shows the description, and
		// doLookFull only restores it in RoomDesc, not in Messages.
		originalRoom, originalBrief := sc.Player.RoomNumber, sc.Player.BriefMode
		sc.Player.RoomNumber, sc.Player.BriefMode = roomNum, false
		lookResult := sc.Engine.doLookFull(sc.Player)
		sc.Player.RoomNumber, sc.Player.BriefMode = originalRoom, originalBrief
		sc.Messages = append(sc.Messages, lookResult.Messages...)
	}
}

// doSetItemVal handles SETITEMVAL ref valIndex value — sets a Val field on a room item.
// carriedScriptItem returns the player's carried item (Worn, Inventory, Wielded or
// OffHand) that sc.ItemRef — the temporary Ref -1 copy a script runs against — stands
// for. Call it BEFORE changing sc.ItemRef: every change is written straight back, so
// until then the real item matches sc.ItemRef field for field, which tells it apart
// from other carried items of the same archetype (two creod staffs locked to
// different owners, say). Matching on archetype alone wrote one item's values onto
// another. Falls back to the first item of the archetype if none matches exactly.
func (sc *ScriptContext) carriedScriptItem() *InventoryItem {
	if sc.ItemRef == nil || sc.Player == nil {
		return nil
	}
	r := sc.ItemRef
	var candidates []*InventoryItem
	if sc.Player.Wielded != nil {
		candidates = append(candidates, sc.Player.Wielded)
	}
	if sc.Player.OffHand != nil {
		candidates = append(candidates, sc.Player.OffHand)
	}
	for i := range sc.Player.Worn {
		candidates = append(candidates, &sc.Player.Worn[i])
	}
	for i := range sc.Player.Inventory {
		candidates = append(candidates, &sc.Player.Inventory[i])
	}
	var first *InventoryItem
	for _, it := range candidates {
		if it.Archetype != r.Archetype {
			continue
		}
		if it.Adj1 == r.Adj1 && it.Adj2 == r.Adj2 && it.Adj3 == r.Adj3 &&
			it.Val1 == r.Val1 && it.Val2 == r.Val2 && it.Val3 == r.Val3 && it.Val4 == r.Val4 && it.Val5 == r.Val5 &&
			it.ItemBits == r.ItemBits && it.CraftedValue == r.CraftedValue {
			return it
		}
		if first == nil {
			first = it
		}
	}
	return first
}

// syncItemRefToPlayerItem writes sc.ItemRef's adjectives, values and item bits back
// onto item, the carried item carriedScriptItem found before the change. Without
// this a change to a Ref -1 item never reaches the real inventory item and is lost.
func (sc *ScriptContext) syncItemRefToPlayerItem(item *InventoryItem) {
	if sc.ItemRef == nil || item == nil {
		return
	}
	r := sc.ItemRef
	item.Adj1, item.Adj2, item.Adj3 = r.Adj1, r.Adj2, r.Adj3
	item.Val1, item.Val2, item.Val3, item.Val4, item.Val5 = r.Val1, r.Val2, r.Val3, r.Val4, r.Val5
	item.ItemBits = r.ItemBits
	item.CraftedValue = r.CraftedValue
	sc.NeedsSave = true
}

// doApplyRoll handles APPLYROLL — applies the seven core stats (STR/AGI/QUI/CON/
// PER/WIL/EMP) previewed by the ROLLSTR/ROLLAGI/.../ROLLEMP pseudo-variables (see
// getVar) to the player. Those pseudo-variables derive deterministically from the
// current item's ItemVal1 (a seed rolled by RANDOM ITEMVAL1 ... and re-rollable by
// the player any number of times before committing), so APPLYROLL always applies
// exactly what the player last saw previewed. A no-op if the item has no seed yet
// (ItemVal1 == 0, i.e. never RUBbed). Level, skills, resource pool maximums (BP/
// fatigue/mana/psi), and everything else are left untouched.
func (sc *ScriptContext) doApplyRoll() {
	if sc.ItemRef == nil || sc.ItemRef.Val1 == 0 {
		return
	}
	str, agi, qui, con, per, wil, emp := RollStatsSeeded(int64(sc.ItemRef.Val1), sc.Player.Race)
	sc.Player.Strength = str
	sc.Player.Agility = agi
	sc.Player.Quickness = qui
	sc.Player.Constitution = con
	sc.Player.Perception = per
	sc.Player.Willpower = wil
	sc.Player.Empathy = emp
	sc.NeedsSave = true
}

func (sc *ScriptContext) doSetItemVal(args []string) {
	if len(args) < 3 {
		return
	}
	ref, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	valIdx, err := strconv.Atoi(args[1])
	if err != nil {
		return
	}
	val := sc.resolveScriptArg(args[2])
	if ref == -1 {
		if sc.ItemRef == nil {
			return
		}
		carried := sc.carriedScriptItem()
		switch valIdx {
		case 1:
			sc.ItemRef.Val1 = val
		case 2:
			sc.ItemRef.Val2 = val
		case 3:
			sc.ItemRef.Val3 = val
		case 4:
			sc.ItemRef.Val4 = val
		case 5:
			sc.ItemRef.Val5 = val
		}
		sc.syncItemRefToPlayerItem(carried)
		return
	}
	if sc.Room == nil {
		return
	}
	for i := len(sc.Room.Items) - 1; i >= 0; i-- {
		if sc.Room.Items[i].Ref == ref {
			switch valIdx {
			case 1:
				sc.Room.Items[i].Val1 = val
			case 2:
				sc.Room.Items[i].Val2 = val
			case 3:
				sc.Room.Items[i].Val3 = val
			case 4:
				sc.Room.Items[i].Val4 = val
			case 5:
				sc.Room.Items[i].Val5 = val
			}
			itemCopy := sc.Room.Items[i]
			sc.Engine.notifyRoomChange(RoomChange{
				RoomNumber: sc.Room.Number,
				Type:       "item_update",
				ItemRef:    ref,
				Item:       &itemCopy,
			})
			return
		}
	}
}

// doAddItemVal handles SUBITEMVAL ref n amount (sign -1) and ADDITEMVAL (sign 1):
// change ITEMVALn of the script's own item (ref -1) or a room item by amount,
// through doSetItemVal so the change is stored. Food scripts use SUBITEMVAL -1 2 1
// to count bites down from PARAMETER1; a food item that hasn't been bitten yet
// has Val2 0 here (doEat sets it on the first bite), so it starts from PARAMETER1.
func (sc *ScriptContext) doAddItemVal(args []string, sign int) {
	if len(args) < 3 {
		return
	}
	ref, err1 := strconv.Atoi(args[0])
	valIdx, err2 := strconv.Atoi(args[1])
	if err1 != nil || err2 != nil || valIdx < 1 || valIdx > 5 {
		return
	}
	var item *gameworld.RoomItem
	if ref == -1 {
		item = sc.ItemRef
	} else if sc.Room != nil {
		for i := len(sc.Room.Items) - 1; i >= 0; i-- {
			if sc.Room.Items[i].Ref == ref {
				item = &sc.Room.Items[i]
				break
			}
		}
	}
	if item == nil {
		return
	}
	cur := [...]int{0, item.Val1, item.Val2, item.Val3, item.Val4, item.Val5}[valIdx]
	if valIdx == 2 && cur == 0 && sc.Engine != nil {
		if def := sc.Engine.items[item.Archetype]; def != nil && def.Type == "FOOD" && def.Parameter1 > 0 {
			cur = def.Parameter1
		}
	}
	newVal := cur + sign*sc.resolveScriptArg(args[2])
	sc.doSetItemVal([]string{args[0], args[1], strconv.Itoa(newVal)})
}

// doExtend handles the runtime EXTEND ref <text...> action — sets a room item's
// Extend (the descriptive suffix shown after its name, e.g. "a window in the
// ground (with a large hole broken in it)"). Distinct from the static top-level
// EXTEND directive parsed at room-load time (see the room parser's "EXTEND" case);
// this one runs inside a conditional block (typically IFPREVERB BREAK) to update
// the item's look after something happens to it — see MALL2.SCR rooms with a
// breakable door/window for an example.
func (sc *ScriptContext) doExtend(args []string) {
	if len(args) < 2 || sc.Room == nil {
		return
	}
	ref, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	text := strings.Join(args[1:], " ")
	for i := range sc.Room.Items {
		if sc.Room.Items[i].Ref == ref {
			sc.Room.Items[i].Extend = text
			itemCopy := sc.Room.Items[i]
			sc.Engine.notifyRoomChange(RoomChange{
				RoomNumber: sc.Room.Number,
				Type:       "item_update",
				ItemRef:    ref,
				Item:       &itemCopy,
			})
			return
		}
	}
}

// doSetItemAdj handles SETITEMADJ ref adjIndex value — sets an adjective on a room item.
// The value arg can be a variable name (e.g., ITEMADJ1) or a literal integer.
func (sc *ScriptContext) doSetItemAdj(args []string) {
	if len(args) < 3 {
		return
	}
	ref, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	adjIdx, err := strconv.Atoi(args[1])
	if err != nil {
		return
	}
	val := sc.resolveScriptArg(args[2])
	if ref == -1 {
		if sc.ItemRef == nil {
			return
		}
		carried := sc.carriedScriptItem()
		switch adjIdx {
		case 1:
			sc.ItemRef.Adj1 = val
		case 2:
			sc.ItemRef.Adj2 = val
		case 3:
			sc.ItemRef.Adj3 = val
		}
		sc.syncItemRefToPlayerItem(carried)
		return
	}
	if sc.Room == nil {
		return
	}
	// Search from the end so NEWITEM-created items (appended last) take priority
	// over any pre-existing room items that happen to share the same ref slot.
	for i := len(sc.Room.Items) - 1; i >= 0; i-- {
		if sc.Room.Items[i].Ref == ref {
			switch adjIdx {
			case 1:
				sc.Room.Items[i].Adj1 = val
			case 2:
				sc.Room.Items[i].Adj2 = val
			case 3:
				sc.Room.Items[i].Adj3 = val
			}
			itemCopy := sc.Room.Items[i]
			sc.Engine.notifyRoomChange(RoomChange{
				RoomNumber: sc.Room.Number,
				Type:       "item_update",
				ItemRef:    ref,
				Item:       &itemCopy,
			})
			return
		}
	}
}

// doRemoveItem handles REMOVEITEM ref — removes item from the room or player inventory.
func (sc *ScriptContext) doRemoveItem(args []string) {
	if len(args) == 0 {
		return
	}
	ref, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	if ref >= 0 && sc.Room != nil {
		// Remove the item with the given ref slot from the current room, and what
		// was PUT in or on it. Things PUT there share its ref, so the item itself
		// (not IsPut) is the one meant: SALOON.SCR's THUMP BOARD removed a dart
		// instead of the dart board once a dart sat ahead of it. Every original
		// script that removes a container puts a fresh one back with fresh
		// contents (the Saloon's darts, LAWKEEP's coffee pot, CARTIN's ale glass,
		// STURM's fire), so the old contents go with it; a persistent container
		// (ITEMBIT19) keeps its saved contents.
		idx := -1
		for i, ri := range sc.Room.Items {
			if ri.Ref == ref && !ri.IsPut {
				idx = i
				break
			}
		}
		if idx < 0 {
			for i, ri := range sc.Room.Items {
				if ri.Ref == ref {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			return
		}
		removed := sc.Room.Items[idx]
		sc.Room.Items = append(sc.Room.Items[:idx], sc.Room.Items[idx+1:]...)
		if !removed.IsPut {
			kept := sc.Room.Items[:0]
			for _, ri := range sc.Room.Items {
				if !(ri.IsPut && ri.PutIn == ref) {
					kept = append(kept, ri)
				}
			}
			sc.Room.Items = kept
			if !sc.Engine.isPersistentContainerRef(sc.Room.Number, ref) {
				sc.Engine.roomContainerDelete(sc.Room.Number, ref)
			}
		}
		sc.Engine.notifyRoomChange(RoomChange{
			RoomNumber: sc.Room.Number,
			Type:       "item_remove",
			ItemRef:    ref,
			Item:       &removed,
		})
		return
	}
	if ref == -1 && sc.ItemRef != nil {
		// If the item is a room item (Ref >= 0), remove it from the room
		if sc.Room != nil && sc.ItemRef.Ref >= 0 {
			for i, ri := range sc.Room.Items {
				if ri.Ref == sc.ItemRef.Ref {
					sc.Room.Items = append(sc.Room.Items[:i], sc.Room.Items[i+1:]...)
					sc.Engine.notifyRoomChange(RoomChange{
						RoomNumber: sc.Room.Number,
						Type:       "item_remove",
						ItemRef:    sc.ItemRef.Ref,
					})
					return
				}
			}
		}
		// Otherwise remove from player inventory by archetype match. Worn items live in
		// their own slice (see doWear) and must be checked too, or REMOVEITEM -1 silently
		// no-ops after an IFCARRY match on something the player has equipped rather than
		// merely carried.
		//
		// Prefer the copy whose adjectives/vals match the script's own item, so that
		// popping a "treasure balloon" (FALLFEST.SCR) removes that balloon and not a
		// plain one carried ahead of it — which would leave the treasure balloon behind
		// to be popped for a second prize. Falls back to the first archetype match.
		ref := sc.ItemRef
		exact := func(ii InventoryItem) bool {
			return ii.Archetype == ref.Archetype && ii.Adj1 == ref.Adj1 && ii.Adj2 == ref.Adj2 && ii.Adj3 == ref.Adj3 &&
				ii.Val1 == ref.Val1 && ii.Val2 == ref.Val2 && ii.Val3 == ref.Val3 && ii.Val4 == ref.Val4 && ii.Val5 == ref.Val5
		}
		loose := func(ii InventoryItem) bool { return ii.Archetype == ref.Archetype }
		for _, match := range []func(InventoryItem) bool{exact, loose} {
			for i, ii := range sc.Player.Inventory {
				if match(ii) {
					sc.Player.Inventory = append(sc.Player.Inventory[:i], sc.Player.Inventory[i+1:]...)
					sc.NeedsSave = true
					return
				}
			}
			for i, ii := range sc.Player.Worn {
				if match(ii) {
					sc.Player.Worn = append(sc.Player.Worn[:i], sc.Player.Worn[i+1:]...)
					sc.NeedsSave = true
					return
				}
			}
		}
	}
}

// doItemState sets the state of a room item (LOCK, UNLOCK, OPEN, CLOSE).
func (sc *ScriptContext) doItemState(args []string, state string) {
	if len(args) == 0 {
		return
	}
	ref, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	for i := range sc.Room.Items {
		if sc.Room.Items[i].Ref == ref && !sc.Room.Items[i].IsPut {
			// State is a single field but scripts treat open/closed and locked/
			// unlocked as independent (CLOSE 4 then LOCK 4; UNLOCK 4 then OPEN 4).
			// Map onto the engine's OPEN / CLOSED (closed, unlocked) / LOCKED
			// convention, same as the player UNLOCK command: CLOSE doesn't unlock
			// a locked item, and UNLOCK leaves the item closed rather than writing
			// "UNLOCKED" (which movement treats as passable).
			cur := strings.ToUpper(sc.Room.Items[i].State)
			switch state {
			case "CLOSED":
				if cur == "LOCKED" {
					return
				}
			case "UNLOCKED":
				if cur != "LOCKED" {
					return
				}
				state = "CLOSED"
			}
			sc.Room.Items[i].State = state
			sc.Engine.notifyRoomChange(RoomChange{RoomNumber: sc.Room.Number, Type: "item_state", ItemRef: ref, NewState: state})
			break
		}
	}
}

// evalIfVar evaluates IFVAR conditions like "INTNUM6 = 2" or "DUMMY3 = FLAG3".
// The right-hand side may be a literal integer or a variable name.
// ORG membership checks (= and !) are handled specially to support multiple orgs.
func (sc *ScriptContext) evalIfVar(args []string) bool {
	if len(args) < 3 {
		return false
	}
	varName := strings.ToUpper(args[0])
	op := args[1]

	// Special-case ORG equality/inequality: check OrgMemberships rather than a single int.
	if varName == "ORG" && (op == "=" || op == "!") {
		orgNum := sc.resolveScriptArg(args[2])
		sc.lastOrgChecked = orgNum
		isMember := sc.Player.IsMemberOf(orgNum)
		if op == "=" {
			return isMember
		}
		return !isMember
	}

	actual := sc.getVar(varName)
	expected := sc.resolveScriptArg(args[2])

	switch op {
	case "=", "==":
		return actual == expected
	case "!":
		return actual != expected
	case ">":
		return actual > expected
	case "<":
		return actual < expected
	case ">=", "=>":
		return actual >= expected
	case "<=", "=<":
		return actual <= expected
	}
	return false
}

// evalIfItem evaluates IFITEM conditions like "IFITEM 0 OPEN" or "IFITEM -1 CLOSED".
// With only a ref arg and no state, it checks existence only.
func (sc *ScriptContext) evalIfItem(args []string) bool {
	if len(args) < 1 {
		return false
	}
	// Handle both "IFITEM -1 WORN" and "IFITEM WORN -1" orderings.
	refStr := args[0]
	var stateStr string
	if len(args) >= 2 {
		stateStr = strings.ToUpper(args[1])
	}
	if _, err := strconv.Atoi(refStr); err != nil {
		refStr, stateStr = stateStr, strings.ToUpper(args[0])
	}
	ref, err := strconv.Atoi(refStr)
	if err != nil {
		return false
	}
	// 1-arg form: existence check only.
	if stateStr == "" {
		if ref == -1 && sc.ItemRef != nil {
			return true
		}
		if sc.Room != nil {
			for _, ri := range sc.Room.Items {
				if ri.Ref == ref {
					return true
				}
			}
		}
		return false
	}
	var ri *gameworld.RoomItem
	if ref == -1 && sc.ItemRef != nil {
		ri = sc.ItemRef
	} else {
		for i := range sc.Room.Items {
			if sc.Room.Items[i].Ref == ref && !sc.Room.Items[i].IsPut {
				ri = &sc.Room.Items[i]
				break
			}
		}
	}
	if ri == nil {
		return false
	}

	state := strings.ToUpper(ri.State)
	switch stateStr {
	case "OPEN":
		return state == "OPEN"
	// A LOCKED item is also closed, and CLOSED/OPEN items are unlocked — scripts
	// test these independently (NEWCITY.SCR nests IFITEM 0 CLOSED around IFITEM 0
	// LOCKED; RIDDLE.SCR's KNOCK checks CLOSED on a door DEEP2's CEVENT re-locked).
	case "CLOSED":
		// GO through a portal only treats CLOSED and LOCKED as shut (doGoPortal), so
		// the doors' own Ephemeral squeeze script must too, or they'd squeeze under
		// doors standing open.
		if ref == -1 && sc.activeVerb == "GO" && sc.ItemDef != nil && isPortal(sc.ItemDef.Type) {
			return state == "CLOSED" || state == "LOCKED"
		}
		return state == "CLOSED" || state == "LOCKED" || state == "UNLOCKED" || state == ""
	case "LOCKED":
		return state == "LOCKED"
	case "UNLOCKED":
		return state == "UNLOCKED" || state == "OPEN" || state == "CLOSED" || state == ""
	case "WORN":
		return state == "WORN"
	case "WIELDED":
		return state == "WIELDED"
	}
	return false
}

// getVar retrieves a variable value for the player or current item.
func (sc *ScriptContext) getVar(name string) int {
	if strings.HasPrefix(name, "DUMMY") {
		idx, err := strconv.Atoi(name[5:])
		if err != nil {
			return 0
		}
		if sc.DummyVars != nil {
			return sc.DummyVars[idx]
		}
		return 0
	}
	if strings.HasPrefix(name, "INTNUM") {
		idx, err := strconv.Atoi(name[6:])
		if err != nil {
			return 0
		}
		if sc.Player.IntNums == nil {
			return 0
		}
		return sc.Player.IntNums[idx]
	}
	if strings.HasPrefix(name, "ITEMBIT") {
		idx, err := strconv.Atoi(name[7:])
		if err != nil || sc.ItemRef == nil {
			return 0
		}
		if sc.ItemRef.ItemBits&(1<<idx) != 0 {
			return 1
		}
		return 0
	}
	if strings.HasPrefix(name, "ITEMVAL") {
		idx, err := strconv.Atoi(name[7:])
		if err != nil || sc.ItemRef == nil {
			return 0
		}
		switch idx {
		case 1:
			return sc.ItemRef.Val1
		case 2:
			return sc.ItemRef.Val2
		case 3:
			return sc.ItemRef.Val3
		case 4:
			return sc.ItemRef.Val4
		case 5:
			return sc.ItemRef.Val5
		}
		return 0
	}
	// ITEMCRAFTEDVALUE is the current item's CraftedValue — the copper sell value
	// crafting and foraging stamp instead of Val1 (see InventoryItem.CraftedValue).
	// ITEMWORTH is the value SELL actually starts from (itemWorth: CraftedValue,
	// Val1, forage/shop value, weight; 0 if stamped CraftedValue < 0) — so a GM
	// buy-back script (e.g. a guild cabinet's IFPREVERB2 PUT) can price crafted,
	// foraged, searched-up and script-made items alike. Not original variables.
	if name == "ITEMCRAFTEDVALUE" {
		if sc.ItemRef == nil {
			return 0
		}
		return sc.ItemRef.CraftedValue
	}
	if name == "ITEMWORTH" {
		if sc.ItemRef == nil || sc.Engine == nil {
			return 0
		}
		ir := sc.ItemRef
		return sc.Engine.itemWorth(sc.Engine.items[ir.Archetype], ir.Adj3, ir.Val1, ir.Val2, ir.CraftedValue)
	}
	if strings.HasPrefix(name, "ITEMADJ") {
		idx, err := strconv.Atoi(name[7:])
		if err != nil || sc.ItemRef == nil {
			return 0
		}
		switch idx {
		case 1:
			return sc.ItemRef.Adj1
		case 2:
			return sc.ItemRef.Adj2
		case 3:
			return sc.ItemRef.Adj3
		}
		return 0
	}
	// ITEMPARAM1-3 read the current item archetype's PARAMETER1-3 fields (an
	// ore's metal, a weapon's skill requirement, etc. — see GMSCRIPT.DOC). Not an
	// original variable; added so GM scripts can inspect them. Read-only: the
	// parameters live on the shared item definition, not the instance.
	if strings.HasPrefix(name, "ITEMPARAM") {
		if sc.ItemDef == nil {
			return 0
		}
		switch name[9:] {
		case "1":
			return sc.ItemDef.Parameter1
		case "2":
			return sc.ItemDef.Parameter2
		case "3":
			return sc.ItemDef.Parameter3
		}
		return 0
	}
	// ITEMFLAG<name> checks whether the current item's archetype (sc.ItemDef) carries
	// a given static Flag from its .SCR definition — e.g. "IFVAR ITEMFLAGDYE = 1" is
	// true for any dye reagent (the DYE flag), "IFVAR ITEMFLAGSKIN = 1" for any pelt/
	// hide (the SKIN flag). Unlike ITEMBIT#, this reads the archetype's fixed Flags
	// list, not a per-instance runtime bit. Most useful inside a container's own
	// IFPREVERB2 PUT -1 script (see runPutIntoTargetScripts in containers.go), where
	// sc.ItemDef is already the definition of whatever item is currently being put in
	// — e.g. a cabinet script routing dye reagents one way and skins another instead
	// of hard-coding every possible archetype number.
	if strings.HasPrefix(name, "ITEMFLAG") {
		flagName := name[8:]
		if flagName == "" || sc.ItemDef == nil {
			return 0
		}
		if containsFlag(sc.ItemDef.Flags, flagName) {
			return 1
		}
		return 0
	}
	// SKILL variables — stored in player Skills map
	if strings.HasPrefix(name, "SKILL") {
		idx, err := strconv.Atoi(name[5:])
		if err != nil {
			return 0
		}
		if sc.Player.Skills == nil {
			return 0
		}
		return sc.Player.Skills[idx]
	}
	// EXIT variables
	if strings.HasPrefix(name, "EXIT") {
		dir := name[4:] // e.g., EXITN -> N, EXITS -> S
		if sc.Room != nil {
			if dest, ok := sc.Room.Exits[dir]; ok {
				return dest
			}
		}
		return 0
	}
	// FLAG variables
	if strings.HasPrefix(name, "FLAG") {
		idx, err := strconv.Atoi(name[4:])
		if err != nil {
			return 0
		}
		sc.Player.syncRoomFlags()
		switch idx {
		case 1:
			return sc.Player.Flag1
		case 2:
			return sc.Player.Flag2
		case 3:
			return sc.Player.Flag3
		case 4:
			return sc.Player.Flag4
		}
		return 0
	}

	if strings.HasPrefix(name, "PVAL") {
		idx, err := strconv.Atoi(name[4:])
		if err != nil {
			return 0
		}
		if sc.Engine.PVals != nil {
			return sc.Engine.PVals[idx]
		}
		return 0
	}

	// ROLLSTR/ROLLAGI/ROLLQUI/ROLLCON/ROLLPER/ROLLWIL/ROLLEMP — a preview reroll of
	// the player's seven core stats, deterministically derived from the current
	// item's ItemVal1 (a seed) and the player's race. Used by the reroll charm
	// (modern_fixes.scr) so RUB can show a new preview and EXAMINE can redisplay the
	// same preview later, without persisting all seven stats on the item — only the
	// seed. 0 if there's no current item or no seed rolled yet (ItemVal1 == 0).
	switch name {
	case "ROLLSTR", "ROLLAGI", "ROLLQUI", "ROLLCON", "ROLLPER", "ROLLWIL", "ROLLEMP":
		if sc.ItemRef == nil || sc.ItemRef.Val1 == 0 {
			return 0
		}
		str, agi, qui, con, per, wil, emp := RollStatsSeeded(int64(sc.ItemRef.Val1), sc.Player.Race)
		switch name {
		case "ROLLSTR":
			return str
		case "ROLLAGI":
			return agi
		case "ROLLQUI":
			return qui
		case "ROLLCON":
			return con
		case "ROLLPER":
			return per
		case "ROLLWIL":
			return wil
		case "ROLLEMP":
			return emp
		}
	}

	switch name {
	// Player level/race
	case "LEV":
		return sc.Player.Level
	case "RAC":
		return sc.Player.Race
	case "MISTFORM":
		if sc.Player.MistForm {
			return 1
		}
		return 0
	// Player stats
	case "STR", "STRT":
		return sc.Player.Strength
	case "AGI", "AGIT":
		return sc.Player.Agility
	case "CON", "CONT":
		return sc.Player.Constitution
	case "QUI", "QUIT":
		return sc.Player.Quickness
	case "WIL", "WILT":
		return sc.Player.Willpower
	case "PER", "PERT":
		return sc.Player.Perception
	case "EMP", "EMPT":
		return sc.Player.Empathy
	// Player resources
	case "BODYPOINTS":
		return sc.Player.BodyPoints
	case "MAXBODY":
		return sc.Player.MaxBodyPoints
	case "FATPOINTS":
		return sc.Player.Fatigue
	case "MAXFAT":
		return sc.Player.MaxFatigue
	case "MANAPOINTS":
		return sc.Player.Mana
	case "MAXMANA":
		return sc.Player.MaxMana
	case "PSIPOINTS":
		return sc.Player.Psi
	case "MAXPSI":
		return sc.Player.MaxPsi
	// Player state
	case "DEAD":
		// Inside a monster's own SCRIPTMACRO-attached script (RunMonsterPreverbScript
		// sets MonsterInst), DEAD means "is THIS monster dead" per GMSCRIPT.DOC's
		// monster-scripting section — e.g. the sheep's IFPREVERB GET wool-clipping
		// script (MONSTERS.SCR MNUMBER 200 SCRIPTMACRO 99) checks DEAD to tell a
		// live sheep from a corpse. Falls back to the player's own Dead outside
		// that context, matching the general player-variable table.
		if sc.MonsterInst != nil {
			if !sc.MonsterInst.Alive {
				return 1
			}
			return 0
		}
		if sc.Player.Dead {
			return 1
		}
		return 0
	case "FLYING":
		if sc.Player.Position == 4 {
			return 1
		}
		return 0
	case "KNEELING":
		if sc.Player.Position == 3 {
			return 1
		}
		return 0
	case "LAYING":
		if sc.Player.Position == 2 {
			return 1
		}
		return 0
	case "SITTING":
		if sc.Player.Position == 1 {
			return 1
		}
		return 0
	case "STANDING":
		if sc.Player.Position == 0 {
			return 1
		}
		return 0
	case "HIDDEN":
		if sc.Player.Hidden {
			return 1
		}
		return 0
	// Organization
	case "ORG":
		// Returns primary org for non-equality comparisons (range checks etc.).
		// Equality/inequality is handled directly in evalIfVar before getVar is called.
		return sc.Player.Organization
	case "ORGRANK":
		// Return rank for the org last evaluated in an IFVAR ORG check.
		if sc.lastOrgChecked != 0 {
			return sc.Player.RankIn(sc.lastOrgChecked)
		}
		return sc.Player.OrgRank
	case "ALIGN":
		return sc.Player.Alignment
	case "POINTS":
		return sc.Player.BuildPoints
	// Wielded
	case "WIELDED":
		// GMSCRIPT.DOC: the archetype number of the item in the primary hand,
		// or 0 if nothing is wielded (e.g. IFVAR WIELDED = 766 for the eldritch hammer).
		if sc.Player.Wielded != nil {
			return sc.Player.Wielded.Archetype
		}
		return 0
	case "ARCHNUM":
		if sc.ItemRef != nil {
			return sc.ItemRef.Archetype
		}
		if sc.Player.Wielded != nil {
			return sc.Player.Wielded.Archetype
		}
		return 0
	// Room info
	case "RNUM":
		return sc.Player.RoomNumber
	case "OUTDOOR":
		if sc.Room != nil && isOutdoorTerrain(sc.Room.Terrain) {
			return 1
		}
		return 0
	case "PLRSINROOM":
		roomNum := sc.Player.RoomNumber
		if sc.Room != nil {
			roomNum = sc.Room.Number
		}
		if sc.Engine.sessions != nil {
			count := 0
			for _, p := range sc.Engine.sessions.OnlinePlayers() {
				if p.RoomNumber == roomNum {
					count++
				}
			}
			return count
		}
		return 1
	case "INCOMBAT":
		// 1 while the player is fighting: a living monster in their room has them
		// as its target, or they have a living monster here as theirs. Lets item
		// and room scripts refuse an action mid-fight (e.g. the Havarth
		// surveyor's instrument).
		if sc.Engine.monsterMgr == nil {
			return 0
		}
		for _, inst := range sc.Engine.monsterMgr.MonstersInRoom(sc.Player.RoomNumber) {
			if strings.EqualFold(inst.Target, sc.Player.FirstName) {
				return 1
			}
			if ct := sc.Player.CombatTarget; ct != nil && ct.IsMonster && ct.MonsterID == inst.ID {
				return 1
			}
		}
		return 0
	case "MONINROOM":
		roomNum := sc.Player.RoomNumber
		if sc.Room != nil {
			roomNum = sc.Room.Number
		}
		if sc.Engine.monsterMgr != nil {
			return len(sc.Engine.monsterMgr.MonstersInRoom(roomNum))
		}
		return 0
	// Time
	case "TIM":
		return GameHour()
	case "DAY":
		if IsDay() {
			return 1
		}
		return 0
	case "NIGHT":
		if IsNight() {
			return 1
		}
		return 0
	case "DATE": // day of month (GMSCRIPT.DOC); 1-7 during the Feast, when MONTH is 13
		return GameDayOfMonth()
	case "MONTH":
		return GameMonth()
	case "YEAR":
		return GameYear()
	// Weather
	case "WEA":
		if sc.Engine.RegionWeather != nil {
			region := 0
			if sc.Room != nil {
				region = sc.Room.Region
			} else if sc.Player != nil {
				if r := sc.Engine.rooms[sc.Player.RoomNumber]; r != nil {
					region = r.Region
				}
			}
			return sc.Engine.RegionWeather[region]
		}
		return 0
	// Gender
	case "GEN", "GENT":
		return sc.Player.Gender
	// Physical attributes
	case "HEI":
		return sc.Player.Height
	case "HEIT":
		return sc.Player.HeightTrue
	case "WEI":
		return sc.Player.Weight
	case "WEIT":
		return sc.Player.WeightTrue
	case "AGE":
		return sc.Player.Age
	case "AGET":
		return sc.Player.AgeTrue
	// Form states
	case "WOLFFORM":
		if sc.Player.WolfForm {
			return 1
		}
		return 0
	case "SLIMEFORM":
		if sc.Player.SlimeForm {
			return 1
		}
		return 0
	case "OTHERFORM":
		if sc.Player.WolfForm || sc.Player.SlimeForm || (sc.Player.Race == 8 && sc.Player.Hidden) {
			return 1
		}
		return 0
	case "UNDEAD":
		if sc.Player.IsUndead() {
			return 1
		}
		return 0
	case "POISONED": // read-only: lets a drink cure only what ails you (FEASTITEMS.SCR)
		if sc.Player.Poisoned {
			return 1
		}
		return 0
	case "DISEASED":
		if sc.Player.Diseased {
			return 1
		}
		return 0
	case "DISGUISED":
		if sc.Player.Disguised {
			return 1
		}
		return 0
	case "SLEEPING":
		// Same monster-context override as DEAD above — the sheep script's
		// guaranteed-clip "sneak up on the sleeping sheep" branch checks this.
		if sc.MonsterInst != nil {
			if sc.MonsterInst.Sleeping {
				return 1
			}
			return 0
		}
		if sc.Player.Sleeping {
			return 1
		}
		return 0
	case "SUBMITTING":
		if sc.Player.Submitting {
			return 1
		}
		return 0
	case "ROUNDTIME":
		if sc.Player.RoundTimeExpiry.After(time.Now()) {
			return sc.Player.RoundTime
		}
		return 0
	case "SPELLNUM":
		return sc.Player.PreparedSpell
	case "POSITION":
		return sc.Player.Position
	// Wealth
	case "WEALTH":
		return sc.Player.Gold*100 + sc.Player.Silver*10 + sc.Player.Copper
	// Room
	case "WILDERNESS":
		if sc.Room != nil {
			switch sc.Room.Terrain {
			case "FOREST", "MOUNTAIN", "PLAIN", "SWAMP", "JUNGLE", "WASTE":
				return 1
			}
		}
		return 0
	case "ASTRAL":
		if sc.Room != nil && sc.Room.Terrain == "ASTRAL" {
			return 1
		}
		return 0
	case "TERRAIN":
		if sc.Room != nil {
			// Return a stable hash for terrain comparisons
			terrainMap := map[string]int{
				"INDOOR_FLOOR": 1, "INDOOR_GROUND": 2, "CAVE": 3, "DEEPCAVE": 4,
				"FOREST": 5, "MOUNTAIN": 6, "PLAIN": 7, "SWAMP": 8, "JUNGLE": 9,
				"WASTE": 10, "OUTDOOR_OTHER": 11, "OUTDOOR_FLOOR": 12, "AERIAL": 13,
				"ASTRAL": 14, "UNDERSEA": 15,
			}
			return terrainMap[sc.Room.Terrain]
		}
		return 0
	case "REGION":
		if sc.Room != nil {
			return sc.Room.Region
		}
		return 0
	case "MOVEABLE":
		if sc.Player.Position == 0 && !sc.Player.IsImmobilized() && !sc.Player.Stunned {
			return 1
		}
		return 0
	case "DEPARTROOM":
		// GMSCRIPT.DOC: "the last room the character departed" — from, as the
		// depart rooms use it (EDDIE/DEEP1/ASTRAL: their corpse vanishes there).
		return sc.Player.LastDepartRoom
	case "WEALTH1", "WEALTH2", "WEALTH3", "WEALTH4", "WEALTH5", "WEALTH6", "WEALTH7", "WEALTH8", "WEALTH9":
		// GMSCRIPT.DOC: "WEALTH1..WEALTH9 — the amount of wealth they have of a
		// particular type" — money type n, i.e. MONEYDEF n (currency.go). Plain
		// WEALTH above is the base gold/silver/copper value in copper.
		return sc.Player.Currencies[int(name[6]-'0')]
	case "OBJWEIGHT":
		if sc.ItemDef != nil {
			w := sc.ItemDef.Weight
			// For containers, include the weight of everything placed inside — e.g. a
			// stream's OBJWEIGHT should grow as boulders are PUT into it so scripts can
			// track dam progress. Static def.Weight alone never changes.
			if sc.Room != nil && sc.ItemRef != nil && sc.ItemRef.Ref >= 0 && isContainerDef(sc.ItemDef) {
				w += sc.Engine.roomContainerContentsWeight(sc.Room, sc.ItemRef.Ref)
			}
			return w
		}
		return 0
	case "PLAYERNUM":
		return sc.Engine.playerNum(sc.Player)
	case "WARRANT":
		return sc.Player.Warrant
	case "GFLAG1":
		return sc.Player.IntNums[901]
	case "GFLAG2":
		return sc.Player.IntNums[902]
	case "GFLAG3":
		return sc.Player.IntNums[903]
	case "GFLAG4":
		return sc.Player.IntNums[904]
	case "NUMPLRS":
		if sc.Engine.sessions != nil {
			return len(sc.Engine.sessions.OnlinePlayers())
		}
		return 0
	case "ARENADEATH":
		return sc.Player.IntNums[905]
	}
	// Check named global variables (DANWATER, TECHSWITCH, etc.)
	if sc.Engine.namedVarNames[name] {
		return sc.Engine.getNamedVar(name)
	}
	return 0
}

// setVar sets a variable value on the player or current item.
func (sc *ScriptContext) setVar(name string, val int) {
	if strings.HasPrefix(name, "DUMMY") {
		idx, _ := strconv.Atoi(name[5:])
		if sc.DummyVars == nil {
			sc.DummyVars = make(map[int]int)
		}
		sc.DummyVars[idx] = val
		return
	}
	if strings.HasPrefix(name, "INTNUM") {
		idx, err := strconv.Atoi(name[6:])
		if err != nil {
			return
		}
		if sc.Player.IntNums == nil {
			sc.Player.IntNums = make(map[int]int)
		}
		sc.Player.IntNums[idx] = val
		sc.NeedsSave = true
		return
	}
	if strings.HasPrefix(name, "ITEMBIT") {
		idx, err := strconv.Atoi(name[7:])
		if err != nil || sc.ItemRef == nil {
			return
		}
		var carried *InventoryItem
		if sc.ItemRef.Ref == -1 {
			carried = sc.carriedScriptItem()
		}
		if val != 0 {
			sc.ItemRef.ItemBits |= 1 << idx
		} else {
			sc.ItemRef.ItemBits &^= 1 << idx
		}
		// For inventory/worn items (Ref=-1), write the change back to the player's
		// actual item so that SavePlayer persists it.
		if sc.ItemRef.Ref == -1 {
			sc.syncItemRefToPlayerItem(carried)
			sc.NeedsSave = true
			return
		}
		// ITEMBIT19 marks this room item as a durable container (see
		// persistent_containers.go) — register/drop it in MongoDB the moment
		// the bit is toggled, not just when its contents next change, so a
		// chest flagged persistent but still empty isn't forgotten on restart.
		// Synchronous, not "go" — a background write isn't guaranteed to finish
		// before the process exits.
		if idx == persistentContainerBit {
			if val != 0 {
				sc.Engine.savePersistentContainer(sc.Room.Number, sc.ItemRef.Ref, sc.Engine.roomContainerGet(sc.Room.Number, sc.ItemRef.Ref))
			} else {
				sc.Engine.deletePersistentContainer(sc.Room.Number, sc.ItemRef.Ref)
			}
		}
		itemCopy := *sc.ItemRef
		sc.Engine.notifyRoomChange(RoomChange{
			RoomNumber: sc.Room.Number, Type: "item_update",
			ItemRef: sc.ItemRef.Ref, Item: &itemCopy,
		})
		return
	}
	if strings.HasPrefix(name, "ITEMVAL") || name == "ITEMCRAFTEDVALUE" {
		if sc.ItemRef == nil {
			return
		}
		idx := 0 // ITEMCRAFTEDVALUE
		if name != "ITEMCRAFTEDVALUE" {
			var err error
			if idx, err = strconv.Atoi(name[7:]); err != nil {
				return
			}
		}
		var carried *InventoryItem
		if sc.ItemRef.Ref == -1 {
			carried = sc.carriedScriptItem()
		}
		switch idx {
		case 0:
			sc.ItemRef.CraftedValue = val
		case 1:
			sc.ItemRef.Val1 = val
		case 2:
			sc.ItemRef.Val2 = val
		case 3:
			sc.ItemRef.Val3 = val
		case 4:
			sc.ItemRef.Val4 = val
		case 5:
			sc.ItemRef.Val5 = val
		}
		// For inventory/worn items (Ref=-1), write the change back to the player's
		// actual item so that SavePlayer persists it.
		if sc.ItemRef.Ref == -1 {
			sc.syncItemRefToPlayerItem(carried)
			sc.NeedsSave = true
			return
		}
		itemCopy := *sc.ItemRef
		sc.Engine.notifyRoomChange(RoomChange{
			RoomNumber: sc.Room.Number, Type: "item_update",
			ItemRef: sc.ItemRef.Ref, Item: &itemCopy,
		})
		return
	}
	if strings.HasPrefix(name, "ITEMADJ") {
		idx, err := strconv.Atoi(name[7:])
		if err != nil || sc.ItemRef == nil {
			return
		}
		var carried *InventoryItem
		if sc.ItemRef.Ref == -1 {
			carried = sc.carriedScriptItem()
		}
		switch idx {
		case 1:
			sc.ItemRef.Adj1 = val
		case 2:
			sc.ItemRef.Adj2 = val
		case 3:
			sc.ItemRef.Adj3 = val
		}
		if sc.ItemRef.Ref == -1 {
			sc.syncItemRefToPlayerItem(carried)
			return
		}
		itemCopy2 := *sc.ItemRef
		sc.Engine.notifyRoomChange(RoomChange{
			RoomNumber: sc.Room.Number, Type: "item_update",
			ItemRef: sc.ItemRef.Ref, Item: &itemCopy2,
		})
		return
	}
	if strings.HasPrefix(name, "FLAG") {
		idx, _ := strconv.Atoi(name[4:])
		sc.Player.syncRoomFlags()
		switch idx {
		case 1:
			sc.Player.Flag1 = val
		case 2:
			sc.Player.Flag2 = val
		case 3:
			sc.Player.Flag3 = val
		case 4:
			sc.Player.Flag4 = val
		}
		sc.NeedsSave = true
		return
	}
	if strings.HasPrefix(name, "PVAL") {
		idx, _ := strconv.Atoi(name[4:])
		if sc.Engine.PVals == nil {
			sc.Engine.PVals = make(map[int]int)
		}
		sc.Engine.PVals[idx] = val
		sc.Engine.savePVals()
		return
	}
	switch name {
	case "ORG":
		if val == 0 && sc.lastOrgChecked != 0 {
			sc.Player.RemoveOrg(sc.lastOrgChecked)
		} else if val != 0 {
			rank := sc.Player.RankIn(val)
			if rank == 0 {
				rank = 1
			}
			sc.Player.AddOrg(val, rank)
		}
	case "ORGRANK":
		if sc.lastOrgChecked != 0 {
			sc.Player.AddOrg(sc.lastOrgChecked, val)
		} else {
			sc.Player.OrgRank = val
		}
	case "DEAD":
		// EQUAL DEAD 1 kills, as KILL PLAYER does: MACRO 88's Sorcerous
		// Summons backlash ("You keel over, dead."), and the "EQUAL DEAD 1 /
		// SPELL 352" rise-as-undead idiom (ITEM2.SCR item 315, PATOFF.SCR).
		// EQUAL DEAD 0 brings a dead player back: Kreebonker's resurrection
		// machine (KREE.SCR MACRO 58), Pat's robot collar (CEVENTS.SCR MACRO
		// 88). A monster's own DEAD is read-only.
		if sc.MonsterInst != nil {
			return
		}
		if val != 0 && !sc.Player.Dead {
			scriptKillPlayer(sc.Player)
			sc.KillPlayer = true
		} else if val == 0 && sc.Player.Dead {
			scriptRevivePlayer(sc.Player)
		}
		sc.NeedsSave = true
	case "WARRANT": // the codex's crime classes, 0-9 (law.go)
		sc.Player.Warrant = min(max(val, 0), maxWarrantLevel)
		sc.NeedsSave = true
	case "ALIGN":
		sc.Player.Alignment = val
	case "BODYPOINTS":
		sc.Player.BodyPoints = val
	case "MANAPOINTS":
		sc.Player.Mana = val
	case "PSIPOINTS":
		sc.Player.Psi = val
	case "FATPOINTS":
		sc.Player.Fatigue = val
	case "ROUNDTIME":
		sc.Player.RoundTime = val
		if val > 0 {
			sc.Player.RoundTimeExpiry = time.Now().Add(time.Duration(val) * time.Second)
			sc.RoundTimeSet = val
			sc.NeedsSave = true
		}
	case "WEALTH":
		// WEALTH is in copper units — split into gold/silver/copper
		sc.Player.Gold = val / 100
		sc.Player.Silver = (val % 100) / 10
		sc.Player.Copper = val % 10
		sc.NeedsSave = true
	case "WEALTH1", "WEALTH2", "WEALTH3", "WEALTH4", "WEALTH5", "WEALTH6", "WEALTH7", "WEALTH8", "WEALTH9":
		// Money type n (currency.go) — see getVar.
		if sc.Player.Currencies == nil {
			sc.Player.Currencies = map[int]int{}
		}
		sc.Player.Currencies[int(name[6]-'0')] = max(val, 0)
		sc.NeedsSave = true
	default:
		// Check named global variables (DANWATER, TECHSWITCH, etc.)
		if sc.Engine.namedVarNames[name] {
			// Skip unchanged writes: Room X re-sets some globals to the
			// same value on its 3-second pass, and each write publishes.
			if !sc.Engine.setNamedVar(name, val) {
				return
			}
			// Publish to event monitor and hub for cross-machine sync
			sc.Engine.Events.Publish("world", fmt.Sprintf("Variable %s = %d", name, val))
			if sc.Engine.onRoomChange != nil {
				sc.Engine.onRoomChange(RoomChange{
					Type: "named_var", NewState: fmt.Sprintf("%s=%d", name, val),
				})
			}
		}
	}
}

// resolveNumericArg resolves a script argument that can be a literal number
// or any variable reference (ITEMVAL2, CARRIAGEROOM, DUMMY1, etc.).
func (sc *ScriptContext) resolveNumericArg(arg string) int {
	upper := strings.ToUpper(arg)
	val, err := strconv.Atoi(arg)
	if err != nil {
		return sc.getVar(upper)
	}
	return val
}

// resolveScriptArg resolves an argument that may be a literal integer or any
// named variable (DUMMY1, FLAG2, DANBET, ITEMVAL1, PVAL10, etc.).
func (sc *ScriptContext) resolveScriptArg(arg string) int {
	val, err := strconv.Atoi(arg)
	if err == nil {
		return val
	}
	return sc.getVar(strings.ToUpper(arg))
}

// expandScriptText replaces script placeholders in text.
// evalIfCarry checks if player carries an item with matching archetype (and optional adj).
func (sc *ScriptContext) evalIfCarry(args []string) bool {
	if len(args) < 1 {
		return false
	}
	adj := -1
	if len(args) >= 2 {
		adj = sc.resolveNumericArg(args[1])
	}
	// IFCARRY WIELDED <adj> is a special form referring to the player's currently
	// wielded weapon rather than a search by archetype number (WIELDED isn't a
	// literal archetype ID). Match it against the wielded item and expose it as
	// the "current item" so nested ITEMADJ1/ITEMADJ2/etc. checks resolve correctly.
	if strings.EqualFold(args[0], "WIELDED") {
		w := sc.Player.Wielded
		if w == nil || (adj >= 0 && w.Adj1 != adj) {
			return false
		}
		sc.ItemRef = &gameworld.RoomItem{
			Ref:          -1,
			Archetype:    w.Archetype,
			Adj1:         w.Adj1,
			Adj2:         w.Adj2,
			Adj3:         w.Adj3,
			Val1:         w.Val1,
			Val2:         w.Val2,
			Val3:         w.Val3,
			Val4:         w.Val4,
			Val5:         w.Val5,
			CraftedValue: w.CraftedValue,
			ItemBits:     w.ItemBits,
			State:        w.State,
		}
		return true
	}
	// Archetype arg may be a literal number or a named variable (e.g. IFCARRY INTNUM83
	// INTNUM84, used to check for whatever quest item a prior CALL/RANDOM chose).
	archetype := sc.resolveNumericArg(args[0])
	// Per GMSCRIPT.DOC, IFCARRY matches anything "in the current player's inventory" —
	// in the original engine that included worn items. This engine splits worn gear into
	// its own Player.Worn slice (see doWear), so both must be searched or IFCARRY wrongly
	// reports false for a worn item (e.g. a ring checked for guild-passage access).
	for _, inv := range [][]InventoryItem{sc.Player.Inventory, sc.Player.Worn} {
		for _, ii := range inv {
			if ii.Archetype == archetype {
				// Check all three adjective slots, not just Adj1 — store-bought "variety"
				// items (e.g. STOREITEM's adjective) are placed in Adj3, not Adj1 (see
				// doBuy), and crafted/found items vary in which slot holds a given adj.
				if adj < 0 || ii.Adj1 == adj || ii.Adj2 == adj || ii.Adj3 == adj {
					// Per GMSCRIPT.DOC: "If it is found, the current item is set to the
					// first such item located." Needed for a following REMOVEITEM -1,
					// %a, or ITEMADJ*/ITEMVAL* to act on the matched item.
					sc.ItemRef = &gameworld.RoomItem{
						Ref: -1, Archetype: ii.Archetype,
						Adj1: ii.Adj1, Adj2: ii.Adj2, Adj3: ii.Adj3,
						Val1: ii.Val1, Val2: ii.Val2, Val3: ii.Val3, Val4: ii.Val4, Val5: ii.Val5, CraftedValue: ii.CraftedValue,
						ItemBits: ii.ItemBits,
						State:    ii.State,
					}
					if sc.Engine != nil {
						sc.ItemDef = sc.Engine.items[ii.Archetype]
					}
					return true
				}
			}
		}
	}
	return false
}

// doCallMacro handles CALL N as an inline, subroutine-style action: it runs macro N's
// script blocks immediately within the current ScriptContext, then execution continues
// with whatever follows the CALL in the calling script. This is distinct from a room/
// item's top-level CALL N (or a monster's SCRIPTMACRO N), which are resolved once at
// parse time into that room/item/monster's own Scripts (see resolveRoomMacroCalls etc.)
// rather than invoked live mid-script.
func (sc *ScriptContext) doCallMacro(args []string) {
	if len(args) < 1 || sc.Engine == nil {
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	for _, block := range sc.Engine.macros[id] {
		if block.Type == "ACTION" {
			for _, action := range block.Actions {
				sc.execAction(action)
			}
		} else {
			sc.execBlock(block)
		}
	}
}

// doRoomCopy copies the exits and description from a template room into sc.Room.
// Used by CEVENT geyser scripts to toggle which exits are open (ROOMCOPY <template>).
func (sc *ScriptContext) doRoomCopy(args []string) {
	if len(args) == 0 || sc.Room == nil || sc.Engine == nil {
		return
	}
	templateNum := sc.resolveNumericArg(args[0])
	if templateNum <= 0 {
		return
	}
	template := sc.Engine.rooms[templateNum]
	if template == nil {
		return
	}
	newExits := make(map[string]int, len(template.Exits))
	for dir, dest := range template.Exits {
		newExits[dir] = dest
	}
	sc.Room.Exits = newExits
	sc.Room.Description = template.Description
}

// doAffect switches script context to a different room.
func (sc *ScriptContext) doAffect(args []string) {
	if len(args) == 0 {
		return
	}
	roomNum := sc.resolveNumericArg(args[0])
	if roomNum > 0 {
		if room := sc.Engine.rooms[roomNum]; room != nil {
			if sc.OrigRoom == nil {
				sc.OrigRoom = sc.Room
			}
			sc.Room = room
		}
	}
}

// doRandom sets a variable to a random value.
// Syntax: RANDOM <var> <min> <max> [base]
// Produces a uniformly random integer in [min, max] inclusive, plus an optional
// base offset added to the result. The 4th arg is NOT a PRNG seed — scripts use
// it to shift the roll into an absolute range, e.g. EVILFAYD.SCR's
// "RANDOM ICDUMMY2 1 24 1069" picks a Fayd-region room number in [1070, 1093]
// for AFFECT, and DNAB2.SCR's "RANDOM DUMMY1 1 15 14" (offset 15-29) is a
// flattened stand-in for the sibling branch's rand(1,15)+rand(1,14) sum. It may
// itself be a variable reference (e.g. "RANDOM hurtme 1 30 ifailed"), so it's
// resolved the same way other numeric args are.
func (sc *ScriptContext) doRandom(args []string) {
	if len(args) < 3 {
		return
	}
	varName := strings.ToUpper(args[0])
	min, err := strconv.Atoi(args[1])
	if err != nil {
		return
	}
	max, err := strconv.Atoi(args[2])
	if err != nil || max < min {
		return
	}
	base := 0
	if len(args) >= 4 {
		base = sc.resolveNumericArg(args[3])
	}
	sc.setVar(varName, base+min+rand.Intn(max-min+1))
}

// doSkillCheck performs a skill-based check and stores the result in a variable.
// Syntax: SKILLCHECK <skillID> <modifier> <resultVar>
// Stores a positive value on success, negative on failure.
func (sc *ScriptContext) doSkillCheck(args []string) {
	if len(args) < 3 {
		return
	}
	skillID, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	modifier, _ := strconv.Atoi(args[1])
	resultVar := strings.ToUpper(args[2])

	skillLevel := 0
	if sc.Player.Skills != nil {
		skillLevel = sc.Player.Skills[skillID]
	}

	// Base 50% success; each skill rank adds 5%; modifier subtracts from target.
	// Clamped to [5%, 95%] so there is always some uncertainty.
	target := 50 + skillLevel*5 - modifier + unemoteSkillBonus(sc.Player)
	if target > 95 {
		target = 95
	} else if target < 5 {
		target = 5
	}
	roll := rand.Intn(100) + 1
	sc.setVar(resultVar, target-roll) // positive = success (roll under target)
}

// doDamagePlr handles DAMAGEPLR [type] <amount> [text...]: the script's text,
// then a direct hit on the player (scriptDamageHit).
func (sc *ScriptContext) doDamagePlr(args []string) {
	dtype, amount, text, ok := sc.parseScriptDamage(args)
	if !ok {
		return
	}
	if text != "" {
		sc.Messages = append(sc.Messages, sc.expandScriptText(text))
	}
	sc.Messages = append(sc.Messages, scriptDamageHit(sc.Engine, sc.Player, dtype, amount)...)
	sc.NeedsSave = true
}

// scriptDamageTypes are the damage types DAMAGEPLR / DAMAGEALL name first.
var scriptDamageTypes = map[string]bool{
	"BODYONLY": true, "CRUSH": true, "SLASH": true, "PUNCTURE": true, "BURN": true,
	"HEAT": true, "FIRE": true, "COLD": true, "ELECTRIC": true, "POISON": true, "DISEASE": true,
}

// parseScriptDamage reads DAMAGEPLR / DAMAGEALL arguments: [type] <amount>
// [text...]. The amount may be a variable ("DAMAGEPLR CRUSH hurtme ...",
// "DAMAGEPLR CRUSH DUMMY1 ...").
func (sc *ScriptContext) parseScriptDamage(args []string) (dtype string, amount int, text string, ok bool) {
	if len(args) < 1 {
		return "", 0, "", false
	}
	idx := 0
	if t := strings.ToUpper(args[0]); scriptDamageTypes[t] {
		dtype, idx = t, 1
	}
	if idx >= len(args) {
		return "", 0, "", false
	}
	amount = sc.resolveNumericArg(args[idx])
	if idx+1 < len(args) {
		text = strings.Join(args[idx+1:], " ")
	}
	return dtype, amount, text, true
}

// scriptDamageHit applies script damage (DAMAGEPLR, DAMAGEALL) to a player as
// a direct hit and returns the lines the victim sees after the script's own
// text. The original showed it like any other hit: a climbing fall
// (AUTOUT.SCR, "DAMAGEPLR CRUSH 15 You make it about halfway, but then slip
// and tumble down!") was followed by " Feeble blow to head. [15 Damage]" in
// the original/csanburn/chandra.txt capture. So a typed hit lands on a body
// part, wounds it, disrupts a prepared spell, and follows the direct-hit rule
// (resolveDirectHitOutcome): exactly 0 body points knocks the player out,
// below 0 kills. The amount is what the script says: no armor or location
// scaling (the capture's 15 stayed 15). BODYONLY, POISON, DISEASE or no type
// is damage to body points alone (a temple's sanctity, "You feel deathly
// ill"), with no body part.
// Undead take it like anyone else; the dead take nothing.
func scriptDamageHit(e *GameEngine, p *Player, dtype string, amount int) []string {
	if p == nil || p.Dead || amount <= 0 {
		return nil
	}
	var msgs []string
	if wake := wakeFromSlumber(p); wake != "" {
		msgs = append(msgs, wake)
	}
	var wtype string
	switch dtype {
	case "CRUSH":
		wtype = "crush"
	case "SLASH":
		wtype = "slash"
	case "PUNCTURE":
		wtype = "puncture"
	case "BURN", "HEAT", "FIRE", "COLD", "ELECTRIC":
		wtype = "burn"
	}
	if wtype == "" { // BODYONLY, POISON, DISEASE, untyped
		p.BodyPoints -= amount
	} else {
		part, _ := rollBodyPart("HUMAN", 0)
		p.Wounds = applyWoundToList(p.Wounds, part, wtype, woundLevelFromDamage(amount, p.MaxBodyPoints), p.CanBleed())
		p.Bleeding = anyBleeding(p.Wounds)
		p.BodyPoints -= amount
		noun := dmgNounForType(wtype)
		switch wtype {
		case "crush":
			noun = "blow"
		case "puncture":
			noun = "puncture"
		}
		msgs = append(msgs, fmt.Sprintf(" %s %s to %s. [%d Damage]", damageSeverity(amount, p.MaxBodyPoints), noun, part, amount))
	}
	if m := interruptPreparedSpell(p); m != "" {
		msgs = append(msgs, m)
	}
	rawBP := p.BodyPoints
	if p.BodyPoints < 0 {
		p.BodyPoints = 0
	}
	if rawBP <= 0 && e != nil {
		const cause = "misfortune"
		outcome, _ := e.resolveDirectHitOutcome(p, rawBP, cause)
		slays := fmt.Sprintf(" %s slays %s.", cause, p.FirstName)
		for _, m := range outcome {
			if m != slays {
				msgs = append(msgs, m)
			}
		}
	}
	return msgs
}

// doDamageAll handles DAMAGEALL [type] <amount> <text...>: DAMAGEPLR for every
// living player in the script's current room (sc.Room, so an AFFECT before it
// aims it at another room), e.g. KARTHEM.SCR room 3404's falling rocks
// ("DAMAGEALL CRUSH 10 %n is struck!"). Each victim takes the damage and sees
// the text with %n etc. filled in for themselves. Like DAMAGEPLR, body points
// stop at 0.
func (sc *ScriptContext) doDamageAll(args []string) {
	if sc.Engine == nil {
		return
	}
	dtype, amount, text, ok := sc.parseScriptDamage(args)
	if !ok {
		return
	}
	roomNum := sc.Player.RoomNumber
	if sc.Room != nil {
		roomNum = sc.Room.Number
	}
	hit := func(victim *Player) []string {
		var msgs []string
		if text != "" {
			vsc := *sc
			vsc.Player = victim
			msgs = append(msgs, vsc.expandScriptText(text))
		}
		return append(msgs, scriptDamageHit(sc.Engine, victim, dtype, amount)...)
	}
	actorHit := false
	if sc.Engine.sessions != nil {
		for _, p := range sc.Engine.sessions.OnlinePlayers() {
			if p.RoomNumber != roomNum || p.Dead {
				continue
			}
			if p == sc.Player || p.FirstName == sc.Player.FirstName {
				actorHit = true
				continue
			}
			msgs := hit(p)
			sc.Engine.SavePlayer(context.Background(), p)
			if len(msgs) > 0 && sc.Engine.sendToPlayer != nil {
				sc.Engine.sendToPlayer(p.FirstName, msgs)
			}
		}
	}
	// The player running the script is hit through sc so the change is saved
	// and the text arrives with the rest of their command output. Covers the
	// session list being unavailable, too.
	if (actorHit || sc.Player.RoomNumber == roomNum) && !sc.Player.Dead {
		sc.Messages = append(sc.Messages, hit(sc.Player)...)
		sc.NeedsSave = true
	}
}

// doAward handles AWARD <id> <xp> — a one-time experience award (e.g. DEEP1.SCR room
// 1772's IFENTRY: "AWARD 57 2500" on first entering the natural bridge). <id> is a
// globally unique award identifier (not an INTNUM/FLAG variable — see AwardFlags on
// Player) that gates the grant to once ever per player, no matter how many times the
// triggering room/event is re-entered. The same id is reused across seasonal or
// indoor/outdoor script variants of the same physical place/event (e.g. AWARD 13 10000
// appears identically in AUTOUT/OUTDOOR/SPRIOUT/SUMOUT/WINOUT.SCR, and AWARD 4 100 in
// both FAYDINDR.SCR and NEWBIE.SCR's Adventurers' Guild), so completing it once through
// any variant correctly prevents re-earning it through another.
func (sc *ScriptContext) doAward(args []string) {
	if len(args) < 2 {
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	amount := sc.resolveScriptArg(args[1])
	if sc.Player.AwardFlags == nil {
		sc.Player.AwardFlags = make(map[int]bool)
	}
	if sc.Player.AwardFlags[id] {
		return
	}
	sc.Player.AwardFlags[id] = true
	sc.Player.Experience += amount
	sc.Messages = append(sc.Messages, fmt.Sprintf("You have been awarded %d experience points.", amount))
}

// doAddExp handles ADDEXP <amount>: experience that can be given again and
// again, unlike AWARD, which pays each award number only once per character.
// The amount may be a variable (FEASTITEMS.SCR's aelfen pays 25 x LEV each time
// it is found). Level-ups are applied and announced as for any other XP.
func (sc *ScriptContext) doAddExp(args []string) {
	if len(args) < 1 || sc.Player == nil || sc.Player.FirstName == "" {
		return
	}
	amount := sc.resolveScriptArg(args[0])
	if amount <= 0 {
		return
	}
	sc.Player.Experience += amount
	sc.Messages = append(sc.Messages, fmt.Sprintf("You have been awarded %d experience points.", amount))
	if sc.Engine != nil {
		sc.Messages = append(sc.Messages, sc.Engine.applyXPChange(sc.Player)...)
	}
	sc.NeedsSave = true
}

// doItemCvt stores an item's full name, article included, in a string variable:
// ITEMCVT <digit> <archetype> [adj1] [adj2] [adj3]. Each may be a number or a
// variable, so a script can name things it has only recorded as numbers, e.g.
// the decorations hung on the feast tree (FEASTITEMS.SCR): "a red christmas
// ornament". An unknown archetype stores an empty string.
func (sc *ScriptContext) doItemCvt(args []string) {
	if len(args) < 2 {
		return
	}
	digit, err := strconv.Atoi(args[0])
	if err != nil || digit < 0 || digit > 9 {
		return
	}
	if sc.StrVars == nil {
		sc.StrVars = make(map[int]string)
	}
	var adj [3]int
	for i := 0; i < 3 && i+2 < len(args); i++ {
		adj[i] = sc.resolveScriptArg(args[i+2])
	}
	name := ""
	if def := sc.Engine.items[sc.resolveScriptArg(args[1])]; def != nil {
		name = sc.Engine.formatItemName(def, adj[0], adj[1], adj[2], "")
	}
	sc.StrVars[digit] = name
}

// doStrCvt converts a variable to a string for %0-%9 substitution.
func (sc *ScriptContext) doStrCvt(args []string) {
	if len(args) < 2 {
		return
	}
	digit, err := strconv.Atoi(args[0])
	if err != nil || digit < 0 || digit > 9 {
		return
	}
	varName := strings.ToUpper(args[1])
	val := sc.getVar(varName)
	if sc.StrVars == nil {
		sc.StrVars = make(map[int]string)
	}
	sc.StrVars[digit] = strconv.Itoa(val)
}

// doAdjCvt stores an adjective's text in a string variable: ADJCVT <digit> <adj>,
// where <adj> is an adjective number or any numeric variable holding one (e.g.
// ITEMADJ3, ITEMVAL4, DUMMY1). "ADJCVT 0 ITEMADJ1" then "ECHO PLAYER It is %0."
// prints the word ("crimson") where STRCVT would print the number. An empty or
// unknown adjective number stores an empty string.
func (sc *ScriptContext) doAdjCvt(args []string) {
	if len(args) < 2 {
		return
	}
	digit, err := strconv.Atoi(args[0])
	if err != nil || digit < 0 || digit > 9 {
		return
	}
	if sc.StrVars == nil {
		sc.StrVars = make(map[int]string)
	}
	sc.StrVars[digit] = sc.Engine.getAdjName(sc.resolveScriptArg(args[1]))
}

// doStrCpy sets a string variable directly: STRCPY <digit> "<text>"
func (sc *ScriptContext) doStrCpy(args []string) {
	if len(args) < 2 {
		return
	}
	digit, err := strconv.Atoi(args[0])
	if err != nil || digit < 0 || digit > 9 {
		return
	}
	// Join remaining args and strip quotes. Underscores stand in for spaces, the same
	// convention IFSAY patterns use, since a script argument can't itself contain a
	// literal space (e.g. STRCPY 0 "some_meteoric_dust" -> "some meteoric dust").
	text := strings.Join(args[1:], " ")
	text = strings.Trim(text, "\"")
	text = strings.ReplaceAll(text, "_", " ")
	if sc.StrVars == nil {
		sc.StrVars = make(map[int]string)
	}
	sc.StrVars[digit] = text
}

// doStrCat appends to a string variable: STRCAT <digit> "<text>". As in
// STRCPY, underscores stand for spaces; the text's % codes (%N, %0-%9, ...) are
// expanded as it is appended, so a list can be built up one entry at a time,
// e.g. ITEMCVT 1 ... then STRCAT 0 ",_%1" (FEASTITEMS.SCR's feast tree). No
// original script uses STRCAT.
func (sc *ScriptContext) doStrCat(args []string) {
	if len(args) < 2 {
		return
	}
	digit, err := strconv.Atoi(args[0])
	if err != nil || digit < 0 || digit > 9 {
		return
	}
	text := strings.Join(args[1:], " ")
	text = strings.Trim(text, "\"")
	text = strings.ReplaceAll(text, "_", " ")
	text = sc.expandScriptText(text)
	if sc.StrVars == nil {
		sc.StrVars = make(map[int]string)
	}
	sc.StrVars[digit] += text
}

// doPosition forces the player into a position.
func (sc *ScriptContext) doPosition(args []string) {
	if len(args) == 0 {
		return
	}
	switch strings.ToUpper(args[0]) {
	case "STAND":
		sc.Player.Position = 0
	case "SIT":
		sc.Player.Position = 1
	case "LAY":
		sc.Player.Position = 2
	case "KNEEL":
		sc.Player.Position = 3
	}
}

// doGFlag sets FLAG for all players in the room.
func (sc *ScriptContext) doGFlag(args []string) {
	if len(args) < 2 {
		return
	}
	idx, _ := strconv.Atoi(args[0])
	val, _ := strconv.Atoi(args[1])
	if sc.Engine.sessions != nil {
		for _, p := range sc.Engine.sessions.OnlinePlayers() {
			if p.RoomNumber == sc.Room.Number {
				p.syncRoomFlags()
				switch idx {
				case 1:
					p.Flag1 = val
				case 2:
					p.Flag2 = val
				case 3:
					p.Flag3 = val
				case 4:
					p.Flag4 = val
				}
			}
		}
	}
}

// doMul handles MUL varName value — multiplies a variable.
func (sc *ScriptContext) doMul(args []string) {
	if len(args) < 2 {
		return
	}
	varName := strings.ToUpper(args[0])
	val := sc.resolveScriptArg(args[1])
	sc.setVar(varName, sc.getVar(varName)*val)
}

// doDiv handles DIV varName value — divides a variable.
func (sc *ScriptContext) doDiv(args []string) {
	if len(args) < 2 {
		return
	}
	varName := strings.ToUpper(args[0])
	val := sc.resolveScriptArg(args[1])
	if val == 0 {
		return
	}
	sc.setVar(varName, sc.getVar(varName)/val)
}

// doMod handles MOD varName value — modulo a variable.
func (sc *ScriptContext) doMod(args []string) {
	if len(args) < 2 {
		return
	}
	varName := strings.ToUpper(args[0])
	val := sc.resolveScriptArg(args[1])
	if val == 0 {
		return
	}
	sc.setVar(varName, sc.getVar(varName)%val)
}

// doGenMon spawns a monster in the current room.
func (sc *ScriptContext) doGenMon(args []string) {
	if len(args) == 0 {
		return
	}
	monNum, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	def := sc.Engine.monsters[monNum]
	if def == nil {
		return
	}
	if sc.Engine.monsterMgr != nil {
		sc.Engine.spawnMonster(def, sc.Room.Number, def.Body)
		name := FormatMonsterName(def, sc.Engine.monAdjs)
		genText := def.TextOverrides["TEXG"]
		if genText == "" {
			genText = fmt.Sprintf("A %s appears!", name)
		}
		// A monster appearing is always announced to everyone in its room. The spawn
		// line used to go only into RoomMsgs — everyone *except* the triggering player,
		// so they never saw it appear — and after an AFFECT (or from a CEVENT, whose
		// placeholder Player is in no room) it went to the wrong room entirely.
		switch {
		case sc.Player.RoomNumber != sc.Room.Number:
			sc.Engine.roomNotice(sc.Room.Number, "", []string{genText})
		case sc.Player.IsConcealed():
			// A hidden/invisible player's RoomMsgs are dropped at the api concealment
			// choke point, but the monster's arrival reveals nothing about them, so the
			// room still hears it — directly, minus the player, who gets it in order below.
			sc.Messages = append(sc.Messages, genText)
			sc.Engine.roomNotice(sc.Room.Number, sc.Player.FirstName, []string{genText})
		default:
			// Same routing as ECHO ALL, so it stays in order with the script's own echoes.
			sc.Messages = append(sc.Messages, genText)
			sc.RoomMsgs = append(sc.RoomMsgs, genText)
		}
		sc.Engine.Events.Publish("monster", fmt.Sprintf("GENMON: %s spawned in room %d", name, sc.Room.Number))
	}
}

// doCallPack triggers the Call the Pack effect (see castCallThePack) in the script's
// room — usable from any item, room, or monster script (the "object or NPC" cast paths;
// GM casting goes through the separate @callpack command instead).
func (sc *ScriptContext) doCallPack() {
	sc.Engine.castCallThePack(sc.Room)
}

// doNewPut handles NEWPUT ref archetype [key=value...] — places item inside a container in the room.
// The archetype and every key value may be a number or any numeric variable
// (ARCHNUM, ITEMADJ1, ITEMVAL1, DUMMY3...), so a container's IFPREVERB2 PUT
// script can store a copy of whatever was put in:
//
//	NEWPUT 0 ARCHNUM ADJ1=ITEMADJ1 ADJ2=ITEMADJ2 ADJ3=ITEMADJ3 VAL1=ITEMVAL1
//
// CRAFTEDVALUE=n sets the copy's CraftedValue (see ITEMCRAFTEDVALUE); it starts at 0.
// Variable support is our addition; the original scripts only use numbers.
func (sc *ScriptContext) doNewPut(args []string) {
	if len(args) < 2 {
		return
	}
	ref, _ := strconv.Atoi(args[0])
	archetype := sc.resolveScriptArg(args[1])
	if archetype <= 0 {
		return
	}
	item := gameworld.RoomItem{Ref: ref, Archetype: archetype, IsPut: true}
	for _, arg := range args[2:] {
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToUpper(parts[0])
		val := sc.resolveScriptArg(parts[1])
		switch key {
		case "ADJ1":
			item.Adj1 = val
		case "ADJ2":
			item.Adj2 = val
		case "ADJ3":
			item.Adj3 = val
		case "VAL1":
			item.Val1 = val
		case "VAL2":
			item.Val2 = val
		case "VAL3":
			item.Val3 = val
		case "VAL4":
			item.Val4 = val
		case "VAL5":
			item.Val5 = val
		case "CRAFTEDVALUE":
			item.CraftedValue = val
		}
	}
	// Find the PutIn target ref
	if ref >= 0 {
		for i := range sc.Room.Items {
			if sc.Room.Items[i].Ref == ref && !sc.Room.Items[i].IsPut {
				item.PutIn = ref
				// A real container: store the item in the runtime contents map, the
				// same place a player's PUT goes, rather than as an IsPut room item.
				// Only roomContainerSet writes through to a persistent (ITEMBIT19)
				// container's MongoDB record, so IsPut items vanished on reboot —
				// e.g. room 9006's cabinet and cooler (witchystuff.scr), which take
				// the player's item and NEWPUT a copy, lost everything, while the
				// rack, filled by plain PUT, kept its pelts. LOOK IN, GET, IFIN and
				// the dye search all read this store already.
				if sc.Engine != nil && sc.Engine.items[sc.Room.Items[i].Archetype] != nil && isContainerDef(sc.Engine.items[sc.Room.Items[i].Archetype]) {
					contents := sc.Engine.roomContainerGet(sc.Room.Number, ref)
					contents = append(contents, InventoryItem{
						Archetype: item.Archetype,
						Adj1:      item.Adj1, Adj2: item.Adj2, Adj3: item.Adj3,
						Val1: item.Val1, Val2: item.Val2, Val3: item.Val3, Val4: item.Val4, Val5: item.Val5,
						CraftedValue: item.CraftedValue,
					})
					sc.Engine.roomContainerSet(sc.Room.Number, ref, contents)
					return
				}
				break
			}
		}
	}
	sc.Room.Items = append(sc.Room.Items, item)
}

// evalIfIn checks if a container in the room holds an item of the given archetype.
// Checks both script-authored starting contents (RoomItem.IsPut/PutIn) and
// anything a player has PUT into the container at runtime, which lives instead
// in the engine's dynamic roomContainerContents map (see the room-container PUT
// path in doPut, containers.go) — without the second check, IFIN would only ever
// see contents the script started with, never anything a player actually put there.
func (sc *ScriptContext) evalIfIn(args []string) bool {
	if len(args) < 2 || sc.Room == nil {
		return false
	}
	containerRef, _ := strconv.Atoi(args[0])
	archName := strings.ToUpper(args[1])
	archNum := sc.getVar(archName)
	if archNum == 0 {
		archNum, _ = strconv.Atoi(args[1])
	}
	for _, ri := range sc.Room.Items {
		if ri.IsPut && ri.PutIn == containerRef && ri.Archetype == archNum {
			return true
		}
	}
	if sc.Engine != nil {
		for _, ci := range sc.Engine.roomContainerGet(sc.Room.Number, containerRef) {
			if ci.Archetype == archNum {
				return true
			}
		}
	}
	return false
}

// doRoutine executes a built-in item magic routine.
// Both ROUTINE 1 and ROUTINE 2 read the spell from Val3; charges are tracked in Val2.
// Val2 == 0 means no charges remain. Charge decrements are persisted to the player's worn/inventory.
// ROUTINE 1 auto-casts the spell on the player; ROUTINE 2 preps it so the player can CAST it.
func (sc *ScriptContext) doRoutine(args []string) {
	if len(args) < 1 || sc.ItemRef == nil {
		return
	}
	routineNum, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	if routineNum != 1 && routineNum != 2 {
		return
	}
	// LEGENDS.DOC, Spellcraft: its "rudimentary incantations and gestures ...
	// allow someone to use magical items such as wands". Game owner: wands and
	// rods need it; amulets, rings and other magic jewelry don't.
	if sc.ItemDef != nil && sc.Engine != nil && sc.Player != nil && !sc.Player.IsGM && sc.Player.Skills[23] < 1 {
		if noun := sc.Engine.getItemNounName(sc.ItemDef); noun == "wand" || noun == "rod" {
			sc.Messages = append(sc.Messages, fmt.Sprintf("Without training in Spellcraft, you cannot call forth the magic of the %s.", noun))
			return
		}
	}

	spellID := sc.ItemRef.Val3
	if spellID <= 0 { // 0 = blank, itemPrimedVal3 = readied for Enchant an Item but empty
		sc.Messages = append(sc.Messages, "The item holds no magical energy.")
		return
	}

	spell := FindSpellByID(spellID)
	if spell == nil {
		sc.Messages = append(sc.Messages, "The item's magic is beyond your comprehension.")
		return
	}

	itemNoun := "item"
	if sc.ItemDef != nil && sc.Engine != nil {
		itemNoun = sc.Engine.getItemNounName(sc.ItemDef)
	}

	// Val2 == 0 means exhausted; Val2 > 0 means charges remain; itemBoundVal2 means
	// a spell is bound but Enchant an Item hasn't charged it yet.
	if sc.ItemRef.Val2 == itemBoundVal2 {
		sc.Messages = append(sc.Messages, fmt.Sprintf("The %s holds no magical energy.", itemNoun))
		return
	}
	if sc.ItemRef.Val2 == 0 {
		sc.Messages = append(sc.Messages, fmt.Sprintf("The %s holds no more magical power.", itemNoun))
		return
	}

	// A blade spell with no weapon to imbue doesn't cost a charge.
	if _, _, verb := bladeSpellCrit(spellID); routineNum == 1 && verb != "" {
		if _, refusal := sc.Engine.bladeSpellWeapon(sc.Player); refusal != "" {
			sc.Messages = append(sc.Messages, refusal)
			return
		}
	}

	if !sc.routineChargePaid {
		newVal2 := sc.ItemRef.Val2 - 1
		// Persist the charge to the actual carried item (not just the first of
		// its archetype, see carriedScriptItem). Only a Ref -1 item is carried.
		var carried *InventoryItem
		if sc.ItemRef.Ref == -1 {
			carried = sc.carriedScriptItem()
		}
		sc.ItemRef.Val2 = newVal2
		sc.routineChargePaid = true
		if carried != nil {
			carried.Val2 = newVal2
			sc.NeedsSave = true
		}
		if newVal2 == 0 {
			sc.Messages = append(sc.Messages, fmt.Sprintf("The %s flickers as its last charge is spent.", itemNoun))
		} else {
			suffix := "s"
			if newVal2 == 1 {
				suffix = ""
			}
			sc.Messages = append(sc.Messages, fmt.Sprintf("(%d charge%s remaining)", newVal2, suffix))
		}
	}

	switch routineNum {
	case 1:
		sc.applyItemSpellOnPlayer(spell)
	case 2:
		sc.Player.PreparedSpell = spellID
		sc.Player.PreparedSpellReagentArch = 0
		sc.Player.PreparedMoonstoneBonus = false
		sc.Player.PreparedWormScaleBonus = false
		sc.Player.PreparedTemperingDiamond = false
		sc.Messages = append(sc.Messages, fmt.Sprintf("The %s glows briefly. %s is prepared for casting. (CAST to release it.)", itemNoun, spell.Name))
		sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("The %s in %s's hands glows briefly.", itemNoun, sc.Player.FirstName))
	}
	sc.NeedsSave = true
}

// doScriptSpell handles SPELL <id> [<castlevel>] — casts a spell on the player
// from a script. The spell always takes effect. The optional second number is
// the cast level, the script counterpart of a monster's CASTLEVEL (which the GM
// manual says "defines the duration of a creature's spell"): it stands in for
// the caster's Spellcraft rank, stretching a timed spell's duration exactly as
// a player's rank would (spellDurationMult). 0 or no number casts at the base
// duration. Instant spells (heals, Unstun, damage) ignore it. It was once read
// as a percent chance to cast, but scripts pass values like 250, 350 and 500,
// and 0 on effects that must happen (the lycanthropy curse in EDDIE1.SCR).
func (sc *ScriptContext) doScriptSpell(args []string) {
	if len(args) < 1 {
		return
	}
	spellID, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	castLevel := 0
	if len(args) >= 2 {
		if n, err2 := strconv.Atoi(args[1]); err2 == nil && n > 0 {
			castLevel = n
		}
	}
	if spellID == raiseUndeadSpellID {
		sc.scriptRaiseUndead()
		return
	}
	spell := FindSpellByID(spellID)
	if spell == nil {
		return
	}
	sc.castLevel = castLevel
	sc.applyItemSpellOnPlayer(spell)
	sc.castLevel = 0
	sc.NeedsSave = true
}

// applyItemSpellOnPlayer applies a spell's effect on the player for item-triggered casts.
// Unlike casting a spell normally, no mana cost or skill check applies — the item does the work.
func (sc *ScriptContext) applyItemSpellOnPlayer(spell *SpellDef) {
	player := sc.Player
	// Item charges cast at the base duration; a script's SPELL cast level
	// stretches it like a caster's Spellcraft would.
	mult := spellDurationMult(sc.castLevel, 0)
	if spell.ID == insectSwarmSpellID {
		// Wild-magic items and traps (ITEM2.SCR, ITEM6.SCR, ICE.SCR) swarm the player.
		swarmPlayer(player)
		sc.Messages = append(sc.Messages, "Insects suddenly boil up from the ground and swarm over you!")
		sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("Insects suddenly boil up from the ground and swarm over %s!", player.DisplayName()))
		return
	}
	if sc.applyItemUtilitySpell(spell, mult) {
		return
	}
	if a := afflictionForSpell(spell.ID); a != nil {
		// Poisoned drinks, tarantula bites and wild-magic items (CHASSO.SCR, SHANTA.SCR, ICE.SCR).
		if afflictPlayer(player, a, a.itemLevel) {
			sc.Messages = append(sc.Messages, fmt.Sprintf("You are %s!", a.adj))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s is %s!", player.DisplayName(), a.adj))
		}
		return
	}
	switch spell.Effect {
	case "heal":
		if spell.ID == 343 { // Regeneration restores withered limbs
			if restored := restoreWitheredLimbs(player); restored != "" {
				sc.Messages = append(sc.Messages, fmt.Sprintf("Life flows back into your %s!", restored))
			}
		}
		healMin, healMax := spell.HealMin, spell.HealMax
		if healMax <= healMin {
			healMax = healMin + 1
		}
		amount := healMin + rand.Intn(healMax-healMin+1)
		// Reconstruction (337) only heals the undead; it fizzles on the living.
		if spell.ID == 337 {
			if !player.IsUndead() {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels %s, but the spell fizzles — you are not undead.", spell.Name))
				return
			}
			player.BodyPoints += amount
			if player.BodyPoints > player.MaxBodyPoints {
				player.BodyPoints = player.MaxBodyPoints
			}
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels %s, knitting your undead flesh back together, healing %d points. [BP: %d/%d]", spell.Name, amount, player.BodyPoints, player.MaxBodyPoints))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s is bathed in dark energy.", player.FirstName))
			return
		}
		// Body Restoration I/II/III (316/317/318) sear the undead with holy energy instead of healing them.
		if (spell.ID == 316 || spell.ID == 317 || spell.ID == 318) && player.IsUndead() {
			player.BodyPoints -= amount
			rawBP := player.BodyPoints
			if player.BodyPoints < 0 {
				player.BodyPoints = 0
			}
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels %s, but your undead flesh sears with holy energy! [-%d BP]", spell.Name, amount))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s cries out in pain!", player.FirstName))
			if rawBP <= 0 {
				outcomeMsgs, _ := sc.Engine.resolveDirectHitOutcome(player, rawBP, "the necromantic backlash")
				sc.Messages = append(sc.Messages, outcomeMsgs...)
			}
			return
		}
		// Invigoration spells restore fatigue
		if spell.ID == 334 || spell.ID == 335 {
			player.Fatigue += amount
			if player.Fatigue > player.MaxFatigue {
				player.Fatigue = player.MaxFatigue
			}
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels %s, invigorating you! [Fatigue: %d/%d]", spell.Name, player.Fatigue, player.MaxFatigue))
		} else {
			player.BodyPoints += amount
			if player.BodyPoints > player.MaxBodyPoints {
				player.BodyPoints = player.MaxBodyPoints
			}
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels %s, healing you for %d points. [BP: %d/%d]", spell.Name, amount, player.BodyPoints, player.MaxBodyPoints))
		}
		sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s is bathed in healing energy.", player.FirstName))

	case "defense":
		mins, _ := applyTimedDefenseBuff(player, spell, mult)
		switch spell.ID {
		case 229: // Wizard's Armor — wards a prepared spell, no defense bonus
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! Your concentration is warded against disruption. (%d minutes)", spell.Name, mins))
		case 234: // Spell Shield — magic resistance, no defense bonus
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! An antimagical field emanates from you. (%d minutes)", spell.Name, mins))
		case 235: // Cloak Mind — psi resistance, no defense bonus
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! You seem changed. (%d minutes)", spell.Name, mins))
		case staunchFlowSpellID: // Staunch Flow — stops bleeding damage, no defense bonus
			sc.Messages = append(sc.Messages, fmt.Sprintf("The flow of blood from your wounds slows and stops. (%d minutes)", mins))
		default:
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! (+%d defense, %d minutes)", spell.Name, spell.DefBonus, mins))
		}
		sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("A shimmer of protective energy surrounds %s.", player.FirstName))

	case "damage":
		dmgMin, dmgMax := spell.DmgMin, spell.DmgMax
		if dmgMax <= dmgMin {
			dmgMax = dmgMin + 1
		}
		amount := dmgMin + rand.Intn(dmgMax-dmgMin+1)
		if selfMsg, roomMsg := absorbLightning(player, amount, spell.DmgType); selfMsg != "" {
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels %s!", spell.Name), selfMsg)
			sc.RoomMsgs = append(sc.RoomMsgs, roomMsg)
			return
		}
		player.BodyPoints -= amount
		rawBP := player.BodyPoints
		if player.BodyPoints < 0 {
			player.BodyPoints = 0
		}
		sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels %s! Searing agony wracks your body. [-%d BP]", spell.Name, amount))
		sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s cries out in pain!", player.FirstName))
		if rawBP <= 0 {
			outcomeMsgs, _ := sc.Engine.resolveDirectHitOutcome(player, rawBP, "a cursed potion")
			sc.Messages = append(sc.Messages, outcomeMsgs...)
		}

	case "buff":
		switch spell.ID {
		case 102: // Mystic Armor
			mins, _ := applyMysticArmorBuff(player, spell, mult)
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! (+%d defense, %d minutes)", spell.Name, spell.DefBonus, mins))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("A shimmering barrier of energy surrounds %s.", player.FirstName))
		case 135, 136, 137: // Storm / Inferno / Winter Blade — imbues the wielded weapon, same as CAST
			weaponDef, refusal := sc.Engine.bladeSpellWeapon(player)
			if refusal != "" {
				sc.Messages = append(sc.Messages, refusal)
				break
			}
			_, _, verb := bladeSpellCrit(spell.ID)
			mins, applied := applyWeaponBladeBuff(player.Wielded, spell, mult)
			w := player.Wielded
			weaponName := sc.Engine.formatItemNameNoArticle(weaponDef, w.Adj1, w.Adj2, w.Adj3, w.Tail)
			if !applied {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s on your %s, renewing its power. (%d minutes remaining)", spell.Name, weaponName, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your %s %s! (%s)", spell.Name, weaponName, verb, minutesText(mins)))
				sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s's weapon %s!", player.DisplayNameCap(), verb))
			}
		case 207, 208, 209: // Strength I/II/III
			bonus, mins, applied, ok := applyStrengthBuff(player, spell, mult)
			if !ok {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s, but you already have a better Strength spell in place.", spell.Name))
			} else if !applied {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your strength pulsates with renewed energy! (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! (+%d STR, %d minutes)", spell.Name, bonus, mins))
				sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s glows with newfound strength.", player.FirstName))
			}
		case 210: // Haste — stacks onto an active one, same as CAST (castHasteSpell)
			// Maintained psionic Speed (42) parks HasteExpiry years out; leave it
			// alone rather than capping it back to a timed haste.
			if player.ActivePsi[42] {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s, but you are already maintaining Speed.", spell.Name))
				break
			}
			var mins int
			var fresh bool
			player.HasteExpiry, mins, fresh = extendTimedSpell(player.HasteExpiry, scaleSpellDuration(20*time.Minute, mult))
			if !fresh {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your speed is already heightened! (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. The world slows around you! (%d minutes)", spell.Name, mins))
				sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s moves with incredible speed.", player.FirstName))
			}
		case 224: // Fly — stacks onto an active one, same as CAST (castFlySpell)
			var mins int
			var fresh bool
			player.CanFly = true
			player.FlyExpiry, mins, fresh = extendTimedSpell(player.FlyExpiry, scaleSpellDuration(20*time.Minute, mult))
			if !fresh {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. You are already aloft! (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. You rise into the air! (%d minutes)", spell.Name, mins))
				sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s rises into the air!", player.FirstName))
			}
		case 225: // Invisibility
			player.Invisible = true
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. You fade from sight.", spell.Name))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s fades from sight.", player.FirstName))
		case 347: // Divine Blessing
			dur := applyDivineBlessingBuff(player, mult)
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. A warm golden light surrounds you, sharpening your combat prowess! (+3 weapon skill, %s)", spell.Name, blessingDurationText(dur)))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("A warm golden light briefly surrounds %s.", player.FirstName))
		case 506: // Resist Weather
			mins, applied := applyElementalShield(&player.ResistWeatherExpiry, mult)
			if !applied {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your resistance to the weather strengthens! (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! The weather's fury will no longer trouble you. (%s)", spell.Name, minutesText(mins)))
			}
		case 507, 508: // Heat Shield / Cold Shield
			var expiry *time.Time
			elementName := "heat"
			if spell.ID == 508 {
				expiry = &player.ColdShieldExpiry
				elementName = "cold"
			} else {
				expiry = &player.HeatShieldExpiry
			}
			mins, applied := applyElementalShield(expiry, mult)
			if !applied {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your resistance to %s strengthens! (%d minutes remaining)", spell.Name, elementName, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! You feel protected from %s. (50%% resistance, %s)", spell.Name, elementName, minutesText(mins)))
				sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("A shimmer surrounds %s.", player.FirstName))
			}
		case 509, 510: // Repel Plants / Repel Plants and Webs
			var expiry *time.Time
			scope := "plant snares"
			if spell.ID == 510 {
				expiry = &player.RepelPlantsAndWebsExpiry
				scope = "plant snares and webs"
			} else {
				expiry = &player.RepelPlantsExpiry
			}
			mins, applied := applyElementalShield(expiry, mult)
			if !applied {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your immunity to %s strengthens! (%d minutes remaining)", spell.Name, scope, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! You feel immune to %s. (%s)", spell.Name, scope, minutesText(mins)))
			}
		case 513, 514, 515: // Agility I/II/III
			bonus, mins, applied, ok := applyAgilityBuff(player, spell, mult)
			if !ok {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s, but you already have a better Agility spell in place.", spell.Name))
			} else if !applied {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your reflexes sharpen with renewed energy! (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s! (+%d AGI, %d minutes)", spell.Name, bonus, mins))
			}
		case 521: // Camouflage
			mins, applied := applyCamouflageBuff(player, mult)
			if !applied {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your camouflage strengthens! (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your skin and clothing shift to blend with your surroundings! (+10 Stealth, %d minutes)", spell.Name, mins))
				sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("%s seems to blur into the background.", player.FirstName))
			}
		default:
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s.", spell.Name))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("A shimmer of magical energy surrounds %s.", player.FirstName))
		}

	case "utility":
		switch spell.ID {
		case 113: // Light — stacks onto an active one, same as CAST (see darkness.go)
			var mins int
			var fresh bool
			player.LightSpellExpiry, mins, fresh = extendTimedSpell(player.LightSpellExpiry, scaleSpellDuration(lightSpellDuration, mult))
			if !fresh {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. The glow around you brightens. (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. A soft glow surrounds you, lighting the area. (%d minutes)", spell.Name, mins))
				sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("A soft glow surrounds %s.", player.FirstName))
			}
		case 114: // Mystic Key
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. You feel it could open any lock.", spell.Name))
		case 228: // Identify
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Magical auras become clear to you.", spell.Name))
		case 338: // Unstun
			player.Stunned = false
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your mind clears!", spell.Name))
		case 401: // Dispel Lesser Magic
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Lesser magical effects dissipate.", spell.Name))
		case 405: // See Hidden
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. You can sense hidden things nearby.", spell.Name))
		case 505: // Freedom
			if len(player.Entangles) > 0 {
				idx := rand.Intn(len(player.Entangles))
				removed := player.Entangles[idx]
				player.Entangles = append(player.Entangles[:idx], player.Entangles[idx+1:]...)
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. The %s releases its hold on you!", spell.Name, removed.SpellName))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s, but you aren't bound by any such magic.", spell.Name))
			}
		case 520: // Night Vision — stacks onto an active one, same as CAST (see darkness.go)
			var mins int
			var fresh bool
			player.NightVisionExpiry, mins, fresh = extendTimedSpell(player.NightVisionExpiry, scaleSpellDuration(nightVisionDuration, mult))
			if !fresh {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. Your night vision is renewed. (%d minutes remaining)", spell.Name, mins))
			} else {
				sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s. The darkness retreats from your eyes. (%d minutes)", spell.Name, mins))
			}
		default:
			sc.Messages = append(sc.Messages, fmt.Sprintf("The item casts %s.", spell.Name))
			sc.RoomMsgs = append(sc.RoomMsgs, fmt.Sprintf("A shimmer of magical energy surrounds %s.", player.FirstName))
		}

	default:
		sc.Messages = append(sc.Messages, fmt.Sprintf("The item channels the power of %s.", spell.Name))
	}
}

func (sc *ScriptContext) expandScriptText(text string) string {
	// Player name — wolf-form Wolflings show as "a wolf" here too, same as
	// speech/emotes/movement/combat (see Player.DisplayNameCap).
	text = strings.ReplaceAll(text, "%N", sc.Player.DisplayNameCap())
	text = strings.ReplaceAll(text, "%n", sc.Player.DisplayNameCap())
	// Group name (just player name for now)
	text = strings.ReplaceAll(text, "%p", sc.Player.DisplayNameCap())
	text = strings.ReplaceAll(text, "%P", sc.Player.DisplayNameCap())
	// Item name
	if sc.ItemRef != nil && sc.ItemDef != nil {
		itemName := sc.Engine.formatItemName(sc.ItemDef, sc.ItemRef.Adj1, sc.ItemRef.Adj2, sc.ItemRef.Adj3, sc.ItemRef.Extend)
		text = strings.ReplaceAll(text, "%A", capitalize(itemName))
		text = strings.ReplaceAll(text, "%a", itemName)
	}
	// Second item in a two-item IFPREVERB2 interaction (see SecondItemName)
	if sc.SecondItemName != "" {
		text = strings.ReplaceAll(text, "%B", capitalize(sc.SecondItemName))
		text = strings.ReplaceAll(text, "%b", sc.SecondItemName)
	}
	// Monster name (empty for now)
	text = strings.ReplaceAll(text, "%m", "")
	// Newline
	text = strings.ReplaceAll(text, "%c", "\n")
	// Gender-based pronouns (canonical from manual). Uppercase variants (%H/%S/%I)
	// are the same pronouns capitalized for sentence-initial use, e.g. item 905's
	// "APPEAR %H pants cling snugly to %h fanny." (ITEM2.SCR) — previously left as
	// a literal "%H" in the text since only the lowercase forms were replaced.
	if sc.Player.Gender == 0 {
		text = strings.ReplaceAll(text, "%h", "his")
		text = strings.ReplaceAll(text, "%s", "he")
		text = strings.ReplaceAll(text, "%i", "him")
		text = strings.ReplaceAll(text, "%H", "His")
		text = strings.ReplaceAll(text, "%S", "He")
		text = strings.ReplaceAll(text, "%I", "Him")
	} else {
		text = strings.ReplaceAll(text, "%h", "her")
		text = strings.ReplaceAll(text, "%s", "she")
		text = strings.ReplaceAll(text, "%i", "her")
		text = strings.ReplaceAll(text, "%H", "Her")
		text = strings.ReplaceAll(text, "%S", "She")
		text = strings.ReplaceAll(text, "%I", "Her")
	}
	// Legacy aliases
	text = strings.ReplaceAll(text, "%e", func() string {
		if sc.Player.Gender == 0 {
			return "he"
		}
		return "she"
	}())
	text = strings.ReplaceAll(text, "%o", func() string {
		if sc.Player.Gender == 0 {
			return "him"
		}
		return "her"
	}())
	// STRCVT %0-%9
	if sc.StrVars != nil {
		for i := 0; i <= 9; i++ {
			if v, ok := sc.StrVars[i]; ok {
				text = strings.ReplaceAll(text, fmt.Sprintf("%%%d", i), v)
			}
		}
	}
	return text
}

// scriptKillPlayer is a script's KILL PLAYER / EQUAL DEAD 1. The script
// supplies its own words; this leaves a corpse that can be raised or DEPART.
func scriptKillPlayer(p *Player) {
	p.BodyPoints = 0
	p.Dead = true
	p.Unconscious = false
	p.CombatTarget = nil
	p.Joined = false
	p.Position = 2 // laying down
	p.Hidden = false
	p.Invisible = false
	p.PhantomForm = false
}

// scriptRevivePlayer is a script's EQUAL DEAD 0: alive again, with at least
// one body point (scripts that mean more set BODYPOINTS themselves).
func scriptRevivePlayer(p *Player) {
	p.Dead = false
	p.Unconscious = false
	if p.BodyPoints < 1 {
		p.BodyPoints = 1
	}
}

// raiseUndeadSpellID is Raise Undead (Necromancy, level 23; LEGENDS.DOC).
const raiseUndeadSpellID = 352

// scriptRaiseUndead is a script's SPELL 352 on the player. Every script that
// casts it does so on a corpse to make it rise undead: EDDIE3.SCR ("The
// chanting suffuses your being, causing your body to animate once more."),
// ITEM2.SCR item 315 ("You feel undead again." after EQUAL DEAD 1), the GM
// tool in PATOFF.SCR ("Rezz_me_dead!"), and the lich's rebirth in the Web
// (EDDIE1.SCR room 3460, after Room X turned the lich's body to dust). The
// player becomes undead for good and, if dead, rises with 1-10 body points as
// Breath of Life gives; the script heals them further if it means to.
func (sc *ScriptContext) scriptRaiseUndead() {
	p := sc.Player
	if p == nil || p.FirstName == "" {
		return
	}
	p.Undead = true
	if p.Dead {
		p.Dead = false
		p.Unconscious = false
		p.BodyPoints = rand.Intn(10) + 1
		if p.BodyPoints > p.MaxBodyPoints && p.MaxBodyPoints > 0 {
			p.BodyPoints = p.MaxBodyPoints
		}
	}
	sc.NeedsSave = true
}
