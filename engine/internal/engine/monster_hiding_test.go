package engine

import (
	"strings"
	"testing"
)

// TestMonsterHideBackstab: a HIDESKILL creature (the Fayd thug, HIDESKILL 90)
// hides, isn't listed or targetable, locks on silently, then reveals itself
// with a backstab ("A ravager reveals itself." / "A ravager backstabs at
// Elarin. Miss." in MOUNTAIN.TXT). SEARCH, See Hidden and damage expose it.
func TestMonsterHideBackstab(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Elarin")
	m := b.monster(19, batchForest) // thug
	id := m.ID
	mon := func() *MonsterInstance { return &b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)] }
	def := b.e.monsters[19]
	if def.HideSkill != 90 {
		t.Fatalf("thug HIDESKILL = %d", def.HideSkill)
	}
	if monsterCanHide(b.e.monsters[22], mon()) {
		t.Error("the mugger has no HIDESKILL and shouldn't hide")
	}
	if !monsterCanHide(def, mon()) {
		t.Fatal("thug can't hide")
	}

	mon().Hidden = true
	if strings.Contains(strings.Join(b.e.monsterNamesInRoom(batchForest), ""), "thug") {
		t.Error("hidden thug listed in the room")
	}
	if got := b.do(p, "attack thug"); strings.Contains(got, "thug") {
		t.Errorf("hidden thug attackable: %s", got)
	}

	// Silent lock-on.
	b.sent["Elarin"], b.room[batchForest] = "", ""
	b.e.monsterCheckAggro(p, batchForest)
	if mon().Target != "Elarin" {
		t.Fatal("hidden thug didn't pick a victim")
	}
	if strings.Contains(b.sent["Elarin"]+b.room[batchForest], "advances") {
		t.Errorf("hidden thug announced itself: %s", b.sent["Elarin"])
	}

	// An unseen stalker doesn't hold the player in melee: HIDE, movement and
	// RETREAT all behave as if nothing were there, and RETREAT doesn't shake it.
	if b.e.isEngagedInMelee(p) {
		t.Error("hidden thug's lock-on counts as melee")
	}
	b.want(b.do(p, "retreat"), "You aren't engaged with anyone.")
	if mon().Target != "Elarin" {
		t.Error("retreat cleared the hidden thug's target")
	}

	// Reveal and backstab.
	b.e.monsterMgr.mu.Lock()
	b.e.monsterCombatTick(mon(), def)
	b.e.monsterMgr.mu.Unlock()
	b.want(b.sent["Elarin"], "A thug reveals itself.")
	b.want(b.sent["Elarin"], "A thug backstabs at Elarin")
	if mon().Hidden || mon().BackstabNext {
		t.Error("thug still hidden or still primed after its backstab")
	}
	b.want(strings.Join(b.e.monsterNamesInRoom(batchForest), ""), "thug")

	// The next blow is an ordinary one.
	p.BodyPoints, p.Dead, p.Unconscious, p.Stunned, p.KnockedDown, p.Position = 400, false, false, false, false, 0
	for i := 0; i < 20; i++ {
		b.sent["Elarin"] = ""
		b.e.monsterMgr.mu.Lock()
		mon().Target = "Elarin"
		b.e.monsterCombatTick(mon(), def)
		b.e.monsterMgr.mu.Unlock()
		if strings.Contains(b.sent["Elarin"], "backstabs") {
			t.Fatalf("visible thug backstabbed: %s", b.sent["Elarin"])
		}
		p.BodyPoints, p.Dead, p.Unconscious, p.Stunned, p.KnockedDown, p.Position = 400, false, false, false, false, 0
		mon().Hidden = false
	}

	// SEARCH finds it.
	p.Perception = 100
	mon().Hidden, mon().Target = true, ""
	found := false
	for i := 0; i < 40 && !found; i++ {
		found = strings.Contains(b.do(p, "search"), "You discover a thug hiding here!")
	}
	if !found || mon().Hidden {
		t.Error("SEARCH never exposed the thug")
	}

	// See Hidden always does.
	mon().Hidden = true
	msgs, room := b.e.exposeHiddenMonsters(p, true)
	if len(msgs) != 1 || mon().Hidden || !strings.Contains(strings.Join(room, ""), "A thug is exposed from hiding.") {
		t.Errorf("see hidden: %v %v", msgs, room)
	}

	// A wound drags it out.
	mon().Hidden = true
	b.e.damageMonster(id, 1, "Elarin")
	if mon().Hidden {
		t.Error("damage didn't reveal the thug")
	}
}

// TestGMSeesConcealed: a GM's room listing shows hidden creatures and
// concealed players with a tag; a player's doesn't show them at all.
func TestGMSeesConcealed(t *testing.T) {
	b := newBatchEnv(t)
	gm, pl := b.player("Gamemaster"), b.player("Plain")
	gm.IsGM = true
	h, i, ph, gi := b.player("Shade"), b.player("Ghost"), b.player("Wisp"), b.player("Overseer")
	h.Hidden, i.Invisible, ph.PhantomForm, gi.GMInvis = true, true, true, true
	m := b.monster(23, batchForest) // thief
	m.Hidden = true

	got := b.do(gm, "look")
	for _, want := range []string{"Shade(H)", "Ghost(I)", "Wisp(P)", "Overseer(G)", "a thief(H)", "Plain"} {
		b.want(got, want)
	}
	got = b.do(pl, "look")
	for _, hidden := range []string{"Shade", "Ghost", "Wisp", "Overseer", "thief", "(H)"} {
		if strings.Contains(got, hidden) {
			t.Errorf("player sees %q:\n%s", hidden, got)
		}
	}
	b.want(got, "Gamemaster")
}
