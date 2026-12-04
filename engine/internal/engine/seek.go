package engine

import (
	"github.com/jonradoff/lofp/internal/gameworld"
)

// IFSEEK <n>: find the item whose Seek ID is n and run the block with it as
// the current item (ITEMVAL, ITEMBIT, IFITEM -1) and, when someone holds it,
// with its holder as the current player, wherever they are.
//
// The original docs list IFSEEK without defining it; the definition comes
// from the GM item editor ("Seek ID field", GM Pages/gm.html @EDITITEM), the
// mind sai's GM note ("a SEEK value of 35 must be entered ... Druid's RoomX
// script uses IFSEEK=35 and ITEMBIT5=1 to reset the owner's" skill, ITEM1.SCR
// and ITEMSPEC.SCR item 35) and the scripts that use it: a CEVENT that runs
// "IFSEEK 202 / IFITEM -1 WORN" and whispers to whoever wears that circlet
// (ITEM2.SCR CEVENT 39), the Fayd gate whose alarm reaches "the Crimson Band
// leaders ... by telepathy" through IFSEEK 734-736 (FAYD.SCR room 281), the
// Eliditur armbands that burn when someone plays with their portal
// (ELIDITUR.SCR). So ECHO PLAYER inside the block reaches the holder, not
// whoever set the script off.
//
// Carried items are found first (wielded, off hand, worn, then inventory, for
// the players on this machine), then items lying in rooms. No match runs the
// ELSE branch, if any.

// seekHit is where findSeekItem found an item.
type seekHit struct {
	holder *Player             // nil for an item lying in a room
	inv    *InventoryItem      // the carried item, when holder != nil
	state  string              // WIELDED / WORN / the inventory state, for IFITEM -1
	room   *gameworld.Room     // the item's room, when it lies in one
	floor  *gameworld.RoomItem // the floor item, when it lies in a room
}

func (e *GameEngine) findSeekItem(seek int) *seekHit {
	if seek == 0 {
		return nil
	}
	if e.sessions != nil {
		var players []*Player
		if lp, ok := e.sessions.(localPlayerLister); ok {
			players = lp.LocalPlayers()
		} else {
			players = e.sessions.OnlinePlayers()
		}
		for _, p := range players {
			if p == nil {
				continue
			}
			if p.Wielded != nil && p.Wielded.Seek == seek {
				return &seekHit{holder: p, inv: p.Wielded, state: "WIELDED"}
			}
			if p.OffHand != nil && p.OffHand.Seek == seek {
				return &seekHit{holder: p, inv: p.OffHand, state: "WIELDED"}
			}
			for i := range p.Worn {
				if p.Worn[i].Seek == seek {
					return &seekHit{holder: p, inv: &p.Worn[i], state: "WORN"}
				}
			}
			for i := range p.Inventory {
				if p.Inventory[i].Seek == seek {
					return &seekHit{holder: p, inv: &p.Inventory[i], state: p.Inventory[i].State}
				}
			}
		}
	}
	for _, room := range e.rooms {
		for i := range room.Items {
			if room.Items[i].Seek == seek {
				return &seekHit{room: room, floor: &room.Items[i]}
			}
		}
	}
	return nil
}

func (sc *ScriptContext) execSeek(block gameworld.ScriptBlock) {
	if sc.Engine == nil || len(block.Args) < 1 {
		return
	}
	hit := sc.Engine.findSeekItem(sc.resolveNumericArg(block.Args[0]))
	if hit == nil {
		sc.execElse(block)
		return
	}

	if hit.holder == nil {
		// Lying in a room: that room and item become current; the player stays.
		def := sc.Engine.items[hit.floor.Archetype]
		saveRoom, saveRef, saveDef := sc.Room, sc.ItemRef, sc.ItemDef
		sc.Room, sc.ItemRef, sc.ItemDef = hit.room, hit.floor, def
		sc.execChildren(block)
		sc.Room, sc.ItemRef, sc.ItemDef = saveRoom, saveRef, saveDef
		return
	}

	// Carried: scripts see a carried item as a Ref -1 stand-in (as for item
	// verbs and IFSAY); changes are copied back to the real item afterwards.
	def := sc.Engine.items[hit.inv.Archetype]
	temp := roomItemFromInventory(hit.inv)
	temp.Ref = -1
	temp.State = hit.state
	writeBack := func() (changed bool) {
		before := *hit.inv
		hit.inv.Adj1, hit.inv.Adj2, hit.inv.Adj3 = temp.Adj1, temp.Adj2, temp.Adj3
		hit.inv.Val1, hit.inv.Val2, hit.inv.Val3 = temp.Val1, temp.Val2, temp.Val3
		hit.inv.Val4, hit.inv.Val5 = temp.Val4, temp.Val5
		hit.inv.ItemBits = temp.ItemBits
		return before.Adj1 != hit.inv.Adj1 || before.Adj2 != hit.inv.Adj2 || before.Adj3 != hit.inv.Adj3 ||
			before.Val1 != hit.inv.Val1 || before.Val2 != hit.inv.Val2 || before.Val3 != hit.inv.Val3 ||
			before.Val4 != hit.inv.Val4 || before.Val5 != hit.inv.Val5 || before.ItemBits != hit.inv.ItemBits
	}

	if hit.holder == sc.Player {
		saveRoom, saveRef, saveDef := sc.Room, sc.ItemRef, sc.ItemDef
		if r := sc.Engine.rooms[sc.Player.RoomNumber]; r != nil {
			sc.Room = r
		}
		sc.ItemRef, sc.ItemDef = &temp, def
		sc.execChildren(block)
		if writeBack() {
			sc.NeedsSave = true
		}
		sc.Room, sc.ItemRef, sc.ItemDef = saveRoom, saveRef, saveDef
		return
	}

	// Someone else holds it: run as them, and send them its output directly.
	room := sc.Engine.rooms[hit.holder.RoomNumber]
	if room == nil {
		return
	}
	sub := &ScriptContext{
		Player:      hit.holder,
		Room:        room,
		Engine:      sc.Engine,
		ItemRef:     &temp,
		ItemDef:     def,
		DummyVars:   sc.DummyVars,
		activeVerb:  sc.activeVerb,
		activeRef:   sc.activeRef,
		preverbOnly: sc.preverbOnly,
		verbOnly:    sc.verbOnly,
		noTrace:     sc.noTrace,
	}
	xpBefore := hit.holder.Experience
	sub.execChildren(block)
	if writeBack() {
		sub.NeedsSave = true
	}
	if hit.holder.Experience != xpBefore {
		sub.Messages = append(sub.Messages, sc.Engine.applyXPChange(hit.holder)...)
	}
	if sc.DummyVars == nil {
		sc.DummyVars = sub.DummyVars
	}
	sc.Engine.deliverDetached(hit.holder, sub)
}
