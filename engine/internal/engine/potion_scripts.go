package engine

import "github.com/jonradoff/lofp/internal/gameworld"

// Potions in vessels and the original potion item's scripts.
//
// In the original game a potion was item 160 (ITEM1.SCR, "potion"), a LIQUID
// item put inside a flask, vial or bottle, with ITEMVAL2 = doses and ITEMVAL3 =
// the spell. Its scripts carry the potion rituals: the psi ritual's CONCENTRATE
// (Mind over Matter transmutes a poison or BD3 potion), PROJECT (imprints a
// brainpattern) and DRINK (the "brain fizz" psi drain), plus the Heal the Body
// potion's DRINK.
//
// This engine keeps a potion on the vessel itself instead (containers.go: Val2 =
// sips, Val3 = spell, Val4 = appearance adjective), so item 160's scripts never
// ran. The helpers here run them against a stand-in item built from the vessel:
//
//	item 160     vessel
//	ITEMVAL1  <> PotionVal1 (Val1 is the vessel's copper value)
//	ITEMVAL2  <> Val2 (sips)
//	ITEMVAL3  <> Val3 (spell)
//	ITEMVAL5  <> PotionVal5 (Val5 counts reagents while brewing)
//	ITEMADJ1  <> Val4 (the appearance: "fizzing", "oily" after the ritual)
//
// Only vessels with no scripts of their own are bridged, so a scripted vessel
// keeps its own behavior.

// potionItemArchetype is the original potion item (ITEM1.SCR).
const potionItemArchetype = 160

// vesselPotionDef returns the potion item's definition when ii is an unscripted
// liquid container holding a potion, or nil.
func (e *GameEngine) vesselPotionDef(def *gameworld.ItemDef, ii *InventoryItem) *gameworld.ItemDef {
	if def == nil || ii == nil || def.Type != "LIQCONTAINER" || len(def.Scripts) > 0 {
		return nil
	}
	if ii.Val2 <= 0 || ii.Val3 == 0 {
		return nil
	}
	return e.items[potionItemArchetype]
}

// potionScriptItem builds the stand-in potion item for ii's scripts.
func potionScriptItem(ii *InventoryItem) gameworld.RoomItem {
	return gameworld.RoomItem{
		Ref: -1, Archetype: potionItemArchetype,
		Adj1: ii.Val4,
		Val1: ii.PotionVal1, Val2: ii.Val2, Val3: ii.Val3, Val5: ii.PotionVal5,
	}
}

// applyPotionScriptItem writes what the potion's scripts changed back to the vessel.
func applyPotionScriptItem(ii *InventoryItem, ri *gameworld.RoomItem) {
	if ii == nil {
		return
	}
	ii.PotionVal1, ii.Val2, ii.Val3, ii.PotionVal5 = ri.Val1, ri.Val2, ri.Val3, ri.Val5
	if ri.Adj1 != 0 {
		ii.Val4 = ri.Adj1
	}
}

// clearPotionState drops the potion-ritual state when a vessel's potion is gone.
func clearPotionState(ii *InventoryItem) {
	ii.PotionVal1, ii.PotionVal5, ii.PotionPoison = 0, 0, 0
}

// poisonPotionLevel is the poison level of a Poison potion (Val3 321): its own
// PotionPoison, or the spell's item level for one without (a Body Destruction III
// potion transmuted by Mind over Matter, or one from before poison levels).
func poisonPotionLevel(ii *InventoryItem) int {
	if ii.PotionPoison > 0 {
		return min(ii.PotionPoison, maxAfflictionLevel)
	}
	return poisonAffliction.itemLevel
}

// runVesselPotionPreverb runs the potion's IFPREVERB blocks for verb (PROJECT,
// which has its own command path) and writes changes back. Returns nil unless a
// CLEARVERB took over the command.
func (e *GameEngine) runVesselPotionPreverb(player *Player, room *gameworld.Room, verb string, ii *InventoryItem, potionDef *gameworld.ItemDef) *CommandResult {
	ri := potionScriptItem(ii)
	sc := e.RunPreverbScripts(player, room, verb, &ri, potionDef)
	applyPotionScriptItem(ii, &ri)
	if len(sc.DeferredSegments) > 0 {
		e.scheduleScriptSegments(player, sc.DeferredSegments)
	}
	if !sc.Blocked {
		return nil
	}
	res := &CommandResult{Messages: sc.Messages, RoomBroadcast: sc.RoomMsgs, GMBroadcast: sc.GMMsgs, PlayerState: player}
	appendScriptRoundTime(res, sc)
	return res
}

// playerItemAt resolves doItemInteraction's candidate (kind, index) back to the
// player's real item, since the candidate list holds copies.
func playerItemAt(player *Player, kind string, idx int) *InventoryItem {
	switch kind {
	case "wielded":
		return player.Wielded
	case "offhand":
		return player.OffHand
	case "worn":
		if idx >= 0 && idx < len(player.Worn) {
			return &player.Worn[idx]
		}
	case "inventory":
		if idx >= 0 && idx < len(player.Inventory) {
			return &player.Inventory[idx]
		}
	}
	return nil
}
