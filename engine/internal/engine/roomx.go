package engine

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Room X: the original engine's global per-player script.
//
// GM updates #64 (GM Pages/updates.html): "The system now calls a script for
// all players once every three seconds. This will allow for things never
// before seen on primetime television. (ROOM X)". The script is room 2's
// (ROOMX.SCR, "Golliwog's Cakewalk #2!"), and it is how the GMs hooked their
// own areas into a world-wide pulse: through it ROOMX.SCR CALLs the Druid
// (MACRO 15: the daily creod roll, arrests), Ilzar and lich (MACRO 20),
// Kreebonker (MACRO 58), Garin's sword (MACRO 47) and Llyerdae (MACRO 88:
// Sorcerous Summons backlash, collars) macros, and runs the drugs, rituals
// and GM query hooks of its own.
//
// Room 2's main body sits inside "IFPREVERB STOMP -1", so the pass runs with
// STOMP as the active preverb (ref -1). Its sibling "IFPREVERB CAST -1" is a
// joke for anyone casting while standing in room 2 itself and stays out of
// the pass; the top-level IFVAR blocks (corpse eye, lycanthropy scans, age and
// lycanthropy GM tools) run every time.
//
// Each player is run in their own room: RNUM, OUTDOOR, REGION and so on are
// theirs, and ECHO OTHERS reaches the people around them.

const (
	roomXNumber   = 2
	roomXInterval = 3 * time.Second
	roomXVerb     = "STOMP"
)

// localPlayerLister is implemented by session providers that can tell this
// machine's own players from the hub's stand-ins for players elsewhere.
type localPlayerLister interface {
	LocalPlayers() []*Player
}

// StartRoomXLoop starts the 3-second Room X pass, if room 2 has a script.
func (e *GameEngine) StartRoomXLoop() {
	if room := e.rooms[roomXNumber]; room == nil || len(room.Scripts) == 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(roomXInterval)
		defer ticker.Stop()
		for range ticker.C {
			e.roomXTick()
		}
	}()
}

// roomXTick runs Room X once for every player on this machine, in PLAYERNUM
// order. Order matters: several scripts do a round-robin over the players by
// recording the first PLAYERNUM they see and finishing when it comes round
// again (ROOMX.SCR's lycanthropy scan, EDDIE1.SCR's Ilzar and lich shakes).
func (e *GameEngine) roomXTick() {
	if e.sessions == nil {
		return
	}
	var players []*Player
	if lp, ok := e.sessions.(localPlayerLister); ok {
		players = lp.LocalPlayers()
	} else {
		players = e.sessions.OnlinePlayers()
	}
	e.prunePlayerNums(players)
	type numbered struct {
		p   *Player
		num int
	}
	list := make([]numbered, 0, len(players))
	for _, p := range players {
		if p == nil || p.FirstName == "" {
			continue
		}
		list = append(list, numbered{p, e.playerNum(p)})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].num < list[j].num })
	for _, n := range list {
		e.runRoomX(n.p)
	}
}

// runRoomX runs room 2's script for one player and delivers what it produced.
func (e *GameEngine) runRoomX(player *Player) {
	defer recoverBackground("Room X for " + player.FirstName)
	// Not while this player's own command is running: both change the player
	// (and Room X reads their IntNums map), from different goroutines.
	unlock := e.lockPlayer(player)
	defer unlock()
	roomX := e.rooms[roomXNumber]
	room := e.rooms[player.RoomNumber]
	if roomX == nil || room == nil {
		return
	}
	sc := &ScriptContext{
		Player:      player,
		Room:        room,
		Engine:      e,
		activeVerb:  roomXVerb,
		activeRef:   "-1",
		preverbOnly: true,
		noTrace:     true,
	}
	xpBefore := player.Experience
	for _, block := range roomX.Scripts {
		if block.Type == "ACTION" {
			for _, action := range block.Actions {
				sc.execAction(action)
			}
			continue
		}
		sc.execBlock(block)
	}
	if player.Experience != xpBefore {
		sc.Messages = append(sc.Messages, e.applyXPChange(player)...)
		sc.NeedsSave = true
	}
	e.deliverDetached(player, sc)
}

// deliverDetached sends the output of a script run outside the player's own
// command (a Room X pass, or an IFSEEK block run as the item's holder): the
// player's own lines, the GM channel, and the room echoes (split at a MOVE
// into the room left and the room arrived in, as applySayMove does).
func (e *GameEngine) deliverDetached(player *Player, sc *ScriptContext) {
	ctx := context.Background()
	toRoom := func(roomNum int, msgs []string) {
		if len(msgs) == 0 || roomNum <= 0 {
			return
		}
		if e.roomBroadcastExclude != nil {
			e.roomBroadcastExclude(roomNum, player.FirstName, msgs)
		} else if e.roomBroadcast != nil {
			e.roomBroadcast(roomNum, msgs)
		}
	}
	if len(sc.GMMsgs) > 0 && e.gmBroadcast != nil {
		e.gmBroadcast(sc.GMMsgs)
	}
	msgs := sc.Messages
	if sc.MoveTo > 0 {
		toRoom(sc.OrigRoomNum, sc.PreMoveMsgs)
		toRoom(player.RoomNumber, sc.RoomMsgs)
		res := &CommandResult{}
		if dest := e.rooms[player.RoomNumber]; dest != nil {
			msgs = append(msgs, e.doLook(player).Messages...)
			e.applyEntryScripts(ctx, player, dest, res)
		}
		msgs = append(msgs, res.Messages...)
		toRoom(player.RoomNumber, res.RoomBroadcast)
		if len(res.GMBroadcast) > 0 && e.gmBroadcast != nil {
			e.gmBroadcast(res.GMBroadcast)
		}
	} else {
		toRoom(player.RoomNumber, sc.RoomMsgs)
	}
	if len(msgs) > 0 && e.sendToPlayer != nil {
		e.sendToPlayer(player.FirstName, msgs)
	}
	if sc.NeedsSave || sc.MoveTo > 0 || sc.KillPlayer {
		e.SavePlayer(ctx, player)
	}
	if len(sc.DeferredSegments) > 0 {
		e.scheduleScriptSegments(player, sc.DeferredSegments)
	}
}

// playerNum is the script variable PLAYERNUM: "-1 if there is no player
// active, or any other number denoting the currently active player"
// (GMSCRIPT.DOC). The original numbers were small connection slots counting
// from 1: EDDIE1.SCR starts its lich clock with "EQUAL LICHCOUNTER 1",
// trusting player 1 to exist, and discards an Ilzar counter above 99 as
// stale. So a player gets the lowest free slot and keeps it until they log
// off. Slots are per machine, which is all a single-instance deployment needs.
func (e *GameEngine) playerNum(p *Player) int {
	if e == nil || p == nil || p.FirstName == "" {
		return -1
	}
	e.playerNumsMu.Lock()
	defer e.playerNumsMu.Unlock()
	if n, ok := e.playerNums[p.FirstName]; ok {
		return n
	}
	if e.playerNums == nil {
		e.playerNums = make(map[string]int)
	}
	used := make(map[int]bool, len(e.playerNums))
	for _, n := range e.playerNums {
		used[n] = true
	}
	n := 1
	for used[n] {
		n++
	}
	e.playerNums[p.FirstName] = n
	return n
}

// releasePlayerNum frees a player's slot when they log off.
func (e *GameEngine) releasePlayerNum(name string) {
	e.playerNumsMu.Lock()
	delete(e.playerNums, name)
	e.playerNumsMu.Unlock()
}

// prunePlayerNums drops slots held by players no longer online, in case a
// disconnect path never reached HandlePlayerDisconnect.
func (e *GameEngine) prunePlayerNums(online []*Player) {
	names := make(map[string]bool, len(online))
	for _, p := range online {
		if p != nil {
			names[p.FirstName] = true
		}
	}
	e.playerNumsMu.Lock()
	for name := range e.playerNums {
		if !names[name] {
			delete(e.playerNums, name)
		}
	}
	e.playerNumsMu.Unlock()
}

// applyRoomXPatch drops one statement from Room X: Lantu's
// "IFVAR WEALTH1 ! 0 / SUB WEALTH1 WEALTH1" (ROOMX.SCR, from LANTWO.SCR),
// which empties every player's currency 1 (the Virtual Cafe's dollar) every
// three seconds wherever they are. Kept out by decision, so dollars stay
// usable; the rest of Room X runs as written.
func (e *GameEngine) applyRoomXPatch() {
	room := e.rooms[roomXNumber]
	if room == nil {
		return
	}
	isWipe := func(b *gameworld.ScriptBlock) bool {
		if b == nil || b.Type != "IFVAR" || len(b.Args) < 3 {
			return false
		}
		return strings.EqualFold(b.Args[0], "WEALTH1") && b.Args[1] == "!" && b.Args[2] == "0"
	}
	var filter func(steps []gameworld.ScriptStep) []gameworld.ScriptStep
	filter = func(steps []gameworld.ScriptStep) []gameworld.ScriptStep {
		out := steps[:0:0]
		for _, s := range steps {
			if isWipe(s.Block) {
				continue
			}
			if s.Block != nil {
				b := *s.Block
				b.Body = filter(b.Body)
				b.ElseBody = filter(b.ElseBody)
				s.Block = &b
			}
			out = append(out, s)
		}
		return out
	}
	scripts := make([]gameworld.ScriptBlock, 0, len(room.Scripts))
	for _, b := range room.Scripts {
		if isWipe(&b) {
			continue
		}
		b.Body = filter(b.Body)
		b.ElseBody = filter(b.ElseBody)
		scripts = append(scripts, b)
	}
	room.Scripts = scripts
}
