package engine

import (
	"strings"
	"testing"
	"time"
)

// psiProject projects discipline id as a GM (whose projections never fail or get
// resisted), so the tests see the effect itself.
func (b *batchEnv) psiProject(p *Player, id int, args ...string) string {
	p.RoundTimeExpiry = time.Time{}
	p.PreparedPsi = id
	p.Psi = 1000
	p.Skills[26] = 1
	p.IsGM = true
	res := b.e.doProjectPsi(b.ctx, p, args)
	p.IsGM = false
	return out(res)
}

// psiMonster spawns a copy of creature 13 in the forest with the given
// DISCIPLINE lines (original numbers) and immunities.
func (b *batchEnv) psiMonster(number int, disciplines []int, immunities map[int]int) *MonsterInstance {
	def := *b.e.monsters[13]
	def.Number = number
	def.Disciplines = disciplines
	def.Immunities = immunities
	def.Race = 0
	b.e.monsters[number] = &def
	return b.monster(number, batchForest)
}

func TestPsychicAttacksStun(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	for _, c := range []struct {
		id     int
		lo, hi int
	}{{psiBlastID, 6, 12}, {psiCrushID, 6, 21}, {psiTerrorID, 6, 21}} {
		b.e.monsterMgr.instances = nil
		m := b.psiMonster(99001, nil, nil)
		hp := m.CurrentHP
		b.psiProject(p, c.id, "lawkeeper")
		secs := time.Until(m.StunExpiry).Seconds()
		if !m.Stunned || secs < float64(c.lo)-1 || secs > float64(c.hi) {
			t.Errorf("%d: stunned %v for %.0fs, want %d-%d", c.id, m.Stunned, secs, c.lo, c.hi)
		}
		if m.CurrentHP != hp {
			t.Errorf("%d: did %d damage; it only stuns", c.id, hp-m.CurrentHP)
		}
		def := b.e.monsters[99001]
		base := monsterEffectiveDefense(def, &MonsterInstance{DefenseBonus: m.DefenseBonus})
		if got := monsterEffectiveDefense(def, m); c.id == psiTerrorID && got != base-terrorDefensePenalty {
			t.Errorf("Terror: defense %d, want %d", got, base-terrorDefensePenalty)
		}
	}
}

func TestPainDamagesStunsAndKneels(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	m := b.psiMonster(99002, nil, nil)
	hp := m.CurrentHP
	b.psiProject(p, psiPainID, "lawkeeper")
	if d := hp - m.CurrentHP; d < 5 || d > 20 {
		t.Errorf("Pain did %d damage, want 5-20", d)
	}
	if secs := time.Until(m.StunExpiry).Seconds(); !m.Stunned || secs < 7 || secs > 21 {
		t.Errorf("Pain stun %.0fs", secs)
	}

	// Against a player: 5-20 damage, a stun, and down on their knees.
	q := b.player("Victim")
	disc := FindPsiByID(psiPainID)
	def := b.e.monsters[99002]
	q.ActivePsi = map[int]bool{}
	q.PsiProbedBy = m.ID // probed: no resistance roll
	b.e.monsterPsiOnPlayer(m, def, disc, q, "", "A lawkeeper")
	if q.Position != 3 || !q.Stunned || q.BodyPoints < 380 || q.BodyPoints > 395 {
		t.Errorf("player after Pain: position %d stunned %v bp %d", q.Position, q.Stunned, q.BodyPoints)
	}
}

func TestPsychicDefensesAndBreakers(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	m := b.psiMonster(99003, []int{28}, nil) // Psychic Shield, tier 2
	if got := b.psiProject(p, psiBlastID, "lawkeeper"); !strings.Contains(got, "psychic defense") || m.Stunned {
		t.Fatalf("Blast through a Shield: %q", got)
	}
	if got := b.psiProject(p, 66, "lawkeeper"); !strings.Contains(got, "too strong") { // Penetration, tier 1
		t.Errorf("Penetration vs Shield: %q", got)
	}
	if got := b.psiProject(p, 70, "lawkeeper"); !strings.Contains(got, "crumples") { // Invasion, tier 2
		t.Errorf("Invasion vs Shield: %q", got)
	}
	b.psiProject(p, psiBlastID, "lawkeeper")
	if !m.Stunned {
		t.Error("Blast after the Shield crumpled didn't stun")
	}

	// No nervous system: immune to mental attacks.
	b.e.monsterMgr.instances = nil
	n := b.psiMonster(99004, nil, map[int]int{6: 0})
	if got := b.psiProject(p, psiBlastID, "lawkeeper"); !strings.Contains(got, "no mind") || n.Stunned {
		t.Errorf("Blast at a mindless creature: %q", got)
	}

	// A player's screen blocks a creature's mental attack; a breaker of its
	// tier crumples it.
	q := b.player("Victim")
	q.ActivePsi = map[int]bool{57: true} // Psychic Shield
	def := b.e.monsters[99004]
	def.PsiSkill = 1000
	msgs, _ := b.e.monsterPsiOnPlayer(n, def, FindPsiByID(psiBlastID), q, "", "A lawkeeper")
	if q.Stunned || !strings.Contains(strings.Join(msgs, " "), "repels") {
		t.Errorf("Blast vs a player's Shield: stunned %v %v", q.Stunned, msgs)
	}
	q.PsiProbedBy = n.ID // probed: no resistance roll
	b.e.monsterPsiOnPlayer(n, def, FindPsiByID(66), q, "", "A lawkeeper")
	if !q.ActivePsi[57] {
		t.Error("Penetration crumpled a Shield")
	}
	b.e.monsterPsiOnPlayer(n, def, FindPsiByID(72), q, "", "A lawkeeper") // Siege
	if q.ActivePsi[57] {
		t.Error("Siege left the Shield standing")
	}
	// Screens no longer add physical defense.
	if d := FindPsiByID(57); d.DefBonus != 0 || d.PsiResist != 25 {
		t.Errorf("Psychic Shield: defense %d, psi resist %d", d.DefBonus, d.PsiResist)
	}
}

func TestProbeAndEject(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	m1 := b.psiMonster(99005, nil, nil)
	m2 := b.monster(99005, batchForest)
	m1 = &b.e.monsterMgr.instances[0] // the second spawn moved the slice
	b.psiProject(p, psiProbeID, "1 lawkeeper")
	if m1.PsiProbedBy != "Psion" || p.PsiProbeTarget != m1.ID {
		t.Fatalf("probe: %q %d", m1.PsiProbedBy, p.PsiProbeTarget)
	}
	b.psiProject(p, psiProbeID, "2 lawkeeper")
	if m1.PsiProbedBy != "" || m2.PsiProbedBy != "Psion" {
		t.Errorf("one probe at a time: %q %q", m1.PsiProbedBy, m2.PsiProbedBy)
	}

	// A creature's probe on a player stays until the player Ejects it.
	q := b.player("Victim")
	q.ActivePsi = map[int]bool{}
	q.Skills[26], q.Skills[27], q.Psi = 1, 30, 100
	def := b.e.monsters[99005]
	def.PsiSkill = 1000
	for i := 0; i < 100 && q.PsiProbedBy == 0; i++ { // a player resists 5% of the time
		b.e.monsterPsiOnPlayer(m1, def, FindPsiByID(psiProbeID), q, "", "A lawkeeper")
	}
	if q.PsiProbedBy != m1.ID {
		t.Fatalf("player not probed")
	}
	q.IsGM = true
	got := b.do(q, "psi eject")
	q.IsGM = false
	if q.PsiProbedBy != 0 {
		t.Errorf("Eject left the probe: %q", got)
	}
}

func TestConfuseWarpAndDisruption(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	m := b.psiMonster(99006, []int{15}, nil)           // Force Field
	m.DefenseBonus = monsterPsiDefenseBonus([]int{15}) // as spawnMonster sets it
	def := b.e.monsters[99006]
	b.psiProject(p, psiConfuseID, "lawkeeper")
	if !m.ConfusedNext {
		t.Error("Confuse")
	}
	b.psiProject(p, psiWarpMindID, "lawkeeper")
	if !time.Now().Before(m.WarpedUntil) {
		t.Error("Warp Mind")
	}
	before := monsterEffectiveDefense(def, m)
	b.psiProject(p, psiDisruptionID, "lawkeeper")
	if got := monsterEffectiveDefense(def, m); got != before-75 {
		t.Errorf("Disruption: defense %d, want %d", got, before-75)
	}

	// On a player: Confuse is -40 on the next skill roll, once.
	q := b.player("Victim")
	q.ActivePsi = map[int]bool{psiTelepathyID: true}
	q.PsiProbedBy = m.ID // probed: no resistance roll
	b.e.monsterPsiOnPlayer(m, def, FindPsiByID(psiConfuseID), q, "", "A lawkeeper")
	if takeNextSkillMod(q) != -40 || takeNextSkillMod(q) != 0 {
		t.Error("Confuse on a player")
	}
	b.e.monsterPsiOnPlayer(m, def, FindPsiByID(psiWarpMindID), q, "", "A lawkeeper")
	b.want(b.do(q, "north"), "too twisted")
	q.WarpedUntil = time.Time{}
	b.e.monsterPsiOnPlayer(m, def, FindPsiByID(psiDisruptionID), q, "", "A lawkeeper")
	if q.ActivePsi[psiTelepathyID] {
		t.Error("Disruption left Telepathy up")
	}
}

func TestPsiDomination(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	m := b.psiMonster(99007, nil, nil)
	m.CurrentHP = 100
	b.psiProject(p, psiDominationID, "lawkeeper")
	if !m.IsSummoned || p.SummonedCreatureID != m.ID {
		t.Fatal("not dominated")
	}
	if d := time.Until(m.ControlExpiry); d < 9*time.Minute || d > 10*time.Minute {
		t.Errorf("domination lasts %v", d)
	}
}

func TestMatterDisciplineFixes(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	p.Skills[26], p.Skills[27], p.Skills[28] = 1, 30, 30
	p.IsGM = true

	// Ethereal Projection is level 24, and attacking phases it back fully.
	if d := FindPsiByID(psiEtherealID); d.Level != 24 {
		t.Errorf("Ethereal Projection level %d", d.Level)
	}
	p.Psi = 1000
	b.do(p, "psi ethereal")
	if !p.ActivePsi[psiEtherealID] || !p.EtherealActive {
		t.Fatal("Ethereal didn't start")
	}
	res := b.e.goOnOffense(p, &CommandResult{})
	if p.ActivePsi[psiEtherealID] || p.EtherealActive || p.Hidden || !strings.Contains(out(res), "phase back") {
		t.Errorf("after attacking: active %v ethereal %v", p.ActivePsi[psiEtherealID], p.EtherealActive)
	}

	// Any spell that goes off ends it too, even a heal on yourself.
	p.Psi = 1000
	b.do(p, "psi ethereal")
	if !p.EtherealActive {
		t.Fatal("Ethereal didn't restart")
	}
	p.Skills[30] = 10
	p.KnownSpells[316] = true
	p.BodyPoints = 100
	b.cast(p, 316)
	p.IsGM = true
	if p.ActivePsi[psiEtherealID] || p.EtherealActive {
		t.Errorf("after a healing spell: active %v ethereal %v", p.ActivePsi[psiEtherealID], p.EtherealActive)
	}

	// Force Field: -75 to offense.
	before := b.e.playerAttackRating(p, nil)
	b.do(p, "psi force field")
	if got := b.e.playerAttackRating(p, nil); got != before-75 {
		t.Errorf("Force Field attack %d, want %d", got, before-75)
	}

	// Levitate lightens the load and doesn't fly.
	capBefore := carryCapacity(p)
	b.do(p, "psi levitate")
	if p.CanFly || p.Position == 4 || carryCapacity(p) != capBefore*3/2 {
		t.Errorf("Levitate: canfly %v position %d capacity %d (was %d)", p.CanFly, p.Position, carryCapacity(p), capBefore)
	}

	// Call on Inner Power: 10 fatigue into 10 psi, 20 second round time.
	p.Fatigue, p.Psi, p.MaxPsi = 50, 20, 100
	got := b.do(p, "psi call")
	if p.Fatigue != 40 || p.Psi != 30 || !strings.Contains(got, "Round: 20") {
		t.Errorf("Call on Inner Power: fatigue %d psi %d %q", p.Fatigue, p.Psi, got)
	}
}

func TestClairvoyanceAndCloakAura(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	p.Marks = map[int]int{2: mainStreet}
	got := b.psiProject(p, psiClairvoyanceID, "2")
	if p.RoomNumber != batchForest || !strings.Contains(got, b.e.rooms[mainStreet].Name) {
		t.Errorf("Clairvoyance: room %d %q", p.RoomNumber, got)
	}

	q := b.player("Veiled")
	q.ActivePsi = map[int]bool{psiCloakAuraID: true}
	b.want(out(b.e.castAuraSense(p, []string{"veiled"})), "veiled")
}

func TestEncumbrance(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Porter")
	// The capture samples: Strength 101 holds about 250, 132 about 390.
	for _, c := range []struct{ str, lo, hi int }{{63, 50, 100}, {101, 240, 270}, {132, 380, 400}} {
		p.Strength = c.str
		if got := carryCapacity(p); got < c.lo || got > c.hi {
			t.Errorf("strength %d: capacity %d", c.str, got)
		}
	}
	// A Strength spell adds to it (the spell raises Strength itself).
	p.Strength = 132
	unbuffed := carryCapacity(p)
	p.Strength, p.StrengthBuffBonus = 162, 30
	if got := carryCapacity(p); got <= unbuffed {
		t.Errorf("buffed capacity %d, unbuffed %d", got, unbuffed)
	}
	p.StrengthBuffBonus = 0

	// Burdened: struggle to your feet; at capacity the round time would be 11.
	p.Inventory = nil
	p.Position = 1
	b.want(b.do(p, "stand"), "You stand up.")
	p.Inventory = []InventoryItem{{Archetype: 18}, {Archetype: 18}, {Archetype: 18}, {Archetype: 18}, {Archetype: 18}} // halberds, 33 lb each
	p.Strength = 63                                                                                                    // capacity 81
	p.Position = 1
	b.want(b.do(p, "stand"), "You struggle to your feet under the weight of all your equipment.")
	if s := b.e.standStrainSeconds(p); s != 11 {
		t.Errorf("strain at capacity %d", s)
	}
	if refusal, warning := b.e.tooHeavyToPickUp(p, 33); refusal != "" || warning == "" {
		t.Errorf("not enforced yet: refusal %q warning %q", refusal, warning)
	}
}

func TestFocusSkill(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	p.Skills[26], p.Skills[27], p.Psi = 1, 30, 100
	p.IsGM = true
	got := b.do(p, "psi focus")
	p.IsGM = false
	if p.NextSkillMod != focusSkillBonus || p.ActivePsi[psiFocusSkillID] {
		t.Fatalf("Focus Skill: mod %d, maintained %v: %q", p.NextSkillMod, p.ActivePsi[psiFocusSkillID], got)
	}
	// Spent by the next skill roll, once.
	if takeNextSkillMod(p) != 25 || takeNextSkillMod(p) != 0 {
		t.Error("Focus Skill bonus not spent once")
	}
}

func TestMonsterForceFieldAndSpawnedDefenses(t *testing.T) {
	b := newBatchEnv(t)
	plain := *b.e.monsters[13]
	plain.Number, plain.Disciplines = 99010, nil
	ff := plain
	ff.Number, ff.Disciplines = 99011, []int{15, 10} // Force Field, Wall of Force
	b.e.monsters[99010], b.e.monsters[99011] = &plain, &ff

	b.e.spawnMonster(&ff, batchForest, ff.Body)
	m := &b.e.monsterMgr.instances[len(b.e.monsterMgr.instances)-1]
	if m.DefenseBonus != 100 {
		t.Errorf("spawned with defense bonus %d, want 100", m.DefenseBonus)
	}
	if got, want := monsterEffectiveAttack(&ff, m), monsterEffectiveAttack(&plain, &MonsterInstance{}); got != want-75 {
		t.Errorf("Force Field attack %d, want %d", got, want-75)
	}
	m.PsiDisruptedUntil = time.Now().Add(time.Minute)
	if got := monsterEffectiveAttack(&ff, m); got != ff.Attack1 {
		t.Errorf("disrupted Force Field still costs attack: %d", got)
	}
}

// TestPsiTrainingDamage: damaging disciplines do +1 damage per level of school
// skill beyond the level the discipline needs.
func TestPsiTrainingDamage(t *testing.T) {
	b := newBatchEnv(t)
	p := b.player("Psion")
	for i := 0; i < 20; i++ {
		b.e.monsterMgr.instances = nil
		m := b.psiMonster(99050, nil, nil)
		hp := m.CurrentHP
		p.Skills[28] = 11 // Kinetic Thrust is level 1: +10
		b.psiProject(p, 1, "lawkeeper")
		if d := hp - m.CurrentHP; d < 14 || d > 25 {
			t.Fatalf("Kinetic Thrust at Mind over Matter 11 did %d damage, want 14-25", d)
		}

		b.e.monsterMgr.instances = nil
		m = b.psiMonster(99051, nil, nil)
		hp = m.CurrentHP
		p.Skills[27] = 26 // Pain is level 21: +5
		b.psiProject(p, psiPainID, "lawkeeper")
		if d := hp - m.CurrentHP; d < 10 || d > 25 {
			t.Fatalf("Pain at Mind over Mind 26 did %d damage, want 10-25", d)
		}
	}
	if got := psiTrainingDamageBonus(&Player{Skills: map[int]int{28: 2}}, FindPsiByID(6)); got != 0 {
		t.Errorf("Electrify (level 6) at skill 2: bonus %d, want 0", got)
	}
}
