package engine

import (
	"strings"
	"testing"
	"time"
)

func msgText(r *CommandResult) string { return strings.Join(r.Messages, " ") }

// TestContactDiscipline: Telepathy and Contact are maintained disciplines toggled
// with PSI. While active they allow THINK and hearing THINKs; Contact also allows
// CONTACT. THINK and CONTACT cost no psi.
func TestContactDiscipline(t *testing.T) {
	b := newBatchEnv(t)
	psi := b.player("Psia")
	bob := b.player("Bob")
	do := func(p *Player, cmd string) *CommandResult {
		p.RoundTimeExpiry = time.Time{}
		return b.e.ProcessCommand(b.ctx, p, cmd)
	}

	if r := do(bob, "think hello"); r.TelepathyMsg != "" || !strings.Contains(msgText(r), "don't have telepathic") {
		t.Errorf("untrained THINK: %+v", r)
	}
	if r := do(bob, "contact psia hi"); r.WhisperMsg != "" || !strings.Contains(msgText(r), "don't know the Contact") {
		t.Errorf("untrained CONTACT: %+v", r)
	}

	psi.Skills[26], psi.Skills[27] = 1, 2
	psi.Psi, psi.MaxPsi = 50, 50
	if CanTelepath(psi) {
		t.Fatal("telepathy without enabling a discipline")
	}
	if r := do(psi, "think hi"); r.TelepathyMsg != "" || !strings.Contains(msgText(r), "PSI TELEPATHY or PSI CONTACT") {
		t.Errorf("THINK with Contact off: %+v", r)
	}
	if r := do(psi, "contact bob hi"); r.WhisperMsg != "" || !strings.Contains(msgText(r), "must enable Contact") {
		t.Errorf("CONTACT with Contact off: %+v", r)
	}

	if r := do(psi, "psi contact"); !psi.ActivePsi[psiContactID] || psi.Psi != 47 {
		t.Fatalf("PSI CONTACT on: active=%v psi=%d %v", psi.ActivePsi[psiContactID], psi.Psi, r.Messages)
	}
	if !CanTelepath(psi) {
		t.Fatal("active Contact does not grant telepathy")
	}
	if r := do(psi, "think Hello All"); r.TelepathyMsg != "Hello All" || r.TelepathySender != "Psia" || psi.Psi != 47 {
		t.Errorf("THINK with Contact on: psi=%d %+v", psi.Psi, r)
	}
	if r := do(psi, "contact bob Meet me"); r.WhisperTarget != "Bob" || !strings.Contains(r.WhisperMsg, "Meet me") || psi.Psi != 47 {
		t.Errorf("CONTACT with Contact on: psi=%d %+v", psi.Psi, r)
	}

	// Upkeep: Contact is level 2, so 1 psi a minute.
	psi.Psi = 10
	if m, _ := b.e.chargePsiUpkeep(psi); m != nil || psi.Psi != 9 {
		t.Errorf("upkeep: psi=%d %v", psi.Psi, m)
	}
	psi.Psi = 0
	if m, _ := b.e.chargePsiUpkeep(psi); psi.ActivePsi[psiContactID] || !strings.Contains(strings.Join(m, " "), "lack the psychic energy") {
		t.Errorf("upkeep at 0 psi: active=%v %v", psi.ActivePsi[psiContactID], m)
	}

	psi.Psi = 50
	do(psi, "psi contact")
	if r := do(psi, "psi contact"); psi.ActivePsi[psiContactID] || CanTelepath(psi) {
		t.Errorf("PSI CONTACT off: %+v", r.Messages)
	}

	// Telepathy alone: THINK yes, CONTACT no.
	psi.Skills[27] = 1
	if r := do(psi, "think hi"); !strings.Contains(msgText(r), "enable Telepathy first") {
		t.Errorf("THINK with Telepathy off: %+v", r.Messages)
	}
	do(psi, "psi telepathy")
	if r := do(psi, "think hi"); r.TelepathyMsg != "hi" {
		t.Errorf("THINK with Telepathy on: %+v", r)
	}
	if r := do(psi, "contact bob hi"); r.WhisperMsg != "" {
		t.Errorf("CONTACT with only Telepathy: %+v", r)
	}
}
