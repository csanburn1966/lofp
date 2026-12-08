package engine

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// --- Invisibility / Mass Invisibility / Phantom Form (225, 212, 248) ---
//
// All three have no duration — they last until the target smiles, casts a
// spell (preparing doesn't count, only the actual cast), or attacks a player
// or monster (see the SMILE handling in emotes.go, the reveal-on-cast check in
// doCastSpell, and the reveal-on-attack check in doAttackMonster). Phantom Form
// behaves identically to Invisible for every mechanical purpose (room listings,
// monster targeting, etc. — see the PhantomForm checks alongside Hidden/
// Invisible throughout combat.go/look.go) except that See Hidden (405) shows
// "a shimmering grey form" instead of revealing the caster's real name.

// castHidingSpell handles Invisibility (225), Mass Invisibility (212), and
// Phantom Form (248): self by default, or a named player in the room —
// matching the self-or-target pattern used by Camouflage/Mass Protection.
func (e *GameEngine) castHidingSpell(player *Player, spell *SpellDef, args []string) *CommandResult {
	if spell.ID == 212 {
		return e.castMassInvisibility(player)
	}
	target := player
	isSelf := true
	if len(args) > 0 {
		t := strings.ToLower(strings.Join(args, " "))
		if t != "me" && t != "myself" && t != "self" {
			found := e.findPlayerInRoom(player, t)
			if found == nil {
				return &CommandResult{Messages: []string{fmt.Sprintf("You don't see '%s' here.", strings.Join(args, " "))}}
			}
			target = found
			isSelf = false
		}
	}

	if spell.ID == 248 {
		target.PhantomForm = true
	} else {
		target.Invisible = true
	}

	if isSelf {
		// "You gesture." as its own message (rather than folded into one combined
		// sentence) matches every other buff spell's format and is what lets the
		// success-roll line get inserted in the right place — see the
		// "You gesture." prefix check around line 1122 in spells.go. Per the
		// original session logs, the caster feels a tingling sensation rather than
		// being told they've faded — they can't see themselves fade any more than
		// anyone else can once they're invisible.
		return &CommandResult{
			Messages:      []string{"You gesture.", "You feel a tingling sensation."},
			RoomBroadcast: []string{fmt.Sprintf("%s fades from sight.", player.DisplayNameCap())},
			// The player is already Invisible/PhantomForm by the time this result
			// reaches api.go's concealed-broadcast choke point, which would otherwise
			// suppress this exact line — the one announcing that they just vanished.
			ConcealedBroadcastOK: true,
		}
	}
	e.SavePlayer(context.Background(), target)
	return &CommandResult{
		Messages:      []string{fmt.Sprintf("You gesture and cast %s on %s. %s fades from sight.", spell.Name, target.FirstName, target.DisplayNameCap())},
		RoomBroadcast: []string{fmt.Sprintf("%s gestures at %s, who fades from sight.", player.DisplayName(), target.DisplayName())},
		TargetName:    target.FirstName,
		TargetMsg:     []string{fmt.Sprintf("%s casts %s on you. You fade from sight.", player.FirstName, spell.Name)},
	}
}

// castMassInvisibility handles Mass Invisibility (212): the caster plus every
// living group-mate in the same room turns invisible. Any group member can cast
// it, not just the leader (groupMates resolves the group from either side). An
// ungrouped caster just turns themselves invisible, same as Invisibility (225).
func (e *GameEngine) castMassInvisibility(player *Player) *CommandResult {
	player.Invisible = true
	var names []string
	for _, mate := range e.groupMates(player) {
		if mate.Dead || mate.RoomNumber != player.RoomNumber {
			continue
		}
		mate.Invisible = true
		e.SavePlayer(context.Background(), mate)
		names = append(names, mate.FirstName)
		if e.sendToPlayer != nil {
			e.sendToPlayer(mate.FirstName, []string{fmt.Sprintf("%s gestures, and the spell washes over you. You feel a tingling sensation.", player.FirstName)})
		}
	}

	if len(names) == 0 {
		return &CommandResult{
			Messages:             []string{"You gesture.", "You feel a tingling sensation."},
			RoomBroadcast:        []string{fmt.Sprintf("%s fades from sight.", player.DisplayNameCap())},
			ConcealedBroadcastOK: true, // see castHidingSpell
		}
	}
	verb := "fade"
	if len(names) == 1 {
		verb = "fades"
	}
	return &CommandResult{
		Messages:             []string{"You gesture.", fmt.Sprintf("You feel a tingling sensation as %s %s from sight along with you.", joinWithAnd(names), verb)},
		RoomBroadcast:        []string{fmt.Sprintf("%s gestures, and %s and %s companions fade from sight.", player.DisplayNameCap(), player.DisplayName(), player.Possessive())},
		ConcealedBroadcastOK: true, // see castHidingSpell
	}
}

// --- See Hidden (405) ---

// castSeeHiddenSpell handles See Hidden (405): reveals every other player in
// the room currently Hidden, Invisible, or in Phantom Form. Hidden players show
// as "You see something.", invisible players show their effective display name
// (real name, or "a wolf"/"some mist"/"a slime"/a disguise name if applicable —
// same as DisplayName elsewhere), and Phantom Form always shows as "You see a
// shimmering grey form." regardless of the caster's true identity. GM @invis is
// not revealed — that's an out-of-game admin tool, not something a spell should
// pierce.
func (e *GameEngine) castSeeHiddenSpell(player *Player, spell *SpellDef) *CommandResult {
	roomMsg := fmt.Sprintf("%s narrows %s eyes and gazes intently about the area.", player.DisplayNameCap(), player.Possessive())
	result := &CommandResult{
		Messages:      []string{"You narrow your eyes and gaze about the area."},
		RoomBroadcast: []string{roomMsg},
	}

	if e.sessions == nil {
		return result
	}
	for _, p := range e.sessions.OnlinePlayers() {
		if p.RoomNumber != player.RoomNumber || p == player || p.Dead {
			continue
		}
		if p.GMInvis {
			continue
		}
		switch {
		case p.PhantomForm:
			result.Messages = append(result.Messages, "You see a shimmering grey form.")
		case p.Hidden:
			result.Messages = append(result.Messages, "You see something.")
		case p.Invisible:
			result.Messages = append(result.Messages, fmt.Sprintf("You see %s.", p.DisplayName()))
		}
	}
	// See Hidden finds hiding creatures too, and drags them out of the shadows.
	monMsgs, monRoom := e.exposeHiddenMonsters(player, true)
	result.Messages = append(result.Messages, monMsgs...)
	result.RoomBroadcast = append(result.RoomBroadcast, monRoom...)
	if len(result.Messages) == 1 {
		result.Messages = append(result.Messages, "You sense nothing hidden nearby.")
	}
	return result
}

// --- Mist Form (232) / Slime Form (245) ---

// castFormSpell handles Mist Form (232) and Slime Form (245): self-only
// transforms that last until the player types TRANSFORM to return to normal
// (see the TRANSFORM case in engine.go). While active the player cannot
// attack, defend, cast, speak, wear/remove items, use magic items, or emote —
// see IsFormLocked/formActionBlockMessage in player.go for the gates. Mist
// Form grants full immunity to physical/magical damage and the ability to
// fly/ascend/descend; Slime Form only reduces damage taken by 90% (see
// formDamageReduction). Successfully casting either spell immediately breaks
// any bond effect (Plant Snare, Imprison) since shifting shape lets the
// caster slip free.
func (e *GameEngine) castFormSpell(player *Player, spell *SpellDef) *CommandResult {
	if player.MistForm || player.SlimeForm || player.WolfForm {
		return &CommandResult{Messages: []string{"You are already in another form."}}
	}
	if msg := formFixedMessage(player); msg != "" {
		return &CommandResult{Messages: []string{"You gesture.", msg}}
	}

	selfMsgs, roomMsg := takeForm(player, spell.ID)
	return &CommandResult{Messages: append([]string{"You gesture."}, selfMsgs...), RoomBroadcast: []string{roomMsg}}
}

// takeForm puts the player into Mist Form (232) or Slime Form (245), slipping free of
// whatever held them. Shared by CAST and by items and scripts that cast it. Returns the
// lines for them and for the room ("Linnaeus suddenly becomes a cloud of mist!",
// original/csanburn/chan0409.txt).
func takeForm(p *Player, spellID int) (selfMsgs []string, roomMsg string) {
	name := p.DisplayNameCap() // before the change turns it into "Some mist"
	what := "a slime"
	if spellID == 232 {
		what = "a cloud of mist"
	}
	dropMsg := removeInsectSwarm(p)
	p.Entangles = nil
	p.ImprisonedExpiry = time.Time{}
	p.MistForm = spellID == 232
	p.SlimeForm = !p.MistForm
	selfMsgs = []string{fmt.Sprintf("You feel your body changing shape. Suddenly, you realize that you are %s! [Type TRANSFORM to assume a material shape again]", what)}
	if dropMsg != "" {
		selfMsgs = append(selfMsgs, dropMsg)
	}
	return selfMsgs, fmt.Sprintf("%s suddenly becomes %s!", name, what)
}

// formDamageReduction adjusts incoming physical/magical damage for a player
// currently in Mist Form or Slime Form. Mist Form grants full immunity (the
// attack passes harmlessly through); Slime Form only reduces damage to 10% of
// what was rolled (90% damage reduction). Returns the target unchanged for
// anyone in neither form.
func formDamageReduction(p *Player, dmg int) int {
	if p.MistForm {
		return 0
	}
	if p.SlimeForm {
		return dmg / 10
	}
	return dmg
}
