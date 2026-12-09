package engine

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// --- Summoning spell implementations ---

// castSummonFamiliar handles spell 122 — Summon Familiar.
// Summons a black cat (MNUMBER 7) or raven (MNUMBER 11) as the player's familiar.
func (e *GameEngine) castSummonFamiliar(player *Player) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	mnumber := []int{7, 11}[rand.Intn(2)]
	return e.spawnSummonedCreature(player, mnumber, true, "A shimmer of magical light coalesces into")
}

// castCallAnimal handles druid spell 504 — Call Animal.
// Summons one of several small animals (cat, falcon, sparrow, owl, raven).
func (e *GameEngine) castCallAnimal(player *Player) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	animalTypes := []int{7, 8, 9, 10, 11}
	mnumber := animalTypes[rand.Intn(len(animalTypes))]
	return e.spawnSummonedCreature(player, mnumber, true, "You call out to the wilds, and")
}

// castStickToSnake handles druid spell 517 — Stick to Snake.
// Transforms a stick into a viper (MNUMBER 15) that serves the caster.
func (e *GameEngine) castStickToSnake(player *Player) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	return e.spawnSummonedCreature(player, 15, true, "A stick nearby writhes and transforms into")
}

// castSummonElemental handles conjuration summon spells 106, 107, 108, 109, 123.
// Reagents are consumed at PREPARE time; this function only needs to spawn.
func (e *GameEngine) castSummonElemental(player *Player, spell *SpellDef) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	player.PreparedSpellReagentArch = 0

	mnumberMap := map[int]int{
		106: 5, // Fire Elemental
		107: 3, // Air Elemental
		108: 6, // Water Elemental
		109: 0, // Gargoyle
		123: 4, // Earth Elemental
	}
	flavorMap := map[int]string{
		106: "A pillar of fire erupts and takes form as",
		107: "The air swirls violently and coalesces into",
		108: "Water rises from nowhere and shapes itself into",
		109: "Stone and shadow merge in a grinding roar into",
		123: "The earth trembles and heaves upward as",
	}

	return e.spawnSummonedCreature(player, mnumberMap[spell.ID], false, flavorMap[spell.ID])
}

// sorcerousSummonsDemon maps Sorcerous Summons I/II (139/140) to the demon each one
// calls: the lesser (MNUMBER 110) and greater (MNUMBER 111) demons of Idemmu Ag. No
// surviving doc names them; they're the only lesser/greater demon pair in MONSTERS.SCR.
var sorcerousSummonsDemon = map[int]int{
	139: 110, // Sorcerous Summons I — lesser demon
	140: 111, // Sorcerous Summons II — greater demon
}

// castSorcerousSummons handles Sorcerous Summons I & II (139/140). Per MAGIC.TXT they
// "summon an angry, uncontrollable demon", so the demon is spawned as an ordinary wild
// monster rather than a summon — no SummonerName, no COMMAND — and the normal hostile
// aggro pass (both demons are STRATEGY 501) turns it on everyone in the room, caster
// included. There's no one-summon limit for the same reason: the caster doesn't own it.
func (e *GameEngine) castSorcerousSummons(player *Player, spell *SpellDef) *CommandResult {
	appear, ok := e.spawnSorcerousDemon(spell.ID, player.RoomNumber)
	if !ok {
		return &CommandResult{Messages: []string{"The summoning fails — no creature answers your call."}}
	}
	return &CommandResult{
		Messages:      []string{appear},
		RoomBroadcast: []string{appear},
	}
}

// spawnSorcerousDemon spawns spell 139/140's demon in roomNum as a wild hostile
// monster and returns its appearance line. Shared by player casts and monsters that
// list the spell (the vith drone, KOSS.SCR's winged panther — see resolveMonsterCast).
// It takes the monster lock itself, so the caller must not hold it.
func (e *GameEngine) spawnSorcerousDemon(spellID, roomNum int) (appear string, ok bool) {
	def := e.monsters[sorcerousSummonsDemon[spellID]]
	if def == nil || e.monsterMgr == nil {
		return "", false
	}
	hp := def.Body
	if def.ExtraBody > 0 {
		hp += rand.Intn(def.ExtraBody/2+1) + def.ExtraBody/2
	}
	e.spawnMonster(def, roomNum, hp)

	// TEXG is the monster's own appearance line (the lesser demon's "A thickening
	// cloud of mist gradually takes the form of a lesser demon."); the greater demon
	// has none, so it gets a generic one.
	appear = def.TextOverrides["TEXG"]
	if appear == "" {
		name := strings.ToLower(FormatMonsterName(def, e.monAdjs))
		appear = fmt.Sprintf("The air tears open with a foul stench, and %s%s steps through!", articleFor(name, def.Unique), name)
	}
	return appear, true
}

// sorcerousDemonPresent reports whether spell 139/140's demon is already alive in
// roomNum. Monsters won't cast the summons again while it is — their mana never
// recovers but KOSS.SCR's panther has 500 of it, enough to flood a room with 25
// demons in one fight. Takes the monster lock itself.
func (e *GameEngine) sorcerousDemonPresent(spellID, roomNum int) bool {
	demon := sorcerousSummonsDemon[spellID]
	for _, m := range e.monsterMgr.MonstersInRoom(roomNum) {
		if m.DefNumber == demon {
			return true
		}
	}
	return false
}

// spawnSummonedCreature creates a summoned monster in the player's room, links it to the player,
// and returns a CommandResult with flavor text. isFamiliar enables COMMAND WATCH.
func (e *GameEngine) spawnSummonedCreature(player *Player, mnumber int, isFamiliar bool, flavorPrefix string) *CommandResult {
	def := e.monsters[mnumber]
	if def == nil {
		return &CommandResult{Messages: []string{"The summoning fails — no creature answers your call."}}
	}

	hp := def.Body
	if def.ExtraBody > 0 {
		hp += rand.Intn(def.ExtraBody/2+1) + def.ExtraBody/2
	}

	e.monsterMgr.mu.Lock()
	inst := MonsterInstance{
		ID:           e.monsterMgr.nextID,
		DefNumber:    mnumber,
		RoomNumber:   player.RoomNumber,
		Alive:        true,
		CurrentHP:    hp,
		MaxHP:        hp,
		DefenseBonus: monsterPsiDefenseBonus(def.Disciplines),
		CurrentMana:  def.Mana,
		CurrentPsi:   def.Psi,
		SummonerName: player.FirstName,
		IsSummoned:   true,
		IsFamiliar:   isFamiliar,
		FollowTarget: player.FirstName,
	}
	idx := len(e.monsterMgr.instances)
	e.monsterMgr.instances = append(e.monsterMgr.instances, inst)
	e.monsterMgr.monstersByRoom[player.RoomNumber] = append(e.monsterMgr.monstersByRoom[player.RoomNumber], idx)
	player.SummonedCreatureID = e.monsterMgr.nextID
	e.monsterMgr.nextID++
	e.monsterMgr.mu.Unlock()

	cname := strings.ToLower(FormatMonsterName(def, e.monAdjs))
	carticle := articleFor(cname, def.Unique)

	summoned := fmt.Sprintf("%s %s%s!", flavorPrefix, carticle, cname)
	if isFamiliar {
		return &CommandResult{
			Messages:      []string{summoned, fmt.Sprintf("You have summoned %s%s as your familiar. (COMMAND FOLLOW ME, COMMAND STAY, COMMAND WATCH, COMMAND LOOK, COMMAND SAY <message>, COMMAND BEGONE)", carticle, cname)},
			RoomBroadcast: []string{fmt.Sprintf("%s%s appears in a shimmer of magical light.", capArticle(carticle), cname)},
		}
	}
	return &CommandResult{
		Messages:      []string{summoned, fmt.Sprintf("You have summoned %s%s. (COMMAND FOLLOW ME, COMMAND STAY, COMMAND GUARD ME, COMMAND UNGUARD ME, COMMAND ATTACK <name>, COMMAND LOOK, COMMAND SAY <message>, COMMAND BEGONE)", carticle, cname)},
		RoomBroadcast: []string{fmt.Sprintf("%s%s appears in a burst of magical energy.", capArticle(carticle), cname)},
	}
}

// castAnimateUndead handles Animate Skeleton (306) and Animate Zombie (307).
// Summons a fresh undead creature (skeleton or zombie) fully under the caster's
// control, exactly like a summoned elemental — permanent until dismissed.
func (e *GameEngine) castAnimateUndead(player *Player, mnumber int, flavorPrefix string) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	return e.spawnSummonedCreature(player, mnumber, false, flavorPrefix)
}

// castSummonSpectralWarrior handles spell 353 — Summon Spectral Warrior (MNUMBER 130).
// Requires ghoul dust (item 512 with Adj1 546) as a reagent, consumed at PREPARE time.
func (e *GameEngine) castSummonSpectralWarrior(player *Player) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	player.PreparedSpellReagentArch = 0
	return e.spawnSummonedCreature(player, 130, false, "Ghostly mist swirls and coalesces into")
}

// castWightAnimation handles spell 336 — Wight Animation. MAGIC.TXT: "necromancers of
// 17th rank can SUMMON a greater wight [MNUMBER 53], using wight dust skinned from a
// lesser." Requires wight dust (item 512 with adjective 547), consumed at PREPARE time.
func (e *GameEngine) castWightAnimation(player *Player) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	player.PreparedSpellReagentArch = 0
	return e.spawnSummonedCreature(player, 53, false, "Grave dust swirls upward and knits itself into")
}

// castControlUndead handles Control Undead I (308), II (309) and III (310). Rather than summoning
// a new creature, it dominates an existing undead creature in the room for 40 minutes,
// after which control lapses and the creature turns hostile again (see monsterTick).
// Which undead each one can take goes by the script's undead class (GMSCRIPT.DOC immunity
// 8: 3 lesser, 2 greater, 1 most powerful), not body points — MAGIC.TXT: "Control Undead
// is NOT based on body points", with I for skeletons, II for gnomen, III for spectral
// lords. Control I takes class 3, Control II classes 3 and 2, Control III any undead.
func (e *GameEngine) castControlUndead(player *Player, spell *SpellDef, args []string) *CommandResult {
	if player.SummonedCreatureID != 0 {
		return &CommandResult{Messages: []string{"You already have a summoned or controlled creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	if len(args) == 0 {
		return &CommandResult{Messages: []string{"Control which undead creature?"}, TargetNotFound: true}
	}
	targetName := strings.Join(args, " ")
	inst, def := e.findMonsterInRoom(player, targetName)
	if inst == nil {
		return &CommandResult{Messages: []string{fmt.Sprintf("You don't see '%s' here.", targetName)}, TargetNotFound: true}
	}
	if def.Race != 22 {
		return &CommandResult{Messages: []string{"Your spell has no effect — that creature is not undead."}, SpellNoEffect: true}
	}
	if inst.IsSummoned {
		return &CommandResult{Messages: []string{"That undead is already under someone's control."}, SpellNoEffect: true}
	}
	if undeadControlClass(def) < controlUndeadMinClass(spell.ID) {
		return &CommandResult{Messages: []string{"This undead's malevolent will is too strong for you to dominate."}, SpellNoEffect: true}
	}

	cname := strings.ToLower(FormatMonsterName(def, e.monAdjs))
	carticle := articleFor(cname, def.Unique)
	instID := inst.ID

	e.monsterMgr.mu.Lock()
	for i := range e.monsterMgr.instances {
		if e.monsterMgr.instances[i].ID == instID {
			e.monsterMgr.instances[i].IsSummoned = true
			e.monsterMgr.instances[i].SummonerName = player.FirstName
			e.monsterMgr.instances[i].FollowTarget = player.FirstName
			e.monsterMgr.instances[i].Target = ""
			e.monsterMgr.instances[i].MonsterTargetID = 0
			e.monsterMgr.instances[i].ControlExpiry = time.Now().Add(40 * time.Minute)
			break
		}
	}
	e.monsterMgr.mu.Unlock()
	player.SummonedCreatureID = instID

	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("You fix your gaze on %s%s and speak words of dark binding!", carticle, cname),
			fmt.Sprintf("%s%s falls under your control for 40 minutes. (COMMAND FOLLOW ME, COMMAND STAY, COMMAND GUARD ME, COMMAND UNGUARD ME, COMMAND ATTACK <name>, COMMAND LOOK, COMMAND SAY <message>, COMMAND BEGONE)", capArticle(carticle), cname),
		},
		RoomBroadcast: []string{fmt.Sprintf("%s fixes %s gaze on %s%s, who suddenly goes still and obedient.", player.DisplayName(), player.Possessive(), carticle, cname)},
	}
}

// undeadControlClass is an undead's class for Control Undead: its undead affecting
// immunity (3 lesser, 2 greater, 1 most powerful), or 2 when the script leaves it unset.
func undeadControlClass(def *gameworld.MonsterDef) int {
	if c := def.Immunities[8]; c >= 1 && c <= 3 {
		return c
	}
	return 2
}

// controlUndeadMinClass is the most powerful class (lowest number) a Control Undead
// spell can take.
func controlUndeadMinClass(spellID int) int {
	switch spellID {
	case 310:
		return 1
	case 309:
		return 2
	}
	return 3
}

// castCommandSpell handles Command (205), Domination I (206), and Domination II (214).
// Each temporarily dominates a living (non-undead) creature in the room, granting the
// same COMMAND-verb control as a summoned elemental, but only for the spell's duration —
// control lapses automatically via the same ControlExpiry check monsterTick already runs
// for Control Undead (see castControlUndead). Recasting on the creature already under the
// caster's control resets the duration rather than stacking it. Caps are checked against
// the creature's CURRENT body points, not its max:
//
//	205 Command:      <=50  current body,  2 minute duration
//	206 Domination I:  <=100 current body, 20 minute duration
//	214 Domination II: <=200 current body, 20 minute duration
func (e *GameEngine) castCommandSpell(player *Player, spell *SpellDef, args []string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: []string{fmt.Sprintf("%s which creature?", spell.Name)}, TargetNotFound: true}
	}
	targetName := strings.Join(args, " ")
	inst, def := e.findMonsterInRoom(player, targetName)
	if inst == nil {
		return &CommandResult{Messages: []string{fmt.Sprintf("You don't see '%s' here.", targetName)}, TargetNotFound: true}
	}
	if def.Race == 22 {
		return &CommandResult{Messages: []string{"Your spell has no effect — that creature is undead."}}
	}

	var bodyCap int
	var duration time.Duration
	switch spell.ID {
	case 205:
		bodyCap, duration = 50, 2*time.Minute
	case 206:
		bodyCap, duration = 100, 20*time.Minute
	default: // 214
		bodyCap, duration = 200, 20*time.Minute
	}

	instID := inst.ID
	recasting := player.SummonedCreatureID != 0 && player.SummonedCreatureID == instID

	if inst.CurrentHP > bodyCap {
		return &CommandResult{Messages: []string{"This creature's will is too strong for you to dominate."}}
	}
	if player.SummonedCreatureID != 0 && !recasting {
		return &CommandResult{Messages: []string{"You already have a summoned or controlled creature. Use COMMAND BEGONE to dismiss it first."}, SpellNoEffect: true}
	}
	if inst.IsSummoned && !recasting {
		return &CommandResult{Messages: []string{"That creature is already under someone's control."}}
	}

	cname := strings.ToLower(FormatMonsterName(def, e.monAdjs))
	carticle := articleFor(cname, def.Unique)
	durLabel := fmt.Sprintf("%d minutes", int(duration.Minutes()))

	e.monsterMgr.mu.Lock()
	for i := range e.monsterMgr.instances {
		if e.monsterMgr.instances[i].ID == instID {
			e.monsterMgr.instances[i].IsSummoned = true
			e.monsterMgr.instances[i].SummonerName = player.FirstName
			if !recasting {
				e.monsterMgr.instances[i].FollowTarget = player.FirstName
				e.monsterMgr.instances[i].Target = ""
				e.monsterMgr.instances[i].MonsterTargetID = 0
			}
			e.monsterMgr.instances[i].ControlExpiry = time.Now().Add(duration)
			break
		}
	}
	e.monsterMgr.mu.Unlock()
	player.SummonedCreatureID = instID

	if recasting {
		return &CommandResult{
			Messages: []string{
				fmt.Sprintf("You fix your gaze on %s%s once more, renewing your dominion!", carticle, cname),
				fmt.Sprintf("Your control over %s%s is refreshed for %s.", carticle, cname, durLabel),
			},
			RoomBroadcast: []string{fmt.Sprintf("%s fixes %s gaze on %s%s again.", player.DisplayName(), player.Possessive(), carticle, cname)},
		}
	}
	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("You fix your gaze on %s%s and speak words of dark binding!", carticle, cname),
			fmt.Sprintf("%s%s falls under your control for %s. (COMMAND FOLLOW ME, COMMAND STAY, COMMAND GUARD ME, COMMAND UNGUARD ME, COMMAND ATTACK <name>, COMMAND LOOK, COMMAND SAY <message>, COMMAND BEGONE)", capArticle(carticle), cname, durLabel),
		},
		RoomBroadcast: []string{fmt.Sprintf("%s fixes %s gaze on %s%s, who suddenly goes still and obedient.", player.DisplayName(), player.Possessive(), carticle, cname)},
	}
}

// castSpeakWithDead handles spell 311 — Speak with Dead. Grants a dead player in the
// room the ability to speak again, even though they remain otherwise incapacitated.
func (e *GameEngine) castSpeakWithDead(player *Player, args []string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: []string{"Speak with Dead requires a target. Cast it on a dead player's body."}, TargetNotFound: true}
	}
	targetName := strings.ToLower(strings.Join(args, " "))
	target := e.findPlayerInRoom(player, targetName)
	if target == nil {
		return &CommandResult{Messages: []string{"You don't see that here."}, TargetNotFound: true}
	}
	if !target.Dead {
		return &CommandResult{Messages: []string{fmt.Sprintf("%s is not dead.", target.FirstName)}}
	}
	target.SpeakWhileDead = true
	return &CommandResult{
		Messages:      []string{fmt.Sprintf("You commune with %s's spirit, granting it the power of speech.", target.FirstName)},
		RoomBroadcast: []string{fmt.Sprintf("%s murmurs strange words over %s's body.", player.DisplayName(), target.DisplayName())},
		TargetName:    target.FirstName,
		TargetMsg:     []string{fmt.Sprintf("%s's words wash over you, and you find you can speak once more, though the rest of you remains still and cold.", player.FirstName)},
		PlayerState:   target,
	}
}

// --- COMMAND verb ---

// doCommand handles the COMMAND verb for controlling summoned creatures.
func (e *GameEngine) doCommand(ctx context.Context, player *Player, args []string, rawInput string) *CommandResult {
	_ = ctx
	if player.SummonedCreatureID == 0 {
		return &CommandResult{Messages: []string{"You have no summoned creature to command."}}
	}
	if len(args) == 0 {
		return &CommandResult{Messages: []string{"Command it to do what? (FOLLOW ME, FOLLOW <name>, STAY, BEGONE, WATCH, GUARD ME, GUARD <name>, UNGUARD ME, UNGUARD <name>, ATTACK/KILL <name>, LOOK, SAY/ECHO <message>, or a direction)"}}
	}

	// Locate the summoned creature in the manager
	e.monsterMgr.mu.Lock()
	var inst *MonsterInstance
	for i := range e.monsterMgr.instances {
		if e.monsterMgr.instances[i].ID == player.SummonedCreatureID && e.monsterMgr.instances[i].Alive {
			inst = &e.monsterMgr.instances[i]
			break
		}
	}
	if inst == nil {
		player.SummonedCreatureID = 0
		e.monsterMgr.mu.Unlock()
		return &CommandResult{Messages: []string{"Your summoned creature is gone."}}
	}
	defNum := inst.DefNumber
	isFamiliar := inst.IsFamiliar
	instRoom := inst.RoomNumber
	instID := inst.ID
	e.monsterMgr.mu.Unlock()

	def := e.monsters[defNum]
	if def == nil {
		return &CommandResult{Messages: []string{"Your summoned creature seems confused."}}
	}

	cname := strings.ToLower(FormatMonsterName(def, e.monAdjs))
	carticle := articleFor(cname, def.Unique)
	capCname := capArticle(carticle) + cname

	sub := strings.ToLower(args[0])
	// LEGENDS.DOC's COMMAND list: KILL <victim> and ECHO ("The creature
	// repeats what you speak") are the manual's names for ATTACK and SAY.
	switch sub {
	case "kill":
		sub = "attack"
	case "echo":
		sub = "say"
	}
	rest := ""
	if len(args) > 1 {
		rest = strings.ToLower(strings.Join(args[1:], " "))
	}
	// rawRest preserves the original case of the message for COMMAND SAY — args is
	// derived from the fully-uppercased input, so it can't be used for that.
	rawRest := extractRawArgs(rawInput, 2)

	// Determine how the player appears to others (hidden/invisible → "something")
	isHidden := player.Hidden || player.Invisible || player.PhantomForm || player.GMInvis
	sameRoom := instRoom == player.RoomNumber

	// commandBroadcast returns the gaze+says lines to show in the player's room to others.
	commandBroadcast := func(commandText string) []string {
		var msgs []string
		if !isHidden {
			if sameRoom {
				msgs = append(msgs, fmt.Sprintf("%s gazes over at %s%s.", player.FirstName, carticle, cname))
			} else {
				msgs = append(msgs, fmt.Sprintf("%s gazes into the distance.", player.FirstName))
			}
		}
		speakerName := player.FirstName
		if isHidden {
			speakerName = "something"
		}
		msgs = append(msgs, fmt.Sprintf("%s says, \"I command you to %s!\"", speakerName, commandText))
		return msgs
	}

	// COMMAND <direction>: "Move in a direction, e.g. NORTH, WEST, etc."
	if dir, ok := scriptDirections[strings.ToUpper(sub)]; ok && rest == "" {
		return e.commandCreatureMove(player, instID, dir, capCname, commandBroadcast)
	}

	switch sub {
	case "follow":
		// COMMAND FOLLOW ME — follow the summoner
		// COMMAND FOLLOW <name> — follow another player in the creature's room
		followTarget := player.FirstName
		followLabel := "follow me"
		if rest != "" && rest != "me" {
			// Find the named player in the creature's room
			found := false
			if e.sessions != nil {
				for _, p := range e.sessions.OnlinePlayers() {
					if p.NameMatches(rest) && p.RoomNumber == instRoom && !p.Dead {
						followTarget = p.FirstName // internal bookkeeping: real name, not the apparent one
						followLabel = "follow " + p.DisplayName()
						found = true
						break
					}
				}
			}
			if !found {
				return &CommandResult{Messages: []string{fmt.Sprintf("You don't see '%s' where your %s is.", rest, cname)}}
			}
		}
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			if e.monsterMgr.instances[i].ID == instID {
				e.monsterMgr.instances[i].FollowTarget = followTarget
				e.monsterMgr.instances[i].WatchMode = false
				e.monsterMgr.instances[i].GuardingPlayers = nil
				break
			}
		}
		e.monsterMgr.mu.Unlock()
		e.setWatching(player.FirstName, 0)
		actionMsg := fmt.Sprintf("%s is now following %s.", capCname, followTarget)
		if sameRoom {
			rb := commandBroadcast(followLabel)
			rb = append(rb, actionMsg)
			return &CommandResult{
				Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
				RoomBroadcast: rb,
			}
		}
		if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{actionMsg})
		}
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
			RoomBroadcast: commandBroadcast(followLabel),
		}

	case "stay":
		// COMMAND STAY — stop following (or guarding) and remain in the current room
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			if e.monsterMgr.instances[i].ID == instID {
				e.monsterMgr.instances[i].FollowTarget = ""
				e.monsterMgr.instances[i].WatchMode = false
				e.monsterMgr.instances[i].GuardingPlayers = nil
				break
			}
		}
		e.monsterMgr.mu.Unlock()
		e.setWatching(player.FirstName, 0)
		actionMsg := fmt.Sprintf("%s stays put.", capCname)
		if sameRoom {
			rb := commandBroadcast("stay")
			rb = append(rb, actionMsg)
			return &CommandResult{
				Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
				RoomBroadcast: rb,
			}
		}
		if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{actionMsg})
		}
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
			RoomBroadcast: commandBroadcast("stay"),
		}

	case "begone":
		// COMMAND BEGONE — dismiss the creature
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			if e.monsterMgr.instances[i].ID == instID {
				instRoom = e.monsterMgr.instances[i].RoomNumber
				e.monsterMgr.instances[i].Alive = false
				break
			}
		}
		roomIdx := e.monsterMgr.monstersByRoom[instRoom]
		for i, ri := range roomIdx {
			if ri < len(e.monsterMgr.instances) && e.monsterMgr.instances[ri].ID == instID {
				e.monsterMgr.monstersByRoom[instRoom] = append(roomIdx[:i], roomIdx[i+1:]...)
				break
			}
		}
		if len(e.monsterMgr.monstersByRoom[instRoom]) == 0 {
			delete(e.monsterMgr.monstersByRoom, instRoom)
		}
		e.monsterMgr.mu.Unlock()
		player.SummonedCreatureID = 0
		e.setWatching(player.FirstName, 0)

		dismissMsg := fmt.Sprintf("%s suddenly vanishes in a puff of gray smoke.", capCname)
		rb := commandBroadcast("begone")
		if sameRoom {
			// Creature is here — append the dismissal to the same room broadcast
			rb = append(rb, dismissMsg)
			return &CommandResult{
				Messages:      []string{dismissMsg},
				RoomBroadcast: rb,
			}
		}
		// Creature is elsewhere — send its dismissal to its room
		if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{dismissMsg})
		}
		return &CommandResult{
			Messages:      []string{dismissMsg},
			RoomBroadcast: rb,
		}

	case "watch":
		// COMMAND WATCH — familiar watches its room and echoes events to the summoner
		if !isFamiliar {
			return &CommandResult{Messages: []string{"Only familiars can watch a room. Elementals and gargoyles use COMMAND GUARD ME instead."}}
		}
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			if e.monsterMgr.instances[i].ID == instID {
				e.monsterMgr.instances[i].WatchMode = true
				e.monsterMgr.instances[i].FollowTarget = ""
				instRoom = e.monsterMgr.instances[i].RoomNumber
				break
			}
		}
		e.monsterMgr.mu.Unlock()
		e.setWatching(player.FirstName, instRoom)
		if instRoom == player.RoomNumber {
			return &CommandResult{Messages: []string{fmt.Sprintf("Your %s will watch this room and relay events to you via ** messages when you move away.", cname)}}
		}
		return &CommandResult{Messages: []string{fmt.Sprintf("Your %s is watching its current room and will relay ** messages to you.", cname)}}

	case "guard":
		// COMMAND GUARD ME / COMMAND GUARD <name>
		if isFamiliar {
			return &CommandResult{Messages: []string{"Familiars cannot guard. Use COMMAND FOLLOW ME to keep them with you."}}
		}
		guardTarget := rest
		if guardTarget == "" || guardTarget == "me" {
			guardTarget = player.FirstName
		}
		if guardTarget != player.FirstName {
			found := false
			if e.sessions != nil {
				for _, p := range e.sessions.OnlinePlayers() {
					if p.NameMatches(guardTarget) && p.RoomNumber == instRoom {
						guardTarget = p.FirstName // internal bookkeeping: real name, not the apparent one
						found = true
						break
					}
				}
			}
			if !found {
				return &CommandResult{Messages: []string{fmt.Sprintf("You don't see '%s' where your %s is.", rest, cname)}}
			}
		}
		var alreadyGuarding bool
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			if e.monsterMgr.instances[i].ID == instID {
				cur := e.monsterMgr.instances[i].GuardingPlayers
				if containsString(cur, guardTarget) {
					// Not a toggle — COMMAND UNGUARD is the only way to stop.
					alreadyGuarding = true
				} else {
					// Guarding is purely additive — it adds guardTarget to the guard
					// list (a creature can guard several people at once) and must never
					// touch FollowTarget. Only COMMAND FOLLOW <target> changes who the
					// creature follows.
					e.monsterMgr.instances[i].GuardingPlayers = append(cur, guardTarget)
					e.monsterMgr.instances[i].Target = ""
				}
				break
			}
		}
		e.monsterMgr.mu.Unlock()

		if alreadyGuarding {
			if guardTarget == player.FirstName {
				return &CommandResult{Messages: []string{fmt.Sprintf("%s is already guarding you.", capCname)}}
			}
			return &CommandResult{Messages: []string{fmt.Sprintf("%s is already guarding %s.", capCname, guardTarget)}}
		}

		guardLabel := "guard " + guardTarget
		if guardTarget == player.FirstName {
			guardLabel = "guard me"
		}
		rb := commandBroadcast(guardLabel)
		if sameRoom {
			rb = append(rb, fmt.Sprintf("%s stands guard over %s.", capCname, guardTarget))
		} else if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{fmt.Sprintf("%s stands guard over %s.", capCname, guardTarget)})
		}
		if guardTarget != player.FirstName && e.sendToPlayer != nil {
			e.sendToPlayer(guardTarget, []string{fmt.Sprintf("%s is now guarding you.", capCname)})
		}
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
			RoomBroadcast: rb,
		}

	case "unguard":
		// COMMAND UNGUARD ME / COMMAND UNGUARD <name> — the only way to stop a guard.
		if isFamiliar {
			return &CommandResult{Messages: []string{"Familiars cannot guard."}}
		}
		var cur []string
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			if e.monsterMgr.instances[i].ID == instID {
				cur = append([]string{}, e.monsterMgr.instances[i].GuardingPlayers...)
				break
			}
		}
		e.monsterMgr.mu.Unlock()
		guardTarget := ""
		if rest == "" || rest == "me" {
			guardTarget = player.FirstName
		} else {
			if e.sessions != nil {
				for _, p := range e.sessions.OnlinePlayers() {
					if p.NameMatches(rest) && containsString(cur, p.FirstName) {
						guardTarget = p.FirstName
						break
					}
				}
			}
			if guardTarget == "" {
				for _, n := range cur {
					if strings.HasPrefix(strings.ToLower(n), strings.ToLower(rest)) {
						guardTarget = n
						break
					}
				}
			}
			if guardTarget == "" {
				return &CommandResult{Messages: []string{fmt.Sprintf("Your %s is not guarding '%s'.", cname, rest)}}
			}
		}
		if !containsString(cur, guardTarget) {
			return &CommandResult{Messages: []string{fmt.Sprintf("%s is not guarding you.", capCname)}}
		}
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			if e.monsterMgr.instances[i].ID == instID {
				var next []string
				for _, n := range e.monsterMgr.instances[i].GuardingPlayers {
					if n != guardTarget {
						next = append(next, n)
					}
				}
				e.monsterMgr.instances[i].GuardingPlayers = next
				break
			}
		}
		e.monsterMgr.mu.Unlock()

		guardLabel := "unguard " + guardTarget
		if guardTarget == player.FirstName {
			guardLabel = "unguard me"
		}
		rb := commandBroadcast(guardLabel)
		if sameRoom {
			rb = append(rb, fmt.Sprintf("%s stops guarding %s.", capCname, guardTarget))
		} else if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{fmt.Sprintf("%s stops guarding %s.", capCname, guardTarget)})
		}
		if guardTarget != player.FirstName && e.sendToPlayer != nil {
			e.sendToPlayer(guardTarget, []string{fmt.Sprintf("%s is no longer guarding you.", capCname)})
		}
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
			RoomBroadcast: rb,
		}

	case "attack":
		// COMMAND ATTACK <name> — direct the creature to attack a player or monster
		if isFamiliar {
			return &CommandResult{Messages: []string{"Familiars cannot attack on command. Summon an elemental or gargoyle for combat support."}}
		}
		if rest == "" {
			return &CommandResult{Messages: []string{"Attack who? (COMMAND ATTACK <name>)"}}
		}

		// Check players first
		var targetPlayer *Player
		if e.sessions != nil {
			for _, p := range e.sessions.OnlinePlayers() {
				if p.NameMatches(rest) && p.RoomNumber == instRoom && !p.Dead {
					targetPlayer = p
					break
				}
			}
		}
		if targetPlayer != nil && targetPlayer.FirstName == player.FirstName {
			return &CommandResult{Messages: []string{"You cannot command your creature to attack you."}}
		}

		if targetPlayer != nil {
			e.monsterMgr.mu.Lock()
			for i := range e.monsterMgr.instances {
				if e.monsterMgr.instances[i].ID == instID {
					e.monsterMgr.instances[i].Target = targetPlayer.FirstName
					e.monsterMgr.instances[i].MonsterTargetID = 0
					// GuardingPlayers is intentionally left alone — guarding and attacking
					// on command aren't mutually exclusive (see the "purely additive"
					// comment in the "guard" case above), so a creature ordered to attack
					// keeps intercepting attacks on whoever it's guarding.
					e.monsterMgr.instances[i].FollowTarget = ""
					break
				}
			}
			e.monsterMgr.mu.Unlock()
			attackLabel := "attack " + targetPlayer.FirstName
			rb := commandBroadcast(attackLabel)
			if sameRoom {
				rb = append(rb, fmt.Sprintf("%s moves to attack %s!", capCname, targetPlayer.FirstName))
			} else if e.localRoomBroadcast != nil {
				e.localRoomBroadcast(instRoom, []string{fmt.Sprintf("%s moves to attack %s!", capCname, targetPlayer.FirstName)})
			}
			return &CommandResult{
				Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
				RoomBroadcast: rb,
			}
		}

		// Check monsters in the creature's room
		var monsterTargetID int
		var monsterTargetName string
		e.monsterMgr.mu.Lock()
		for i := range e.monsterMgr.instances {
			m := &e.monsterMgr.instances[i]
			if !m.Alive || m.RoomNumber != instRoom || m.ID == instID {
				continue
			}
			mDef := e.monsters[m.DefNumber]
			if mDef == nil {
				continue
			}
			mName := strings.ToLower(FormatMonsterName(mDef, e.monAdjs))
			if strings.Contains(mName, rest) {
				monsterTargetID = m.ID
				monsterTargetName = mName
				break
			}
		}
		if monsterTargetID > 0 {
			for i := range e.monsterMgr.instances {
				if e.monsterMgr.instances[i].ID == instID {
					e.monsterMgr.instances[i].MonsterTargetID = monsterTargetID
					e.monsterMgr.instances[i].Target = ""
					// GuardingPlayers left alone — see the player-target attack branch above.
					e.monsterMgr.instances[i].FollowTarget = ""
					break
				}
			}
		}
		e.monsterMgr.mu.Unlock()

		if monsterTargetID == 0 {
			return &CommandResult{Messages: []string{fmt.Sprintf("You don't see '%s' where your %s is.", rest, cname)}}
		}
		mArt := articleFor(monsterTargetName, false)
		attackLabel := "attack " + mArt + monsterTargetName
		rb := commandBroadcast(attackLabel)
		if sameRoom {
			rb = append(rb, fmt.Sprintf("%s moves to attack %s%s!", capCname, mArt, monsterTargetName))
		} else if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{fmt.Sprintf("%s moves to attack %s%s!", capCname, mArt, monsterTargetName)})
		}
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
			RoomBroadcast: rb,
		}

	case "say":
		// COMMAND SAY <message> — the creature repeats the message aloud
		if rawRest == "" {
			return &CommandResult{Messages: []string{"Command it to say what? (COMMAND SAY <message>)"}}
		}
		// Unlike every other COMMAND, SAY skips the commandBroadcast echo (the gaze
		// and "I command you to say ...!") so onlookers hear only the creature.
		spokenLine := fmt.Sprintf("%s says, \"%s\"", capCname, rawRest)
		if sameRoom {
			return &CommandResult{
				Messages:      []string{spokenLine},
				RoomBroadcast: []string{spokenLine},
			}
		}
		if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{spokenLine})
		}
		return &CommandResult{
			Messages: []string{fmt.Sprintf("%s acknowledges your command.", capCname)},
		}

	case "look":
		// COMMAND LOOK — the creature gazes around, and the summoner sees the room
		// through its senses, exactly as if they were standing there themselves.
		lookMsg := fmt.Sprintf("%s gazes at the surroundings.", capCname)
		rb := commandBroadcast("look")

		savedRoom := player.RoomNumber
		player.RoomNumber = instRoom
		lookResult := e.doLook(player)
		player.RoomNumber = savedRoom
		msgs := append([]string{fmt.Sprintf("Through your %s's senses, you see:", cname)}, lookResult.Messages...)

		if sameRoom {
			rb = append(rb, lookMsg)
			return &CommandResult{
				Messages:      msgs,
				RoomBroadcast: rb,
			}
		}
		if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(instRoom, []string{lookMsg})
		}
		return &CommandResult{
			Messages:      msgs,
			RoomBroadcast: rb,
		}

	default:
		return &CommandResult{Messages: []string{"Unknown command. Options: FOLLOW ME, FOLLOW <name>, STAY, BEGONE, WATCH, GUARD ME, GUARD <name>, UNGUARD ME, UNGUARD <name>, ATTACK/KILL <name>, LOOK, SAY/ECHO <message>, or a direction"}}
	}
}

// ForwardToWatchers relays room broadcast messages (player speech, actions, combat,
// arrivals/departures) to players whose familiar/summoned creature is watching that room
// via COMMAND WATCH. Exported so the API layer can call it for the RoomBroadcast/
// OldRoomMsg paths, not just monster AI activity routed through SetLocalRoomBroadcast.
func (e *GameEngine) ForwardToWatchers(roomNum int, messages []string) {
	e.forwardToWatchers(roomNum, messages)
}

// forwardToWatchers sends room broadcast messages to players whose familiar is watching that room.
// Uses e.watching (protected by e.watchMu) — safe to call while monsterMgr.mu is held.
func (e *GameEngine) forwardToWatchers(roomNum int, messages []string) {
	if e.sendToPlayer == nil || e.sessions == nil || len(messages) == 0 {
		return
	}

	e.watchMu.RLock()
	var summoners []string
	for playerName, watchRoom := range e.watching {
		if watchRoom == roomNum {
			summoners = append(summoners, playerName)
		}
	}
	e.watchMu.RUnlock()

	if len(summoners) == 0 {
		return
	}

	prefixed := make([]string, len(messages))
	for i, m := range messages {
		prefixed[i] = "** " + m
	}

	players := e.sessions.OnlinePlayers()
	for _, name := range summoners {
		for _, p := range players {
			if p.FirstName == name && p.RoomNumber != roomNum {
				e.sendToPlayer(name, prefixed)
				break
			}
		}
	}
}

// dismissSummonedCreature removes the player's summoned creature from the world.
// Safe to call without any lock held. Does nothing if the player has no summoned creature.
func (e *GameEngine) dismissSummonedCreature(player *Player) {
	if player.SummonedCreatureID == 0 || e.monsterMgr == nil {
		return
	}
	e.monsterMgr.mu.Lock()
	idx := e.monsterMgr.indexOfID(player.SummonedCreatureID)
	if idx < 0 {
		player.SummonedCreatureID = 0
		e.monsterMgr.mu.Unlock()
		return
	}
	inst := &e.monsterMgr.instances[idx]
	if !inst.Alive {
		player.SummonedCreatureID = 0
		e.monsterMgr.mu.Unlock()
		return
	}

	def := e.monsters[inst.DefNumber]
	roomNum := inst.RoomNumber
	inst.Alive = false
	inst.DeathTime = time.Now()

	roomIdx := e.monsterMgr.monstersByRoom[roomNum]
	for i, ri := range roomIdx {
		if ri < len(e.monsterMgr.instances) && e.monsterMgr.instances[ri].ID == inst.ID {
			e.monsterMgr.monstersByRoom[roomNum] = append(roomIdx[:i], roomIdx[i+1:]...)
			break
		}
	}
	if len(e.monsterMgr.monstersByRoom[roomNum]) == 0 {
		delete(e.monsterMgr.monstersByRoom, roomNum)
	}
	e.monsterMgr.mu.Unlock()

	player.SummonedCreatureID = 0
	e.setWatching(player.FirstName, 0)

	if e.localRoomBroadcast != nil && def != nil {
		cname := strings.ToLower(FormatMonsterName(def, e.monAdjs))
		carticle := capArticle(articleFor(cname, def.Unique))
		texD := def.TextOverrides["TEXD"]
		var msg string
		if texD != "" {
			msg = fmt.Sprintf("%s%s %s", carticle, cname, texD)
		} else {
			msg = fmt.Sprintf("%s%s dissipates as its summoner departs.", carticle, cname)
		}
		e.localRoomBroadcast(roomNum, []string{msg})
	}
}

// leaveCreaturesBehind makes the summoned and controlled creatures in roomNum stop
// following and guarding player, who has gone past a closed door they can't. They
// stay under their controller's command. Returns the messages to show player.
func (e *GameEngine) leaveCreaturesBehind(player *Player, roomNum int, door string) (msgs []string) {
	if e.monsterMgr == nil {
		return nil
	}
	e.monsterMgr.mu.Lock()
	defer e.monsterMgr.mu.Unlock()
	for i := range e.monsterMgr.instances {
		inst := &e.monsterMgr.instances[i]
		if !inst.Alive || !inst.IsSummoned || inst.RoomNumber != roomNum ||
			(inst.FollowTarget != player.FirstName && !containsString(inst.GuardingPlayers, player.FirstName)) {
			continue
		}
		if inst.FollowTarget == player.FirstName {
			inst.FollowTarget = ""
		}
		// Off guard duty too, or monsterTick sets it following again.
		inst.GuardingPlayers = removeFromStringSlice(append([]string(nil), inst.GuardingPlayers...), player.FirstName)
		if def := e.monsters[inst.DefNumber]; def != nil {
			cname := strings.ToLower(FormatMonsterName(def, e.monAdjs))
			msgs = append(msgs, fmt.Sprintf("%s%s can't follow you through the closed %s and is left behind.", capArticle(articleFor(cname, def.Unique)), cname, door))
		}
	}
	return msgs
}

// clearPlayerFromGuards removes playerName from all summoned creatures' GuardingPlayers lists.
// Call this when a player dies or disconnects so guards no longer reference them.
func (e *GameEngine) clearPlayerFromGuards(playerName string) {
	if e.monsterMgr == nil {
		return
	}
	e.monsterMgr.mu.Lock()
	for i := range e.monsterMgr.instances {
		inst := &e.monsterMgr.instances[i]
		if !inst.IsSummoned || len(inst.GuardingPlayers) == 0 {
			continue
		}
		var next []string
		for _, n := range inst.GuardingPlayers {
			if n != playerName {
				next = append(next, n)
			}
		}
		inst.GuardingPlayers = next
	}
	e.monsterMgr.mu.Unlock()
}

// commandCreatureMove sends a summoned or controlled creature through one of
// its room's exits (COMMAND <direction>). It stops following or guarding — it
// was told to go somewhere else — and a watching familiar watches its new room.
func (e *GameEngine) commandCreatureMove(player *Player, instID int, dir, capCname string, commandBroadcast func(string) []string) *CommandResult {
	dirName := directionNames[dir]
	e.monsterMgr.mu.Lock()
	idx := e.monsterMgr.indexOfID(instID)
	if idx < 0 || !e.monsterMgr.instances[idx].Alive {
		e.monsterMgr.mu.Unlock()
		return &CommandResult{Messages: []string{"Your summoned creature is gone."}}
	}
	inst := &e.monsterMgr.instances[idx]
	fromRoom := inst.RoomNumber
	room := e.rooms[fromRoom]
	dest := 0
	if room != nil {
		dest = room.Exits[dir]
	}
	switch {
	case dest <= 0 || e.rooms[dest] == nil:
		e.monsterMgr.mu.Unlock()
		return &CommandResult{Messages: []string{fmt.Sprintf("%s can't go %s from where it is.", capCname, dirName)}}
	case inst.Target != "" || inst.MonsterTargetID > 0:
		e.monsterMgr.mu.Unlock()
		return &CommandResult{Messages: []string{fmt.Sprintf("%s is too busy fighting to go anywhere.", capCname)}}
	case inst.heldInPlace() || inst.Sleeping || inst.Webbed || inst.Tentacled || inst.Stunned || inst.KnockedDown || inst.Immobilized || inst.Imprisoned:
		e.monsterMgr.mu.Unlock()
		return &CommandResult{Messages: []string{fmt.Sprintf("%s can't move right now.", capCname)}}
	}
	inst.FollowTarget = ""
	inst.GuardingPlayers = nil
	watching := inst.WatchMode
	e.monsterMgr.moveMonster(idx, dest)
	e.moveMonsterStalkers(instID, fromRoom, dest)
	e.monsterMgr.mu.Unlock()
	if watching {
		e.setWatching(player.FirstName, dest)
	}

	leaveMsg := fmt.Sprintf("%s goes %s.", capCname, dirName)
	arriveMsg := fmt.Sprintf("%s arrives.", capCname)
	result := &CommandResult{Messages: []string{fmt.Sprintf("%s acknowledges your command and goes %s.", capCname, dirName)}}
	if fromRoom == player.RoomNumber {
		result.RoomBroadcast = append(commandBroadcast("go "+dirName), leaveMsg)
	} else {
		result.RoomBroadcast = commandBroadcast("go " + dirName)
		if e.localRoomBroadcast != nil {
			e.localRoomBroadcast(fromRoom, []string{leaveMsg})
		}
	}
	if e.localRoomBroadcast != nil {
		e.localRoomBroadcast(dest, []string{arriveMsg})
	}
	return result
}
