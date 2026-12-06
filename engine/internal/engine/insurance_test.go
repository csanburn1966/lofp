package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestEternityInsurance(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Insured", "Test", RaceHuman, GenderMale, nil)
	if policyCount(p) != 5 || !p.FreePoliciesGranted {
		t.Fatalf("new character policies %d", policyCount(p))
	}
	// An existing character gets the five once, never again.
	old := &Player{IntNums: map[int]int{3: 7}}
	if !grantFreePolicies(old) || policyCount(old) != 5 || old.IntNums[3] != 7 {
		t.Errorf("existing grant: %+v", old.IntNums)
	}
	setPolicyCount(old, 1)
	if grantFreePolicies(old) || policyCount(old) != 1 {
		t.Error("free policies granted twice")
	}
	if !strings.Contains(strings.Join(e.doStatus(p).Messages, "\n"), "Eternity, Inc. policies: 5") {
		t.Error("STAT doesn't show policies")
	}

	// Buying: only at the office, rising price, at most five.
	if out := strings.Join(e.doBuy(ctx, p, []string{"policy"}).Messages, " "); policyCount(p) != 5 {
		t.Errorf("bought away from the office: %q", out)
	}
	p.RoomNumber = eternityOfficeRoom
	out := strings.Join(e.doBuy(ctx, p, []string{"policy"}).Messages, " ")
	if !strings.Contains(out, "more than 5") {
		t.Errorf("sixth policy: %q", out)
	}
	setPolicyCount(p, 3)
	p.Gold, p.Silver, p.Copper = 250, 0, 0
	out = strings.Join(e.doBuy(ctx, p, []string{"policy"}).Messages, " ")
	if policyCount(p) != 4 || p.Gold != 150 || !strings.Contains(out, "cost you 100 gold crowns. Your next one will cost 200") {
		t.Errorf("first purchase: count %d gold %d, %q", policyCount(p), p.Gold, out)
	}
	out = strings.Join(e.doBuy(ctx, p, []string{"policy"}).Messages, " ")
	if policyCount(p) != 4 || p.Gold != 150 || !strings.Contains(out, "200 gold crowns") {
		t.Errorf("can't afford 200: count %d gold %d, %q", policyCount(p), p.Gold, out)
	}
	p.Gold = 200
	p.RoundTimeExpiry = time.Time{}
	res := e.ProcessCommand(ctx, p, "say I want to buy a policy")
	if policyCount(p) != 5 || p.Gold != 0 || !strings.Contains(strings.Join(res.Messages, " "), "You now have 5 of them") {
		t.Errorf("buying by asking: count %d gold %d, %q", policyCount(p), p.Gold, res.Messages)
	}

	// DEPART from Fayd: to Eternity's waiting room, one policy used.
	room := e.rooms[201]
	if d, ok := e.departDestination(room); !ok || d != eternityWaitingRoom {
		t.Fatalf("Fayd depart destination %d %v", d, ok)
	}
	p.RoomNumber, p.Dead = 201, true
	setPolicyCount(p, 1)
	out = strings.Join(e.doDepart(p).Messages, "\n")
	if p.Dead || p.RoomNumber != eternityWaitingRoom || policyCount(p) != 0 || !strings.Contains(out, "You have 0 policies left") {
		t.Fatalf("depart with a policy: dead %v room %d policies %d, %q", p.Dead, p.RoomNumber, policyCount(p), out)
	}
	if p.LastDepartRoom != 201 || (&ScriptContext{Player: p, Engine: e}).getVar("DEPARTROOM") != 201 {
		t.Errorf("DEPARTROOM %d", p.LastDepartRoom)
	}
	if p.Position != 2 || p.BodyPoints != 1 {
		t.Errorf("waiting room entry script didn't run: position %d bp %d", p.Position, p.BodyPoints)
	}
	// No policy left: refused, still dead where they fell.
	p.RoomNumber, p.Dead = 201, true
	out = strings.Join(e.doDepart(p).Messages, "\n")
	if !p.Dead || p.RoomNumber != 201 || !strings.Contains(out, "no policy on file") {
		t.Errorf("depart without a policy: dead %v room %d, %q", p.Dead, p.RoomNumber, out)
	}

	// A ghoul comes back a ghoul.
	setPolicyCount(p, 1)
	p.Undead = true
	e.doDepart(p)
	if p.Dead || !p.Undead {
		t.Errorf("ghoul depart: dead %v undead %v", p.Dead, p.Undead)
	}

	// The Deep Realms temple's room script refuses DEPART (DEEP1.SCR room 1395).
	p.RoomNumber, p.Dead = 1395, true
	setPolicyCount(p, 1)
	out = strings.Join(e.doDepart(p).Messages, "\n")
	if !p.Dead || !strings.Contains(out, "You have already departed") || policyCount(p) != 1 {
		t.Errorf("temple depart: dead %v, %q", p.Dead, out)
	}

	// A region with DEPART 0 can't be departed from.
	noDepart := 0
	for n, r := range e.rooms {
		if reg := e.regions[r.Region]; reg != nil && reg.DepartRoom == 0 {
			if _, set := reg.Properties["DEPART"]; set {
				noDepart = n
				break
			}
		}
	}
	if noDepart == 0 {
		t.Fatal("no DEPART 0 room found")
	}
	p.RoomNumber, p.Dead = noDepart, true
	out = strings.Join(e.doDepart(p).Messages, "\n")
	if !p.Dead || !strings.Contains(out, "No one can retrieve you") {
		t.Errorf("DEPART 0 region (room %d): dead %v, %q", noDepart, p.Dead, out)
	}

	// Another region's own depart room needs no Eternity policy.
	other := 0
	for n, r := range e.rooms {
		if reg := e.regions[r.Region]; reg != nil && reg.DepartRoom == 242 && len(r.Scripts) == 0 {
			other = n
			break
		}
	}
	if other != 0 {
		p.RoomNumber, p.Dead = other, true
		setPolicyCount(p, 0)
		e.doDepart(p)
		if p.Dead || p.RoomNumber == other {
			t.Errorf("region 150 depart without a policy: dead %v room %d", p.Dead, p.RoomNumber)
		}
	}
}

func TestEternityOfficeSign(t *testing.T) {
	e := loadFullEngine(t)
	ctx := context.Background()
	p := e.CreateNewPlayer(ctx, "Reader", "Test", RaceHuman, GenderMale, nil)
	p.RoomNumber = eternityOfficeRoom
	look := strings.Join(e.ProcessCommand(ctx, p, "look").Messages, "\n")
	if !strings.Contains(look, "A sign is posted") {
		t.Errorf("office description: %q", look)
	}
	read := strings.Join(e.ProcessCommand(ctx, p, "read sign").Messages, "\n")
	for _, want := range []string{"BUY POLICY", "I want to buy a policy", "first policy costs 100 gold crowns", "100 gold crowns more", "more than five", "STAT"} {
		if !strings.Contains(read, want) {
			t.Errorf("sign lacks %q: %q", want, read)
		}
	}
	if strings.Contains(read, "%c") {
		t.Errorf("sign shows %%c: %q", read)
	}
	// Patching twice doesn't post a second sign.
	e.applyEternitySignPatch()
	n := 0
	for _, ri := range e.rooms[eternityOfficeRoom].Items {
		if ri.Archetype == signItemArch {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d signs in the office", n)
	}
}
