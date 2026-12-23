package engine

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// GameVersion is the release version reported by the VERSION command and the
// telnet GMCP Core.Hello. Keep in sync with MainMenu.tsx / VersionNotes.tsx.
const GameVersion = "15.27.0"

var validNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z'-]{2,19}$`) // min 3 chars total

// reservedExactNames are blocked as whole-word matches only.
// Monster/creature names and game terms — "Pendragon" is fine, "Dragon" is not.
var reservedExactNames = map[string]bool{
	// Monster/creature names
	"skeleton": true, "zombie": true, "ghoul": true, "vampire": true, "lich": true,
	"goblin": true, "ogre": true, "troll": true, "orc": true, "dragon": true,
	"demon": true, "devil": true, "golem": true, "elemental": true, "gargoyle": true,
	"spider": true, "rat": true, "wolf": true, "bear": true, "snake": true,
	"guard": true, "sentry": true, "bandit": true, "thief": true, "assassin": true,
	"mummy": true, "wraith": true, "spectre": true, "ghost": true, "wight": true,
	"banshee": true, "ursine": true, "giant": true, "drake": true, "wyrm": true,
	// Game terms
	"admin": true, "moderator": true, "gamemaster": true, "system": true, "server": true,
	"god": true, "goddess": true, "eternity": true, "legends": true,
}

// reservedSubstrings are blocked as substrings — these are slurs and profanity
// where even partial matches (e.g., in compound names) should be caught.
var reservedSubstrings = []string{
	"fuck", "shit", "cunt", "nigger", "nigga", "faggot",
	"nazi", "hitler",
}

// ValidateCharacterInput checks character creation parameters.
func ValidateCharacterInput(firstName, lastName string, race, gender int) error {
	if !validNamePattern.MatchString(firstName) {
		return fmt.Errorf("first name must be 1-20 letters (may include ' and -)")
	}
	if !validNamePattern.MatchString(lastName) {
		return fmt.Errorf("last name must be 1-20 letters (may include ' and -)")
	}
	fnLower := strings.ToLower(firstName)
	lnLower := strings.ToLower(lastName)

	// Exact match against reserved names (monster names, game terms)
	if reservedExactNames[fnLower] {
		return fmt.Errorf("that first name is reserved. Please choose another")
	}
	if reservedExactNames[lnLower] {
		return fmt.Errorf("that last name is reserved. Please choose another")
	}

	// Substring match for slurs/profanity only
	for _, word := range reservedSubstrings {
		if strings.Contains(fnLower, word) || strings.Contains(lnLower, word) {
			return fmt.Errorf("that name contains an inappropriate word. Please choose another")
		}
	}

	if race < 1 || race > 8 {
		return fmt.Errorf("invalid race")
	}
	if gender < 0 || gender > 1 {
		return fmt.Errorf("invalid gender")
	}
	return nil
}

// SessionProvider gives the engine read access to online session info.
type SessionProvider interface {
	// OnlinePlayers returns the list of currently connected players.
	OnlinePlayers() []*Player
}

// RoomChange describes a mutation to room state that must be synced across machines.
type RoomChange struct {
	RoomNumber int                 `json:"roomNumber"`
	Type       string              `json:"type"` // "item_state", "item_update", "item_add", "item_remove"
	ItemRef    int                 `json:"itemRef,omitempty"`
	Item       *gameworld.RoomItem `json:"item,omitempty"` // full item snapshot for item_add or item_update
	NewState   string              `json:"newState,omitempty"`
}

// RoomChangeCallback is called whenever room state is mutated locally.
type RoomChangeCallback func(change RoomChange)

// RoomBroadcastFunc sends messages to all players in a room (used by background tasks).
type RoomBroadcastFunc func(roomNumber int, messages []string)

// RoomBroadcastExcludeFunc sends messages to all players in a room except the named player.
// Used when a scheduled script segment already delivered the same text directly to that
// player (e.g. ECHO ALL, which populates both the direct-message and room-broadcast lists).
type RoomBroadcastExcludeFunc func(roomNumber int, excludeName string, messages []string)

// LocalRoomBroadcastFunc sends messages to players on THIS machine only (not via hub).
// Used for monster ambient text and combat which is per-machine.
type LocalRoomBroadcastFunc func(roomNumber int, messages []string)

// LocalRoomBroadcastExcludeFunc is LocalRoomBroadcastFunc's counterpart to
// RoomBroadcastExcludeFunc: local-only, but skips one named player. Used for monster
// combat's public room line when that player already got their own private detail
// message (e.g. the [ToHit/Roll] breakdown or a spell's damage line) and would
// otherwise see the same event described twice.
type LocalRoomBroadcastExcludeFunc func(roomNumber int, excludeName string, messages []string)

// PlayerMessageFunc sends messages to a specific player by name (used by background tasks).
type PlayerMessageFunc func(playerName string, messages []string)

// GMBroadcastFunc sends messages to every currently online GM (used by background
// tasks — e.g. reporting a GM-staged treasure queue drop — that have no
// CommandResult of their own to attach a GMBroadcast to).
type GMBroadcastFunc func(messages []string)

// GameEngine holds the loaded game world and processes commands.
type GameEngine struct {
	db                        *mongo.Database
	nouns                     map[int]string
	adjectives                map[int]string
	monAdjs                   map[int]string
	vocabSources              map[string]map[int]string // "noun"/"adjective"/"monadj" -> ID -> defining script file (GM Number Ranges)
	breakMods                map[int]int // adjective ID -> weapon hardness modifier (BREAKMOD)
	items                     map[int]*gameworld.ItemDef
	rooms                     map[int]*gameworld.Room
	monsters                  map[int]*gameworld.MonsterDef
	startRoom                 int
	departRoom                int // safe room for DEPART (bump room)
	sessions                  SessionProvider
	onRoomChange              RoomChangeCallback
	roomBroadcast             RoomBroadcastFunc
	roomBroadcastExclude      RoomBroadcastExcludeFunc
	localRoomBroadcast        LocalRoomBroadcastFunc
	localRoomNotice           LocalRoomBroadcastExcludeFunc
	localRoomBroadcastExclude LocalRoomBroadcastExcludeFunc
	sendToPlayer              PlayerMessageFunc
	gmBroadcast               GMBroadcastFunc
	monsterMgr                *monsterManager
	RegionWeather             map[int]int                        // region -> weather state
	monsterLists              []gameworld.MonsterList            // base + current season MLISTs
	baseMonsterLists          []gameworld.MonsterList            // always-loaded MLISTs
	seasonalMonsterLists      map[string][]gameworld.MonsterList // per-season MLISTs
	seasonalRooms             map[string][]gameworld.Room        // per-season room overrides
	currentSeason             string                             // current active season key
	cevents                   []gameworld.CEvent
	// Disk-script definitions captured at startup, before any GM script is applied —
	// what disabling a GM script restores (see gm_scripts.go: revertScriptEntities).
	baseRooms                 map[int]*gameworld.Room
	baseItems                 map[int]*gameworld.ItemDef
	baseMonsters              map[int]*gameworld.MonsterDef
	baseMacros                map[int][]gameworld.ScriptBlock
	baseCEvents               []gameworld.CEvent
	macros                    map[int][]gameworld.ScriptBlock // macro# -> scripts, for inline CALL N actions
	forageDefs                []gameworld.ForageDef            // year-round FORAGEDEFs (non-seasonal scripts, GM-loaded)
	seasonalForageDefs        map[string][]gameworld.ForageDef // season key -> that season's FORAGEDEFs
	regions                   map[int]*gameworld.Region
	moneyDefs                 map[int]*gameworld.MoneyDef // regional currencies by type 1-9 (currency.go)
	PVals                     map[int]int               // persistent global values
	NamedVars                 map[string]int            // VARIABLE-defined global named variables (DANWATER, etc.); guarded by namedVarsMu
	namedVarsMu               sync.RWMutex
	namedVarNames             map[string]bool           // set of valid named variable names
	orgDefs                   map[int]*gameworld.OrgDef // org# -> OrgDef
	Events                    *EventBus
	Banner                    string // active login banner; in-memory so it works even if MongoDB is down
	lastAssistName            string // last player who used ASSIST (for @answer)
	lastAssistRoom            int    // room number of last ASSIST
	lastDeathRoom             int    // room number of the most recent player death (for Scry's eye of scrying, item 520)
	// roomContainerContents stores the contents of room-level containers (transient).
	// Key: "<roomNumber>:<itemRef>"
	roomContainerContents map[string][]InventoryItem
	watchMu               sync.RWMutex
	watching              map[string]int // playerFirstName → roomNum their familiar is watching (0 = not watching)
	// treasureQueue is the GM-managed FIFO of staged items (see @queue/@unqueue in
	// gm_commands.go) that can drop from any dying monster — see
	// rollQueuedTreasureDrop in combat.go. Transient like roomContainerContents
	// above (cleared on restart, not hub-synced); fine under the current
	// single-machine deployment (see CLAUDE.md's multi-machine coordination notes).
	maelstroms      maelstromSet // Energy Maelstroms in progress (maelstrom.go)
	treasureQueue   []InventoryItem
	treasureQueueMu sync.Mutex
	// playerNums holds each online player's PLAYERNUM slot (roomx.go).
	playerNums   map[string]int
	playerNumsMu sync.Mutex
	// playerLocks: one *sync.Mutex per player name (lockPlayer).
	playerLocks sync.Map
	// booths holds the player-owned market booths by owner ID (booths.go).
	booths  map[string]*boothDoc
	boothMu sync.Mutex
}

// SetSessionProvider sets the session provider (called by API layer after init).
func (e *GameEngine) SetSessionProvider(sp SessionProvider) {
	e.sessions = sp
}

// SetRoomChangeCallback sets the callback for cross-machine room state sync.
func (e *GameEngine) SetRoomChangeCallback(cb RoomChangeCallback) {
	e.onRoomChange = cb
}

// SetRoomBroadcast sets the function used by background tasks to send messages to rooms.
func (e *GameEngine) SetRoomBroadcast(fn RoomBroadcastFunc) {
	e.roomBroadcast = fn
}

// SetRoomBroadcastExclude sets the function used to send messages to a room while
// excluding one player by name (used by scheduled script segments — see RoomBroadcastExcludeFunc).
func (e *GameEngine) SetRoomBroadcastExclude(fn RoomBroadcastExcludeFunc) {
	e.roomBroadcastExclude = fn
}

// SetLocalRoomBroadcast sets a local-only broadcast (no hub). Used for monster activity.
// The broadcast is wrapped to also forward messages to watchers (familiar WATCH mode).
func (e *GameEngine) SetLocalRoomBroadcast(fn LocalRoomBroadcastFunc) {
	e.localRoomBroadcast = func(roomNum int, messages []string) {
		fn(roomNum, messages)
		e.forwardToWatchers(roomNum, messages)
	}
}

// SetLocalRoomNotice sets the local-only broadcast for monster *presence* changes —
// spawning, wandering in, wandering out. Unlike SetLocalRoomBroadcast it is never
// suppressed by BATTLEBRIEF: per LEGENDS.DOC that option only hides "RP actions by
// monsters" and trims combat scroll, and hiding spawns left players unaware a monster
// had appeared at all. Watchers are forwarded to, same as SetLocalRoomBroadcast.
// excludeName ("" for none) skips one player who already got the line another way.
func (e *GameEngine) SetLocalRoomNotice(fn LocalRoomBroadcastExcludeFunc) {
	e.localRoomNotice = func(roomNum int, excludeName string, messages []string) {
		fn(roomNum, excludeName, messages)
		e.forwardToWatchers(roomNum, messages)
	}
}

// roomNotice sends a monster-presence line (spawn / wander in / wander out) via
// localRoomNotice, falling back to the regular local broadcast if the notice channel
// was never wired up (e.g. an api package that predates SetLocalRoomNotice) — a nil
// func call here would panic inside the monster tick and take the whole server down.
func (e *GameEngine) roomNotice(roomNum int, excludeName string, messages []string) {
	switch {
	case e.localRoomNotice != nil:
		e.localRoomNotice(roomNum, excludeName, messages)
	case excludeName != "" && e.localRoomBroadcastExclude != nil:
		e.localRoomBroadcastExclude(roomNum, excludeName, messages)
	case e.localRoomBroadcast != nil:
		e.localRoomBroadcast(roomNum, messages)
	}
}

// recoverBackground is deferred at the top of background work (monster tick, CEVENT
// loop, timers). With no recover anywhere, a panic in any of them killed the whole
// process — every player disconnected at once. It logs the panic with its stack trace
// so the underlying bug can be found, and lets the loop carry on with the next tick.
func recoverBackground(where string) {
	if r := recover(); r != nil {
		log.Printf("PANIC recovered in %s: %v\n%s", where, r, debug.Stack())
	}
}

// SetLocalRoomBroadcastExclude sets a local-only broadcast that skips one named player
// (see LocalRoomBroadcastExcludeFunc). Watchers still get the full message, same as
// SetLocalRoomBroadcast — the exclusion only applies to the room's live players.
func (e *GameEngine) SetLocalRoomBroadcastExclude(fn LocalRoomBroadcastExcludeFunc) {
	e.localRoomBroadcastExclude = func(roomNum int, excludeName string, messages []string) {
		fn(roomNum, excludeName, messages)
		e.forwardToWatchers(roomNum, messages)
	}
}

// setWatching registers or clears a player's familiar watch on a room.
// roomNum == 0 clears the watch. Safe to call from any goroutine.
// Also used by @monitor (see gmMonitor in gm_commands.go) — a GM and a familiar's
// COMMAND WATCH share the same one-room-per-player slot, so setting one
// replaces the other.
func (e *GameEngine) setWatching(playerName string, roomNum int) {
	e.watchMu.Lock()
	if e.watching == nil {
		e.watching = make(map[string]int)
	}
	if roomNum == 0 {
		delete(e.watching, playerName)
	} else {
		e.watching[playerName] = roomNum
	}
	e.watchMu.Unlock()
}

// getWatching returns the room number playerName is currently watching, or 0 if none.
func (e *GameEngine) getWatching(playerName string) int {
	e.watchMu.RLock()
	defer e.watchMu.RUnlock()
	return e.watching[playerName]
}

// SetSendToPlayer sets the function for sending targeted messages from background tasks.
func (e *GameEngine) SetSendToPlayer(fn PlayerMessageFunc) {
	e.sendToPlayer = fn
}

// SetGMBroadcast sets the function for notifying every online GM from background tasks.
func (e *GameEngine) SetGMBroadcast(fn GMBroadcastFunc) {
	e.gmBroadcast = fn
}

// GetBanner returns the current login banner (empty if none).
func (e *GameEngine) GetBanner() string {
	return e.Banner
}

// SetBanner sets the in-memory banner and persists it to MongoDB (best-effort).
func (e *GameEngine) SetBanner(text string) {
	e.Banner = text
	go e.saveBanner(text)
}

// LoadBanner loads the banner from MongoDB on startup (best-effort; in-memory is authoritative at runtime).
func (e *GameEngine) LoadBanner() {
	if e.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var doc struct {
		Text string `bson:"text"`
	}
	err := e.db.Collection("game_state").FindOne(ctx, bson.M{"_id": "banner"}).Decode(&doc)
	if err == nil && doc.Text != "" {
		e.Banner = doc.Text
		log.Printf("Loaded login banner: %q", e.Banner)
	}
}

func (e *GameEngine) saveBanner(text string) {
	if e.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if text == "" {
		e.db.Collection("game_state").DeleteOne(ctx, bson.M{"_id": "banner"})
	} else {
		opts := options.Replace().SetUpsert(true)
		e.db.Collection("game_state").ReplaceOne(ctx, bson.M{"_id": "banner"},
			bson.M{"_id": "banner", "text": text}, opts)
	}
}

// notifyRoomChange fires the callback if set.
func (e *GameEngine) notifyRoomChange(change RoomChange) {
	if e.onRoomChange != nil {
		e.onRoomChange(change)
	}
	if e.Events != nil {
		e.Events.Publish("world", fmt.Sprintf("Room %d: %s (ref %d, state: %s)", change.RoomNumber, change.Type, change.ItemRef, change.NewState))
	}
}

// ApplyRoomChange applies a remote room state change from another machine.
func (e *GameEngine) ApplyRoomChange(change RoomChange) {
	room := e.rooms[change.RoomNumber]
	if room == nil {
		return
	}
	switch change.Type {
	case "item_state":
		for i := range room.Items {
			if room.Items[i].Ref == change.ItemRef && !room.Items[i].IsPut {
				room.Items[i].State = change.NewState
				break
			}
		}
	case "item_update":
		// Full item snapshot update (state, vals, adjs, etc.)
		if change.Item != nil {
			for i := range room.Items {
				if room.Items[i].Ref == change.ItemRef && !room.Items[i].IsPut {
					room.Items[i] = *change.Item
					break
				}
			}
		}
	case "item_add":
		if change.Item != nil {
			room.Items = append(room.Items, *change.Item)
		}
	case "item_remove":
		// Something PUT on a room item shares that item's ref (the Saloon's darts
		// on the dart board), so a removal that carries the item says which kind
		// went: an IsPut one is matched by what it is, never the item under it.
		putGone := change.Item != nil && change.Item.IsPut
		for i := range room.Items {
			ri := room.Items[i]
			if ri.Ref != change.ItemRef || ri.IsPut != putGone {
				continue
			}
			if putGone && (ri.Archetype != change.Item.Archetype || ri.PutIn != change.Item.PutIn) {
				continue
			}
			room.Items = append(room.Items[:i], room.Items[i+1:]...)
			// A script's REMOVEITEM of a container takes what was PUT on it too
			// (doRemoveItem); mirror that here.
			if !putGone && change.Item != nil {
				kept := room.Items[:0]
				for _, r := range room.Items {
					if !(r.IsPut && r.PutIn == change.ItemRef) {
						kept = append(kept, r)
					}
				}
				room.Items = kept
			}
			break
		}
	case "named_var":
		// Sync a named variable from another machine: "VARNAME=VALUE"
		if change.NewState != "" {
			parts := strings.SplitN(change.NewState, "=", 2)
			if len(parts) == 2 {
				name := parts[0]
				val, _ := strconv.Atoi(parts[1])
				if e.namedVarNames[name] {
					e.setNamedVar(name, val)
				}
			}
		}
	}
}

// NewGameEngine creates an engine with lookups from parsed data.
func NewGameEngine(db *mongo.Database, parsed *gameworld.ParsedData) *GameEngine {
	e := &GameEngine{
		db:         db,
		nouns:      make(map[int]string),
		adjectives: make(map[int]string),
		monAdjs:    make(map[int]string),
		breakMods:  make(map[int]int),
		items:      make(map[int]*gameworld.ItemDef),
		rooms:      make(map[int]*gameworld.Room),
		monsters:   make(map[int]*gameworld.MonsterDef),
		startRoom:  parsed.StartRoom,
		departRoom: parsed.BumpRoom,
	}
	for i := range parsed.Nouns {
		e.nouns[parsed.Nouns[i].ID] = parsed.Nouns[i].Name
	}
	for i := range parsed.Adjectives {
		e.adjectives[parsed.Adjectives[i].ID] = parsed.Adjectives[i].Name
	}
	for i := range parsed.MonsterAdjs {
		e.monAdjs[parsed.MonsterAdjs[i].ID] = parsed.MonsterAdjs[i].Name
	}
	e.recordVocabSources(parsed)
	for i := range parsed.BreakMods {
		e.breakMods[parsed.BreakMods[i].AdjID] = parsed.BreakMods[i].Modifier
	}
	for i := range parsed.Items {
		e.items[parsed.Items[i].Number] = &parsed.Items[i]
	}
	for i := range parsed.Rooms {
		e.rooms[parsed.Rooms[i].Number] = &parsed.Rooms[i]
	}
	for i := range parsed.Monsters {
		e.monsters[parsed.Monsters[i].Number] = &parsed.Monsters[i]
	}

	// Load forage definitions
	e.forageDefs = parsed.ForageDefs
	e.seasonalForageDefs = parsed.SeasonalForageDefs

	// Build region lookup map
	e.regions = make(map[int]*gameworld.Region)
	for i := range parsed.Regions {
		reg := &parsed.Regions[i]
		e.regions[reg.ID] = reg
	}
	log.Printf("Loaded %d regions", len(e.regions))
	e.loadMoneyDefs(parsed.MoneyDefs)
	log.Printf("Loaded %d currencies", len(e.moneyDefs))

	// Initialize event bus for admin monitoring
	e.Events = NewEventBus()

	// Load persisted game time from MongoDB (must happen before season determination)
	LoadGameTime(db)

	// Initialize monster manager with season-aware MLIST selection
	e.monsterMgr = newMonsterManager()
	e.baseMonsterLists = parsed.MonsterLists
	e.seasonalMonsterLists = parsed.SeasonalMonsterLists
	e.seasonalRooms = parsed.SeasonalRooms
	e.currentSeason = GameSeason()
	e.applySeasonalRooms()
	e.monsterLists = e.buildActiveMonsterLists()
	count := e.monsterMgr.SpawnInitialMonsters(e.monsterLists, e.monsters)
	log.Printf("Season: %s (%s). Base MLISTs: %d, Seasonal: %d, Total: %d",
		SeasonName(), e.currentSeason, len(e.baseMonsterLists),
		len(e.seasonalMonsterLists[e.currentSeason]), len(e.monsterLists))
	e.Events.Publish("monster", fmt.Sprintf("Spawned %d monsters across the world (season: %s)", count, SeasonName()))

	// Initialize weather (all regions sunny)
	e.RegionWeather = make(map[int]int)

	// Initialize named variables from VARIABLE definitions (all default to 0)
	e.NamedVars = make(map[string]int)
	e.namedVarNames = make(map[string]bool)
	for _, v := range parsed.Variables {
		name := strings.ToUpper(v.Name)
		e.namedVarNames[name] = true
		e.NamedVars[name] = 0
	}

	// Store CEvents
	e.cevents = parsed.CEvents

	// Store macros for inline CALL N actions (subroutine-style invocation from within
	// an already-running script, as opposed to CALL/SCRIPTMACRO at room/item/monster
	// definition time, which is resolved statically into Scripts at parse time).
	e.macros = make(map[int][]gameworld.ScriptBlock, len(parsed.Macros))
	for _, m := range parsed.Macros {
		e.macros[m.ID] = m.Scripts
	}
	e.snapshotBaseDefinitions()

	// Load organization definitions
	e.orgDefs = make(map[int]*gameworld.OrgDef)
	for i := range parsed.OrgDefs {
		def := &parsed.OrgDefs[i]
		e.orgDefs[def.Number] = def
	}
	log.Printf("Loaded %d organization definitions", len(e.orgDefs))

	// Initialize PVals
	e.PVals = make(map[int]int)
	e.loadPVals()

	e.initContainerMap()
	// NOTE: persistent containers (see persistent_containers.go) are restored by
	// LoadPersistentContainers, called explicitly from main() AFTER LoadGMScripts —
	// NOT here. GM-uploaded scripts (stored in Mongo, loaded separately after this
	// constructor returns) can define or overwrite rooms built here from disk
	// scripts, e.g. a player-home room reusing a room number that also exists on
	// disk. Restoring here, before GM scripts load, would look up the room-item's
	// ref against the wrong (soon-to-be-replaced) Room and silently find nothing.

	// Apply content patches for planned-but-commented-out script content.
	e.applyContentPatches()

	return e
}

// CommandResult is what gets sent back to the client.
type CommandResult struct {
	Messages         []string `json:"messages"`
	RoomName         string   `json:"roomName,omitempty"`
	RoomDesc         string   `json:"roomDesc,omitempty"`
	Exits            []string `json:"exits,omitempty"`
	Items            []string `json:"items,omitempty"`
	Error            string   `json:"error,omitempty"`
	Quit             bool     `json:"quit,omitempty"`
	PromptIndicators string   `json:"promptIndicators,omitempty"`
	PlayerState      *Player  `json:"playerState,omitempty"`

	// GMCP: room exits as direction→roomNumber map for automapper
	RoomExits   map[string]int `json:"-"`
	RoomTerrain string         `json:"-"`
	RoomRegion  int            `json:"-"`

	// Multiplayer: messages broadcast to others in the same room.
	// OldRoom is set on movement to broadcast departure to the room left.
	RoomBroadcast []string `json:"-"`
	OldRoom       int      `json:"-"`
	OldRoomMsg    []string `json:"-"`
	// BroadcastExclude: players who don't get RoomBroadcast even though they're
	// in the room, e.g. group members who arrived with the leader (they get their
	// own "You follow X." instead of "X's group arrives.").
	BroadcastExclude []string `json:"-"`
	// ConcealedBroadcastOK: by default, dispatchCommandResult (api.go) suppresses
	// RoomBroadcast/OldRoomMsg entirely for a concealed actor (Hidden/Invisible/
	// PhantomForm/GM @hide/@invis) — the safe default for commands that never
	// anonymize their own text. A command that has ALREADY built an
	// appropriately-anonymized RoomBroadcast for a still-concealed actor (e.g. GIVE's
	// "Something gives a sword to Bob." for an invisible giver) sets this true so
	// that text is sent as-is instead of being swallowed by the blanket suppression.
	ConcealedBroadcastOK bool `json:"-"`
	// GMOnlyEcho: RoomBroadcast and TargetMsg reach only GMs. Set on spells cast by
	// a GM under @invis (see gmSilentCast); overrides ConcealedBroadcastOK.
	GMOnlyEcho bool `json:"-"`
	// Whisper: targeted message to a specific player (only they see the content).
	WhisperTarget string `json:"-"`
	WhisperMsg    string `json:"-"`
	// TargetMsg: second-person message sent to the emote target (they see "X kicks you."
	// instead of the RoomBroadcast). The target is excluded from RoomBroadcast.
	TargetName string   `json:"-"`
	TargetMsg  []string `json:"-"`
	// GlobalBroadcast: sent to all online players.
	GlobalBroadcast []string `json:"-"`
	// GMBroadcast: sent to all online GMs.
	GMBroadcast []string `json:"-"`
	// GMChannelMsg: sent to every other GM listening on the @GM channel.
	GMChannelMsg    []string `json:"-"`
	GMChannelSender string   `json:"-"`
	// TelepathyMsg: telepathy message to send to telepathy-enabled players.
	TelepathyMsg    string `json:"-"`
	TelepathySender string `json:"-"`
	// CantMsg: thieves' cant — delivered only to players with Legerdemain 6+ (CanCant).
	CantMsg    string `json:"-"`
	CantSender string `json:"-"`
	// TargetNotFound: set by a spell-cast handler when it couldn't resolve a
	// target (bad name, typo, or none given) — the caster never actually spoke
	// the words, so doCastSpell rolls back the mana/PreparedSpell it already
	// consumed instead of burning the prepare on a fizzle that never happened.
	TargetNotFound bool `json:"-"`
	// Resisted: set by a spell-cast/psi-project handler when magicResisted/
	// psiResisted stopped the effect from landing. There is no such thing in
	// the original game as a spell "successfully casting" and then separately
	// being resisted — the target's resistance is a modifier on the SAME cast
	// roll, so a resisted cast is just a failed one. doCastSpell/doProjectPsi
	// use this to swap the "[Success: X%, Roll Y] Success!" readout they'd
	// otherwise unconditionally prepend for a "Failure." one, so the player
	// never sees a definitive "Success!" contradicted by a resist message
	// right after it.
	Resisted bool `json:"-"`
	// SpellNoEffect: the spell went off but did nothing (a cure on someone not
	// afflicted, a heal at full health, an undead-only spell on the living), so
	// it earns no alignment shift (spellAlignmentShift).
	SpellNoEffect bool `json:"-"`
	// LogEvent: optional event to log (type, detail).
	LogEventType   string `json:"-"`
	LogEventDetail string `json:"-"`
}

// extractOriginalArgs returns the original-case text after the first word of input.
func extractOriginalArgs(input string) string {
	trimmed := strings.TrimSpace(input)
	idx := strings.IndexByte(trimmed, ' ')
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(trimmed[idx+1:])
}

const maxInputLength = 500

// ProcessCommand parses and executes a player command.
func (e *GameEngine) ProcessCommand(ctx context.Context, player *Player, input string) (result *CommandResult) {
	unlock := e.lockPlayer(player)
	defer unlock()

	// Most XP sources outside combat (crafting, TEND, picking locks, script
	// AWARD, ...) just add to Experience; catch them all here so build points
	// and level update the moment the XP is earned, not at the next kill or
	// STATUS/EXP.
	xpBefore := player.Experience
	defer func() {
		if result == nil || player.Experience == xpBefore {
			return
		}
		result.PlayerState = player
		if msgs := e.applyXPChange(player); len(msgs) > 0 {
			result.Messages = append(result.Messages, msgs...)
			e.SavePlayer(ctx, player)
		}
	}()

	input = strings.TrimSpace(input)
	if input == "" {
		return &CommandResult{Messages: []string{"What would you like to do?"}}
	}
	if len(input) > maxInputLength {
		input = input[:maxInputLength]
	}

	// Lazily expire a timed melee-crit stun (3-6 sec, see doAttackMonster/
	// monsterAttackPlayer in combat.go) right when a command is processed,
	// rather than waiting for regen.go's once-a-minute tick to notice —
	// that was the only place player.Stunned got cleared, so a stun that
	// should last a few seconds could visibly pin the player for up to a
	// full minute (avg ~30s) while a monster's own stun clears within ~3s
	// via the monster AI tick (monsterTick, every 3 real sec).
	if player.Stunned && !player.StunExpiry.IsZero() && time.Now().After(player.StunExpiry) {
		player.Stunned = false
		player.StunExpiry = time.Time{}
	}
	// EMBROIDER / EMBELLISH replace-warning: YES, Y or NO answers an open question.
	if res := e.handleEmbroiderConfirm(ctx, player, input); res != nil {
		return res
	}

	// "." repeats the last command entered.
	if input == "." {
		if player.LastCommand == "" {
			return &CommandResult{Messages: []string{"You haven't entered a command yet."}}
		}
		input = player.LastCommand
	} else {
		player.LastCommand = input
	}

	// New player tutorial (tutorial.go): SKIP TUTORIAL and the gate sergeant's
	// own refusals first; afterwards, advance the lesson on what was done.
	if r := e.tutorialPreCommand(ctx, player, input); r != nil {
		return r
	}
	tutorialCarried := takeTutorialPending(player) // queued before this command
	defer func() { e.tutorialAfterCommand(ctx, player, input, result, tutorialCarried) }()

	player.breakStaleGuard()

	// Being carried is passive — any action the carried player takes breaks it,
	// unless they're dead or out cold: a corpse typing LOOK doesn't stir.
	stir := func() {
		if player.CarriedBy != "" && !player.isLimp() {
			e.breakCarryAsCarried(ctx, player, fmt.Sprintf("%s stirs and slips from your grip!", player.FirstName))
		}
	}
	e.endStaleCarry(ctx, player)
	stir()
	defer func() {
		e.endStaleCarry(ctx, player)
		if !player.Submitting {
			stir() // the command woke them
		}
	}()

	// Clean up stale follow state — if leader is no longer online, clear Following
	if player.Following != "" && e.sessions != nil {
		leaderOnline := false
		for _, p := range e.sessions.OnlinePlayers() {
			if p.FirstName == player.Following {
				leaderOnline = true
				break
			}
		}
		if !leaderOnline {
			e.removeFromGroup(player)
		}
	}

	// A withered leg (Wither Limb, 351) makes every move take longer.
	moveFrom := player.RoomNumber
	defer func() {
		if result != nil && player.RoomNumber != moveFrom && isWalkingCommand(input) {
			if line := witheredLegDelay(player); line != "" {
				result.Messages = append(result.Messages, line)
			}
		}
	}()

	isQuoteSpeech := strings.HasPrefix(input, "'") || strings.HasPrefix(input, "\"")
	isSayVerb := len(input) >= 3 && strings.EqualFold(input[:3], "say") && (len(input) == 3 || input[3] == ' ')

	// DEPART and REPORT must always work — they're the way out of (and the way
	// to tell us about) a stuck state, so no dead/unconscious/stun gate below
	// may block them. Neither handler checks roundtime either. GM characters
	// skip those gates entirely so they can always act, even while dead.
	firstVerb := ""
	if f := strings.Fields(input); len(f) > 0 {
		firstVerb = resolveVerb(strings.ToUpper(f[0]))
	}
	alwaysAllowed := firstVerb == "DEPART" || firstVerb == "REPORT" || player.IsGM

	// The Lockup holds its prisoners (law.go).
	if msg := jailRefusal(player, firstVerb); msg != "" {
		return &CommandResult{Messages: []string{msg}}
	}
	defer e.keepInJail(ctx, player)

	// Dead players can only DEPART, LOOK, WHO, QUIT, EXP, STATUS, HEALTH — unless
	// Speak with Dead (spell 311) has granted them the power of speech.
	if player.Dead && !alwaysAllowed {
		isSpeech := isQuoteSpeech || isSayVerb
		if !(isSpeech && player.SpeakWhileDead) {
			verb := strings.ToUpper(strings.Fields(input)[0])
			switch verb {
			case "DEPART", "LOOK", "WHO", "QUIT", "EXP", "EXPERIENCE", "STATUS", "HEALTH", "HELP":
				// allowed — fall through to normal processing
			default:
				return &CommandResult{Messages: []string{"You are dead and can't do much of anything. Type DEPART to allow Eternity, Inc. to retrieve you."}}
			}
		}
	}

	// Unconscious players (knocked out at exactly 0 body points — a hit that would have
	// driven them below 0 kills instead, see resolveDirectHitOutcome) can only LOOK, WHO,
	// QUIT, EXP, STATUS, HEALTH, HELP — no speech, no actions — until they're healed
	// back above 0 or natural regen gets them there (wakeFromUnconscious).
	if player.Unconscious && !alwaysAllowed {
		verb := strings.ToUpper(strings.Fields(input)[0])
		switch verb {
		case "LOOK", "WHO", "QUIT", "EXP", "EXPERIENCE", "STATUS", "HEALTH", "HELP":
			// allowed — fall through to normal processing
		default:
			return &CommandResult{Messages: []string{"You are unconscious and cannot do anything."}}
		}
	}

	// Stunned players (melee crit, summoned-creature backlash) can't take any
	// physical action until the stun wears off — LEGENDS.DOC: "you are unable to
	// attack or move again until the stun wears off." Allowlist rather than
	// blocklist so movement directions, room-script verbs and anything added
	// later default to blocked. Speech/telepathy and pure info commands stay
	// allowed; GM @commands are exempt.
	if player.Stunned && !alwaysAllowed && !isQuoteSpeech && !isSayVerb && !strings.HasPrefix(input, "@") {
		verb := resolveVerb(strings.ToUpper(strings.Fields(input)[0]))
		if !stunAllowedVerbs[verb] {
			return &CommandResult{Messages: []string{"You are stunned and cannot do that until the stun wears off!"}}
		}
	}
	// Warp Mind (psi_mental.go): "unable to attack, cast spells, use psionics or
	// perform other useful actions for the duration" — the same allowlist as a stun.
	if playerWarped(player) && !alwaysAllowed && !isQuoteSpeech && !isSayVerb && !strings.HasPrefix(input, "@") {
		verb := resolveVerb(strings.ToUpper(strings.Fields(input)[0]))
		if !stunAllowedVerbs[verb] {
			return &CommandResult{Messages: []string{"Your thoughts are too twisted to manage that!"}}
		}
	}

	// Handle speech: '<msg>, "<msg>, or SAY <msg>
	if isQuoteSpeech || isSayVerb {
		if player.IsSilenced() {
			return &CommandResult{Messages: []string{"You try to speak, but no sound comes out!"}}
		}
		if msg := formActionBlockMessage(player); msg != "" {
			return &CommandResult{Messages: []string{msg}}
		}
		var msg string
		if isQuoteSpeech {
			msg = input[1:]
		} else {
			msg = strings.TrimSpace(input[3:])
			if msg == "" {
				return &CommandResult{Messages: []string{"Say what?"}}
			}
		}
		verb := "say"
		thirdVerb := "says"
		if strings.HasSuffix(msg, "?") {
			verb = "ask"
			thirdVerb = "asks"
		} else if strings.HasSuffix(msg, "!") {
			verb = "exclaim"
			thirdVerb = "exclaims"
		}
		// Wolf form always speaks as growls/snarls (asks stays asks) and never
		// uses a custom SpeechAdverb — see the SpeechAdverb condition below.
		if player.WolfForm {
			switch thirdVerb {
			case "says":
				verb, thirdVerb = "growl", "growls"
			case "exclaims":
				verb, thirdVerb = "snarl", "snarls"
			}
		}
		// An undead ghoul (Raise Undead) rasps instead of saying.
		if player.speaksAsGhoul() && thirdVerb == "says" {
			verb, thirdVerb = "rasp", "rasps"
		}
		// An unemoted mechanoid intones everything — statements, questions and
		// exclamations alike (GM updates #22; captures: Warsprite intones, "do we
		// have any other kind ?") — overriding any custom speech pattern.
		unemoted := player.IsUnemoted() && !player.WolfForm
		if unemoted {
			verb, thirdVerb = "intone", "intones"
		}
		// Custom speech pattern overrides the verb (e.g., "says grimly", "squawks")
		if player.SpeechAdverb != "" && !player.WolfForm && !unemoted {
			// A concealed speaker (Hidden/Invisible/@hide/@invis) never leaks their name or
			// custom speech verb to onlookers — just the generic "Something says/asks/exclaims".
			roomLine := fmt.Sprintf("%s %ss, \"%s\"", player.DisplayNameCap(), player.SpeechAdverb, msg)
			if player.IsConcealed() {
				roomLine = fmt.Sprintf("Something %s, \"%s\"", thirdVerb, msg)
			}
			result := &CommandResult{
				Messages:      []string{fmt.Sprintf("You %s, \"%s\"", player.SpeechAdverb, msg)},
				RoomBroadcast: []string{roomLine},
				// roomLine is already anonymized above for a concealed speaker, so this
				// opts out of api.go's default choke-point suppression rather than
				// having the whole line (including the "Something says" fallback) dropped.
				ConcealedBroadcastOK: true,
			}
			// Run IFSAY scripts
			room := e.rooms[player.RoomNumber]
			if room != nil {
				sc := e.RunSayScripts(player, room, msg)
				if len(sc.Messages) > 0 {
					result.Messages = append(result.Messages, sc.Messages...)
				}
				if len(sc.RoomMsgs) > 0 {
					result.RoomBroadcast = append(result.RoomBroadcast, sc.RoomMsgs...)
				}
				if sc.MoveGroupTo > 0 {
					// Everything accumulated in RoomBroadcast so far (the SAY line itself,
					// plus any pre-move ECHO ALL/OTHERS) describes the room being left — a
					// script's own AFFECT+ECHO ALL idiom, if used, already broadcast the
					// arrival directly to the destination room during RunSayScripts above.
					result.OldRoom = player.RoomNumber
					result.OldRoomMsg = append(result.OldRoomMsg, result.RoomBroadcast...)
					result.RoomBroadcast = nil
					e.moveGroupToRoom(ctx, player.RoomNumber, sc.MoveGroupTo)
				} else if sc.MoveTo > 0 {
					e.applySayMove(ctx, player, sc, result)
				}
				e.SavePlayer(ctx, player)
				// PLREVENT/CONTPLREVENT-deferred actions (e.g. a multi-part scripted
				// reply) must be scheduled, or everything after the delay is lost.
				if len(sc.DeferredSegments) > 0 {
					e.scheduleScriptSegments(player, sc.DeferredSegments)
				}
			}
			e.sellPolicyOnRequest(ctx, player, msg, result)
			return result
		}
		roomLine := fmt.Sprintf("%s %s, \"%s\"", player.DisplayNameCap(), thirdVerb, msg)
		if player.IsConcealed() {
			roomLine = fmt.Sprintf("Something %s, \"%s\"", thirdVerb, msg)
		}
		result := &CommandResult{
			Messages:      []string{fmt.Sprintf("You %s, \"%s\"", verb, msg)},
			RoomBroadcast: []string{roomLine},
			// roomLine is already anonymized above for a concealed speaker, so this
			// opts out of api.go's default choke-point suppression rather than
			// having the whole line (including the "Something says" fallback) dropped.
			ConcealedBroadcastOK: true,
		}
		// Run IFSAY scripts
		room := e.rooms[player.RoomNumber]
		if room != nil {
			sc := e.RunSayScripts(player, room, msg)
			if len(sc.Messages) > 0 {
				result.Messages = append(result.Messages, sc.Messages...)
				e.Events.Publish("script", fmt.Sprintf("IFSAY triggered by %s in room %d: \"%s\"", player.FirstName, room.Number, msg))
			}
			if len(sc.RoomMsgs) > 0 {
				result.RoomBroadcast = append(result.RoomBroadcast, sc.RoomMsgs...)
			}
			if len(sc.GMMsgs) > 0 {
				result.GMBroadcast = append(result.GMBroadcast, sc.GMMsgs...)
			}
			if sc.MoveGroupTo > 0 {
				// Everything accumulated in RoomBroadcast so far (the SAY line itself,
				// plus any pre-move ECHO ALL/OTHERS) describes the room being left — a
				// script's own AFFECT+ECHO ALL idiom, if used, already broadcast the
				// arrival directly to the destination room during RunSayScripts above.
				result.OldRoom = player.RoomNumber
				result.OldRoomMsg = append(result.OldRoomMsg, result.RoomBroadcast...)
				result.RoomBroadcast = nil
				e.moveGroupToRoom(ctx, player.RoomNumber, sc.MoveGroupTo)
			} else if sc.MoveTo > 0 {
				e.applySayMove(ctx, player, sc, result)
			}
			e.SavePlayer(ctx, player)
			// PLREVENT/CONTPLREVENT-deferred actions (e.g. a multi-part scripted
			// reply) must be scheduled, or everything after the delay is lost.
			if len(sc.DeferredSegments) > 0 {
				e.scheduleScriptSegments(player, sc.DeferredSegments)
			}
		}
		e.sellPolicyOnRequest(ctx, player, msg, result)
		return result
	}

	parts := strings.Fields(strings.ToUpper(input))
	if len(parts) == 0 {
		return &CommandResult{Messages: []string{"What would you like to do?"}}
	}

	verb := parts[0]
	args := parts[1:]

	// GM commands (@ prefix) — silent fail if not GM, also check bot GM permission
	if strings.HasPrefix(verb, "@") {
		if !player.IsGM {
			return &CommandResult{Messages: []string{fmt.Sprintf("I don't understand \"%s\". Type HELP for commands.", strings.ToLower(input))}}
		}
		if player.IsBot && !player.BotGMAllowed {
			return &CommandResult{Messages: []string{"This bot does not have permission to use GM commands."}}
		}
		return e.processGMCommand(ctx, player, verb, args, input)
	}

	// Resolve verb abbreviations to canonical full form for ALL verbs.
	// This ensures IFPREVERB matching works regardless of abbreviation used.
	// Direction shortcuts map to both full name (for scripts) and short form (for movement).
	dirFullNames := map[string]string{
		"N": "NORTH", "S": "SOUTH", "E": "EAST", "W": "WEST",
		"NE": "NORTHEAST", "NW": "NORTHWEST", "SE": "SOUTHEAST", "SW": "SOUTHWEST",
		"U": "UP", "D": "DOWN", "O": "OUT",
	}
	dirMap := map[string]string{
		"N": "N", "NORTH": "N", "S": "S", "SOUTH": "S",
		"E": "E", "EAST": "E", "W": "W", "WEST": "W",
		"NE": "NE", "NORTHEAST": "NE", "NW": "NW", "NORTHWEST": "NW",
		"SE": "SE", "SOUTHEAST": "SE", "SW": "SW", "SOUTHWEST": "SW",
		"U": "U", "UP": "U", "D": "D", "DOWN": "D",
		"O": "O", "OUT": "O",
	}
	// Resolve the verb to its full canonical name for script matching
	canonicalVerb := verb
	if full, ok := dirFullNames[verb]; ok {
		canonicalVerb = full
	}

	if dir, ok := dirMap[verb]; ok {
		// Roundtime check BEFORE scripts: scripts may set roundtime as a post-move
		// penalty (EQUAL ROUNDTIME without CLEARVERB), so we must check here rather
		// than relying on doMove's check (which would see the newly-set expiry and block).
		if player.RoundTimeExpiry.After(time.Now()) {
			remaining := int(player.RoundTimeExpiry.Sub(time.Now()).Seconds()) + 1
			return &CommandResult{Messages: []string{fmt.Sprintf("[Wait %d seconds...]", remaining)}}
		}
		// Check for IFPREVERB scripts on the direction using canonical verb name
		room := e.rooms[player.RoomNumber]
		if room != nil {
			origRoom := player.RoomNumber // capture before scripts may MOVE the player
			sc := &ScriptContext{Player: player, Room: room, Engine: e, activeVerb: canonicalVerb, activeRef: "-1"}
			for _, block := range room.Scripts {
				if block.Type == "IFPREVERB" && len(block.Args) >= 2 {
					// Scripts name directions either way — IFPREVERB DOWN -1 or
					// IFPREVERB D -1 (38 short-form blocks, e.g. the Mullock Heaps
					// chute) — so match on the direction, not the spelling.
					if verbsMatch(strings.ToUpper(block.Args[0]), canonicalVerb) && block.Args[1] == "-1" {
						sc.execBlock(block)
					}
				}
			}
			// MOVEGROUP: move all players in this room to destination. This always
			// ends the command — moveGroupToRoom already sends the new room's look,
			// so there's no "You can't go that way." fallback (SALOON.SCR room 3176's
			// OUT has only ECHO OTHERS, which used to trigger it), and no doMove from
			// the new room.
			if sc.MoveGroupTo > 0 {
				return e.finishPreverbMoveGroup(ctx, player, sc)
			}
			if sc.Blocked || sc.MoveTo > 0 {
				result := &CommandResult{}
				result.Messages = append(result.Messages, sc.Messages...)
				result.RoomBroadcast = append(result.RoomBroadcast, sc.RoomMsgs...)
				if sc.MoveTo > 0 && !sc.Blocked {
					// Script provided a MOVE destination
					dest := e.rooms[sc.MoveTo]
					if dest != nil {
						player.RoomNumber = sc.MoveTo
						e.SavePlayer(ctx, player)
						lookResult := e.doLook(player)
						result.Messages = append(result.Messages, lookResult.Messages...)
						result.RoomName = lookResult.RoomName
						result.RoomDesc = lookResult.RoomDesc
						result.Exits = lookResult.Exits
						result.Items = lookResult.Items
						result.OldRoom = origRoom
						if len(sc.PreMoveMsgs) > 0 {
							result.OldRoomMsg = sc.PreMoveMsgs
						} else {
							// A scripted exit still names its direction ("X goes north."),
							// as an unscripted one does.
							exitMsg, _ := npcStyleMovementText(player, strings.ToLower(canonicalVerb))
							result.OldRoomMsg = []string{exitMsg}
						}
						result.RoomBroadcast = append(result.RoomBroadcast, fmt.Sprintf("%s arrives.", player.DisplayNameCap()))
						e.applyEntryScripts(ctx, player, dest, result)
					}
				} else if sc.MoveTo > 0 {
					// CLEARVERB + MOVE = script-controlled movement
					dest := e.rooms[sc.MoveTo]
					if dest != nil {
						player.RoomNumber = sc.MoveTo
						e.SavePlayer(ctx, player)
						lookResult := e.doLook(player)
						result.Messages = append(result.Messages, lookResult.Messages...)
						result.RoomName = lookResult.RoomName
						result.RoomDesc = lookResult.RoomDesc
						result.Exits = lookResult.Exits
						result.Items = lookResult.Items
						result.OldRoom = origRoom
						if len(sc.PreMoveMsgs) > 0 {
							result.OldRoomMsg = sc.PreMoveMsgs
						} else {
							// A scripted exit still names its direction ("X goes north."),
							// as an unscripted one does.
							exitMsg, _ := npcStyleMovementText(player, strings.ToLower(canonicalVerb))
							result.OldRoomMsg = []string{exitMsg}
						}
						result.RoomBroadcast = append(result.RoomBroadcast, fmt.Sprintf("%s arrives.", player.DisplayNameCap()))
						e.applyEntryScripts(ctx, player, dest, result)
					}
				}
				if len(result.Messages) == 0 {
					result.Messages = []string{"You can't go that way."}
				}
				return result
			}
			// Scripts ran but didn't block — movement proceeds. If scripts set a
			// roundtime (post-move penalty), temporarily clear it so doMove's own
			// roundtime check doesn't block the move, then restore it after.
			postMoveExpiry := player.RoundTimeExpiry
			postMoveRT := sc.RoundTimeSet
			if postMoveRT > 0 {
				player.RoundTimeExpiry = time.Time{}
			}
			var moveResult *CommandResult
			if len(sc.Messages) > 0 {
				moveResult = e.doMove(ctx, player, dir)
				moveResult.Messages = append(sc.Messages, moveResult.Messages...)
			} else {
				moveResult = e.doMove(ctx, player, dir)
			}
			if postMoveRT > 0 && postMoveExpiry.After(time.Now()) {
				player.RoundTimeExpiry = postMoveExpiry
				player.RoundTime = postMoveRT
				e.SavePlayer(ctx, player)
				if !messagesHaveRoundTime(moveResult.Messages) {
					moveResult.Messages = append(moveResult.Messages, fmt.Sprintf("[Round: %d sec]", postMoveRT))
				}
			}
			return moveResult
		}
		return e.doMove(ctx, player, dir)
	}

	// Resolve verb abbreviations — try exact match first, then unique prefix
	verb = resolveVerb(verb)

	// Room scripts for a bare verb the handler below wouldn't run them for
	// (see bare_verbs.go). Text from a non-blocking IFPREVERB block goes
	// ahead of the command's own output.
	if len(args) == 0 {
		res, preMsgs, preRoom := e.runBareVerbRoomScripts(ctx, player, verb)
		if res != nil {
			return res
		}
		if len(preMsgs) > 0 || len(preRoom) > 0 {
			defer func() {
				if result != nil {
					result.Messages = append(append([]string{}, preMsgs...), result.Messages...)
					result.RoomBroadcast = append(append([]string{}, preRoom...), result.RoomBroadcast...)
				}
			}()
		}
	}

	switch verb {
	case "LOOK", "EXAMINE", "INSPECT":
		if len(args) == 0 {
			return e.doLookFull(player)
		}
		return e.doLookAt(ctx, player, args)
	case "GO":
		return e.doGo(ctx, player, args)
	case "CLIMB":
		return e.doClimb(ctx, player, args)
	case "GET", "TAKE":
		return e.doGetEnhanced(ctx, player, verb, args)
	case "DROP":
		return e.doDrop(ctx, player, args)
	case "INVENTORY":
		return e.doInventoryEnhanced(player, strings.Join(args, " "))
	case "STATUS":
		if len(args) > 0 {
			t := strings.ToLower(strings.Join(args, " "))
			if t == "me" || t == "myself" || t == "self" {
				return e.doStatus(player)
			}
			if found := e.findPlayerInRoom(player, t); found != nil {
				return e.doStatus(found)
			}
			return &CommandResult{Messages: []string{"You don't see that person here."}}
		}
		return e.doStatus(player)
	case "HEAL":
		return e.doTend(ctx, player, args)
	case "HEALTH", "DIAGNOSE":
		if len(args) > 0 {
			t := strings.ToLower(strings.Join(args, " "))
			if t == "me" || t == "myself" || t == "self" {
				return e.doHealth(player)
			}
			if found := e.findPlayerInRoom(player, t); found != nil {
				return e.doHealth(found)
			}
			return &CommandResult{Messages: []string{"You don't see that person here."}}
		}
		return e.doHealth(player)
	case "FATIGUE":
		return e.doFatigue(player)
	case "WIELD":
		return e.doWield(ctx, player, args)
	case "UNWIELD":
		return e.doUnwield(ctx, player, args)
	case "WEAR":
		return e.doWear(ctx, player, args)
	case "REMOVE":
		return e.doRemove(ctx, player, args)
	case "OPEN":
		return e.doOpen(player, args)
	case "CLOSE":
		return e.doClose(player, args)
	case "SIT":
		if player.Position == 4 {
			return &CommandResult{Messages: []string{"You are flying and have nothing to sit on! Type LAND first."}}
		}
		if player.Position == 1 {
			return &CommandResult{Messages: []string{"You are already sitting."}}
		}
		wasLaying := player.Position == 2
		player.Position = 1
		if wasLaying {
			return e.doPositionWithScripts(ctx, player, verb, "You sit up.", fmt.Sprintf("%s sits up.", player.DisplayNameCap()))
		}
		return e.doPositionWithScripts(ctx, player, verb, "You sit down.", fmt.Sprintf("%s sits down.", player.DisplayNameCap()))
	case "STAND":
		if player.Position == 4 {
			return &CommandResult{Messages: []string{"You are flying! Type LAND first."}}
		}
		if player.Position == 0 {
			return &CommandResult{Messages: []string{"You are already standing."}}
		}
		// Snared while down (e.g. Plant Snare) holds a laying player down until
		// it wears off or Freedom (505) removes it — mirrors how a knocked-down,
		// webbed/tentacled monster stays down until the snare itself expires
		// (see monsterTick in combat.go). Doesn't block SIT/KNEEL/LAY — roots
		// around your feet stop you rising, not settling into another position.
		if player.Position == 2 && len(player.Entangles) > 0 {
			return &CommandResult{Messages: []string{fmt.Sprintf("You are bound by %s and cannot stand up!", entangleNoun(player.Entangles[0]))}}
		}
		player.Position = 0
		player.KnockedDown = false // "a -50 penalty ... until you stand up again" — LEGENDS.DOC
		// A heavy load makes it a struggle (encumbrance.go).
		selfMsg, roomMsg, strainRT := e.standUpMessages(player)
		res := e.doPositionWithScripts(ctx, player, verb, selfMsg, roomMsg)
		if strainRT > 0 && res != nil {
			rt := applyRoundTime(player, strainRT)
			player.RoundTimeExpiry = time.Now().Add(time.Duration(rt) * time.Second)
			res.Messages = append(res.Messages, fmt.Sprintf(" [Round: %d sec]", rt))
		}
		return res
	case "KNEEL":
		if player.Position == 4 {
			return &CommandResult{Messages: []string{"You are flying and have nothing to kneel on! Type LAND first."}}
		}
		if player.Position == 3 {
			return &CommandResult{Messages: []string{"You are already kneeling."}}
		}
		player.Position = 3
		return e.doPositionWithScripts(ctx, player, verb, "You kneel down.", fmt.Sprintf("%s kneels down.", player.DisplayNameCap()))
	case "LAY":
		if len(args) > 0 {
			return e.doLayCarried(ctx, player, args)
		}
		if player.Position == 4 {
			return &CommandResult{Messages: []string{"You are flying and have nothing to lie on! Type LAND first."}}
		}
		if player.Position == 2 {
			return &CommandResult{Messages: []string{"You are already lying down."}}
		}
		player.Position = 2
		return e.doPositionWithScripts(ctx, player, verb, "You lie down.", fmt.Sprintf("%s lies down.", player.DisplayNameCap()))
	case "PRAY":
		return e.doPray(player)
	case "BRIEF":
		player.BriefMode = true
		return &CommandResult{Messages: []string{"Brief mode on."}}
	case "FULL":
		player.BriefMode = false
		return &CommandResult{Messages: []string{"Full descriptions on."}}
	case "PROMPT":
		player.PromptMode = !player.PromptMode
		if player.PromptMode {
			return &CommandResult{Messages: []string{"Status prompt on."}}
		}
		return &CommandResult{Messages: []string{"Status prompt off."}}
	case "WHO":
		return e.doWho(player)
	case "SKILLS":
		return e.doSkillsList(player)
	case "WEALTH":
		return &CommandResult{Messages: e.wealthLines(player)}
	case "COUNT":
		if len(args) > 0 && strings.ToUpper(args[0]) == "MONEY" {
			return &CommandResult{
				Messages:      append([]string{"You count your money."}, e.wealthLines(player)...),
				RoomBroadcast: []string{fmt.Sprintf("%s counts %s money.", player.DisplayName(), player.Possessive())},
			}
		}
		return &CommandResult{Messages: []string{"Count what?"}}
	case "EXPERIENCE", "EXP":
		// Recalc to make sure BP is current
		recalcBuildPoints(player)
		spentBP := playerBPSpent(player)
		totalBP := player.BuildPoints + spentBP
		xpUntilNext := xpUntilNextBuildPoint(player)
		return &CommandResult{Messages: []string{
			fmt.Sprintf("Experience: %d", player.Experience),
			fmt.Sprintf("Build Points to date: %d", totalBP),
			fmt.Sprintf("Unspent Build Points: %d", player.BuildPoints),
			fmt.Sprintf("Experience Points until next Build Point: %d", xpUntilNext),
		}}
	case "INFO":
		return e.doInfo(player)
	case "TIME":
		moonPhases := []string{"new", "waxing crescent", "first quarter", "waxing gibbous", "full", "waning gibbous", "last quarter", "waning crescent"}
		greatMoon := moonPhases[GameDay()%8]
		phulcrus := moonPhases[(GameDay()+4)%8]
		return &CommandResult{Messages: []string{
			fmt.Sprintf("It is %s (Year of the Wyrm).", GameDateText()),
			fmt.Sprintf("It is %s. The season is %s.", TimePeriod(), SeasonName()),
			fmt.Sprintf("The Great Moon is %s and Phulcrus is %s.", greatMoon, phulcrus),
		}}
	case "DATECVT":
		return e.doDateCvt(args)
	case "WEATHER":
		return e.doWeather(player)
	case "PAY":
		if res := e.payFine(ctx, player, args); res != nil {
			return res
		}
		return e.doPay(ctx, player)
	case "WHISPER":
		return e.doWhisper(player, args, input)
	case "SAYTO":
		return e.doSayTo(player, args, input)
	case "CONTACT":
		return e.doContact(player, args, input)
	case "YELL":
		return e.doYell(player, args, input)
	case "GIVE":
		return e.doGive(ctx, player, args)
	case "EAT":
		return e.doEat(ctx, player, args)
	case "SPEECH":
		return &CommandResult{Messages: []string{"Speech patterns are set by gamemasters. Ask a GM if you'd like a custom speech style."}}
	case "QUIT":
		result := &CommandResult{Messages: []string{"You fade from the Shattered Realms..."}, Quit: true}
		// GMs log in and out frequently for admin work — skip the announcement for
		// them regardless of GMInvis/GMHidden, matching the entry/disconnect paths.
		if !player.GMInvis && !player.GMHidden && !player.IsGM {
			result.GlobalBroadcast = []string{fmt.Sprintf("** %s has just left the Realms.", player.DisplayNameCap())}
		}
		return result
	case "HELP":
		return e.doHelp(args)
	case "ADVICE":
		if len(args) > 0 {
			switch strings.ToUpper(args[0]) {
			case "HINTS":
				return &CommandResult{Messages: adviceHints}
			case "CRAFTING":
				return e.doAdviceCrafting(player)
			}
		}
		return &CommandResult{Messages: []string{
			"Welcome, adventurer! Here are some tips:",
			"- Use LOOK to examine your surroundings",
			"- Move with N, S, E, W, NE, NW, SE, SW, or GO <portal>",
			"- GET and DROP items, WIELD weapons, WEAR armor",
			"- Check your STATUS, HEALTH, INVENTORY, and WEALTH",
			"- Type HELP for a full command list",
			"- Type ADVICE HINTS for newcomer hints, or ADVICE CRAFTING for crafting tips",
		}}
	case "HOLD":
		// HOLD <player> → group hold; otherwise fallthrough to emote
		if len(args) > 0 {
			target := strings.ToLower(strings.Join(args, " "))
			if found := e.findPlayerInRoom(player, target); found != nil {
				return e.doHold(player, found)
			}
		}
		return e.doRoomVerbScriptsThenEmote(player, verb, args)
	case "SING":
		// If args provided, treat as SAY variant with sing/sings
		if len(args) > 0 {
			if player.IsSilenced() {
				return &CommandResult{Messages: []string{"You try to sing, but no sound comes out!"}}
			}
			if msg := formActionBlockMessage(player); msg != "" {
				return &CommandResult{Messages: []string{msg}}
			}
			text := extractOriginalArgs(input)
			adverb := ""
			if player.SpeechAdverb != "" {
				adverb = player.SpeechAdverb + " "
			}
			// Support \ as line break for poetry/songs, same as RECITE
			lines := strings.Split(text, "\\")
			var selfMsgs, roomMsgs []string
			for i, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				if i == 0 {
					selfMsgs = append(selfMsgs, fmt.Sprintf("You %ssing, \"%s", adverb, line))
					roomMsgs = append(roomMsgs, fmt.Sprintf("%s %ssings, \"%s", player.DisplayNameCap(), adverb, line))
				} else {
					selfMsgs = append(selfMsgs, fmt.Sprintf("  %s", line))
					roomMsgs = append(roomMsgs, fmt.Sprintf("  %s", line))
				}
			}
			if len(selfMsgs) > 0 {
				selfMsgs[len(selfMsgs)-1] += "\""
				roomMsgs[len(roomMsgs)-1] += "\""
			}
			return &CommandResult{Messages: selfMsgs, RoomBroadcast: roomMsgs}
		}
		return e.doRoomVerbScriptsThenEmote(player, verb, args)
	case "PLAY":
		// Let a named item's own script (e.g. item 631's IFPREVERB PLAY -1, which
		// distinguishes wielded vs not-wielded) run before falling back to the generic
		// instrument flavor text below.
		room := e.rooms[player.RoomNumber]
		if len(args) > 0 {
			target := strings.ToLower(strings.Join(args, " "))
			if result := e.runVerbScriptsForTarget(ctx, player, room, "PLAY", target); result != nil {
				return result
			}
		} else if player.Wielded != nil {
			// Bare "PLAY" with no target: a player playing their wielded instrument
			// shouldn't have to name it too — give its own script (e.g. item 968's
			// harp, which tracks a whole ITEMVAL1 tune state machine via CONCENTRATE)
			// the same chance to react as "PLAY <item>" gets above, before falling
			// back to the generic instrument flavor text below.
			if wDef := e.items[player.Wielded.Archetype]; wDef != nil {
				target := strings.ToLower(e.getItemNounName(wDef))
				if result := e.runVerbScriptsForTarget(ctx, player, room, "PLAY", target); result != nil {
					return result
				}
			}
		}
		// If wielding an instrument, produce special music output
		if player.Wielded != nil {
			wDef := e.items[player.Wielded.Archetype]
			if wDef != nil {
				wieldedNoun := strings.ToLower(e.getItemNounName(wDef))
				wieldedFullName := e.formatItemNameNoArticle(wDef, player.Wielded.Adj1, player.Wielded.Adj2, player.Wielded.Adj3, player.Wielded.Tail)
				instruments := []string{"harp", "lyre", "violin", "flute", "drum", "horn", "lute"}
				for _, inst := range instruments {
					if strings.Contains(wieldedNoun, inst) || strings.Contains(strings.ToLower(wieldedFullName), inst) {
						return &CommandResult{
							Messages:      []string{fmt.Sprintf("You play your %s, filling the air with beautiful music.", wieldedFullName)},
							RoomBroadcast: []string{fmt.Sprintf("%s plays %s, filling the air with beautiful music.", player.DisplayName(), wieldedFullName)},
						}
					}
				}
			}
		}
		return e.doRoomVerbScriptsThenEmote(player, verb, args)
	case "TAP":
		// If wielding a staff in a dark room, produce light flavor text
		if player.Wielded != nil {
			wDef := e.items[player.Wielded.Archetype]
			if wDef != nil {
				wieldedNoun := strings.ToLower(e.getItemNounName(wDef))
				wieldedFullName := e.formatItemName(wDef, player.Wielded.Adj1, player.Wielded.Adj2, player.Wielded.Adj3, player.Wielded.Tail)
				if strings.Contains(wieldedNoun, "staff") || strings.Contains(strings.ToLower(wieldedFullName), "staff") {
					room := e.rooms[player.RoomNumber]
					isDark := room != nil && (room.Terrain == "CAVE" || room.Terrain == "DEEPCAVE" || room.Terrain == "UNDERGROUND")
					if isDark {
						return &CommandResult{
							Messages: []string{
								"You rap your staff on the ground.",
								"A small orb of light appears and floats beside you.",
								// NOTE: full light system integration pending — this is flavor text only for now
							},
							RoomBroadcast: []string{fmt.Sprintf("%s raps %s staff on the ground. A small orb of light appears.", player.DisplayName(), player.Possessive())},
						}
					}
				}
			}
		}
		// If args provided, check item interaction first
		if len(args) > 0 {
			return e.doItemInteraction(ctx, player, "TAP", args)
		}
		return e.doRoomVerbScriptsThenEmote(player, verb, args)
	// Roleplay verbs — dispatched via emote table
	case "PICK":
		if len(args) > 0 {
			return e.doPickLock(ctx, player, args)
		}
		return e.doEmoteWithScripts(ctx, player, verb, args)
	case "WAVE":
		if len(args) > 0 {
			result := e.doItemInteraction(ctx, player, verb, args)
			if result != nil && len(result.Messages) > 0 && result.Messages[0] != "You don't see that here." {
				return result
			}
		}
		return e.doRoomVerbScriptsThenEmote(player, verb, args)
	case "WRITE":
		// "WRITE <item> WITH <text>" inscribes a WRITEABLE item (item 940's plain
		// note, etc.) for later READ — see doWriteNote. It returns nil for anything
		// that doesn't actually look like that (no target found, no "with" clause),
		// so plain "WRITE" or freeform "write furiously" keep working as the
		// original roleplay emote below.
		if len(args) > 0 {
			// WRITE <scroll> WITH <ink> finishes a scribed scroll (scribe.go).
			if result := e.doWriteScroll(ctx, player, args); result != nil {
				return result
			}
			result := e.doWriteNote(ctx, player, args, input)
			if result != nil {
				return result
			}
		}
		return e.doRoomVerbScriptsThenEmote(player, verb, args)
	case "SMILE", "BOW", "CURTSEY", "CURTSY", "NOD", "LAUGH", "CHUCKLE",
		"GRIN", "FROWN", "SIGH", "SHRUG", "WINK", "CRY", "DANCE",
		"HUG", "KISS", "POKE", "TICKLE", "SLAP", "HOWL",
		"PACE", "FIDGET", "SHIVER", "SNORT", "GROAN", "MUMBLE",
		"BABBLE", "BEAM", "SWOON", "TOAST", "SHUDDER", "POINT",
		"KICK", "KNOCK", "PET", "PUNCH", "SPIT",
		"GAZE", "GLARE", "SCOWL", "COMFORT", "YAWN",
		"BLINK", "BLUSH", "CRINGE", "CUDDLE", "COUGH", "FURROW",
		"GASP", "GIGGLE", "GRIMACE", "GROWL", "GULP", "JUMP",
		"LEAN", "NUZZLE", "PANT", "PONDER", "POUT", "ROLL",
		"SCREAM", "SMIRK", "SNICKER", "SALUTE", "STRETCH",
		"TWIRL", "WINCE", "WHISTLE", "MUTTER", "CARESS", "NUDGE",
		"ARCH", "RAISE", "HEAD", "SCRATCH", "CLAP",
		// Additional emotes
		"LICK", "NIBBLE", "BARK", "CLAW", "CURSE", "DUCK", "FUCK", "HISS",
		"HULA", "JIG", "MOAN", "MASSAGE", "PINCH",
		"PURR", "ROAR", "SNARL", "SNUGGLE", "WAG", "WAIT",
		"YOWL", "STOMP", "APPLAUD", "PEER", "GRUNT", "DIP",
		"HANDRAISE", "HANDSHAKE", "HEADSHAKE", "GESTURE",
		// Wolf-form-only emotes (no-op human-side fallback via generic emote)
		"SHAKE", "PAW", "POUNCE",
		// Additional self-emotes
		"FUME", "SQUINT", "HUM", "SNIFFLE", "SLOUCH", "SNORE", "SNEEZE",
		"STARE", "PUCKER", "CRACK", "BOUNCE", "STRIKE", "CLUTCH",
		"WIPE", "GRIT", "TOSS", "ATTENTION", "TONGUE", "WRINKLE", "PUFF",
		"DIZZY", "BAT", "FLAIL", "WAKE", "SOB",
		// Race-specific emotes (handled by race check in processEmote)
		"FLICK", "BARE", "SPREAD", "FOLD", "SWISH",
		"RUBEARS", "PULLBEARD", "SCENT", "WHINE", "DROOP", "CHASE",
		"BEEP", "CLICK", "BUZZ":
		return e.doEmoteWithScripts(ctx, player, verb, args)
	case "ACT":
		if len(args) == 0 {
			return &CommandResult{Messages: []string{"Act how?"}}
		}
		action := extractOriginalArgs(input)
		// DisplayNameCap covers Mist/Slime/Wolf Form and disguises ("A slime sloshes
		// around" rather than the player's real name), same as everywhere else those
		// forms mask identity.
		actName := player.DisplayNameCap()
		var selfMsg string
		if player.ActBrief {
			selfMsg = fmt.Sprintf("%s %s", actName, action)
		} else {
			selfMsg = fmt.Sprintf("(%s %s)", actName, action)
		}
		// RoomBroadcast always uses the parenthesized form; each viewer's own
		// ActBrief preference strips the parens in filterBroadcastForPlayer.
		broadcastMsg := fmt.Sprintf("(%s %s)", actName, action)
		return &CommandResult{Messages: []string{selfMsg}, RoomBroadcast: []string{broadcastMsg}}
	case "EMOTE", "UNEMOTE":
		result := e.doEmoteMode(player, verb == "EMOTE")
		e.SavePlayer(ctx, player)
		return result
	case "RECITE":
		if len(args) == 0 {
			return &CommandResult{Messages: []string{"Recite what?"}}
		}
		if player.IsSilenced() {
			return &CommandResult{Messages: []string{"You try to recite, but no sound comes out!"}}
		}
		if msg := formActionBlockMessage(player); msg != "" {
			return &CommandResult{Messages: []string{msg}}
		}
		text := extractOriginalArgs(input)
		text = strings.Trim(text, "'\"")
		// Support \ as line break for poetry/songs
		lines := strings.Split(text, "\\")
		var selfMsgs, roomMsgs []string
		for i, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if i == 0 {
				selfMsgs = append(selfMsgs, fmt.Sprintf("You recite, '%s", line))
				roomMsgs = append(roomMsgs, fmt.Sprintf("%s recites, '%s", player.DisplayNameCap(), line))
			} else {
				selfMsgs = append(selfMsgs, fmt.Sprintf("  %s", line))
				roomMsgs = append(roomMsgs, fmt.Sprintf("  %s", line))
			}
		}
		if len(selfMsgs) > 0 {
			selfMsgs[len(selfMsgs)-1] += "'"
			roomMsgs[len(roomMsgs)-1] += "'"
		}
		return &CommandResult{Messages: selfMsgs, RoomBroadcast: roomMsgs}
	case "READ":
		if e.tooDarkToSee(player) { // darkness.go
			return tooDarkResult()
		}
		return e.doRead(player, args)
	case "SEARCH":
		if e.tooDarkToSee(player) {
			return tooDarkResult()
		}
		if player.RoundTimeExpiry.After(time.Now()) {
			remaining := int(player.RoundTimeExpiry.Sub(time.Now()).Seconds()) + 1
			return &CommandResult{Messages: []string{fmt.Sprintf("[Wait %d seconds...]", remaining)}}
		}
		if len(args) > 0 {
			// Try to search a dead monster first
			if result := e.doSearchMonster(ctx, player, args); result != nil {
				return result
			}
			return e.doItemInteraction(ctx, player, verb, args)
		}
		// A room's bare SEARCH script that ends in CLEARVERB (e.g. KARTHEM.SCR
		// room 3404's "careful search", with its own round time) replaces the
		// generic search instead of following it.
		if room := e.rooms[player.RoomNumber]; room != nil {
			if sc := e.RunRoomVerbScripts(player, room, "SEARCH"); sc.Blocked {
				if len(sc.DeferredSegments) > 0 {
					e.scheduleScriptSegments(player, sc.DeferredSegments)
				}
				if sc.NeedsSave {
					e.SavePlayer(ctx, player)
				}
				return &CommandResult{Messages: sc.Messages, RoomBroadcast: sc.RoomMsgs, GMBroadcast: sc.GMMsgs, PlayerState: player}
			}
		}
		// Bare SEARCH: scan the area for hidden players
		searchRT := applyRoundTime(player, 5)
		player.RoundTimeExpiry = time.Now().Add(time.Duration(searchRT) * time.Second)
		msgs := []string{"You search the area.", fmt.Sprintf("[Round: %d sec]", searchRT)}
		concealBonus := e.hideConcealmentBonus(player.RoomNumber, player)
		var revealed []string
		if e.sessions != nil {
			for _, p := range e.sessions.OnlinePlayers() {
				if p.RoomNumber == player.RoomNumber && p.Hidden && !p.EtherealActive && p.FirstName != player.FirstName {
					if rand.Intn(100) < searchFindChance(player, p, concealBonus) {
						p.Hidden = false
						revealed = append(revealed, p.FirstName)
					}
				}
			}
		}
		if len(revealed) > 0 {
			for _, name := range revealed {
				msgs = append(msgs, fmt.Sprintf("You discover %s hiding here!", name))
			}
		}
		// Hidden creatures (HIDESKILL) can be found the same way.
		monMsgs, roomBroadcast := e.exposeHiddenMonsters(player, false)
		msgs = append(msgs, monMsgs...)
		// Run room bare-verb SEARCH scripts (e.g. IFVERB SEARCH -1 to echo hidden items)
		if room := e.rooms[player.RoomNumber]; room != nil {
			sc := e.RunRoomVerbScripts(player, room, "SEARCH")
			msgs = append(msgs, sc.Messages...)
			roomBroadcast = append(roomBroadcast, sc.RoomMsgs...)
		}
		return &CommandResult{Messages: msgs, RoomBroadcast: roomBroadcast}
	case "RUB":
		if len(args) > 0 {
			if part := strings.ToLower(args[len(args)-1]); part == "back" || part == "foot" || part == "feet" {
				return e.processRubPart(player, args[:len(args)-1], part)
			}
		}
		result := e.doItemInteraction(ctx, player, verb, args)
		if result != nil && len(result.Messages) > 0 && result.Messages[0] != "You don't see that here." {
			return result
		}
		return e.doRoomVerbScriptsThenEmote(player, verb, args)
	case "POP", "RIP", "LIFT", "PRY", "UNWRAP":
		// Script-only verbs: they do nothing on their own, but items define IFPREVERB
		// blocks for them (the balloon's RIP in ITEM1.SCR, FALLFEST.SCR's POP,
		// HALLOWEEN2026.SCR's LIFT/PRY SLAB, and FEASTITEMS.SCR's UNWRAP PRESENT). A trailing "with <tool>" ("pry slab with
		// prybar") is dropped — the scripts check IFCARRY for the tool themselves.
		for i, a := range args {
			if strings.EqualFold(a, "with") && i > 0 {
				args = args[:i]
				break
			}
		}
		return e.doItemInteraction(ctx, player, verb, args)
	case "PULL", "PUSH", "TWIST", "TOUCH", "DIG", "USE", "THUMP":
		result := e.doItemInteraction(ctx, player, verb, args)
		// If item interaction found nothing, fall back to emote for verbs that have emote entries
		if result != nil && len(result.Messages) > 0 && result.Messages[0] != "You don't see that here." {
			return result
		}
		if verb == "THUMP" || verb == "TOUCH" || verb == "PULL" {
			return e.doRoomVerbScriptsThenEmote(player, verb, args)
		}
		return result
	case "TURN":
		if result := e.doTurnPage(ctx, player, args); result != nil {
			return result
		}
		return e.doItemInteraction(ctx, player, verb, args)
	case "RECALL":
		if len(args) == 0 {
			return e.doRoomRecall(player)
		}
		return e.doItemInteraction(ctx, player, verb, args)
	case "CONCENTRATE":
		// "CONCENTRATE ON TREE" (the feast tree, FEASTITEMS.SCR) names the
		// same item as "CONCENTRATE TREE".
		if len(args) > 1 && strings.EqualFold(args[0], "on") {
			args = args[1:]
		}
		if len(args) > 0 {
			return e.doItemInteraction(ctx, player, verb, args)
		}
		return &CommandResult{Messages: []string{"You concentrate deeply."}}
	case "BROWSE":
		return e.doBrowse(player, args)
	case "MAKERSMARK":
		return e.doMakersMark(ctx, player, input)
	case "BOOTH":
		return e.doBooth(ctx, player, args, input)
	case "BUY", "ORDER":
		return e.doBuy(ctx, player, args)
	case "SELL":
		if len(args) >= 2 && strings.ToUpper(args[0]) == "ALL" {
			noun := strings.ToLower(strings.Join(args[1:], " "))
			return e.doSellAll(ctx, player, noun)
		}
		return e.doSell(ctx, player, args)
	case "NOSELL":
		return e.doNoSell(ctx, player, args)
	case "APPRAISE":
		return e.doAppraise(ctx, player, args)
	case "DRINK", "SIP":
		return e.doDrink(ctx, player, args)
	case "LIGHT":
		return e.doLight(ctx, player, args, true)
	case "EXTINGUISH", "DOUSE":
		return e.doLight(ctx, player, args, false)
	case "FLIP":
		return e.doFlip(ctx, player, args)
	case "LATCH":
		return e.doLatch(player, args, true)
	case "UNLATCH":
		return e.doLatch(player, args, false)
	case "DEPOSIT":
		return e.doDeposit(ctx, player, args)
	case "WITHDRAW":
		return e.doWithdraw(ctx, player, args)
	case "TRAIN":
		return e.doTrainWithBP(ctx, player, args)
	case "MINE":
		return e.doMineReal(ctx, player, args)
	case "FORAGE":
		return e.doForageReal(ctx, player)
	case "SMELT":
		return e.doSmelt(ctx, player, args)
	case "CRAFT", "FORGE":
		return e.doCraft(ctx, player, args)
	case "DYE":
		return e.doDye(ctx, player, args)
	case "BREW":
		return e.doBrew(ctx, player, args)
	case "ANALYZE":
		return e.doAnalyze(ctx, player, args)
	case "WEAVE":
		return e.doCraft(ctx, player, args) // weave uses same craft logic at LOOM
	case "WORK":
		return e.doWork(ctx, player, args)
	case "REPAIR":
		return e.doRepair(ctx, player, args)
	case "ENCRUST":
		return e.doEncrust(ctx, player, args)
	case "REINFORCE":
		return e.doReinforce(ctx, player, args)
	case "INLAY":
		return e.doInlay(ctx, player, args)
	case "INSET":
		return e.doInset(ctx, player, args)
	case "ENGRAVE":
		return e.doEngrave(ctx, player, args, input)
	case "EMBROIDER":
		return e.doEmbroider(ctx, player, args, input)
	case "EMBELLISH":
		return e.doEmbellish(ctx, player, args, input)
	// === MOVEMENT/STEALTH ===
	case "HIDE":
		return e.doHide(ctx, player)
	case "REVEAL", "UNHIDE":
		if !player.Hidden {
			return &CommandResult{Messages: []string{"You are not hidden."}}
		}
		player.Hidden = false
		e.SavePlayer(ctx, player)
		return &CommandResult{
			Messages:      []string{"You reveal yourself."},
			RoomBroadcast: []string{fmt.Sprintf("%s reveals themselves.", player.DisplayName())},
		}
	case "SNEAK":
		return e.doSneak(ctx, player, args)
	case "FLY":
		return e.doFly(ctx, player)
	case "ASCEND", "DESCEND":
		if player.Position != 4 {
			return &CommandResult{Messages: []string{fmt.Sprintf("You must be flying to %s.", strings.ToLower(verb))}}
		}
		exitKey := "ABOVE"
		cantMsg := "There is nowhere to ascend to from here."
		if verb == "DESCEND" {
			exitKey = "BELOW"
			cantMsg = "There is nowhere to descend to from here."
		}
		flyRoom := e.rooms[player.RoomNumber]
		if flyRoom == nil {
			return &CommandResult{Error: "You are nowhere!"}
		}
		// Run IFPREVERB ASCEND/DESCEND -1 scripts before attempting movement.
		flyOrigRoom := player.RoomNumber
		flySC := &ScriptContext{Player: player, Room: flyRoom, Engine: e, activeVerb: verb, activeRef: "-1"}
		for _, block := range flyRoom.Scripts {
			if block.Type == "IFPREVERB" && len(block.Args) >= 2 &&
				strings.ToUpper(block.Args[0]) == verb && block.Args[1] == "-1" {
				flySC.execBlock(block)
			}
		}
		if flySC.MoveGroupTo > 0 {
			return e.finishPreverbMoveGroup(ctx, player, flySC)
		}
		if flySC.Blocked || flySC.MoveTo > 0 {
			flyResult := &CommandResult{}
			flyResult.Messages = append(flyResult.Messages, flySC.Messages...)
			flyResult.RoomBroadcast = append(flyResult.RoomBroadcast, flySC.RoomMsgs...)
			if flySC.MoveTo > 0 && !flySC.Blocked {
				if flyDest := e.rooms[flySC.MoveTo]; flyDest != nil {
					player.RoomNumber = flySC.MoveTo
					e.SavePlayer(ctx, player)
					flyLook := e.doLook(player)
					flyResult.Messages = append(flyResult.Messages, flyLook.Messages...)
					flyResult.RoomName = flyLook.RoomName
					flyResult.RoomDesc = flyLook.RoomDesc
					flyResult.Exits = flyLook.Exits
					flyResult.Items = flyLook.Items
					flyResult.OldRoom = flyOrigRoom
					flyDir := "upward"
					if verb == "DESCEND" {
						flyDir = "downward"
					}
					flyExit, _ := npcStyleMovementText(player, flyDir)
					flyResult.OldRoomMsg = []string{flyExit}
					flyResult.RoomBroadcast = append(flyResult.RoomBroadcast, fmt.Sprintf("%s arrives.", player.DisplayNameCap()))
					e.applyEntryScripts(ctx, player, flyDest, flyResult)
				}
			}
			if len(flyResult.Messages) == 0 {
				flyResult.Messages = []string{cantMsg}
			}
			return flyResult
		}
		if _, hasExit := flyRoom.Exits[exitKey]; !hasExit {
			if verb == "DESCEND" {
				// LEGENDS.DOC: "When at your lowest altitude already this causes
				// you to land." (no equivalent ceiling behavior is documented for
				// ASCEND, which keeps the plain cantMsg error above.)
				player.Position = 0
				e.SavePlayer(ctx, player)
				return &CommandResult{
					Messages:      []string{"You are at your lowest possible altitude, so you land."},
					RoomBroadcast: []string{fmt.Sprintf("%s lands.", player.DisplayName())},
				}
			}
			return &CommandResult{Messages: []string{cantMsg}}
		}
		return e.doMove(ctx, player, exitKey)
	case "LAND":
		if player.Position != 4 {
			return &CommandResult{Messages: []string{"You aren't flying."}}
		}
		player.Position = 0
		e.SavePlayer(ctx, player)
		return &CommandResult{Messages: []string{"You land."}, RoomBroadcast: []string{fmt.Sprintf("%s lands.", player.DisplayName())}}
	// === ITEM INTERACTION ===
	case "PUT", "PLACE":
		return e.doPut(ctx, player, args)
	case "DUMP":
		return e.doDump(ctx, player, args)
	case "FILL":
		return e.doFill(ctx, player, args)
	case "MARK":
		return e.doMark(ctx, player, args)
	case "UNDRESS":
		return e.doUndress(ctx, player)
	case "SKIN":
		if e.tooDarkToSee(player) { // original: "skin mu" / "It is too dark to do that."
			return tooDarkResult()
		}
		return e.doSkin(ctx, player, args)
	// === INFO ===
	case "BALANCE":
		return e.doBalance(player)
	case "SPELL":
		return e.doSpellList(player)
	case "UNPROMPT":
		player.PromptMode = false
		e.SavePlayer(ctx, player)
		return &CommandResult{Messages: []string{"Prompt indicators off."}}
	case "VERSION", "NEWS", "NOTES":
		return &CommandResult{Messages: []string{"Legends of Future Past v" + GameVersion}}
	case "CREDITS":
		return &CommandResult{Messages: []string{
			"",
			"  LEGENDS OF FUTURE PAST",
			"  ======================",
			"",
			"  Original Game (1992-1999)",
			"  Copyright (c) 1992-1999 Inner Circle Software / NovaLink USA Corp",
			"",
			"  Created & Programmed by .... Jon Radoff",
			"  Additional Programming ..... Ichiro Lambe",
			"  Co-Producer ................ Angela Bull",
			"  Legends Manager ............ Gary Whitten",
			"  World Building ............. Gary Whitten, David Goodman,",
			"                               Tony Spataro, Stacy Jannis,",
			"                               Kevin Jepson, Daniel Brainerd,",
			"                               Michael Hjerppe",
			"  Documentation .............. Gary Whitten",
			"  Quality Assurance .......... David Goodman, Stacy Jannis",
			"  Published by ............... NovaLink USA",
			"",
			"  2026 Re-Release",
			"  ---------------",
			"  Reimplemented from original script files and documentation",
			"  by Jon Radoff (https://metavert.io) using Claude Code.",
			"",
			"  Special thanks to David Goodman for supplying much of the",
			"  original materials used to reconstruct the game.",
			"",
			"  Available under the MIT License.",
			"  https://github.com/jonradoff/lofp",
			"",
		}}
	// === COMMUNICATION ===
	case "THINK":
		return e.doThink(player, input)
	case "TELEPATHY":
		if player.hasInnateTelepathy() { // Ephemeral or Telepathor (cyberware.go): switch it on/off
			player.TelepathyActive = !player.TelepathyActive
			e.SavePlayer(ctx, player)
			if player.TelepathyActive {
				return &CommandResult{Messages: []string{"You open your mind to telepathic communication."}, PlayerState: player}
			}
			return &CommandResult{Messages: []string{"You close your mind to telepathic communication."}, PlayerState: player}
		}
		if !player.TelepathyActive {
			if player.ActivePsi[psiTelepathyID] || player.ActivePsi[psiContactID] {
				return &CommandResult{Messages: []string{"Your psionics hold your mind open. Use PSI TELEPATHY or PSI CONTACT to close it."}}
			}
			if knowsPsiID(player, psiTelepathyID) {
				return &CommandResult{Messages: []string{"Use PSI TELEPATHY to open your mind to telepathic communication."}}
			}
			return &CommandResult{Messages: []string{"You don't have telepathic ability right now."}}
		}
		player.TelepathyActive = false
		e.SavePlayer(ctx, player)
		return &CommandResult{Messages: []string{"You close your mind to telepathic communication."}, PlayerState: player}
	case "DEPART":
		return e.doDepart(player)
	case "CANT":
		return e.doCant(player, args, input)
	// === COMBAT ===
	case "ATTACK", "KILL", "SLAY", "SMITE", "HIT":
		if len(args) == 0 {
			return &CommandResult{Messages: []string{"Attack what?"}}
		}
		return e.doAttackMonster(ctx, player, strings.Join(args, " "))
	case "TARGET":
		return e.doTarget(player, args)
	case "FLEE":
		return e.doFlee(ctx, player)
	case "ADVANCE":
		return e.doAdvance(ctx, player, args)
	case "RETREAT":
		return e.doRetreat(ctx, player)
	case "GUARD":
		return e.doGuard(player, args)
	case "UNGUARD":
		return e.doUnguard(player, args)
	case "BACKSTAB":
		if !player.Hidden {
			return &CommandResult{Messages: []string{"You must be hidden to backstab!"}}
		}
		if len(args) == 0 {
			return &CommandResult{Messages: []string{"Backstab what?"}}
		}
		return e.doBackstab(ctx, player, strings.Join(args, " "))
	case "BITE":
		if player.Race != RaceDrakin && player.Race != RaceWolfling && player.Race != RaceMurg {
			return &CommandResult{Messages: []string{"Your race cannot bite effectively in combat."}}
		}
		if len(args) == 0 {
			return &CommandResult{Messages: []string{"Bite what?"}}
		}
		return e.doAttackMonster(ctx, player, strings.Join(args, " "))
	case "AVOID":
		return e.doAvoid(ctx, player, args)
	case "UNAVOID":
		return e.doUnavoid(ctx, player, args)
	case "ALLOW":
		return e.doAllow(ctx, player, args)
	case "UNALLOW":
		return e.doUnallow(ctx, player, args)
	case "BERSERK":
		return e.doStance(player, StanceBerserk)
	case "FRENZY":
		return e.doFrenzy(player)
	case "DEFENSIVE":
		return e.doStance(player, StanceDefensive)
	case "OFFENSIVE":
		return e.doStance(player, StanceOffensive)
	case "WARY":
		return e.doStance(player, StanceWary)
	case "MODERATE", "NORMAL":
		return e.doStance(player, StanceNormal)
	case "PREPARE", "INVOKE":
		return gmSilentCast(player, e.doPrepareSpell(player, args))
	case "CAST":
		if result := e.tryCastCarriedItem(ctx, player, args); result != nil {
			return gmSilentCast(player, result)
		}
		return gmSilentCast(player, e.doCastSpell(ctx, player, args))
	case "PSI":
		return e.doPreparePsi(player, args)
	case "PROJECT":
		return e.doProjectPsi(ctx, player, args)
	case "CHANT":
		return gmSilentCast(player, e.doChant(ctx, player, args))
	case "COMMAND":
		return e.doCommand(ctx, player, args, input)
	case "APPEARANCE":
		return e.doAppearance(ctx, player, input)
	case "MASTER":
		return e.doMasterSpell(ctx, player, args)
	case "NOCK", "LOAD":
		return e.doLoadWeapon(ctx, player, args)
	case "SPECIALIZE":
		return e.doSpecializeWeapon(ctx, player, args)
	// === SKILL-BASED (TODO: implement) ===
	case "DISARM":
		return e.doDisarm(ctx, player, args)
	case "STEAL", "FILCH":
		return e.doSteal(ctx, player, args)
	case "ROB", "PICKPOCKET":
		if verb == "PICKPOCKET" && len(args) == 0 {
			return &CommandResult{Messages: []string{"Pick whose pocket?"}}
		}
		return e.doRob(ctx, player, args)
	case "STALK":
		return e.doStalk(player, args)
	case "TEACH":
		return e.doTeach(ctx, player, args)
	case "SELFTRAIN":
		return e.doSelfTrain(ctx, player, args)
	case "UNLEARN":
		return e.doUnlearn(ctx, player, args)
	case "LEARN":
		return e.doLearn(ctx, player, args)
	case "ANOINT", "POISON": // LEGENDS.DOC: POISON, synonym ANOINT
		return e.doAnoint(ctx, player, args)
	case "TRAP":
		return e.doSetTrap(ctx, player, args)
	case "SURVEY":
		return e.doSurvey(ctx, player)
	case "SPLIT":
		return e.doSplit(ctx, player, args)
	// === RACIAL/SPECIAL (TODO: implement) ===
	case "BLEND":
		if player.Race != RaceHighlander {
			return &CommandResult{Messages: []string{"Only Highlanders can blend with their surroundings."}}
		}
		room := e.rooms[player.RoomNumber]
		if room == nil || (room.Terrain != "MOUNTAIN" && room.Terrain != "CAVE" && room.Terrain != "DEEPCAVE") {
			return &CommandResult{Messages: []string{"You can only blend in mountainous or cavernous terrain."}}
		}
		player.Hidden = true
		return &CommandResult{
			Messages:      []string{"You blend into the rocky surroundings, becoming nearly invisible."},
			RoomBroadcast: []string{fmt.Sprintf("%s seems to meld into the rock.", player.DisplayName())},
		}
	case "CALL":
		// LEGENDS.DOC: "Aelfen have the power to CALL a woodland creature to
		// serve them. This works only in wilderness." Same animals as the druid
		// spell Call Animal (504), and the same one-summon limit.
		if player.Race != RaceAelfen {
			return &CommandResult{Messages: []string{"Only the aelfen can call woodland creatures to serve them."}}
		}
		room := e.rooms[player.RoomNumber]
		if room == nil {
			return &CommandResult{Messages: []string{"No woodland creature answers your call here."}}
		}
		switch room.Terrain {
		case "FOREST", "MOUNTAIN", "PLAIN", "SWAMP", "JUNGLE", "WASTE": // matches the WILDERNESS script var
		default:
			return &CommandResult{Messages: []string{"No woodland creature answers your call here. You must be in the wilderness."}}
		}
		return e.castCallAnimal(player)
	case "TRANSFORM":
		if msg := formFixedMessage(player); msg != "" {
			return &CommandResult{Messages: []string{msg}}
		}
		if player.MistForm || player.SlimeForm {
			// Mist Form / Slime Form → normal: the only way out of either form
			// (see castFormSpell in hiding_forms.go).
			preFormName := player.DisplayName() // "some mist" / "a slime", captured before flipping the flags
			player.MistForm = false
			player.SlimeForm = false
			transformRT := applyRoundTime(player, 15)
			player.RoundTimeExpiry = time.Now().Add(time.Duration(transformRT) * time.Second)
			e.SavePlayer(ctx, player)
			return &CommandResult{
				Messages:      []string{"You congeal back into your body.", fmt.Sprintf("[Round: %d sec]", transformRT)},
				RoomBroadcast: []string{fmt.Sprintf("%s shudders and congeals, resuming the shape of %s.", capitalize(preFormName), player.DisplayName())},
			}
		}
		// Anyone in Wolf Form (536) changes back this way; only a wolfling can
		// become a wolf at will.
		if player.Race != RaceWolfling && !player.WolfForm {
			return &CommandResult{Messages: []string{"Only wolflings can transform."}}
		}
		if !player.WolfForm && (player.Wielded != nil || player.OffHand != nil) {
			return &CommandResult{Messages: []string{"You must unwield your weapon and shield before you can transform."}}
		}
		transformRT := applyRoundTime(player, 7)
		player.RoundTimeExpiry = time.Now().Add(time.Duration(transformRT) * time.Second)
		// Per MAGIC.TXT, "Wolflings can transform out of" webs, plants, insects and
		// tentacles, like Mist/Slime Form (castFormSpell). bog.txt shows the swarm's
		// "The insects drop off and die." after a wolfling's TRANSFORM.
		var shakeOff []string
		if dropMsg := removeInsectSwarm(player); dropMsg != "" {
			shakeOff = append(shakeOff, dropMsg)
		}
		for _, ent := range player.Entangles {
			shakeOff = append(shakeOff, entangleReleaseMsg(ent))
		}
		player.Entangles = nil
		if player.WolfForm {
			// Wolf → human
			player.WolfForm = false
			e.SavePlayer(ctx, player)
			return &CommandResult{
				Messages:      append([]string{"You howl in pain as your body undergoes a metamorphosis and resumes humanoid form.", "[Round: 7 sec]"}, shakeOff...),
				RoomBroadcast: []string{fmt.Sprintf("A wolf shudders and transforms, resuming the shape of %s. Where the wolf stood, %s rises in humanoid form.", player.DisplayName(), player.Pronoun())},
			}
		}
		// Human → wolf
		preTransformName := player.DisplayName() // capture before WolfForm flips DisplayName to "a wolf"
		player.WolfForm = true
		e.SavePlayer(ctx, player)
		return &CommandResult{
			Messages:      append([]string{"You groan in pain as your body undergoes a metamorphosis and assumes the form of a wolf.", "[Round: 7 sec]"}, shakeOff...),
			RoomBroadcast: []string{fmt.Sprintf("Without warning, %s howls and collapses to the ground, shaking. Undergoing a terrible transformation, %s changes shape into that of a wolf!", preTransformName, player.Pronoun())},
		}
	case "MOLD":
		return e.doMold(ctx, player, args)
	case "DISGUISE":
		return e.doDisguise(ctx, player, args)
	case "SUBMIT":
		if player.Submitting {
			return &CommandResult{Messages: []string{"You are already submitting."}}
		}
		player.Submitting = true
		if e.surrender(ctx, player) { // a wanted player comes along quietly (law.go)
			return &CommandResult{Messages: []string{"You submit, and come along quietly."}, PlayerState: player}
		}
		return &CommandResult{
			Messages:      []string{"You submit, accepting whatever may come."},
			RoomBroadcast: []string{fmt.Sprintf("%s submits.", player.DisplayName())},
		}
	case "UNSUBMIT":
		if !player.Submitting {
			return &CommandResult{Messages: []string{"You are not submitting."}}
		}
		player.Submitting = false
		e.breakCarryAsCarried(ctx, player, fmt.Sprintf("%s stops submitting and slips from your grip!", player.FirstName))
		return &CommandResult{
			Messages:      []string{"You stop submitting."},
			RoomBroadcast: []string{fmt.Sprintf("%s stops submitting.", player.DisplayName())},
		}
	case "CARRY":
		return e.doCarry(ctx, player, args)
	case "RELEASE":
		return e.doRelease(ctx, player)
	case "PUTDOWN":
		return e.doReleaseCarry(ctx, player)
	case "ARREST":
		return e.doArrest(ctx, player, args)
	case "WARRANT":
		return e.doWarrant(ctx, player, args)
	case "ENROLL":
		return e.doEnroll(ctx, player)
	case "INITIATE":
		return e.doInitiate(ctx, player, args)
	case "FOLLOW":
		return e.doFollow(player, args)
	case "JOIN":
		// JOIN with args → group follow; JOIN alone → old stub
		if len(args) > 0 {
			return e.doFollow(player, args)
		}
		return &CommandResult{Messages: []string{"Follow whom?"}}
	case "LEAVE":
		return e.doLeave(player)
	case "DISBAND":
		return e.doDisband(player)
	case "SHAREDXP":
		return e.doSharedXP(player)
	case "TEND":
		return e.doTend(ctx, player, args)
	case "BREAK", "DESTROY":
		if len(args) == 1 && strings.EqualFold(args[0], "FREE") {
			return e.doBreakFree(ctx, player)
		}
		return e.doBreak(ctx, player, args)
	case "ASSIST":
		room := e.rooms[player.RoomNumber]
		roomName := "unknown"
		if room != nil {
			roomName = room.Name
		}
		e.lastAssistName = player.FirstName
		e.lastAssistRoom = player.RoomNumber
		return &CommandResult{
			Messages:    []string{"Your request for assistance has been noted. A gamemaster will be with you as soon as possible."},
			GMBroadcast: []string{fmt.Sprintf("[GM] %s is requesting assistance at %s (room %d). Use @answer to respond.", player.FirstName, roomName, player.RoomNumber)},
		}
	case "ANSWER":
		return e.doAnswer(ctx, player)
	case "REPORT":
		if len(args) == 0 {
			return &CommandResult{Messages: []string{"Report what? Usage: REPORT <message>"}}
		}
		reportText := strings.Join(strings.Fields(input)[1:], " ")
		room := e.rooms[player.RoomNumber]
		roomName := "unknown"
		if room != nil {
			roomName = room.Name
		}
		e.Events.Publish("report", fmt.Sprintf("[REPORT] %s (room %d %s): %s", player.FirstName, player.RoomNumber, roomName, reportText))
		return &CommandResult{
			Messages:       []string{"Your report has been filed. Thank you!"},
			GMBroadcast:    []string{fmt.Sprintf("[REPORT] %s (room %d, %s): %s", player.FirstName, player.RoomNumber, roomName, reportText)},
			LogEventType:   "report",
			LogEventDetail: reportText,
		}
	case "LOCK":
		return e.doLock(ctx, player, args)
	case "UNLOCK":
		return e.doUnlock(ctx, player, args)
	case "POUR":
		return e.doPour(ctx, player, args)
	case "ACTBRIEF":
		return e.doSet(ctx, player, []string{"ACTBRIEF"})
	case "RPBRIEF":
		return e.doSet(ctx, player, []string{"RPBRIEF"})
	case "SET":
		return e.doSet(ctx, player, args)
	case "SNIFF", "SMELL":
		return e.doEmoteWithScripts(ctx, player, verb, args)
	case "LISTEN":
		return e.doEmoteWithScripts(ctx, player, "LISTEN", args)
	default:
		return &CommandResult{Messages: []string{fmt.Sprintf("I don't understand \"%s\". Type HELP for commands.", strings.ToLower(input))}}
	}
}

var adviceHints = []string{
	"Here are some hints for newcomers:",
	"1. See the Physicians Guild, southwest side of Fayd — buy some thesnia leaf, eat it, and you're in on the telepathy stuff.",
	"2. Physicians Guild — just sit in the first room and they'll tend your wounds, cure disease or poison, for a fee but they'll let it slide if you're a little short.",
	"3. Get over to the Key 'n Anchor, south side of Fayd near the liquor store — say 'lockpick' and they'll sell you one too.",
	"4. Armorer's Guild, Bazaar West, buys old and damaged weapons and armor off adventurers — there's a manuscript on the table listing what they've got for sale too.",
	"5. Randolph's, up on Park Avenue in the north end — that's where you unload gems and jewelry for real coin.",
	"6. The Physicians Guild will also buy skinned animal parts, and some of what you forage in the wild.",
	"7. The Bowyer Fletcher Shop on First Street — that's where you pick up Wood Lore.",
	"8. Crafter's Guild, southwest of the Adventurers' Guild — Jewelers, Weavers, and Alchemy all under one roof.",
	"9. The Foundry, southwest of the Physicians Guild — Weaponsmiths' Union Hall is back there, that's your smithing.",
	"10. Bazaar North's got Mining — learn it and buy your supplies right there.",
	"11. Library of Fayd, on Broadway — spend some time there for general knowledge, it's worth your while.",
	"12. Down the stairs at the Adventurers' Guild, through the arch — that's the Test Tunnels, where you cut your teeth on combat. Fair warning: the arch back out isn't where you came in, it's a few rooms off — north, northeast, then west.",
	"13. Bank of Fayd, on Main Street — deposit your coin so nobody can rob you blind, and for one gold crown they'll hold actual items in a box for you too. Free to take them back out.",
	"14. First time you walk into the Adventurers' Guild, type TRAIN — shows you everything you can spend your build points on.",
	"15. Tower of Silver Arcana, Main Street — that's the wizards' guild, if you're looking to learn spells.",
	"16. JOIN <name> to fall in with somebody — good way to not die alone out there.",
	"17. If you've got one of those spells that hits a group — chain lightning, flaming arrows, that sort — TARGET lets you spread it across more than one of them instead of dumping it all on whoever's first.",
	"18. Forget what a command does? Just type HELP, it's all in there.",
	"19. Don't just stand around waiting to heal — sit down and you'll mend twice as fast, lay down and it's triple. Standing's the slowest way to do it.",
	"20. Watch yourself out there — die and you'll lose up to 90% of the experience you've built up toward your next build point. Not worth getting greedy.",
	"21. Need a map? Check the Facebook group at https://www.facebook.com/groups/706470415857887 or grab the PDF at https://sanburnlab.com/lofp-andor-maps.pdf",
}

// allVerbs is the canonical list of all recognized command verbs.
// Abbreviation resolution matches against this list.
var allVerbs = []string{
	"LOOK", "EXAMINE", "INSPECT", "GO", "GET", "TAKE", "DROP",
	"INVENTORY", "STATUS", "HEALTH", "DIAGNOSE", "FATIGUE",
	"WIELD", "UNWIELD", "WEAR", "REMOVE", "APPRAISE",
	"OPEN", "CLOSE", "SIT", "STAND", "KNEEL", "LAY",
	"BRIEF", "FULL", "PROMPT", "WHO", "SKILLS", "WEALTH",
	"QUIT", "HELP", "ADVICE", "ASSIST", "ANSWER", "ACT", "EMOTE", "RECITE", "READ", "CLIMB",
	"PULL", "PUSH", "TURN", "TWIST", "RUB", "TAP", "TOUCH", "SEARCH", "DIG", "RECALL", "USE", "PRAY",
	"POP", "RIP", "LIFT", "PRY", "UNWRAP",
	"CAST", "CONCENTRATE", "BUY", "SELL", "NOSELL", "PAY", "BROWSE", "BOOTH", "MAKERSMARK",
	"DRINK", "SIP", "LIGHT", "EXTINGUISH", "DOUSE",
	"FLIP", "LATCH", "UNLATCH",
	"DEPOSIT", "WITHDRAW", "TRAIN",
	"MINE", "FORAGE",
	"CRAFT", "FORGE", "SMELT", "WEAVE", "DYE", "BREW", "ANALYZE", "WORK", "REPAIR",
	// Movement/stealth
	"HIDE", "SNEAK", "FLY", "ASCEND", "DESCEND", "LAND",
	// Interaction
	"PUT", "PLACE", "FILL", "MARK", "UNDRESS", "SKIN",
	// Info
	"BALANCE", "SPELL", "BRIEF", "FULL", "PROMPT", "UNPROMPT", "VERSION", "CREDITS",
	// Communication
	"THINK", "CANT",
	// Combat (TODO: implement)
	"ATTACK", "KILL", "SLAY", "SMITE", "ADVANCE", "RETREAT", "GUARD", "UNGUARD", "TARGET",
	"BACKSTAB", "BITE", "AVOID", "UNAVOID", "ALLOW", "UNALLOW", "BERSERK", "FRENZY",
	"DEFENSIVE", "OFFENSIVE", "WARY", "NORMAL",
	"INVOKE", "PREPARE", "CHANT", "COMMAND", "MASTER", "APPEARANCE",
	"NOCK", "LOAD", "SPECIALIZE",
	// Skill-based (TODO: implement)
	"DISARM", "STEAL", "FILCH", "ROB", "PICKPOCKET", "STALK",
	"TEACH", "SELFTRAIN", "UNLEARN", "LEARN",
	"ANOINT", "POISON", "TRAP",
	"SURVEY", "SPLIT",
	// Racial (TODO: implement)
	"BLEND", "CALL", "TRANSFORM", "MOLD",
	"DISGUISE", "SUBMIT", "UNSUBMIT", "ARREST", "WARRANT", "CARRY", "RELEASE", "PUTDOWN",
	"ENROLL", "INITIATE", "JOIN", "FOLLOW", "LEAVE", "DISBAND", "SHAREDXP",
	"TEND", "BREAK", "DESTROY",
	"SNIFF", "SMELL", "LISTEN",
	// Communication
	"WHISPER", "YELL", "SPEECH", "THINK", "TELEPATHY", "CONTACT", "SAYTO",
	// Interaction
	"GIVE", "EAT", "COUNT", "DEPART",
	// Info
	"TIME", "DATECVT", "EXPERIENCE", "INFO", "WEATHER",
	// Roleplay verbs
	"SMILE", "BOW", "CURTSEY", "WAVE", "NOD", "LAUGH", "CHUCKLE",
	"GRIN", "FROWN", "SIGH", "SHRUG", "WINK", "CRY", "DANCE",
	"HUG", "KISS", "POKE", "TICKLE", "SLAP", "HOWL", "SING",
	"PACE", "FIDGET", "SHIVER", "SNORT", "GROAN", "MUMBLE",
	"BABBLE", "BEAM", "SWOON", "TOAST", "SHUDDER", "POINT",
	"KICK", "KNOCK", "TOUCH", "RUB", "PET", "PUNCH", "SPIT",
	"GAZE", "GLARE", "SCOWL", "COMFORT", "RECITE", "YAWN",
	// New emotes
	"BLINK", "BLUSH", "CRINGE", "CUDDLE", "COUGH", "FURROW",
	"GASP", "GIGGLE", "GRIMACE", "GROWL", "GULP", "JUMP",
	"LEAN", "NUZZLE", "PANT", "PONDER", "POUT", "ROLL",
	"SCREAM", "SMIRK", "SNICKER", "SALUTE", "STRETCH", "TAP",
	"TWIRL", "WINCE", "WHISTLE", "MUTTER", "CARESS", "NUDGE",
	"ARCH", "RAISE", "HEAD", "SCRATCH", "CLAP",
	// Additional emotes
	"LICK", "NIBBLE", "BARK", "CLAW", "CURSE", "DUCK", "FUCK", "HISS",
	"HOLD", "HULA", "JIG", "MOAN", "MASSAGE", "PINCH", "PLAY",
	"PURR", "ROAR", "SNARL", "SNUGGLE", "WAG", "WAIT", "WRITE",
	"YOWL", "THUMP", "APPLAUD", "PEER", "GRUNT", "DIP",
	"HANDRAISE", "HANDSHAKE", "HEADSHAKE", "PICK", "GESTURE",
	"CURTSY",
	// Wolf-form-only emotes
	"SHAKE", "PAW", "POUNCE",
	// Additional verbs
	"ORDER", "UNLIGHT", "IGNITE", "QUAFF", "SHOUT",
	"LOCK", "UNLOCK", "POUR", "UNEMOTE", "ACTBRIEF", "RPBRIEF",
	"FLEE", "MODERATE", "HIT", "PSI", "PROJECT", "DEPART", "REVEAL", "UNHIDE", "REPORT", "SET",
	// Self-emotes
	"FUME", "SQUINT", "HUM", "SNIFFLE", "SLOUCH", "SNORE", "SNEEZE",
	"STARE", "PUCKER", "CRACK", "BOUNCE", "STRIKE", "CLUTCH",
	"WIPE", "GRIT", "TOSS", "ATTENTION", "TONGUE", "WRINKLE", "PUFF",
	"DIZZY", "BAT", "FLAIL", "WAKE", "SOB",
	// Race-specific
	"FLICK", "BARE", "SPREAD", "FOLD", "SWISH",
	"RUBEARS", "PULLBEARD", "SCENT", "WHINE", "DROOP",
	"BEEP", "CLICK", "BUZZ",
}

// stunAllowedVerbs are the non-physical commands a stunned player may still
// use (see the Stunned gate in ProcessCommand): looking, info, speech,
// telepathy, and client/session settings.
var stunAllowedVerbs = map[string]bool{
	"LOOK": true, "EXAMINE": true, "INSPECT": true, "INVENTORY": true,
	"STATUS": true, "HEALTH": true, "DIAGNOSE": true, "FATIGUE": true,
	"WHO": true, "SKILLS": true, "WEALTH": true, "EXP": true, "EXPERIENCE": true,
	"INFO": true, "TIME": true, "DATECVT": true, "WEATHER": true, "SPELL": true, "LISTEN": true,
	"HELP": true, "ADVICE": true, "QUIT": true, "REPORT": true, "SET": true,
	"BRIEF": true, "FULL": true, "PROMPT": true, "UNPROMPT": true,
	"ACTBRIEF": true, "RPBRIEF": true, "VERSION": true, "CREDITS": true,
	"TARGET": true,
	"WHISPER": true, "YELL": true, "SAYTO": true, "SPEECH": true, "CANT": true,
	"THINK": true, "TELEPATHY": true, "CONTACT": true,
}

// verbAliases maps short exact aliases that should bypass prefix matching.
// These are kept for single-letter or legacy shortcuts.
var verbAliases = map[string]string{
	"L": "LOOK", "I": "INVENTORY", "Q": "QUIT", "X": "QUIT",
	"INV": "INVENTORY", "STAT": "STATUS", "UNUSE": "UNWIELD",
	"MAKERMARK": "MAKERSMARK",
	// UNWRAP shares UNWIELD's prefix; keep the short forms meaning UNWIELD.
	"UNW": "UNWIELD",
	"DON": "WEAR", "EXIT": "QUIT", "SKILL": "SKILLS",
	"WHI": "WHISPER", "THIN": "THINK", "CONTA": "CONTACT",
	// Keep these abbreviations working now that BUZZ/CLICK (mechanoid emotes) share their prefixes.
	"BU": "BUY", "CLI": "CLIMB",
	// and WARY's, now that WARRANT shares it.
	"WAR": "WARY",
	// DESTROY (BREAK's synonym) would otherwise make "des" ambiguous with DESCEND.
	"DES": "DESCEND",
	"DI":    "DIAGNOSE",
	"FAT":   "FATIGUE",
	"ORDER": "BUY", "UNLIGHT": "EXTINGUISH", "IGNITE": "LIGHT",
	"QUAFF": "DRINK", "SHOUT": "YELL", "A": "ATTACK",
	"PLACE": "PUT", "TRANS": "TRANSFORM",
	"PSIONICS": "PSI",
	// These 3-letter forms are ambiguous by prefix alone (e.g. "MAS" matches both
	// MASSAGE and MASTER) — resolveVerb would otherwise refuse to guess and fall
	// through to "I don't understand". Pinned to the far more commonly used side
	// of each pair; the loser is still reachable by typing one more letter (e.g.
	// "mast" for MASTER, "pois" for POISON) or the full word.
	"MAS": "MASSAGE", "PRO": "PROJECT", "SEL": "SELL",
	"FLI": "FLIP", "POI": "POINT", "SLA": "SLAP",
	"HEA": "HEADSHAKE",
	// "LEA" matches LEAN/LEARN/LEAVE; "SNI" matches SNICKER/SNIFF/SNIFFLE. LEARN
	// and LEAVE stay reachable via "lear"/"leav"; SNICKER/SNIFFLE via "snic"/"sniffl".
	"LEA": "LEAN", "SNI": "SNIFF",
	// "CUR" matches CURSE/CURTSEY/CURTSY (CURTSEY/CURTSY stay reachable via "curtse"
	// or the full word). "DRO" matches DROOP/DROP (DROOP stays reachable via "droo").
	"CUR": "CURSE", "DRO": "DROP", "FUC": "FUCK",
	// "ADV" matches ADVANCE/ADVICE by prefix alone; pinned to ADVANCE (the combat
	// command players need a quick abbreviation for mid-fight) since ADVICE stays
	// reachable via "advi" or the full word.
	"ADV": "ADVANCE",
	// PICKPOCKET made "PIC" ambiguous with PICK; keep it on PICK.
	"PIC": "PICK",
}

// resolveVerb resolves a typed verb to its canonical form.
// First checks exact aliases, then tries unique prefix matching against allVerbs.
func resolveVerb(input string) string {
	// Exact alias match
	if canonical, ok := verbAliases[input]; ok {
		return canonical
	}
	// Exact match in verb list
	for _, v := range allVerbs {
		if v == input {
			return v
		}
	}
	// Prefix match — must be unique. allVerbs has a handful of accidental duplicate
	// entries (e.g. TOUCH, PROMPT — see the list above), so ambiguity is judged by
	// distinct matching verbs, not raw list entries, or a verb's own duplicate would
	// falsely "collide" with itself and never resolve.
	var match string
	for _, v := range allVerbs {
		if strings.HasPrefix(v, input) {
			if match != "" && match != v {
				// Ambiguous — return input unchanged so it falls through to "don't understand"
				return input
			}
			match = v
		}
	}
	if match != "" {
		return match
	}
	return input
}
