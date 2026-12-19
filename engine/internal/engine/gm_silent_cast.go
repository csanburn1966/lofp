package engine

// A GM under @invis casts unseen: neither the target nor anyone else in the room
// is told about the spell, except other GMs.

// castHiddenFrom reports whether viewer must not be told of a spell caster casts.
// A nil caster (a monster's spell) is never hidden.
func castHiddenFrom(caster, viewer *Player) bool {
	return caster != nil && caster.GMInvis && !viewer.IsGM
}

// gmSilentCast marks a spell command's result so that dispatchCommandResult
// (api.go) shows its echoes only to GMs when the caster is under @invis.
func gmSilentCast(caster *Player, res *CommandResult) *CommandResult {
	if res != nil && caster.GMInvis {
		res.GMOnlyEcho = true
	}
	return res
}

// sendCastNotice sends viewer a message about caster's spell directly, for spells
// that tell each player something different instead of using the result's echoes.
func (e *GameEngine) sendCastNotice(caster, viewer *Player, msgs []string) {
	if !castHiddenFrom(caster, viewer) {
		e.sendToPlayerMsgs(viewer, msgs)
	}
}
