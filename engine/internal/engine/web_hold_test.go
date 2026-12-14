package engine

import (
	"strings"
	"testing"
	"time"
)

// A webbed hostile can't advance on or attack anyone (so a guard never has
// anything to block); it struggles against the web instead, and is free again
// once the web runs out.
func TestWebbedMonsterStruggles(t *testing.T) {
	b := newBatchEnv(t)
	p, q := b.player("Webber"), b.player("Friend")
	m := b.monster(117, batchForest) // ursine
	if b.e.monsters[117].Strategy < 301 {
		t.Skip("ursine isn't hostile")
	}
	id := m.ID
	mon := func() *MonsterInstance { return &b.e.monsterMgr.instances[b.e.monsterMgr.indexOfID(id)] }
	b.want(out(b.cast(p, webSpellID, "ursine")), "covered with strands of sticky webbing")
	const struggle = "An ursine struggles against the thick web."

	// Someone walks in: no advance, a struggle.
	b.room[batchForest], b.sent["Friend"] = "", ""
	b.e.monsterCheckAggro(q, batchForest)
	if mon().Target != "" {
		t.Fatal("webbed monster advanced on an arriving player")
	}
	b.want(b.room[batchForest], struggle)

	// Its own action ticks: still no advance (and no PendingAggro countdown), only struggling.
	b.room[batchForest] = ""
	for i := 0; i < 5; i++ {
		b.e.monsterTick(0)
	}
	if mon().Target != "" || len(mon().PendingAggro) != 0 {
		t.Fatalf("webbed monster picked a target: %q %v", mon().Target, mon().PendingAggro)
	}
	b.want(b.room[batchForest], struggle)
	if strings.Contains(b.room[batchForest]+b.sent["Friend"]+b.sent["Webber"], "advances towards") {
		t.Error("advance announced while webbed")
	}

	// Already fighting: it struggles rather than attacks.
	mon().Target = "Friend"
	hp := q.BodyPoints
	b.room[batchForest], b.sent["Friend"] = "", ""
	b.e.monsterMgr.mu.Lock()
	b.e.monsterCombatTick(mon(), b.e.monsters[117])
	b.e.monsterMgr.mu.Unlock()
	b.want(b.room[batchForest], struggle)
	if q.BodyPoints != hp || strings.Contains(b.sent["Friend"], "ursine") && !strings.Contains(b.sent["Friend"], "struggles") {
		t.Errorf("webbed monster attacked: %q", b.sent["Friend"])
	}

	// The web runs out while it's idle: it's told free, and can advance again.
	mon().Target = ""
	mon().WebExpiry = time.Now().Add(-time.Second)
	b.room[batchForest] = ""
	b.e.monsterTick(0)
	b.want(b.room[batchForest], "breaks free of the webs")
	if mon().Webbed || mon().webbedOrTentacled() {
		t.Error("web never ended")
	}
}
