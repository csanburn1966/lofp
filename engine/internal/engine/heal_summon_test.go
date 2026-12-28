package engine

import "testing"

// Body Restoration cast on a summoned creature heals the creature, not the caster,
// and a name that matches nobody no longer falls back to the caster.
func TestBodyRestorationOnSummons(t *testing.T) {
	b := newBatchEnv(t)
	p, bob := b.player("Mage"), b.player("Bob")
	summon := func(def int) int {
		m := b.monster(def, batchForest)
		m.IsSummoned, m.SummonerName, m.CurrentHP = true, "Mage", 5
		return m.ID
	}
	hp := func(id int) int { return b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)].CurrentHP }
	remove := func(id int) { b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)].Alive = false }

	for _, def := range []int{3, 4, 5, 6} { // air, earth, fire, water
		id := summon(def)
		for _, spell := range []int{316, 317, 318} {
			p.BodyPoints = 100
			before, sp := hp(id), FindSpellByID(spell)
			res := b.cast(p, spell, "elemental")
			if got := hp(id) - before; got < sp.HealMin || got > sp.HealMax {
				t.Errorf("spell %d on elemental %d healed %d, want %d-%d:\n%s", spell, def, got, sp.HealMin, sp.HealMax, out(res))
			}
			if p.BodyPoints != 100 {
				t.Errorf("spell %d on elemental %d changed the caster to %d BP", spell, def, p.BodyPoints)
			}
		}
		b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)].CurrentHP = b.e.monsters[def].Body
		b.want(out(b.cast(p, 318, "elemental")), "already at full health")
		b.sent = map[string]string{}
		b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)].CurrentHP = 5
		b.cast(bob, 316, "elemental")
		b.want(b.sent["Mage"], "Bob casts Body Restoration I on your")
		remove(id)
	}

	// IMMUNITY 7 0: no life force to restore.
	id := summon(1)
	p.BodyPoints = 100
	b.want(out(b.cast(p, 318, "skeleton")), "no life force")
	if hp(id) != 5 || p.BodyPoints != 100 {
		t.Errorf("skeleton HP %d, caster BP %d after Body Restoration", hp(id), p.BodyPoints)
	}

	// Wrong names and spells creatures can't use: nothing healed, spell and mana kept.
	p.Fatigue = 1
	for spell, target := range map[int]string{318: "nobody", 334: "skeleton", 343: "skeleton"} {
		b.cast(p, spell, target)
		if p.BodyPoints != 100 || p.Fatigue != 1 || p.Mana != 1000 || p.PreparedSpell != spell {
			t.Errorf("spell %d at %s: BP %d, fatigue %d, mana %d, prepared %d", spell, target, p.BodyPoints, p.Fatigue, p.Mana, p.PreparedSpell)
		}
	}

	// Self and other players still work.
	b.cast(p, 316)
	bob.BodyPoints = 100
	b.cast(p, 316, "bob")
	if p.BodyPoints <= 100 || bob.BodyPoints <= 100 {
		t.Errorf("self %d, bob %d after Body Restoration I", p.BodyPoints, bob.BodyPoints)
	}
}
