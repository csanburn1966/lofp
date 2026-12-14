package engine

import "testing"

// CAST only casts a prepared spell; naming a spell doesn't prepare it.
func TestCastWithoutPreparedSpell(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Chandra")
	p.KnownSpells[121] = true
	for _, cmd := range []string{"cast", "cas mou", "cast freezing sphere"} {
		p.PreparedSpell = 0
		got := b.do(p, cmd)
		if got != "You have not prepared a spell." {
			t.Errorf("%q: %q", cmd, got)
		}
		if p.PreparedSpell != 0 {
			t.Errorf("%q prepared spell %d", cmd, p.PreparedSpell)
		}
	}
}
