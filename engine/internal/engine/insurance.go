package engine

import (
	"context"
	"fmt"
	"strings"

	"github.com/jonradoff/lofp/internal/gameworld"
)

// Eternity, Inc. death insurance, rebuilt from the original scripts:
//
//   - scripts-older/NEWCITY.SCR (rooms 3298/3299, an older copy of the Eternity
//     offices) keeps the number of policies in INTNUM122 and a price step in
//     INTNUM124. Saying "I want to buy a policy" in the office charged 100 times
//     the step, raised the step by one and added a policy: 100, 200, 300, ...
//     Arriving in the waiting room after a DEPART used one up ("You have %0
//     policies left.").
//   - LEGENDS.DOC: departing works "assuming you have paid for this service at
//     their offices in Fayd (new citizens begin with five free treatments)".
//   - REGIONDEF n DEPART: where a region's dead are taken. Only Eternity's
//     waiting room (room 96) needs a policy; other regions' depart rooms run
//     their own arrangements (the Deep Realms temple keeps INTNUM80 donations).
//
// Game owner's choices: the price is in gold crowns, everyone starts with the
// five free treatments, and no one may hold more than five at a time.
const (
	policyIntNum        = 122 // INTNUM122: policies held
	policyStepIntNum    = 124 // INTNUM124: price step (next policy costs 100 x this)
	policyPriceGold     = 100
	maxPolicies         = 5
	freePolicies        = 5
	eternityOfficeRoom  = 220 // Eternity Inc. (FAYDINDR.SCR)
	eternityWaitingRoom = 96  // Eternity, Inc., Waiting Room: Fayd's DEPART room
	signItemArch        = 204 // ITEM1.SCR "sign" (hidden, READ text from the room), as in room 96
)

// eternityOffices are the rooms that sell policies. Only Fayd's office is in the
// loaded world (the astral city's copy in scripts-older/NEWCITY.SCR, which
// charged kentaurs, isn't). Each office prices in its region's currency
// (roomCurrency), so another office added here sells in its own money.
var eternityOffices = map[int]bool{eternityOfficeRoom: true}

// eternityWaitingRooms are DEPART destinations run by Eternity, Inc., where a
// policy is needed and used up.
var eternityWaitingRooms = map[int]bool{eternityWaitingRoom: true}

// policyPrice is the next policy's cost for p at office, in that office's
// currency (nil = base gold/silver/copper, amount in copper).
func (e *GameEngine) policyPrice(p *Player, office int) (*gameworld.MoneyDef, int) {
	md := e.roomCurrency(office)
	return md, copperToCurrency(md, nextPolicyPriceGold(p)*100)
}

// policySignText is the READ text of the sign in an office.
func (e *GameEngine) policySignText(office int) string {
	md := e.roomCurrency(office)
	first := formatCurrency(md, copperToCurrency(md, policyPriceGold*100))
	return "+------------------------------------------------------------+\n" +
		"|          TARINTH'S ETERNITY, INC. -- DEATH INSURANCE         |\n" +
		"+------------------------------------------------------------+\n" +
		"Each policy lets Eternity, Inc. restore you once when you DEPART.\n\n" +
		"To buy a policy, say \"I want to buy a policy\" or type BUY POLICY.\n\n" +
		"Your first policy costs " + first + ". Each policy after that costs " + first + " more than the one before it.\n\n" +
		"No client may hold more than five policies at a time. New citizens receive five treatments free. Type STAT to see how many policies you hold.\n\n" +
		"\"We're there because we care.\""
}

func policyCount(p *Player) int {
	if p.IntNums == nil {
		return 0
	}
	return p.IntNums[policyIntNum]
}

func setPolicyCount(p *Player, n int) {
	if p.IntNums == nil {
		p.IntNums = map[int]int{}
	}
	p.IntNums[policyIntNum] = n
}

// grantFreePolicies gives a character the five free treatments once.
func grantFreePolicies(p *Player) bool {
	if p.FreePoliciesGranted {
		return false
	}
	setPolicyCount(p, max(policyCount(p), freePolicies))
	p.FreePoliciesGranted = true
	return true
}

// nextPolicyPriceGold is what the next policy costs p.
func nextPolicyPriceGold(p *Player) int {
	step := 1
	if p.IntNums != nil && p.IntNums[policyStepIntNum] > 0 {
		step = p.IntNums[policyStepIntNum]
	}
	return step * policyPriceGold
}

// isPolicyRequest reports whether a SAY in the office asks for a policy, as the
// original's IFSAY I_want_to_buy_a_policy did.
func isPolicyRequest(msg string) bool {
	m := strings.ToLower(strings.TrimRight(strings.TrimSpace(msg), ".!?"))
	return strings.Contains(m, "buy a policy") || strings.Contains(m, "buy an insurance policy") ||
		strings.Contains(m, "buy insurance")
}

// isPolicyItem reports whether BUY's argument names a policy.
func isPolicyItem(target string) bool {
	t := strings.ToLower(target)
	return t == "policy" || t == "insurance" || t == "insurance policy" || t == "a policy"
}

// buyPolicy sells p one Eternity, Inc. policy at the office.
func (e *GameEngine) buyPolicy(ctx context.Context, p *Player) *CommandResult {
	if !eternityOffices[p.RoomNumber] {
		return &CommandResult{Messages: []string{"Policies are sold at the offices of Eternity, Inc. in Fayd."}}
	}
	if policyCount(p) >= maxPolicies {
		return &CommandResult{Messages: []string{fmt.Sprintf(
			"The agent glances at your file. \"You already hold %d policies. Our underwriters won't allow any client more than %d.\"",
			policyCount(p), maxPolicies)}}
	}
	md, price := e.policyPrice(p, p.RoomNumber)
	if !e.spendFunds(p, md, price) {
		return &CommandResult{Messages: []string{fmt.Sprintf(
			"The agent shakes his head. \"Your policy will cost %s. Come back when you can pay for it.\"", formatCurrency(md, price))}}
	}
	setPolicyCount(p, policyCount(p)+1)
	p.IntNums[policyStepIntNum] = nextPolicyPriceGold(p)/policyPriceGold + 1
	_, next := e.policyPrice(p, p.RoomNumber)
	e.SavePlayer(ctx, p)
	return &CommandResult{
		Messages: []string{
			fmt.Sprintf("You just bought an insurance policy. You now have %d of them.", policyCount(p)),
			fmt.Sprintf("This policy cost you %s. Your next one will cost %s.", formatCurrency(md, price), formatCurrency(md, next)),
		},
		RoomBroadcast: []string{fmt.Sprintf("%s signs a stack of papers for the agent.", p.DisplayNameCap())},
		PlayerState:   p,
	}
}

// departDestination is where p's spirit goes from room: the region's DEPART
// room, else the default region's, else the bump room. ok is false where the
// region says DEPART 0 (no departing from here).
func (e *GameEngine) departDestination(room *gameworld.Room) (dest int, ok bool) {
	lookup := func(id int) (int, bool, bool) {
		reg := e.regions[id]
		if reg == nil {
			return 0, false, false
		}
		if _, set := reg.Properties["DEPART"]; !set {
			return 0, false, false
		}
		if reg.DepartRoom <= 0 {
			return 0, true, false // DEPART 0: can't depart
		}
		if e.rooms[reg.DepartRoom] == nil {
			return 0, false, false // a depart room that was never built
		}
		return reg.DepartRoom, true, true
	}
	if room != nil {
		if d, found, allowed := lookup(room.Region); found {
			return d, allowed
		}
	}
	if d, found, allowed := lookup(0); found && allowed {
		return d, true
	}
	if e.departRoom > 0 {
		return e.departRoom, true
	}
	return e.startRoom, true
}

// sellPolicyOnRequest answers "I want to buy a policy" said in the office
// (the original's IFSAY I_want_to_buy_a_policy) by adding the sale to result.
func (e *GameEngine) sellPolicyOnRequest(ctx context.Context, p *Player, msg string, result *CommandResult) {
	if !eternityOffices[p.RoomNumber] || !isPolicyRequest(msg) {
		return
	}
	sale := e.buyPolicy(ctx, p)
	result.Messages = append(result.Messages, sale.Messages...)
	result.RoomBroadcast = append(result.RoomBroadcast, sale.RoomBroadcast...)
}

// applyEternitySignPatch posts the policy sign in each Eternity office: the
// original office's insurance policy (scripts-older/ITEM1.SCR item 203) is
// gone from the current scripts, which leaves nothing in the room saying how
// to buy one.
func (e *GameEngine) applyEternitySignPatch() {
	for office := range eternityOffices {
		room := e.rooms[office]
		if room == nil {
			continue
		}
		ref, used := 0, map[int]bool{}
		for _, ri := range room.Items {
			used[ri.Ref] = true
			if ri.Archetype == signItemArch {
				ref = -1 // already posted
			}
		}
		if ref < 0 {
			continue
		}
		for used[ref] {
			ref++
		}
		room.Items = append(room.Items, gameworld.RoomItem{Ref: ref, Archetype: signItemArch})
		if room.ItemDescriptions == nil {
			room.ItemDescriptions = map[string]string{}
		}
		text := e.policySignText(office)
		room.ItemDescriptions[fmt.Sprintf("READ:%d", ref)] = text
		room.ItemDescriptions[fmt.Sprintf("EXAMINE:%d", ref)] = text
		if !strings.Contains(strings.ToLower(room.Description), "sign") {
			room.Description = strings.TrimRight(room.Description, " ") + " A sign is posted on the wall beside the desk."
		}
	}
}
