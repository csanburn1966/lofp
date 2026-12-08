package engine

import (
	"fmt"
	"math/rand"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Monster hiding and backstab (HIDESKILL).
//
// GMSCRIPT.DOC: "HIDESKILL <X> This defines a percentage chance that the
// creature will be able to hide. It is also used to define the creatures skill
// at backstab." TEXH is shown "when the creature fails to hide". The captures
// show the result: a hidden creature is not listed in the room, and when it
// strikes it first reveals itself and then backstabs —
//
//	A ravager reveals itself.
//	A ravager backstabs at Elarin. Miss.          (original/csanburn/MOUNTAIN.TXT)
//
//	A coldfire bat reveals itself.
//	A coldfire bat backstabs at Nord. Hit! Massive damage.   (rorinquest.txt)
//
// The coldfire bat captures show it doing this again and again in one fight,
// so a hiding creature also slips back into the shadows mid-combat.
//
// Only hostile creatures (STRATEGY 301+) lie in ambush; a hidden creature never
// wanders (hostile ones don't anyway). SEARCH and See Hidden expose them, and
// any damage drags them out of hiding.

const (
	// monsterIdleHideChance is the chance per action tick that an idle hiding
	// creature that isn't already hidden tries to hide.
	monsterIdleHideChance = 35
	// monsterCombatHideChance is the chance per action tick that a hiding
	// creature in a fight breaks off and tries to slip back into hiding.
	monsterCombatHideChance = 15
	// A backstab adds HIDESKILL / monsterBackstabToHitDivisor to the
	// creature's attack rating: the victim never saw it coming.
	monsterBackstabToHitDivisor = 4
)

// monsterCanHide reports whether this creature hides at all right now.
func monsterCanHide(def *gameworld.MonsterDef, inst *MonsterInstance) bool {
	if def == nil || inst == nil || def.HideSkill <= 0 || !inst.Alive {
		return false
	}
	if def.Strategy < 301 || def.Guardian || inst.IsSummoned {
		return false
	}
	if inst.Sleeping || inst.Webbed || inst.Tentacled || inst.Stunned || inst.KnockedDown ||
		inst.Imprisoned || inst.Immobilized || inst.Casting || inst.PsiCasting || inst.heldInPlace() {
		return false
	}
	return true
}

// monsterHideRoll rolls HIDESKILL as a straight percentage (values over 100,
// like the stalker's 150, always succeed).
func monsterHideRoll(def *gameworld.MonsterDef) bool {
	return rand.Intn(100) < def.HideSkill
}

// monsterTryHide makes a hide attempt. On success the creature is hidden with
// no message; on failure the room sees TEXH if the creature has one. Must be
// called with monsterMgr.mu held.
func (e *GameEngine) monsterTryHide(inst *MonsterInstance, def *gameworld.MonsterDef) bool {
	if monsterHideRoll(def) {
		inst.Hidden = true
		return true
	}
	if texH := def.TextOverrides["TEXH"]; texH != "" && e.localRoomBroadcast != nil {
		e.localRoomBroadcast(inst.RoomNumber, []string{texH})
	}
	return false
}

// monsterRevealLine is the room line for a creature coming out of hiding.
func (e *GameEngine) monsterRevealLine(def *gameworld.MonsterDef) string {
	name := FormatMonsterName(def, e.monAdjs)
	return fmt.Sprintf("%s%s reveals itself.", capArticle(articleFor(name, def.Unique)), name)
}

// monsterSearchFindChance is the chance a SEARCH exposes a hidden creature:
// the same shape as searchFindChance for hidden players, with HIDESKILL in
// place of the hider's agility and stealth.
func monsterSearchFindChance(searcher *Player, def *gameworld.MonsterDef) int {
	chance := 99 - (def.HideSkill - searcher.Perception - searcher.cyberHearingBonus())
	return max(searchMinChance, min(chance, searchMaxChance))
}

// exposeHiddenMonsters runs a searcher's SEARCH against the hidden creatures
// in their room. It returns the searcher's lines and the room's lines.
func (e *GameEngine) exposeHiddenMonsters(searcher *Player, always bool) (msgs, roomMsgs []string) {
	if e.monsterMgr == nil {
		return nil, nil
	}
	e.monsterMgr.mu.Lock()
	defer e.monsterMgr.mu.Unlock()
	for _, idx := range e.monsterMgr.monstersByRoom[searcher.RoomNumber] {
		if idx >= len(e.monsterMgr.instances) {
			continue
		}
		inst := &e.monsterMgr.instances[idx]
		if !inst.Alive || !inst.Hidden {
			continue
		}
		def := e.monsters[inst.DefNumber]
		if def == nil {
			continue
		}
		if !always && rand.Intn(100) >= monsterSearchFindChance(searcher, def) {
			continue
		}
		inst.Hidden = false
		name := FormatMonsterName(def, e.monAdjs)
		article := articleFor(name, def.Unique)
		msgs = append(msgs, fmt.Sprintf("You discover %s%s hiding here!", article, name))
		roomMsgs = append(roomMsgs, fmt.Sprintf("%s%s is exposed from hiding.", capArticle(article), name))
	}
	return msgs, roomMsgs
}

// monsterBackstabVerb is the attack verb a backstab uses in place of the
// creature's weapon verb.
const monsterBackstabVerb = "backstabs at"
