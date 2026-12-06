package engine

import "github.com/jonradoff/lofp/internal/gameworld"

// Hand rules from LEGENDS.DOC's skill list:
//   - Polearms "are considered 2 handed weapons and may not be used with
//     shields"; missile weapons "may not be used with shields" and can't be
//     used with two weapons. Both are treated as two-handed, like a
//     TWOHAND_WEAPON: nothing in the off hand.
//   - Crushing, missile, thrown and polearm weapons "cannot be used in
//     conjunction with the two-weapon skill", in either hand. Edged and Drakin
//     weapons can (Drakin ones of every kind, so the naginata isn't two-handed).

// needsBothHands reports whether a weapon leaves no hand free for a shield or
// an off-hand weapon.
func needsBothHands(def *gameworld.ItemDef) bool {
	if def == nil {
		return false
	}
	switch def.Type {
	case "TWOHAND_WEAPON", "BOW_WEAPON", "HANDGUN", "RIFLE", "POLE_WEAPON", "POLETHROWN":
		return true
	}
	return false
}

// barredFromTwoWeapons reports whether a weapon can't be part of a two-weapon
// pair, and the group name for the message.
func barredFromTwoWeapons(def *gameworld.ItemDef) (string, bool) {
	if def == nil {
		return "", false
	}
	switch def.Type {
	case "CRUSH_WEAPON", "BLUNT_WEAPON":
		return "Crushing weapons", true
	case "BOW_WEAPON", "HANDGUN", "RIFLE":
		return "Missile weapons", true
	case "THROWN_WEAPON":
		return "Thrown weapons", true
	case "POLE_WEAPON", "POLETHROWN":
		return "Polearms", true
	}
	return "", false
}

// twoWeaponPairAllowed reports whether main and off-hand weapons may be fought
// with together under the Two Weapons skill.
func twoWeaponPairAllowed(main, off *gameworld.ItemDef) bool {
	if needsBothHands(main) {
		return false
	}
	_, mainBarred := barredFromTwoWeapons(main)
	_, offBarred := barredFromTwoWeapons(off)
	return !mainBarred && !offBarred
}
