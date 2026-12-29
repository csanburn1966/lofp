package engine

import "testing"

// Cure Poison and Cure Disease work on summoned and wild creatures as well as
// players, and a name that matches nobody no longer falls back to the caster.
func TestCureSpellTargets(t *testing.T) {
	b := newBatchEnv(t)
	p, bob := b.player("Mage"), b.player("Bob")
	pet := b.monster(6, batchForest) // water elemental
	pet.IsSummoned, pet.SummonerName = true, "Mage"
	petID := pet.ID
	wildID := b.monster(28, batchForest).ID
	wild := b.e.monsters[28].Name
	live := func(id int) *MonsterInstance { return &b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)] }

	for _, c := range []struct {
		spell    int
		a, other *affliction
	}{{303, poisonAffliction, diseaseAffliction}, {319, diseaseAffliction, poisonAffliction}} {
		sick := func() {
			for _, a := range afflictions {
				for _, pl := range []*Player{p, bob} {
					on, lvl := a.player(pl)
					*on, *lvl = true, 5
				}
				for _, id := range []int{petID, wildID} {
					on, lvl, caster := a.monster(live(id))
					*on, *lvl, *caster = true, 5, "Bob"
				}
			}
		}
		// check that only the affliction on the named target was cured.
		check := func(who string) {
			t.Helper()
			for _, a := range afflictions {
				for n, pl := range map[string]*Player{"self": p, "bob": bob} {
					on, lvl := a.player(pl)
					if want := !(a == c.a && n == who); *on != want || (*lvl != 0) != want {
						t.Errorf("spell %d at %s: %s on %s is %v level %d", c.spell, who, a.noun, n, *on, *lvl)
					}
				}
				for n, id := range map[string]int{"elemental": petID, wild: wildID} {
					on, lvl, caster := a.monster(live(id))
					if want := !(a == c.a && n == who); *on != want || (*lvl != 0) != want || (*caster != "") != want {
						t.Errorf("spell %d at %s: %s on %s is %v level %d by %q", c.spell, who, a.noun, n, *on, *lvl, *caster)
					}
				}
			}
		}

		for _, who := range []string{"elemental", wild} {
			sick()
			b.want(out(b.cast(p, c.spell, who)), "The "+c.a.noun+" leaves the ")
			check(who)
			b.want(out(b.cast(p, c.spell, who)), "but it is not "+c.a.adj)
		}
		sick()
		b.want(out(b.cast(p, c.spell, "bob")), "on Bob")
		check("bob")
		sick()
		b.want(out(b.cast(p, c.spell)), "The "+c.a.noun+" leaves you.")
		check("self")

		// A wrong name cures nobody and keeps the spell and mana.
		sick()
		b.want(out(b.cast(p, c.spell, "nobody")), "You don't see 'nobody' here.")
		check("none")
		if p.Mana != 1000 || p.PreparedSpell != c.spell {
			t.Errorf("spell %d at nobody: mana %d, prepared %d", c.spell, p.Mana, p.PreparedSpell)
		}

		// The owner hears when someone else cures their creature.
		b.sent = map[string]string{}
		b.cast(bob, c.spell, "elemental")
		b.want(b.sent["Mage"], "Bob casts "+FindSpellByID(c.spell).Name+" on your ")
	}
}
