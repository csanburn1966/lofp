package engine

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Mind over Mind: attacks on a mind, the psychic defenses against them, and the
// screen-breakers that crumple those defenses (LEGENDS.DOC, PSIONICS section).
//
//   - Mental attacks (Probe, Blast, Crush, Confuse, Terror, Domination,
//     Disruption, Warp Mind, Pain) are stopped outright by a psychic defense, and
//     creatures without a normal nervous system (IMMUNITY 6 at 0) or undead are
//     immune: "Undead and creatures without nervous systems are typically immune
//     to psionic mental attacks."
//   - The defenses (Screen, Shield, Barrier, Fortress) are tiers 1-4. Each
//     breaker crumples defenses up to its own tier: Penetration a Screen,
//     Invasion a Shield or Screen, Insinuation a Barrier and below, Siege all.
//     They no longer add physical defense; they add PsiResist against the
//     physical psionic attacks (Kinetic Thrust, Pyrokinetics...).
//   - A Psychic Probe leaves its target "vulnerable to all further mental attacks
//     without resistance as long as they come from the originating psionicist",
//     one probe at a time, until the target Ejects it.
//
// Monsters' defensive disciplines are always active (GMSCRIPT.DOC), so a broken
// or disrupted monster defense comes back after a minute.

// Internal discipline IDs used here (players type the LEGENDS.DOC numbers; see
// psiDocNumbers).
const (
	psiCallInnerPowerID = 11
	psiForceFieldID     = 13
	psiEtherealID       = 15
	psiProbeID          = 52
	psiBlastID          = 53
	psiCrushID          = 55
	psiTerrorID         = 56
	psiConfuseID        = 59
	psiDominationID     = 61
	psiDisruptionID     = 62
	psiWarpMindID       = 64
	psiPainID           = 65
	psiClairvoyanceID   = 67
	psiEjectID          = 68
	psiFocusSkillID     = 60
	psiCloakAuraID      = 69
)

const (
	focusSkillBonus           = 25 // Focus Skill: "a +25 bonus to whatever the psionicist's next skill roll happens to be"
	confusePenalty            = 40 // Confuse: "a -40 penalty on whatever the victim's next skill roll happens to be"
	terrorDefensePenalty      = 25 // Terror: "-25 defense penalty"
	forceFieldOffensePenalty  = 75 // Force Field: "+75 bonus to defense but also a -75 penalty to offense"
	painKneelDefensePenalty   = 10 // a kneeling creature defends worse, as a kneeling player does
	monsterPsiDefenseDowntime = time.Minute
	psiDominationBodyCap      = 150 // between Domination I (level 12, 100) and II (level 24, 200)
	psiDominationDuration     = 10 * time.Minute
	callInnerPowerAmount      = 10
)

// Stun ranges in seconds, from LEGENDS.DOC (Pain's from the user's ruling).
var psiStunRange = map[int][2]int{
	psiBlastID:  {6, 12},
	psiCrushID:  {6, 21},
	psiTerrorID: {6, 21},
	psiPainID:   {8, 21},
}

// Warp Mind's duration isn't documented; it sits just above Pain's stun.
var warpMindRange = [2]int{12, 24}

func randRange(r [2]int) int { return r[0] + rand.Intn(r[1]-r[0]+1) }

// psiMaintained reports whether disc is toggled on and drawn on each minute.
func psiMaintained(disc *PsiDiscipline) bool {
	return disc.Effect == "buff" || disc.Effect == "defense" || disc.Effect == "mentaldef"
}

// psiAttack reports whether disc is projected at an opponent.
func psiAttack(disc *PsiDiscipline) bool {
	return disc.Effect == "damage" || disc.Effect == "mental" || disc.Effect == "breaker"
}

// takeNextSkillMod returns and clears the modifier Confuse left on p's next skill roll.
func takeNextSkillMod(p *Player) int {
	m := p.NextSkillMod
	p.NextSkillMod = 0
	return m
}

// playerPsiScreen is p's strongest active psychic defense, or nil.
func playerPsiScreen(p *Player) *PsiDiscipline {
	var best *PsiDiscipline
	for i := range psiRegistry {
		d := &psiRegistry[i]
		if d.Effect == "mentaldef" && p.ActivePsi[d.ID] && (best == nil || d.Tier > best.Tier) {
			best = d
		}
	}
	return best
}

// playerPsiScreenResist is the active psychic defense's bonus against physical psionics.
func playerPsiScreenResist(p *Player) int {
	if d := playerPsiScreen(p); d != nil {
		return d.PsiResist
	}
	return 0
}

// mentalImmune reports whether a creature has no mind for a mental attack to work on.
func mentalImmune(def *gameworld.MonsterDef) bool {
	if lvl, ok := def.Immunities[6]; ok && lvl == 0 {
		return true
	}
	return def.Race == 22 || def.Immunities[8] > 0
}

func monsterDisrupted(inst *MonsterInstance) bool {
	return time.Now().Before(inst.PsiDisruptedUntil)
}

// monsterPsiScreenTier is the tier of a creature's standing psychic defense (0 if
// none, or if it's been crumpled or disrupted and not yet raised again).
func monsterPsiScreenTier(def *gameworld.MonsterDef, inst *MonsterInstance) int {
	if monsterDisrupted(inst) {
		return 0
	}
	tier := 0
	for _, n := range def.Disciplines {
		if d := FindPsiByNumber(n); d != nil && d.Effect == "mentaldef" && d.Tier > tier {
			tier = d.Tier
		}
	}
	if tier > 0 && inst.PsiScreenBrokenTier >= tier && time.Now().Before(inst.PsiScreenBrokenUntil) {
		return 0
	}
	return tier
}

// psiTargetName is PROJECT's target: the arguments, else the monster being fought.
func (e *GameEngine) psiTargetName(player *Player, args []string) string {
	if len(args) > 0 {
		return strings.Join(args, " ")
	}
	if player.CombatTarget == nil || !player.CombatTarget.IsMonster {
		return ""
	}
	e.monsterMgr.mu.RLock()
	defer e.monsterMgr.mu.RUnlock()
	for _, inst := range e.monsterMgr.instances {
		if inst.ID == player.CombatTarget.MonsterID && inst.Alive {
			if def := e.monsters[inst.DefNumber]; def != nil {
				return def.Name
			}
		}
	}
	return ""
}

// projectMental resolves a mental attack or a screen-breaker a player projects at
// a creature.
func (e *GameEngine) projectMental(player *Player, disc *PsiDiscipline, args []string, psiRoll, castChance int) *CommandResult {
	targetName := e.psiTargetName(player, args)
	if targetName == "" {
		return &CommandResult{Messages: []string{"Project at what? Specify a target."}}
	}
	inst, def, refusal := e.findHostileMonsterInRoom(player, targetName)
	if refusal != nil {
		return refusal
	}
	if inst == nil {
		if found := e.findPlayerInRoom(player, targetName); found != nil {
			return &CommandResult{Messages: []string{fmt.Sprintf("You can't project %s at %s. Psionic attacks against players are not yet implemented.", disc.Name, found.FirstName)}}
		}
		return &CommandResult{Messages: []string{fmt.Sprintf("You don't see '%s' here.", targetName)}}
	}
	name := FormatMonsterName(def, e.monAdjs)
	the := articleFor(name, def.Unique) + name
	room := fmt.Sprintf("%s concentrates on %s.", player.FirstName, the)

	if disc.Effect == "breaker" {
		return e.projectBreaker(player, disc, inst, def, the, room, psiRoll, castChance)
	}

	if mentalImmune(def) {
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project %s at %s, but find no mind there to grasp.", disc.Name, the)},
			RoomBroadcast: []string{room},
		}
	}
	if monsterPsiScreenTier(def, inst) > 0 {
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project %s at %s, but it breaks against a psychic defense!", disc.Name, the)},
			RoomBroadcast: []string{room},
			Resisted:      true,
		}
	}
	probed := inst.PsiProbedBy == player.FirstName
	resist := def.PsiResist
	if resist <= 0 {
		resist = def.MagicResist
	}
	if !probed && psiResisted(player, disc, resist, psiRoll, castChance) {
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project %s at %s, but it resists!", disc.Name, the)},
			RoomBroadcast: []string{fmt.Sprintf("%s concentrates on %s, but it resists!", player.FirstName, the)},
			Resisted:      true,
		}
	}

	capThe := capitalize(the)
	now := time.Now()
	switch disc.ID {
	case psiProbeID:
		e.clearPlayerProbe(player)
		player.PsiProbeTarget = inst.ID
		e.updateMonster(inst.ID, func(m *MonsterInstance) { m.PsiProbedBy = player.FirstName })
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project Psychic Probe at %s. Your mind slips past its defenses; its thoughts lie open to you.", the)},
			RoomBroadcast: []string{room},
		}

	case psiBlastID, psiCrushID, psiTerrorID:
		secs := randRange(psiStunRange[disc.ID])
		e.updateMonster(inst.ID, func(m *MonsterInstance) {
			m.Stunned, m.StunExpiry = true, now.Add(time.Duration(secs)*time.Second)
			if disc.ID == psiTerrorID {
				m.TimedDefenseBuffs = append(m.TimedDefenseBuffs, TimedDefenseBuff{SpellID: -psiTerrorID, SpellName: "Terror", Bonus: -terrorDefensePenalty, Expiry: m.StunExpiry})
			}
		})
		msg := fmt.Sprintf("You project %s at %s! It reels, stunned.", disc.Name, the)
		bc := fmt.Sprintf("%s concentrates on %s, who reels, stunned!", player.FirstName, the)
		if disc.ID == psiTerrorID {
			msg = fmt.Sprintf("You project Terror at %s! It cowers in mindless fear.", the)
			bc = fmt.Sprintf("%s concentrates on %s, who cowers in mindless fear!", player.FirstName, the)
		}
		return &CommandResult{Messages: []string{msg, fmt.Sprintf("[Stunned: %d sec]", secs)}, RoomBroadcast: []string{bc}}

	case psiPainID:
		dmg := rand.Intn(disc.DmgMax-disc.DmgMin+1) + disc.DmgMin + psiMasteryDamageBonus(psiMasteryLevel(player, disc), player) + psiTrainingDamageBonus(player, disc)
		secs := randRange(psiStunRange[psiPainID])
		msg := fmt.Sprintf("You project Pain at %s for %d damage! It drops to its knees, writhing.", the, dmg)
		bc := fmt.Sprintf("%s concentrates on %s, who drops to its knees, writhing in agony!", player.FirstName, the)
		killed, _ := e.damageMonster(inst.ID, dmg, player.FirstName)
		if killed {
			deathMsg := fmt.Sprintf("%s collapses, dead!", capThe)
			if t := def.TextOverrides["TEXD"]; t != "" {
				deathMsg = fmt.Sprintf("%s %s", capThe, t)
			}
			e.handleMonsterDeath(e.sharedXPRecipients(player), inst, def)
			return &CommandResult{
				Messages:      []string{fmt.Sprintf("You project Pain at %s for %d damage!", the, dmg), deathMsg},
				RoomBroadcast: []string{fmt.Sprintf("%s concentrates on %s, who writhes in agony!", player.FirstName, the), deathMsg},
			}
		}
		e.updateMonster(inst.ID, func(m *MonsterInstance) {
			m.Stunned, m.StunExpiry = true, now.Add(time.Duration(secs)*time.Second)
			m.TimedDefenseBuffs = append(m.TimedDefenseBuffs, TimedDefenseBuff{SpellID: -psiPainID, SpellName: "Pain", Bonus: -painKneelDefensePenalty, Expiry: m.StunExpiry})
		})
		return &CommandResult{Messages: []string{msg, fmt.Sprintf("[Stunned: %d sec]", secs)}, RoomBroadcast: []string{bc}}

	case psiConfuseID:
		e.updateMonster(inst.ID, func(m *MonsterInstance) { m.ConfusedNext = true })
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project Confuse at %s. Its eyes cloud with bewilderment.", the)},
			RoomBroadcast: []string{fmt.Sprintf("%s concentrates on %s, whose eyes cloud with bewilderment.", player.FirstName, the)},
		}

	case psiWarpMindID:
		secs := randRange(warpMindRange)
		e.updateMonster(inst.ID, func(m *MonsterInstance) {
			m.WarpedUntil = now.Add(time.Duration(secs) * time.Second)
			m.PsiCasting, m.PsiCastDiscID = false, 0
		})
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project Warp Mind at %s! It stares about blankly, its thoughts twisted into knots.", the), fmt.Sprintf("[Warped: %d sec]", secs)},
			RoomBroadcast: []string{fmt.Sprintf("%s concentrates on %s, who stares about blankly.", player.FirstName, the)},
		}

	case psiDisruptionID:
		if len(def.Disciplines) == 0 {
			return &CommandResult{
				Messages:      []string{fmt.Sprintf("You project Disruption at %s, but it maintains no disciplines to disrupt.", the)},
				RoomBroadcast: []string{room},
			}
		}
		e.updateMonster(inst.ID, func(m *MonsterInstance) {
			m.PsiDisruptedUntil = now.Add(monsterPsiDefenseDowntime)
			m.PsiCasting, m.PsiCastDiscID = false, 0
		})
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project Disruption at %s! Its maintained disciplines unravel.", the)},
			RoomBroadcast: []string{fmt.Sprintf("%s concentrates on %s, whose psychic aura flickers and fades.", player.FirstName, the)},
		}

	case psiDominationID:
		return e.psiDominate(player, inst, def, the)
	}
	return &CommandResult{Messages: []string{fmt.Sprintf("You project %s at %s.", disc.Name, the)}, RoomBroadcast: []string{room}}
}

// projectBreaker crumples a creature's psychic defense, if it's no stronger than
// the breaker's tier.
func (e *GameEngine) projectBreaker(player *Player, disc *PsiDiscipline, inst *MonsterInstance, def *gameworld.MonsterDef, the, room string, psiRoll, castChance int) *CommandResult {
	tier := monsterPsiScreenTier(def, inst)
	if tier == 0 {
		return &CommandResult{Messages: []string{fmt.Sprintf("You project %s at %s, but find no psychic defense to crumple.", disc.Name, the)}, RoomBroadcast: []string{room}}
	}
	if tier > disc.Tier {
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project %s at %s, but its psychic defense is too strong to crumple.", disc.Name, the)},
			RoomBroadcast: []string{room},
			Resisted:      true,
		}
	}
	resist := def.PsiResist
	if resist <= 0 {
		resist = def.MagicResist
	}
	if inst.PsiProbedBy != player.FirstName && psiResisted(player, disc, resist, psiRoll, castChance) {
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project %s at %s, but its psychic defense holds!", disc.Name, the)},
			RoomBroadcast: []string{room},
			Resisted:      true,
		}
	}
	e.updateMonster(inst.ID, func(m *MonsterInstance) {
		m.PsiScreenBrokenTier = tier
		m.PsiScreenBrokenUntil = time.Now().Add(monsterPsiDefenseDowntime)
	})
	return &CommandResult{
		Messages:      []string{fmt.Sprintf("You project %s at %s! Its psychic defense crumples.", disc.Name, the)},
		RoomBroadcast: []string{room},
	}
}

// psiDominate is the psionic Domination: like the Domination spells
// (castCommandSpell), for a creature of up to psiDominationBodyCap body points,
// for ten minutes ("numb a weak-minded and weak-willed creature's brain for a
// ten-minute period"). COMMAND gives it orders.
func (e *GameEngine) psiDominate(player *Player, inst *MonsterInstance, def *gameworld.MonsterDef, the string) *CommandResult {
	recasting := player.SummonedCreatureID != 0 && player.SummonedCreatureID == inst.ID
	if inst.CurrentHP > psiDominationBodyCap {
		return &CommandResult{Messages: []string{fmt.Sprintf("You project Domination at %s, but its will is too strong for you to dominate.", the)}, Resisted: true}
	}
	if player.SummonedCreatureID != 0 && !recasting {
		return &CommandResult{Messages: []string{"You already have a summoned or controlled creature. Use COMMAND BEGONE to dismiss it first."}}
	}
	if inst.IsSummoned && !recasting {
		return &CommandResult{Messages: []string{"That creature is already under someone's control."}}
	}
	e.updateMonster(inst.ID, func(m *MonsterInstance) {
		m.IsSummoned = true
		m.SummonerName = player.FirstName
		if !recasting {
			m.FollowTarget = player.FirstName
			m.Target = ""
			m.MonsterTargetID = 0
		}
		m.ControlExpiry = time.Now().Add(psiDominationDuration)
	})
	player.SummonedCreatureID = inst.ID
	if recasting {
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You project Domination at %s once more. Your hold on its mind is renewed for 10 minutes.", the)},
			RoomBroadcast: []string{fmt.Sprintf("%s concentrates on %s.", player.FirstName, the)},
		}
	}
	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("You project Domination at %s! Its mind goes numb under yours.", the),
			fmt.Sprintf("%s falls under your control for 10 minutes. (COMMAND FOLLOW ME, COMMAND STAY, COMMAND GUARD ME, COMMAND UNGUARD ME, COMMAND ATTACK <name>, COMMAND LOOK, COMMAND SAY <message>, COMMAND BEGONE)", capitalize(the)),
		},
		RoomBroadcast: []string{fmt.Sprintf("%s concentrates on %s, who goes still and obedient.", player.FirstName, the)},
	}
}

// clearPlayerProbe ends the probe p holds on a creature (one at a time).
func (e *GameEngine) clearPlayerProbe(p *Player) {
	if p.PsiProbeTarget == 0 {
		return
	}
	e.updateMonster(p.PsiProbeTarget, func(m *MonsterInstance) {
		if m.PsiProbedBy == p.FirstName {
			m.PsiProbedBy = ""
		}
	})
	p.PsiProbeTarget = 0
}

// psiCastChance is a player's chance to invoke disc (the same shape doProjectPsi uses).
func psiCastChance(player *Player, disc *PsiDiscipline) int {
	school := player.Skills[27]
	if disc.School == "Mind over Matter" {
		school = player.Skills[28]
	}
	c := 50 + (player.Skills[26]+school)*3 + player.Willpower/5 - disc.Level*2 + takeNextSkillMod(player)
	if c < 15 {
		c = 15
	}
	if c > 95 {
		c = 95
	}
	if player.IsGM {
		c = 100
	}
	return c
}

// activateInstantPsi handles the disciplines that take effect at PSI with no
// target: Call on Inner Power, Eject and Focus Skill.
func (e *GameEngine) activateInstantPsi(player *Player, disc *PsiDiscipline, psiCost int) *CommandResult {
	if disc.ID == psiEjectID && player.PsiProbedBy == 0 {
		return &CommandResult{Messages: []string{"There is no hostile probe in your mind to eject."}}
	}
	if disc.ID == psiCallInnerPowerID && player.Fatigue <= 0 {
		return &CommandResult{Messages: []string{"You have no strength left to draw upon."}}
	}
	player.Psi -= psiCost
	result := &CommandResult{RoomBroadcast: []string{fmt.Sprintf("%s concentrates intently.", player.FirstName)}}
	defer func() {
		if disc.RoundSec > 0 {
			rt := applyRoundTime(player, disc.RoundSec)
			player.RoundTimeExpiry = time.Now().Add(time.Duration(rt) * time.Second)
			result.Messages = append(result.Messages, fmt.Sprintf(" [Round: %d sec]", rt))
		}
	}()
	chance := psiCastChance(player, disc)
	roll := rand.Intn(100) + 1
	if roll > chance {
		result.Messages = []string{fmt.Sprintf("[Success: %d%%, Roll %d] You fail to focus %s.", chance, roll, disc.Name)}
		return result
	}
	switch disc.ID {
	case psiFocusSkillID:
		// Rides on the same next-roll modifier Confuse uses: the next attack,
		// spell or psionic roll gets it, then it's spent. Focusing again before
		// then doesn't stack past +25.
		player.NextSkillMod = min(player.NextSkillMod+focusSkillBonus, focusSkillBonus)
		result.Messages = []string{fmt.Sprintf("[Success: %d%%, Roll %d] You sharpen your mental focus. (+%d to your next skill roll)", chance, roll, focusSkillBonus)}
	case psiEjectID:
		player.PsiProbedBy = 0
		result.Messages = []string{fmt.Sprintf("[Success: %d%%, Roll %d] You thrust the hostile probe out of your mind.", chance, roll)}
	case psiCallInnerPowerID:
		// "Transforms 10 fatigue from the psionicist to a net gain of 10 psi.
		// ... Draining excessive fatigue may be hazardous!" Whatever the
		// psionicist's fatigue can't cover comes out of their body.
		drain := min(callInnerPowerAmount, player.Fatigue)
		shortfall := callInnerPowerAmount - drain
		player.Fatigue -= drain
		player.Psi = min(player.Psi+callInnerPowerAmount, max(player.MaxPsi, player.Psi))
		result.Messages = []string{fmt.Sprintf("[Success: %d%%, Roll %d] You call upon your inner power, turning weariness into psychic strength.", chance, roll)}
		if shortfall > 0 {
			player.BodyPoints -= shortfall
			result.Messages = append(result.Messages, fmt.Sprintf("You draw too deeply! The strain tears at your body. [%d Damage]", shortfall))
			if player.BodyPoints <= 0 {
				player.BodyPoints = 0
				msgs, _ := e.resolveDirectHitOutcome(player, 0, "")
				result.Messages = append(result.Messages, msgs...)
			}
		}
	}
	return result
}

// projectClairvoyance shows a marked room: PROJECT <mark #>. "Allows a psionicist
// to have a vision of a location they have visited before."
func (e *GameEngine) projectClairvoyance(player *Player, args []string) *CommandResult {
	if len(player.Marks) == 0 {
		return &CommandResult{Messages: []string{"You have no marks set. Use MARK <1-10> to mark a location first."}}
	}
	markNum := 1
	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 || n > 10 {
			return &CommandResult{Messages: []string{"Mark number must be 1-10."}}
		}
		markNum = n
	}
	roomNum, ok := player.Marks[markNum]
	if !ok {
		return &CommandResult{Messages: []string{fmt.Sprintf("Mark %d is not set.", markNum)}}
	}
	if e.rooms[roomNum] == nil {
		return &CommandResult{Messages: []string{"Your vision finds only emptiness; that place is gone."}}
	}
	// doLook describes the player's own room; look at the marked one instead,
	// keeping only the text so the client doesn't take it for a move.
	here := player.RoomNumber
	player.RoomNumber = roomNum
	look := e.doLook(player)
	player.RoomNumber = here
	msgs := append([]string{"You close your eyes, and a vision of a distant place forms in your mind..."}, look.Messages...)
	return &CommandResult{
		Messages:      append(msgs, "The vision fades."),
		RoomBroadcast: []string{fmt.Sprintf("%s closes %s eyes, lost in concentration.", player.FirstName, player.Possessive())},
	}
}

// etherealPhaseBack ends Ethereal Projection when its psionicist makes a hostile
// move: "The psionicist will phase back upon making any hostile maneuver."
func (e *GameEngine) etherealPhaseBack(p *Player, res *CommandResult) *CommandResult {
	if res == nil || !p.ActivePsi[psiEtherealID] {
		return res
	}
	disc := FindPsiByID(psiEtherealID)
	e.releasePsi(p, disc)
	res.Messages = append(res.Messages, "You phase back into the physical world.")
	res.RoomBroadcast = append(res.RoomBroadcast, fmt.Sprintf("%s shimmers into view.", p.DisplayNameCap()))
	return res
}

// goOnOffense is what every hostile maneuver does to the attacker's own state:
// it phases back an Ethereal Projection and draws an Ephemeral onto the
// physical plane.
func (e *GameEngine) goOnOffense(p *Player, res *CommandResult) *CommandResult {
	return ephemeralGoOnOffense(p, e.etherealPhaseBack(p, res))
}

// playerWarped reports whether Warp Mind still holds p.
func playerWarped(p *Player) bool { return time.Now().Before(p.WarpedUntil) }

// monsterPsiOnPlayer resolves a mental attack or screen-breaker a creature
// projects at a player (resolveMonsterPsi handles the physical ones).
func (e *GameEngine) monsterPsiOnPlayer(inst *MonsterInstance, def *gameworld.MonsterDef, disc *PsiDiscipline, target *Player, gestureMsg, capName string) (playerMsgs, roomMsgs []string) {
	who := target.DisplayName()
	if disc.Effect == "breaker" {
		screen := playerPsiScreen(target)
		if screen == nil || screen.Tier > disc.Tier {
			playerMsgs = append(playerMsgs, gestureMsg, "Your psychic defenses hold against the assault.")
			return playerMsgs, append(roomMsgs, fmt.Sprintf("%s strains against %s's mind, without effect.", capName, who))
		}
		if target.PsiProbedBy != inst.ID && playerPsiResistRoll(target, def.PsiSkill) {
			playerMsgs = append(playerMsgs, gestureMsg, "Your psychic defenses hold against the assault.")
			return playerMsgs, append(roomMsgs, fmt.Sprintf("%s strains against %s's mind, without effect.", capName, who))
		}
		// Everything at or below the breaker's tier goes down.
		for i := range psiRegistry {
			d := &psiRegistry[i]
			if d.Effect == "mentaldef" && d.Tier <= disc.Tier && target.ActivePsi[d.ID] {
				delete(target.ActivePsi, d.ID)
				playerMsgs = append(playerMsgs, fmt.Sprintf("Your %s crumples!", d.Name))
			}
		}
		playerMsgs = append([]string{gestureMsg, fmt.Sprintf("%s batters at your mind with %s!", capName, disc.Name)}, playerMsgs...)
		return playerMsgs, append(roomMsgs, fmt.Sprintf("%s batters at %s's mind!", capName, who))
	}

	if target.IsUndead() {
		return append(playerMsgs, gestureMsg, "Something brushes against your mind and finds nothing living there."), roomMsgs
	}
	if screen := playerPsiScreen(target); screen != nil {
		playerMsgs = append(playerMsgs, gestureMsg, fmt.Sprintf("Your %s repels %s's %s!", screen.Name, strings.ToLower(capName), disc.Name))
		return playerMsgs, append(roomMsgs, fmt.Sprintf("%s glares at %s, without effect.", capName, who))
	}
	if target.PsiProbedBy != inst.ID && playerPsiResistRoll(target, def.PsiSkill) {
		playerMsgs = append(playerMsgs, gestureMsg, "You shrug off the psychic assault!")
		return playerMsgs, append(roomMsgs, fmt.Sprintf("%s glares at %s, who shrugs it off.", capName, who))
	}

	hit := monsterPsiHitFlavor(disc, capName, target.FirstName)
	now := time.Now()
	stun := func(secs int) string {
		target.Stunned = true
		target.StunExpiry = now.Add(time.Duration(secs) * time.Second)
		return fmt.Sprintf("You are stunned! [%d sec]", secs)
	}
	switch disc.ID {
	case psiProbeID:
		target.PsiProbedBy = inst.ID
		return append(playerMsgs, gestureMsg, "You feel an alien presence slide into your mind."), roomMsgs
	case psiBlastID, psiCrushID:
		playerMsgs = append(playerMsgs, gestureMsg, hit, stun(randRange(psiStunRange[disc.ID])))
		return playerMsgs, append(roomMsgs, fmt.Sprintf("%s %s reels, stunned!", hit, who))
	case psiTerrorID:
		msg := stun(randRange(psiStunRange[psiTerrorID]))
		target.TerrorUntil = target.StunExpiry
		playerMsgs = append(playerMsgs, gestureMsg, hit, "Your every nerve screams in terror!", msg)
		return playerMsgs, append(roomMsgs, fmt.Sprintf("%s %s cowers in terror!", hit, who))
	case psiPainID:
		dmg := rand.Intn(disc.DmgMax-disc.DmgMin+1) + disc.DmgMin
		raw := target.BodyPoints - dmg
		target.BodyPoints = max(raw, 0)
		playerMsgs = append(playerMsgs, gestureMsg, hit, fmt.Sprintf("Agony floods every nerve in your body! [%d Damage]", dmg))
		bc := fmt.Sprintf("%s %s writhes in agony!", hit, who)
		if raw <= 0 {
			out, died := e.resolveDirectHitOutcome(target, raw, FormatMonsterName(def, e.monAdjs))
			playerMsgs = append(playerMsgs, out...)
			if died {
				bc += fmt.Sprintf(" %s slays %s!", capName, target.FirstName)
			}
			return playerMsgs, append(roomMsgs, bc)
		}
		playerMsgs = append(playerMsgs, stun(randRange(psiStunRange[psiPainID])))
		if target.Position == 0 {
			target.Position = 3
			playerMsgs = append(playerMsgs, "You drop to your knees.")
			bc += fmt.Sprintf(" %s drops to %s knees.", target.FirstName, target.Possessive())
		}
		return playerMsgs, append(roomMsgs, bc)
	case psiConfuseID:
		target.NextSkillMod = -confusePenalty
		return append(playerMsgs, gestureMsg, "Your thoughts blur and scatter."), append(roomMsgs, fmt.Sprintf("%s stares at %s, who looks bewildered.", capName, who))
	case psiWarpMindID:
		secs := randRange(warpMindRange)
		target.WarpedUntil = now.Add(time.Duration(secs) * time.Second)
		playerMsgs = append(playerMsgs, gestureMsg, fmt.Sprintf("Your thoughts twist into knots; you can't focus on anything! [%d sec]", secs))
		return playerMsgs, append(roomMsgs, fmt.Sprintf("%s stares at %s, who looks about blankly.", capName, who))
	case psiDisruptionID:
		var dropped []string
		for i := range psiRegistry {
			if d := &psiRegistry[i]; target.ActivePsi[d.ID] {
				dropped = append(dropped, e.releasePsi(target, d).Messages...)
			}
		}
		if len(dropped) == 0 {
			return append(playerMsgs, gestureMsg, "Something plucks at your mind, but you maintain no disciplines to disrupt."), roomMsgs
		}
		playerMsgs = append(append(playerMsgs, gestureMsg, "Your concentration shatters!"), dropped...)
		return playerMsgs, append(roomMsgs, fmt.Sprintf("%s stares at %s, whose concentration shatters.", capName, who))
	}
	return append(playerMsgs, gestureMsg, hit), roomMsgs
}
