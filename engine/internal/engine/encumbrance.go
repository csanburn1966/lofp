package engine

import (
	"fmt"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Carrying capacity. LEGENDS.DOC: "The stronger you are, the more you can carry";
// Levitate "permits the psionicist to carry 50% more equipment than usual." No
// document gives the formula, so this is fitted to the 1990s captures in
// original/csanburn, where STAT shows "Load: <pounds carried>":
//
//   - Strength 63 was refused a pickup at Load 70 ("It is too heavy to carry that
//     in addition to what you already have.").
//   - Strength 101-103 was refused at Load 250-300, and stood with an 11 second
//     round time at Load 250 ("You struggle to your feet under the weight of all
//     your equipment.").
//   - Strength 132 at Load 150 struggled up with a 2 second round time.
//
// Strength spells raise capacity (players cast them to carry more, and the logs
// show pickups allowed after a cast). The captures where a buffed Strength 176 or
// 207 was still refused around Load 275-300 are read as a buff that had worn
// off before the STAT shown, so they aren't used for the fit.
//
// Standing with no load costs nothing ("You stand up." has no round time). Past a
// third of capacity the player struggles up, for 2 seconds rising to 11 at full
// capacity, which matches the samples above.
//
// Not enforced yet: encumbranceEnforced is false, so players get the messages but
// no extra round time and are never refused a pickup. Flip it once the numbers
// look right.
const encumbranceEnforced = false

const (
	minCarryCapacity  = 50
	struggleMinRT     = 2
	struggleMaxRT     = 11
	levitateCarryMult = 3 // with levitateCarryDiv: Levitate carries 50% more
	levitateCarryDiv  = 2
	// Combat Maneuvering (skill 10): each rank adds this many pounds before the
	// struggle and too-heavy messages. LEGENDS.DOC gives the +5 lb per rank
	// against combat fatigue and says it doesn't change overall capacity; the
	// game owner chose to apply it to the carry limit.
	cmCarryPerRank = 5
	// overloadMoveFatigue is what each move costs a player carrying more than
	// their capacity.
	overloadMoveFatigue = 1
)

// carryCapacity is how many pounds p can carry.
func carryCapacity(p *Player) int {
	// Strength already includes any Strength spell's bonus.
	c := max((p.Strength-45)*9/2, minCarryCapacity)
	if p.ActivePsi[2] { // Levitate
		c = c * levitateCarryMult / levitateCarryDiv
	}
	return c + p.Skills[cmSkillID]*cmCarryPerRank
}

const cmSkillID = 10 // Combat Maneuvering

// overloadedMoveBlock charges an overloaded player the fatigue for one move.
// It returns a refusal when they have no fatigue left to spend, else "".
func (e *GameEngine) overloadedMoveBlock(p *Player) string {
	if p.IsGM || e.playerLoad(p) <= carryCapacity(p) {
		return ""
	}
	if p.Fatigue < overloadMoveFatigue {
		return "You are too exhausted to move under the weight of all your equipment."
	}
	p.Fatigue -= overloadMoveFatigue
	return ""
}

// playerLoad is the weight p carries: inventory, worn and held items, and
// half of what is inside containers among them (see loadWeight).
func (e *GameEngine) playerLoad(p *Player) int {
	total := 0
	for i := range p.Inventory {
		total += e.loadWeight(&p.Inventory[i])
	}
	for i := range p.Worn {
		total += e.loadWeight(&p.Worn[i])
	}
	if p.Wielded != nil {
		total += e.loadWeight(p.Wielded)
	}
	if p.OffHand != nil {
		total += e.loadWeight(p.OffHand)
	}
	return total
}

// loadWeight is what a carried item adds to its carrier's load: its own weight
// plus half its contents' full weight, rounded down, since packed gear is easier
// to manage (a game owner's choice; the documents give no rule). Contents are
// halved once, at the outermost container, so nesting bags doesn't lighten them
// further. Physical weight (OBJWEIGHT, what an Ephemeral can lift) is unchanged:
// see inventoryItemWeight.
func (e *GameEngine) loadWeight(ii *InventoryItem) int {
	own := 0
	if def := e.items[ii.Archetype]; def != nil {
		own = def.Weight
	}
	return own + (e.inventoryItemWeight(ii)-own)/2
}

// roomItemLoadWeight is what picking up a floor item adds to a load, with a
// container's contents counted at half as in loadWeight.
func (e *GameEngine) roomItemLoadWeight(room *gameworld.Room, ri *gameworld.RoomItem) int {
	def := e.items[ri.Archetype]
	if def == nil {
		return 0
	}
	return def.Weight + (e.roomItemWeight(room, ri)-def.Weight)/2
}

// standStrainSeconds is the round time for standing up under p's load (0 if
// they aren't burdened).
func (e *GameEngine) standStrainSeconds(p *Player) int {
	capacity := carryCapacity(p)
	burdened := capacity / 3
	load := e.playerLoad(p)
	if load <= burdened {
		return 0
	}
	rt := struggleMinRT + (struggleMaxRT-struggleMinRT)*(load-burdened)/max(capacity-burdened, 1)
	return min(rt, struggleMaxRT)
}

// tooHeavyToPickUp checks a pickup of weight more pounds. When it would put p
// over capacity it returns the refusal (enforced) or a warning to add after
// the pickup (not enforced); otherwise both are "".
func (e *GameEngine) tooHeavyToPickUp(p *Player, weight int) (refusal, warning string) {
	if p.IsGM || e.playerLoad(p)+weight <= carryCapacity(p) {
		return "", ""
	}
	if encumbranceEnforced {
		return "It is too heavy to carry that in addition to what you already have.", ""
	}
	return "", "You are carrying more than you can manage."
}

// standUpMessages are the STAND messages for p under their current load, and
// the round time to apply (0 unless encumbrance is enforced).
func (e *GameEngine) standUpMessages(p *Player) (self, room string, rt int) {
	secs := e.standStrainSeconds(p)
	if secs == 0 {
		return "You stand up.", fmt.Sprintf("%s stands up.", p.DisplayNameCap()), 0
	}
	if !encumbranceEnforced {
		secs = 0
	}
	return "You struggle to your feet under the weight of all your equipment.",
		fmt.Sprintf("%s struggles to %s feet.", p.DisplayNameCap(), p.Possessive()), secs
}
