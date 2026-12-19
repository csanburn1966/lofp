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

// SkillCost defines the build point cost for a skill.
// First = cost of first rank, PerRank = cost per additional rank.
type SkillCost struct {
	First   int
	PerRank int
}

// SkillCosts maps skill ID to build point costs (from skills.txt).
var SkillCosts = map[int]SkillCost{
	0:  {10, 5}, // Jeweler
	1:  {10, 4}, // Two Weapons
	2:  {12, 5}, // Backstab
	3:  {12, 5}, // Missile Weapons
	4:  {10, 3}, // Natural Weapons (Claws)
	5:  {6, 3},  // Climbing
	6:  {8, 4},  // Dodging & Parrying
	7:  {10, 5}, // Conjuration
	8:  {10, 5}, // Weaponsmithing
	9:  {12, 5}, // Crushing Weapons
	10: {10, 5}, // Combat Maneuvering
	11: {8, 4},  // Endurance
	12: {6, 3},  // Trap & Poison Lore
	13: {12, 5}, // Edged Weapons
	14: {10, 5}, // Enchantment
	15: {8, 4},  // Dyeing/Weaving
	16: {12, 5}, // Drakin Weapons
	17: {10, 5}, // Druidic Magic
	18: {8, 3},  // Wood Lore
	19: {12, 5}, // Thrown Weapons
	20: {20, 2}, // Healing
	21: {12, 4}, // Legerdemain
	22: {10, 4}, // Lockpicking
	23: {20, 5}, // Spellcraft
	24: {12, 5}, // Martial Arts
	25: {12, 5}, // Polearms
	26: {20, 5}, // Psionics
	27: {10, 5}, // Mind over Mind
	28: {10, 5}, // Mind over Matter
	29: {10, 2}, // Transcendence
	30: {10, 5}, // Necromancy
	31: {15, 5}, // Alchemy
	32: {5, 3},  // Sagecraft
	33: {10, 4}, // Stealth
	34: {15, 10}, // Disguise
	35: {8, 4},  // Mining
}

// skillBPCost returns the build point cost for training to the next rank.
func skillBPCost(skillID, currentRank int) int {
	cost, ok := SkillCosts[skillID]
	if !ok {
		return 5 // default
	}
	if currentRank == 0 {
		return cost.First
	}
	return cost.PerRank
}

// SkillPrerequisites maps skill ID to required prerequisite skill IDs.
// Player must have at least 1 rank in each prerequisite.
var SkillPrerequisites = map[int][]int{
	6:  {13, 16, 9, 4, 24, 3, 25}, // Dodge: any one weapon skill (OR logic)
	7:  {23},                        // Conjuration requires Spellcraft
	14: {23},                        // Enchantment requires Spellcraft
	17: {23},                        // Druidic requires Spellcraft
	30: {23},                        // Necromancy requires Spellcraft
	27: {26},                        // Mind over Mind requires Psionics
	28: {26},                        // Mind over Matter requires Psionics
	34: {33},                        // Disguise requires Stealth
	21: {33},                        // Legerdemain requires Stealth (house rule)
	2:  {33},                        // Backstab requires Stealth (house rule; skills.txt lists none)
}

// checkPrerequisite returns true if the player meets prerequisites for a skill.
// For Dodge/Parry (skill 6), any ONE of the weapon skills suffices (OR logic).
func checkPrerequisite(player *Player, skillID int) bool {
	prereqs, ok := SkillPrerequisites[skillID]
	if !ok {
		return true // no prerequisites
	}
	if skillID == 6 {
		// Dodge: need at least one weapon skill
		for _, p := range prereqs {
			if player.Skills[p] > 0 {
				return true
			}
		}
		return false
	}
	// Standard: need all prerequisites
	for _, p := range prereqs {
		if player.Skills[p] < 1 {
			return false
		}
	}
	return true
}

// ---- TRAIN command (with BP costs and prerequisites) ----

func (e *GameEngine) doTrainWithBP(ctx context.Context, player *Player, args []string) *CommandResult {
	room := e.rooms[player.RoomNumber]

	// Collect effective skill offers: room trainers boosted/extended by player teachers.
	// roomMaxLevel tracks how far the room's own (paid) trainer goes; ranks above
	// that — whether from a teacher extending an existing offer or a teacher
	// providing a skill the room doesn't train at all — are taught by a fellow
	// player and are free of the gold charge.
	type skillOffer struct {
		skillID      int
		maxLevel     int
		roomMaxLevel int
		teacher      *Player // fellow player extending or providing this offer, if any
	}
	var offers []skillOffer
	if room != nil {
		for _, ts := range room.TrainingSkills {
			offers = append(offers, skillOffer{ts.SkillID, ts.MaxLevel, ts.MaxLevel, nil})
		}
	}

	// Find any player teacher in this room.
	var spellTeacher *Player
	var taughtSpell *SpellDef
	if e.sessions != nil {
		for _, p := range e.sessions.OnlinePlayers() {
			if p.ID == player.ID || p.RoomNumber != player.RoomNumber {
				continue
			}
			if p.Teaching > 0 {
				found := false
				for i, o := range offers {
					if o.skillID == p.Teaching {
						found = true
						if p.TeachingLevel > offers[i].maxLevel {
							offers[i].maxLevel = p.TeachingLevel
							offers[i].teacher = p
						}
						break
					}
				}
				if !found {
					offers = append(offers, skillOffer{p.Teaching, p.TeachingLevel, 0, p})
				}
			}
			if p.TeachingSpell > 0 && spellTeacher == nil {
				sp := FindSpellByID(p.TeachingSpell)
				if sp != nil {
					spellTeacher = p
					taughtSpell = sp
				}
			}
		}
	}

	if len(args) == 0 {
		if len(offers) == 0 && spellTeacher == nil {
			return &CommandResult{Messages: []string{"There is no training available here."}}
		}
		var msgs []string
		if len(offers) > 0 {
			msgs = append(msgs, "Training available here:")
			for _, o := range offers {
				name := SkillNames[o.skillID]
				if name == "" {
					name = fmt.Sprintf("Skill #%d", o.skillID)
				}
				currentLvl := player.Skills[o.skillID]
				bpCost := skillBPCost(o.skillID, currentLvl)
				msgs = append(msgs, fmt.Sprintf("  %s (rank %d/%d, next: %d BP)", name, currentLvl, o.maxLevel, bpCost))
			}
		}
		if spellTeacher != nil {
			msgs = append(msgs, fmt.Sprintf("Spell being taught: %s is teaching \"%s\" (Number %d, level %d).",
				spellTeacher.FirstName, taughtSpell.Name, taughtSpell.ID, taughtSpell.Level))
		}
		msgs = append(msgs, fmt.Sprintf("Your build points: %d", player.BuildPoints))
		return &CommandResult{Messages: msgs}
	}

	target := strings.ToLower(strings.Join(args, " "))

	// Check for spell training from player teacher first.
	if spellTeacher != nil {
		numStr := fmt.Sprintf("%d", taughtSpell.ID)
		if target == numStr || strings.HasPrefix(strings.ToLower(taughtSpell.Name), target) {
			return e.trainSpellFromTeacher(ctx, player, spellTeacher, taughtSpell)
		}
	}

	// Skill training.
	if len(offers) == 0 {
		return &CommandResult{Messages: []string{"There is no training available here."}}
	}

	for _, o := range offers {
		name := SkillNames[o.skillID]
		numStr := fmt.Sprintf("%d", o.skillID)
		if !strings.HasPrefix(strings.ToLower(name), target) && target != numStr {
			continue
		}
		if player.Skills == nil {
			player.Skills = make(map[int]int)
		}
		currentLvl := player.Skills[o.skillID]

		if currentLvl >= o.maxLevel {
			return &CommandResult{Messages: []string{fmt.Sprintf("You have reached the maximum %s training available here (%d).", name, o.maxLevel)}}
		}

		if !checkPrerequisite(player, o.skillID) {
			prereqNames := ""
			for _, p := range SkillPrerequisites[o.skillID] {
				if prereqNames != "" {
					prereqNames += ", "
				}
				prereqNames += SkillNames[p]
			}
			return &CommandResult{Messages: []string{fmt.Sprintf("You need training in %s before you can learn %s.", prereqNames, name)}}
		}

		bpCost := skillBPCost(o.skillID, currentLvl)
		if player.BuildPoints < bpCost {
			return &CommandResult{Messages: []string{fmt.Sprintf("Not enough build points. %s costs %d BP (you have %d).", name, bpCost, player.BuildPoints)}}
		}

		// Only ranks within the room's own posted training cap are charged a fee;
		// ranks made available by a fellow player's TEACH are free. The fee is
		// 5 gold crowns per rank, charged in the room's regional currency at the
		// MONEYDEF exchange rate (currency.go) — e.g. the Kragenholm
		// weaponmaster's yard takes kragenmarks, like the town's shops do.
		md := e.roomCurrency(player.RoomNumber)
		fee := 0
		if player.Level > 4 && currentLvl+1 <= o.roomMaxLevel {
			fee = copperToCurrency(md, 5*(currentLvl+1)*100)
		}
		if fee > 0 && playerFunds(player, md) < fee {
			return &CommandResult{Messages: []string{fmt.Sprintf("Training costs %s. You only have %s.", formatCurrency(md, fee), formatCurrency(md, playerFunds(player, md)))}}
		}

		player.BuildPoints -= bpCost
		if fee > 0 {
			e.spendFunds(player, md, fee)
		}
		player.Skills[o.skillID] = currentLvl + 1

		if o.skillID == 11 { // Endurance: +4 max body points per rank
			player.MaxBodyPoints += 4
			player.BodyPoints += 4
		}

		var giftMsg string
		if player.RoomNumber == 298 && currentLvl == 0 {
			if school := magicSkillSchool(o.skillID); school != "" {
				if scroll, spellName := e.guildScrollGift(school); scroll != nil {
					player.Inventory = append(player.Inventory, *scroll)
					giftMsg = fmt.Sprintf("\"Congratulations on beginning your studies in %s!\" the guildmaster says, handing you a scroll of %s. \"May it serve you well on your path.\"", name, spellName)
				}
			}
		}

		rankMsg := e.autoTrainOrgRank(player, player.RoomNumber, bpCost)

		e.SavePlayer(ctx, player)

		goldMsg := ""
		if fee > 0 {
			goldMsg = ", " + formatCurrency(md, fee)
		}
		msgs := []string{fmt.Sprintf("You train in %s to rank %d. (-%d BP%s, %d BP remaining)", name, currentLvl+1, bpCost, goldMsg, player.BuildPoints)}
		if giftMsg != "" {
			msgs = append(msgs, giftMsg)
		}
		if rankMsg != "" {
			msgs = append(msgs, rankMsg)
		}
		result := &CommandResult{
			Messages:    msgs,
			PlayerState: player,
		}
		if !player.IsConcealed() {
			// Ranks above the room's own cap come from the fellow player teaching.
			if o.teacher != nil && currentLvl+1 > o.roomMaxLevel {
				result.RoomBroadcast = []string{fmt.Sprintf("%s trains in %s with %s.", player.DisplayNameCap(), name, o.teacher.DisplayName())}
			} else {
				result.RoomBroadcast = []string{fmt.Sprintf("%s trains in %s.", player.DisplayNameCap(), name)}
			}
		}
		return result
	}
	return &CommandResult{Messages: []string{"That skill is not available for training here."}}
}

// ---- SELFTRAIN ----

// selfTrainSurcharge is SELFTRAIN's extra cost per rank over TRAIN (LEGENDS.DOC:
// "The build point cost is one build point higher than usual").
const selfTrainSurcharge = 1

// selfTrainedRanks is how many of a skill's current ranks were self-trained.
func selfTrainedRanks(player *Player, skillID int) int {
	return max(0, min(player.SelfTrained[skillID], player.Skills[skillID]))
}

// setSkillRank sets a skill's rank. When ranks are taken away, self-trained ranks
// go first, so their surcharge is what gets refunded first.
func setSkillRank(player *Player, skillID, level int) {
	if player.Skills == nil {
		player.Skills = make(map[int]int)
	}
	if removed := player.Skills[skillID] - level; removed > 0 {
		st := max(0, min(player.SelfTrained[skillID]-removed, level))
		if st == 0 {
			delete(player.SelfTrained, skillID)
		} else {
			player.SelfTrained[skillID] = st
		}
	}
	player.Skills[skillID] = level
}

// forgetUnqualifiedAbilities removes the spells and psionic disciplines player
// no longer has the ranks for, after a skill was lowered (@EDSK or UNLEARN).
// Psionic disciplines aren't stored — they follow the school ranks (psiKnown) —
// so for those it only releases maintained ones and drops a prepared one.
// Returns the messages to show the player.
func (e *GameEngine) forgetUnqualifiedAbilities(player *Player) []string {
	if player.IsGM {
		return nil
	}
	var msgs []string
	for id := range player.KnownSpells {
		spell := FindSpellByID(id)
		if spell == nil {
			continue
		}
		req := schoolSkillID(spell.School)
		if req < 0 || player.Skills[req] >= spell.Level {
			continue
		}
		delete(player.KnownSpells, id)
		if player.PreparedSpell == id {
			player.PreparedSpell = 0
		}
		msgs = append(msgs, fmt.Sprintf("You can no longer remember the %s spell.", spell.Name))
	}
	for i := range psiRegistry {
		disc := &psiRegistry[i]
		if psiKnown(player, disc) {
			continue
		}
		if player.ActivePsi[disc.ID] {
			msgs = append(msgs, e.releasePsi(player, disc).Messages...)
		}
		if player.PreparedPsi == disc.ID {
			player.PreparedPsi = 0
			msgs = append(msgs, fmt.Sprintf("Your focus on %s dissipates.", disc.Name))
		}
	}
	return msgs
}

// findSkillByArg resolves a skill number or name prefix (lowest skill # wins).
func findSkillByArg(arg string) (int, bool) {
	arg = strings.ToLower(strings.TrimSpace(arg))
	if id, err := strconv.Atoi(arg); err == nil {
		_, ok := SkillNames[id]
		return id, ok
	}
	for id := 0; id <= 35; id++ {
		if name, ok := SkillNames[id]; ok && strings.HasPrefix(strings.ToLower(name), arg) {
			return id, true
		}
	}
	return 0, false
}

// doSelfTrain handles SELFTRAIN <skill# or name>: train yourself one rank in a
// skill you already know, anywhere, for the usual BP cost plus selfTrainSurcharge
// — for players who have outgrown every available trainer. No gold fee.
func (e *GameEngine) doSelfTrain(ctx context.Context, player *Player, args []string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: []string{"Selftrain which skill? (SELFTRAIN <skill#>)"}}
	}
	skillID, ok := findSkillByArg(strings.Join(args, " "))
	if !ok {
		return &CommandResult{Messages: []string{"There is no such skill."}}
	}
	name := SkillNames[skillID]
	currentLvl := player.Skills[skillID]
	if currentLvl < 1 {
		return &CommandResult{Messages: []string{fmt.Sprintf("You can only train yourself in a skill you already know, and you have no ranks in %s.", name)}}
	}
	bpCost := skillBPCost(skillID, currentLvl) + selfTrainSurcharge
	if player.BuildPoints < bpCost {
		return &CommandResult{Messages: []string{fmt.Sprintf("Not enough build points. Selftraining %s costs %d BP (you have %d).", name, bpCost, player.BuildPoints)}}
	}

	player.BuildPoints -= bpCost
	setSkillRank(player, skillID, currentLvl+1)
	if player.SelfTrained == nil {
		player.SelfTrained = make(map[int]int)
	}
	player.SelfTrained[skillID]++
	if skillID == 11 { // Endurance: +4 max body points per rank, as in TRAIN
		player.MaxBodyPoints += 4
		player.BodyPoints += 4
	}
	e.SavePlayer(ctx, player)
	return &CommandResult{
		Messages:    []string{fmt.Sprintf("You train yourself in %s to rank %d. (-%d BP, %d BP remaining)", name, currentLvl+1, bpCost, player.BuildPoints)},
		PlayerState: player,
	}
}

// ---- ANOINT (apply poison to weapon) ----

// poisonPotionLevels maps the potions that can coat a weapon, by bound spell
// (VAL3), to the poison level they give: Body Destruction I, II and III are
// level 1, 2 and 3 poisons. No poison potion survives in the original data
// (LEGENDS.DOC's "ANOINT <weapon> WITH <poison potion>" names none), so these
// were chosen as the game's poisons. Poison potions (Val3 321) carry their own
// level, see poisonPotionLevel.
var poisonPotionLevels = map[int]int{313: 1, 314: 2, 315: 3}

// doAnoint handles ANOINT/POISON <weapon> WITH <potion> (Trap & Poison Lore,
// skill #12). One sip of a poison potion coats the wielded weapon; the
// weapon's VAL4 holds the poison (51-100 = level 1-50, see weaponPoisonLevel).
// skills.txt: "every level of skill provides you with the ability to place a
// level higher poison on the weapon", so the potion's level can't exceed the
// skill rank.
func (e *GameEngine) doAnoint(ctx context.Context, player *Player, args []string) *CommandResult {
	trapSkill := player.Skills[12] // Trap & Poison Lore
	if trapSkill < 1 {
		return &CommandResult{Messages: []string{"You have no training in Trap & Poison Lore."}}
	}
	weaponName, potionName := parseWithClause(strings.ToLower(strings.Join(args, " ")))
	if weaponName == "" || potionName == "" {
		return &CommandResult{Messages: []string{"Anoint what with what? (ANOINT <weapon> WITH <poison potion>)"}}
	}
	weapon, weaponDef := e.findHeldItem(player, weaponName)
	if weapon == nil {
		return &CommandResult{Messages: []string{"You must be wielding the weapon you want to anoint."}}
	}
	if weaponDef == nil || !isWeaponItemType(weaponDef.Type) {
		return &CommandResult{Messages: []string{"You can only anoint a weapon."}}
	}
	if weapon.Val4 != 0 && weaponPoisonLevel(weapon) == 0 {
		return &CommandResult{Messages: []string{"Something about that weapon won't take a poison."}}
	}
	potion, _, potionDef := e.findMutableItemTarget(player, potionName)
	if potion == nil || potion == weapon {
		return &CommandResult{Messages: []string{"You don't have that."}}
	}
	level := poisonPotionLevels[potion.Val3]
	if potion.Val3 == poisonAffliction.spellID {
		level = poisonPotionLevel(potion)
	}
	if level == 0 || potion.Val2 <= 0 {
		return &CommandResult{Messages: []string{"That isn't a poison you can use on a weapon."}}
	}
	if level > trapSkill {
		return &CommandResult{Messages: []string{"You don't know enough about poisons to handle one that potent."}}
	}

	potion.Val2--
	potionMsg := ""
	if potion.Val2 <= 0 {
		potion.Val2, potion.Val3, potion.Val4 = 0, 0, 0
		clearPotionState(potion)
		potionMsg = " That was the last of it."
	}
	weapon.Val4 = 50 + level
	weapon.PoisonSwings = poisonSwingsBase + poisonSwingsPerRank*trapSkill
	e.SavePlayer(ctx, player)

	wepName := e.getItemNounName(weaponDef)
	vessel := "potion"
	if potionDef != nil {
		vessel = e.getItemNounName(potionDef)
	}
	return &CommandResult{
		Messages:      []string{fmt.Sprintf("You carefully coat your %s with poison from the %s. (a level %d poison, good for %d swings)%s", wepName, vessel, level, weapon.PoisonSwings, potionMsg)},
		RoomBroadcast: []string{fmt.Sprintf("%s applies something to %s %s.", player.DisplayNameCap(), player.Possessive(), wepName)},
		PlayerState:   player,
	}
}

// findHeldItem finds the item in player's hands (wielded, then off hand) that
// target names, ordinals counting held items only, so a carried item with the
// same name can't shadow the one being held.
func (e *GameEngine) findHeldItem(player *Player, target string) (*InventoryItem, *gameworld.ItemDef) {
	target, skip := parseOrdinal(strings.ToLower(strings.TrimSpace(target)))
	target, _ = stripMyPrefix(target)
	for _, ii := range []*InventoryItem{player.Wielded, player.OffHand} {
		if ii == nil {
			continue
		}
		def := e.items[ii.Archetype]
		if def == nil {
			continue
		}
		if matchesTargetOrdinal(e.getItemNounName(def), target, &skip, e.getAdjName(ii.Adj1), e.getAdjName(ii.Adj2), e.getAdjName(ii.Adj3)) {
			return ii, def
		}
	}
	return nil, nil
}

// ---- PICK (Lockpicking skill) ----

// lockpickBreakChance returns the percentage chance a lockpick breaks on extreme failure,
// based on the material adjective name.
func lockpickBreakChance(material string) int {
	switch strings.ToLower(material) {
	case "tin", "copper":
		return 60
	case "brass", "bronze":
		return 45
	case "iron":
		return 35
	case "steel":
		return 25
	case "truesteel":
		return 10
	case "randar", "elkyri":
		return 5
	default:
		return 50
	}
}

// pickRoundTime is PICK's round time in seconds (5 in every capture).
const pickRoundTime = 5

func (e *GameEngine) doPickLock(ctx context.Context, player *Player, args []string) *CommandResult {
	lockSkill := player.Skills[22]
	if lockSkill < 1 {
		return &CommandResult{Messages: []string{"You have no training in Lockpicking."}}
	}
	if player.RoundTimeExpiry.After(time.Now()) {
		remaining := int(time.Until(player.RoundTimeExpiry).Seconds()) + 1
		return &CommandResult{Messages: []string{fmt.Sprintf("[Wait %d seconds...]", remaining)}}
	}

	raw := strings.ToLower(strings.Join(args, " "))
	containerTarget := raw

	// Strip the optional "with <lockpick>" clause. The tool is always the first
	// lockpick carried, and players abbreviate it ("pick my ches with lock" in
	// ranlong.txt), so the clause is dropped whatever it says.
	if idx := strings.Index(raw, " with "); idx >= 0 {
		containerTarget = strings.TrimSpace(raw[:idx])
	}
	containerTarget, containerMine := stripMyPrefix(containerTarget)
	containerTarget, ordSkip := parseOrdinal(containerTarget)
	skip := ordSkip

	// Find a lockpick in inventory, recording its index and material adjective.
	pickIdx := -1
	pickMaterial := ""
	pickName := "lockpick"
	pickNoun := "lockpick"
	for i, ii := range player.Inventory {
		def := e.items[ii.Archetype]
		if def == nil || def.Type != "LOCKPICK" {
			continue
		}
		pickIdx = i
		// Material is in Adj1; fall back to Adj2 if Adj1 is non-material (e.g. colour).
		pickMaterial = strings.ToLower(e.getAdjName(ii.Adj1))
		if pickMaterial == "" {
			pickMaterial = strings.ToLower(e.getAdjName(ii.Adj2))
		}
		pickName = e.formatItemName(def, ii.Adj1, ii.Adj2, ii.Adj3, ii.Tail)
		pickNoun = e.formatItemNameNoArticle(def, ii.Adj1, ii.Adj2, ii.Adj3, ii.Tail)
		break
	}
	if pickIdx < 0 {
		return &CommandResult{Messages: []string{"You need a lockpick to do that."}}
	}

	// Every attempt (and setting off a trap) costs pickRoundTime seconds, halved
	// by spell Haste or psionic Speed via applyRoundTime.
	roundTime := func() string {
		rt := applyRoundTime(player, pickRoundTime)
		player.RoundTime = rt
		player.RoundTimeExpiry = time.Now().Add(time.Duration(rt) * time.Second)
		return fmt.Sprintf(" [Round: %d sec]", rt)
	}

	// attempt rolls one pick against a lock of difficulty lockDiff, calling unlock
	// on success. Output follows the captures (ranlong.txt, rori0627.txt,
	// chan0327.txt): a [Success/Roll] line, the result, then the round time. The
	// chance is not floored — the captures show 0% and 1% locks.
	attempt := func(displayName string, lockDiff int, unlock func()) *CommandResult {
		chance := max(0, min(100, 30+lockSkill*5+player.Agility/5-lockDiff+unemoteSkillBonus(player)))
		if player.IsGM {
			chance = 100
		}
		roll := rand.Intn(100) + 1
		if roll <= chance {
			unlock()
			player.Experience += 50 * lockDiff
			msgs := []string{
				fmt.Sprintf("[Success: %d%%, Roll: %d] Success!", chance, roll),
				fmt.Sprintf("You hear a click as you succeed in picking the lock on %s.", displayName),
				roundTime(),
			}
			e.SavePlayer(ctx, player)
			return &CommandResult{
				Messages:      msgs,
				RoomBroadcast: []string{fmt.Sprintf("You hear a click as %s succeeds in picking the lock on %s.", player.DisplayName(), displayName)},
				PlayerState:   player,
			}
		}
		msgs := []string{
			fmt.Sprintf("[Success: %d%%, Roll: %d] Failure.", chance, roll),
			fmt.Sprintf("You fail to pick the lock on %s.", displayName),
		}
		// An extreme failure (top third of the failure range) may snap the pick,
		// depending on its material.
		if roll > 100-max(1, 100-chance)/3 && rand.Intn(100) < lockpickBreakChance(pickMaterial) {
			player.Inventory = append(player.Inventory[:pickIdx], player.Inventory[pickIdx+1:]...)
			msgs = append(msgs, fmt.Sprintf("Your %s snaps with a sharp CRACK!", pickNoun))
		}
		msgs = append(msgs, roundTime())
		e.SavePlayer(ctx, player)
		return &CommandResult{
			Messages:      msgs,
			RoomBroadcast: []string{fmt.Sprintf("%s fiddles with the lock on %s but fails to pick it.", player.DisplayNameCap(), displayName)},
			PlayerState:   player,
		}
	}

	// trapResult: working the lock of a trapped container springs the trap and
	// ends the attempt (see traps.go). An acid trap also "dissolves lockpick"
	// (GMSCRIPT.DOC VAL4 #3/#9); acid never destroys the container, so pickIdx
	// is still valid after spring.
	trapResult := func(displayName string, code int, spring func() ([]string, bool)) *CommandResult {
		trapMsgs, _ := spring()
		msgs := append([]string{fmt.Sprintf("You set off a trap on %s!", displayName)}, trapMsgs...)
		if code == 3 || code == 9 {
			player.Inventory = append(player.Inventory[:pickIdx], player.Inventory[pickIdx+1:]...)
			msgs = append(msgs, fmt.Sprintf("The acid eats away %s!", pickName))
		}
		msgs = append(msgs, roundTime())
		e.SavePlayer(ctx, player)
		return &CommandResult{
			Messages:      msgs,
			RoomBroadcast: []string{fmt.Sprintf("%s sets off a trap on %s!", player.DisplayNameCap(), displayName)},
			PlayerState:   player,
		}
	}

	// Check inventory items first — a container you're holding takes priority
	// over one merely lying in the room (matches doPut/doGetAllFromContainer).
	for i, ii := range player.Inventory {
		def := e.items[ii.Archetype]
		if def == nil {
			continue
		}
		if !matchesTarget(e.getItemNounName(def), containerTarget, e.getAdjName(ii.Adj1), e.getAdjName(ii.Adj2), e.getAdjName(ii.Adj3)) {
			continue
		}
		if skip > 0 {
			skip--
			continue
		}
		displayName := e.formatItemName(def, ii.Adj1, ii.Adj2, ii.Adj3, ii.Tail)
		if strings.ToUpper(ii.State) != "LOCKED" {
			return &CommandResult{Messages: []string{fmt.Sprintf("%s isn't locked.", displayName)}}
		}
		if code := trapCodeOf(def, ii.Val4, ii.Val5); code != 0 {
			return trapResult(displayName, code, func() ([]string, bool) {
				return e.springCarriedTrap(player, &player.Inventory, i, displayName)
			})
		}
		return attempt(displayName, ii.Val1, func() { player.Inventory[i].State = "CLOSED" })
	}

	// Room items — skipped when "my" was used (e.g. "pick lock my chest").
	room := e.rooms[player.RoomNumber]
	if room != nil && !containerMine {
		for i, ri := range room.Items {
			def := e.items[ri.Archetype]
			if def == nil {
				continue
			}
			if !matchesTarget(e.getItemNounName(def), containerTarget, e.getAdjName(ri.Adj1), e.getAdjName(ri.Adj2), e.getAdjName(ri.Adj3)) {
				continue
			}
			if skip > 0 {
				skip--
				continue
			}
			displayName := e.formatItemName(def, ri.Adj1, ri.Adj2, ri.Adj3, ri.Extend)
			if strings.ToUpper(ri.State) != "LOCKED" {
				return &CommandResult{Messages: []string{fmt.Sprintf("%s isn't locked.", displayName)}}
			}
			if code := trapCodeOf(def, ri.Val4, ri.Val5); code != 0 {
				return trapResult(displayName, code, func() ([]string, bool) {
					return e.springRoomTrap(player, room, i, displayName)
				})
			}
			return attempt(displayName, ri.Val1, func() {
				room.Items[i].State = "CLOSED"
				e.notifyRoomChange(RoomChange{RoomNumber: player.RoomNumber, Type: "item_state", ItemRef: ri.Ref, NewState: "CLOSED"})
			})
		}
	}

	return &CommandResult{Messages: []string{"You don't see anything locked here."}}
}

// ---- TEND (Healing skill) ----

func (e *GameEngine) doTend(ctx context.Context, player *Player, args []string) *CommandResult {
	healSkill := player.Skills[20] // Healing
	if healSkill < 1 {
		return &CommandResult{Messages: []string{"You have no training in Healing."}}
	}

	// Can't heal during combat
	if player.CombatTarget != nil {
		return &CommandResult{Messages: []string{"You can't tend wounds while in combat!"}}
	}

	// Round timer check
	if time.Now().Before(player.RoundTimeExpiry) {
		remaining := time.Until(player.RoundTimeExpiry).Seconds()
		return &CommandResult{Messages: []string{fmt.Sprintf("You must wait %.0f more seconds.", remaining)}}
	}

	// Determine target: self, another player, or a monster/corpse in the room
	if len(args) == 0 {
		return e.tendPlayer(ctx, player, player, "yourself", healSkill)
	}
	t := strings.ToLower(strings.Join(args, " "))
	if t == "me" || t == "myself" || t == "self" {
		return e.tendPlayer(ctx, player, player, "yourself", healSkill)
	}
	if found := e.findPlayerInRoom(player, t); found != nil {
		return e.tendPlayer(ctx, player, found, found.DisplayName(), healSkill)
	}
	if inst, def := e.findMonsterInRoomIncludeDead(player, t); inst != nil {
		name := FormatMonsterName(def, e.monAdjs)
		return e.tendMonster(ctx, player, inst, name, healSkill)
	}
	return &CommandResult{Messages: []string{"You don't see them here."}}
}

// selectTendableWound finds the least-severe wound in wounds and checks
// whether healSkill is high enough to treat it — wounds are always removed
// least-severe-first, and if the healer can't yet manage even that one they
// can't skip ahead to a different wound.
func selectTendableWound(wounds []Wound, healSkill int) (wound Wound, idx int, failMsg string) {
	if len(wounds) == 0 {
		return Wound{}, -1, ""
	}
	idx = 0
	for i := 1; i < len(wounds); i++ {
		if wounds[i].Level < wounds[idx].Level {
			idx = i
		}
	}
	wound = wounds[idx]
	required := (wound.Level*20 + 11) / 12 // proportional 1-12 -> 2-20; skill 20 heals any severity
	if healSkill < required {
		return Wound{}, -1, fmt.Sprintf("Your Healing skill isn't advanced enough to tend that wound yet. (need %d, have %d)", required, healSkill)
	}
	return wound, idx, ""
}

// tendPlayer handles TEND when the target is a player (self or another).
func (e *GameEngine) tendPlayer(ctx context.Context, healer, target *Player, targetName string, healSkill int) *CommandResult {
	isSelf := target == healer
	if len(target.Wounds) == 0 {
		if isSelf {
			return &CommandResult{Messages: []string{"You don't need healing."}}
		}
		return &CommandResult{Messages: []string{fmt.Sprintf("%s doesn't need healing.", targetName)}}
	}
	if target.Position != 1 && target.Position != 2 {
		if isSelf {
			return &CommandResult{Messages: []string{"You must be sitting or lying down to tend your wounds."}}
		}
		return &CommandResult{Messages: []string{fmt.Sprintf("%s must be sitting or lying down to be tended.", targetName)}}
	}

	wound, idx, failMsg := selectTendableWound(target.Wounds, healSkill)
	if failMsg != "" {
		return &CommandResult{Messages: []string{failMsg}}
	}

	heal := wound.Level
	if target.Race == healer.Race {
		heal = heal * 3 / 2
	}
	target.BodyPoints += heal
	if target.BodyPoints > target.MaxBodyPoints {
		target.BodyPoints = target.MaxBodyPoints
	}
	target.Wounds = append(target.Wounds[:idx], target.Wounds[idx+1:]...)
	target.Bleeding = anyBleeding(target.Wounds)

	woundDesc := woundWord(wound.DamageType, wound.Level) + " " + wound.Location
	healer.Experience += 10 * wound.Level

	firstAidRT := applyRoundTime(healer, 5)
	healer.RoundTimeExpiry = time.Now().Add(time.Duration(firstAidRT) * time.Second)

	// If this brought the target back above 0 body points, wake them immediately
	// rather than making them wait for the next regen tick.
	wakeMsg := wakeFromUnconscious(target)

	e.SavePlayer(ctx, healer)
	if !isSelf {
		e.SavePlayer(ctx, target)
	}

	if isSelf {
		msgs := []string{fmt.Sprintf("You tend to your %s, healing %d body points. [BP: %d/%d]", woundDesc, heal, target.BodyPoints, target.MaxBodyPoints), fmt.Sprintf("[Round: %d sec]", firstAidRT)}
		if wakeMsg != "" {
			msgs = append(msgs, wakeMsg)
		}
		return &CommandResult{
			Messages:      msgs,
			RoomBroadcast: []string{fmt.Sprintf("%s tends to %s wounds.", healer.DisplayNameCap(), healer.Possessive())},
			PlayerState:   healer,
		}
	}

	targetMsgs := []string{fmt.Sprintf("%s tends to your %s, healing %d body points. [BP: %d/%d]", healer.DisplayName(), woundDesc, heal, target.BodyPoints, target.MaxBodyPoints)}
	if wakeMsg != "" {
		targetMsgs = append(targetMsgs, wakeMsg)
	}
	return &CommandResult{
		Messages:      []string{fmt.Sprintf("You tend to %s's %s, healing %d body points.", targetName, woundDesc, heal), fmt.Sprintf("[Round: %d sec]", firstAidRT)},
		RoomBroadcast: []string{fmt.Sprintf("%s tends to %s's wounds.", healer.DisplayNameCap(), targetName)},
		TargetName:    target.FirstName,
		TargetMsg:     targetMsgs,
		PlayerState:   healer,
	}
}

// tendMonster handles TEND when the target is a monster (dead or alive).
// Monster targets have no position requirement and gain no body-point
// healing of their own from being tended — only the wound is removed and the
// healer gains XP, as if patching up a corpse or a downed creature.
func (e *GameEngine) tendMonster(ctx context.Context, healer *Player, inst *MonsterInstance, targetName string, healSkill int) *CommandResult {
	if len(inst.Wounds) == 0 {
		return &CommandResult{Messages: []string{fmt.Sprintf("%s doesn't need healing.", targetName)}}
	}

	_, idx, failMsg := selectTendableWound(inst.Wounds, healSkill)
	if failMsg != "" {
		return &CommandResult{Messages: []string{failMsg}}
	}

	removed, ok := e.removeMonsterWound(inst.ID, idx)
	if !ok {
		return &CommandResult{Messages: []string{fmt.Sprintf("%s doesn't need healing.", targetName)}}
	}

	woundDesc := woundWord(removed.DamageType, removed.Level) + " " + removed.Location
	healer.Experience += 10 * removed.Level

	firstAidRT := applyRoundTime(healer, 5)
	healer.RoundTimeExpiry = time.Now().Add(time.Duration(firstAidRT) * time.Second)
	e.SavePlayer(ctx, healer)

	return &CommandResult{
		Messages:      []string{fmt.Sprintf("You tend to %s's %s.", targetName, woundDesc), fmt.Sprintf("[Round: %d sec]", firstAidRT)},
		RoomBroadcast: []string{fmt.Sprintf("%s tends to %s's wounds.", healer.DisplayNameCap(), targetName)},
		PlayerState:   healer,
	}
}

// magicSkillSchool returns the spell school for a magic skill, or "" if not a magic skill.
func magicSkillSchool(skillID int) string {
	switch skillID {
	case 23:
		return "General"
	case 7:
		return "Conjuration"
	case 14:
		return "Enchantment"
	case 17:
		return "Druidic"
	case 30:
		return "Necromancy"
	}
	return ""
}

// guildScrollGift returns a scroll item containing a random level-1 spell from the given school.
func (e *GameEngine) guildScrollGift(school string) (*InventoryItem, string) {
	var candidates []SpellDef
	for _, sp := range spellRegistry {
		if sp.School == school && sp.Level == 1 && spellObtainable(sp) {
			candidates = append(candidates, sp)
		}
	}
	if len(candidates) == 0 {
		return nil, ""
	}
	spell := candidates[rand.Intn(len(candidates))]

	scrollArch := 168
	if e.items[scrollArch] == nil {
		return nil, ""
	}

	item := &InventoryItem{
		Archetype: scrollArch,
		Val3:      spell.ID,
	}
	adjWord := scrollAdjectiveWords[rand.Intn(len(scrollAdjectiveWords))]
	if adjID := e.adjByName(adjWord); adjID != 0 {
		item.Adj1 = adjID
	}
	return item, spell.Name
}
