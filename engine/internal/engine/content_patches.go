package engine

import (
	"strings"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// applyContentPatches adds game content that was planned in the original scripts but left
// commented-out or missing — most commonly because the destination area was never built.
// This is called at the end of NewGameEngine after all script content is loaded.
func (e *GameEngine) applyContentPatches() {
	e.applyGrymwoodStatuePatch()
	e.applyRoomXPatch()
	e.applyIntNum3StatuePatch()
	e.applyBrainFizzRoomXPatch()
	e.applyFortuneCookieGMMsgPatch()
	e.applyEternitySignPatch()
	e.applyNightshadeForagePatch()
}

// applyFortuneCookieGMMsgPatch gives the fortune cookie (item 790) back its GM
// messages. ITEM6.SCR's copy follows each fortune's ECHO PLAYER with
// GMMSG %N's fortune is, "...", so GMs can see (or act on) what a player was
// told. DEJOBAAN.SC1 redefines the item later in LEGENDS.CFG, which makes it the
// copy that loads; it corrects the fortunes' spelling but has no GMMSG lines.
// This adds one after every fortune, worded from the ECHO it follows.
func (e *GameEngine) applyFortuneCookieGMMsgPatch() {
	def := e.items[790]
	if def == nil {
		return
	}
	var patch func(steps []gameworld.ScriptStep) []gameworld.ScriptStep
	patch = func(steps []gameworld.ScriptStep) []gameworld.ScriptStep {
		for _, st := range steps {
			if a := st.Action; a != nil && strings.EqualFold(a.Command, "GMMSG") {
				return steps // already has its GM message
			}
		}
		out := make([]gameworld.ScriptStep, 0, len(steps)+1)
		for _, st := range steps {
			out = append(out, st)
			if b := st.Block; b != nil {
				b.Body = patch(b.Body)
				b.ElseBody = patch(b.ElseBody)
				continue
			}
			a := st.Action
			if a == nil || !strings.EqualFold(a.Command, "ECHO") || len(a.Args) < 2 || !strings.EqualFold(a.Args[0], "PLAYER") {
				continue
			}
			text := strings.TrimSpace(strings.Join(a.Args[1:], " "))
			if !strings.HasPrefix(text, "\"") {
				continue // the cookie's narration, not a fortune
			}
			out = append(out, gameworld.ScriptStep{Action: &gameworld.ScriptAction{
				Command: "GMMSG", Args: []string{"%N's fortune is, " + text}}})
		}
		return out
	}
	for i := range def.Scripts {
		blk := &def.Scripts[i]
		if blk.Type == "IFPREVERB" && len(blk.Args) > 0 && strings.EqualFold(blk.Args[0], "EAT") {
			blk.Body = patch(blk.Body)
		}
	}
}

// applyBrainFizzRoomXPatch moves the psi ritual's "brain fizz" out of CEVENT 94
// (CEVENTS.SCR, room 44) into Room X. Drinking an imprinted potion sets PPOISON1-3
// to the drinker's INTNUM3 (ITEM1.SCR item 160); the three IFVAR PPOISONn blocks
// then give that player 5 psi for 10 mana and 1 fatigue each pulse until mana or
// fatigue runs out. They test the player's own INTNUM3 and change their psi and
// mana, and the GM help statue in room 917 says the potion "will use roomx", but
// the engine runs a CEVENT with no player, so they never matched. Room X runs per
// player every 3 seconds, the same pulse as a CEVENT cycle. Only these blocks
// move: the rest of CEVENT 94 (Garin's Lightbringer counter) must keep running
// once per pulse, not once per player.
func (e *GameEngine) applyBrainFizzRoomXPatch() {
	room := e.rooms[roomXNumber]
	if room == nil {
		return
	}
	isFizz := func(b *gameworld.ScriptBlock) bool {
		if b == nil || b.Type != "IFVAR" || len(b.Args) == 0 {
			return false
		}
		switch strings.ToUpper(b.Args[0]) {
		case "PPOISON1", "PPOISON2", "PPOISON3":
			return true
		}
		return false
	}
	for i := range room.Scripts {
		if isFizz(&room.Scripts[i]) {
			return // already moved
		}
	}
	for i := range e.cevents {
		ce := &e.cevents[i]
		if ce.ID != 94 || ce.Room != 44 {
			continue
		}
		kept := make([]gameworld.ScriptBlock, 0, len(ce.Scripts))
		for _, b := range ce.Scripts {
			if isFizz(&b) {
				room.Scripts = append(room.Scripts, b)
				continue
			}
			kept = append(kept, b)
		}
		ce.Scripts = kept
	}
}

// applyIntNum3StatuePatch adds @intnum3 to the GM help statue in room 917
// (PATOFF.SCR). CLIMB tells a GM to set P3player to a player's PLAYERNUM and
// P3check to 1, but the script that read those variables did not survive: only
// their declarations in VARIABLE.SCR remain, so setting them does nothing. The
// @intnum3 GM command does the same job.
func (e *GameEngine) applyIntNum3StatuePatch() {
	room := e.rooms[917]
	if room == nil {
		return
	}
	const note = "The script that read P3player and P3check was lost. Use @intnum3 instead:%c" +
		"  @intnum3 (player) shows that player's INTNUM3, online or offline.%c" +
		"  @intnum3 lists every player who has an INTNUM3.%c" +
		"  @intnum3 (player) (value) assigns one, refused if another player already has it."
	var patch func(steps []gameworld.ScriptStep) ([]gameworld.ScriptStep, bool)
	patch = func(steps []gameworld.ScriptStep) ([]gameworld.ScriptStep, bool) {
		for i, st := range steps {
			if a := st.Action; a != nil && strings.EqualFold(a.Command, "ECHO") &&
				strings.Contains(strings.Join(a.Args, " "), "P3player") {
				if i+1 < len(steps) && steps[i+1].Action != nil &&
					strings.Contains(strings.Join(steps[i+1].Action.Args, " "), "@intnum3") {
					return steps, true // already patched
				}
				add := gameworld.ScriptStep{Action: &gameworld.ScriptAction{Command: "ECHO", Args: []string{"PLAYER", note}}}
				out := append(append(append([]gameworld.ScriptStep{}, steps[:i+1]...), add), steps[i+1:]...)
				return out, true
			}
			if b := st.Block; b != nil {
				if body, ok := patch(b.Body); ok {
					b.Body = body
					return steps, true
				}
			}
		}
		return steps, false
	}
	for i := range room.Scripts {
		blk := &room.Scripts[i]
		if blk.Type != "IFPREVERB" || len(blk.Args) == 0 || !strings.EqualFold(blk.Args[0], "CLIMB") {
			continue
		}
		if body, ok := patch(blk.Body); ok {
			blk.Body = body
			return
		}
	}
}

// applyGrymwoodStatuePatch wires up the "kiss the statue three times" puzzle in
// Grymwood, dead end (room 123). The IFVERB KISS 0 block was present in spriout.scr
// but commented out because room 170 (the destination) was never built.
//
// Mechanics:
//   - FLAG1 tracks how many times the player has kissed the statue.
//   - On the 3rd kiss the statue animates, sends a gender-specific echo to the room,
//     then teleports the player to room 170 (the tiny tunnels).
//   - AFFECT 170 / AFFECT 123 sequence: after MOVE 170 immediately updates
//     player.RoomNumber, AFFECT 170 makes affectRoom=false (player == sc.Room),
//     then AFFECT 123 makes affectRoom=true so the gender ECHO OTHERS fires directly
//     into room 123 via roomBroadcast.
func (e *GameEngine) applyGrymwoodStatuePatch() {
	// --- Room 170: Grymwood, the tiny tunnels ---
	// Created here because it was never defined in any original script file.
	if e.rooms[170] == nil {
		if ScriptParser != nil {
			const room170Script = `NUMBER 170
NAME Grymwood, the tiny tunnels
*DESCRIPTION_START
The world around you is impossibly, catastrophically large. What should be tangled forest roots and soil is now a cathedral of earth, each root thicker than a house, arching overhead like the vaulted ceiling of some vast underground temple. Strange bioluminescent fungi cling to the walls, casting a faint blue-green glow that is just enough to see by. The smell of rich earth fills your nose. You have been shrunk to the size of a small insect and deposited here — wherever here is. Somewhere far above, almost beyond sight, light filters through what must be a crack in the forest floor.
*DESCRIPTION_END
EXIT ABOVE 123
UNDERGROUND
PARTIAL_DARKNESS
;
`
			if parsed, err := ScriptParser(room170Script, "content_patches"); err == nil {
				for i := range parsed.Rooms {
					r := parsed.Rooms[i]
					e.rooms[r.Number] = &r
				}
			}
		}
	}

	// --- Room 123: add IFVERB KISS 0 script blocks ---
	room := e.rooms[123]
	if room == nil {
		return
	}

	// Don't double-apply if already patched.
	for _, blk := range room.Scripts {
		if blk.Type == "IFVERB" && len(blk.Args) >= 2 &&
			blk.Args[0] == "KISS" && blk.Args[1] == "0" {
			return
		}
	}

	// The IFVERB KISS 0 block increments FLAG1 (the kiss counter) and, on the
	// third kiss, teleports the player to room 170.
	//
	// Kisses 1 and 2 produce no script output, so the default emote fires
	// ("You kiss the statue.") — natural for observers in the room.
	//
	// Execution order on the 3rd kiss (steps run in the order listed below):
	//   ECHO PLAYER voice  — player receives the farewell message
	//   MOVE 170           — sc.MoveTo=170; player.RoomNumber=170 immediately
	//   AFFECT 170         — sc.Room=170; affectRoom=(170!=170)=false
	//   ECHO PLAYER shrink — goes to player
	//   AFFECT 123         — sc.Room=123; affectRoom=(123!=170)=true
	//   IFVAR GEN=0/1 → ECHO OTHERS gender_msg → roomBroadcast(123, msg)
	//
	// Room 123 players see the gender echo (via roomBroadcast) before "[Name] leaves."
	action := func(cmd string, args ...string) gameworld.ScriptStep {
		return gameworld.ScriptStep{Action: &gameworld.ScriptAction{Command: cmd, Args: args}}
	}
	block := func(b gameworld.ScriptBlock) gameworld.ScriptStep {
		return gameworld.ScriptStep{Block: &b}
	}

	kissBlock := gameworld.ScriptBlock{
		Type: "IFVERB",
		Args: []string{"KISS", "0"},
		Body: []gameworld.ScriptStep{
			action("ADD", "FLAG1", "1"),
			block(gameworld.ScriptBlock{
				Type: "IFVAR",
				Args: []string{"FLAG1", "=", "3"},
				Body: []gameworld.ScriptStep{
					action("ECHO", "PLAYER",
						`You hear the stone maiden's voice in your head, "You have freed me, if only for a moment, and as your reward, I am sending you on a great adventure, or at least you'll think so... if you live."%c%cSuddenly, you are jarred by a bolt of energy!%c`),
					action("MOVE", "170"),
					action("AFFECT", "170"),
					action("ECHO", "PLAYER",
						"Your body is wracked with pain and you realize that you are shrinking. How small you will get, you don't know.%cSuddenly the pain stops..."),
					action("AFFECT", "123"),
					block(gameworld.ScriptBlock{
						Type: "IFVAR",
						Args: []string{"GEN", "=", "0"},
						Body: []gameworld.ScriptStep{
							action("ECHO", "OTHERS",
								"As %n lustily kisses the stone maiden for a third time the statue comes to life! Smiling at %n, she points. Suddenly a spark flies from her fingertips and %n disappears.%cThe maiden becomes stone again."),
						},
					}),
					block(gameworld.ScriptBlock{
						Type: "IFVAR",
						Args: []string{"GEN", "=", "1"},
						Body: []gameworld.ScriptStep{
							action("ECHO", "OTHERS",
								"As %n playfully pecks the statue for a third time the statue comes to life! Smiling at %n, she points. Suddenly a spark flies from her fingertips and %n disappears.%cThe maiden becomes stone again."),
						},
					}),
				},
			}),
		},
	}

	room.Scripts = append(room.Scripts, kissBlock)
}

// nightshadeForage is deadly nightshade (item 587, adj 554), Raise Undead's
// reagent, as a rare swamp find: ratio 1, the same as mandrake root, Breath of
// Life's reagent, on the plains (SPRIOUT.SCR/SUMOUT.SCR FORAGEDEF PLAIN 494 542 1).
var nightshadeForage = gameworld.ForageDef{Terrain: "SWAMP", ItemNum: nightshadeReagentArch, AdjNum: 554, Ratio: 1}

// applyNightshadeForagePatch adds nightshadeForage to every forage list (year-
// round or seasonal) that has mandrake root, so nightshade is in season when
// mandrake root is (spring and summer) and equally rare.
func (e *GameEngine) applyNightshadeForagePatch() {
	add := func(defs []gameworld.ForageDef) []gameworld.ForageDef {
		hasMandrake := false
		for _, fd := range defs {
			if fd == nightshadeForage {
				return defs
			}
			if fd.ItemNum == 494 && fd.AdjNum == mandrakeAdj {
				hasMandrake = true
			}
		}
		if hasMandrake {
			defs = append(defs, nightshadeForage)
		}
		return defs
	}
	e.forageDefs = add(e.forageDefs)
	for season, defs := range e.seasonalForageDefs {
		e.seasonalForageDefs[season] = add(defs)
	}
}
