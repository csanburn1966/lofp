package engine

import (
	"strings"
	"testing"
)

// TestInitiate: members of the top two ranks (100+) initiate a kneeling
// player in the room into their organization at rank 1 (LEGENDS.DOC INITIATE).
func TestInitiate(t *testing.T) {
	b := newBatchEnv(t)
	master, journeyman, novice, other := b.player("Master"), b.player("Journey"), b.player("Novice"), b.player("Other")
	const band, law = 6, 3 // Crimson Band (training room 2702), Lawkeepers
	master.AddOrg(band, 120)
	journeyman.AddOrg(band, 99)

	b.want(b.do(other, "initiate novice"), "Only those of high standing")
	b.want(b.do(journeyman, "initiate novice"), "Only those of high standing")
	b.want(b.do(master, "initiate"), "Usage: INITIATE")
	b.want(b.do(master, "initiate nobody"), "You don't see 'nobody' here.")
	b.want(b.do(master, "initiate novice"), "Novice must kneel before you")
	if novice.IsMemberOf(band) {
		t.Fatal("initiated while standing")
	}

	novice.Position = 3
	res := b.e.ProcessCommand(b.ctx, master, "initiate novice")
	b.want(out(res), "You initiate Novice into the Crimson Band.")
	if res.TargetName != "Novice" || len(res.TargetMsg) != 1 || res.TargetMsg[0] != "Master initiates you into the Crimson Band. Welcome!" {
		t.Errorf("target %q %q", res.TargetName, res.TargetMsg)
	}
	b.want(strings.Join(res.RoomBroadcast, "\n"), "Master initiates Novice into the Crimson Band.")
	if novice.RankIn(band) != 1 {
		t.Errorf("rank %d after initiation", novice.RankIn(band))
	}
	b.want(b.do(master, "initiate novice"), "already a member of the Crimson Band")
	b.want(b.do(master, "initiate journey"), "already a member")

	// Top rank in two organizations: name one, or stand in its training room.
	master.AddOrg(law, 200)
	other.Position = 3
	b.want(b.do(master, "initiate other"), "Into which organization? You may initiate into the Lawkeepers or the Crimson Band.")
	b.want(b.do(master, "initiate other guild of shadowmancers"), "no high rank in any organization called")
	b.want(b.do(master, "initiate other lawkeep"), "You initiate Other into the Lawkeepers.")
	master.RoomNumber, other.RoomNumber = 2702, 2702
	b.want(b.do(master, "initiate other"), "You initiate Other into the Crimson Band.")
	if !other.IsMemberOf(law) || !other.IsMemberOf(band) {
		t.Errorf("orgs %v", other.OrgList())
	}

	// A GM without rank is pointed to @initiate.
	gm := b.player("Gm")
	gm.IsGM = true
	b.want(b.do(gm, "initiate other"), "@initiate")
}
