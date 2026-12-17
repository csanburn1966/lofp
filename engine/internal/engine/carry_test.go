package engine

import (
	"strings"
	"testing"
)

// The dead can be picked up with GET or CARRY and stay put on the carrier's
// shoulder until set down, raised or retrieved (LEGENDS.DOC, GET).
func TestGetDeadPlayer(t *testing.T) {
	b := newBatchEnv(t)
	hero, body := b.player("Hero"), b.player("Zedbody")
	say := func(p *Player, cmd string) string {
		return strings.Join(b.e.ProcessCommand(b.ctx, p, cmd).Messages, "\n")
	}

	if out := say(hero, "get zedbody"); hero.Carrying != "" || !strings.Contains(out, "must be") {
		t.Fatalf("picked up someone standing: %s", out)
	}
	for _, verb := range []string{"get", "take", "carry"} {
		body.Dead, body.Position = true, 2
		if out := say(hero, verb+" zedbody"); !strings.Contains(out, "You heave Zedbody's body over your shoulder.") || body.CarriedBy != "Hero" {
			t.Fatalf("%s: %s", verb, out)
		}
		say(body, "look")
		say(body, "north") // refused: dead
		if body.CarriedBy != "Hero" || hero.Carrying != "Zedbody" {
			t.Fatalf("%s: typing while dead broke the carry", verb)
		}
		from := hero.RoomNumber
		say(hero, "north")
		if hero.RoomNumber == from || body.RoomNumber != hero.RoomNumber {
			t.Fatalf("%s: hero in %d, body in %d", verb, hero.RoomNumber, body.RoomNumber)
		}
		say(hero, "drop zedbody")
		if hero.Carrying != "" || body.CarriedBy != "" {
			t.Fatalf("%s: not set down", verb)
		}
	}

	// Unconscious and sleeping people can be picked up too.
	body.Dead = false
	for _, set := range []*bool{&body.Unconscious, &body.Sleeping} {
		*set = true
		if say(hero, "get zedbody"); hero.Carrying != "Zedbody" {
			t.Error("couldn't pick up someone out cold")
		}
		say(hero, "drop zedbody")
		*set = false
	}

	// Raised from the dead, they stir on their next command.
	body.Dead = true
	say(hero, "get zedbody")
	body.Dead = false
	if say(body, "look"); hero.Carrying != "" || body.CarriedBy != "" {
		t.Error("still carried after being raised")
	}

	// A carrier who dies drops the body.
	body.Dead = true
	say(hero, "get zedbody")
	b.e.handlePlayerDeath(hero, "a wolf")
	if hero.Carrying != "" || body.CarriedBy != "" {
		t.Error("a dead carrier is still carrying")
	}
	hero.Dead, hero.Position = false, 0

	// A move that takes only the carrier ends the carry.
	say(hero, "get zedbody")
	hero.RoomNumber = batchForest + batchIndoor - body.RoomNumber
	if say(hero, "look"); hero.RoomNumber == body.RoomNumber || hero.Carrying != "" || body.CarriedBy != "" {
		t.Error("carry outlived a separation")
	}
}

// Eternity retrieves a body out of the carrier's arms.
func TestDepartWhileCarried(t *testing.T) {
	b := newBatchEnv(t)
	hero, body := b.player("Hero"), b.player("Zedbody")
	body.Dead = true
	setPolicyCount(body, 2)
	b.e.ProcessCommand(b.ctx, hero, "get zedbody")
	b.e.ProcessCommand(b.ctx, body, "depart")
	if body.Dead || hero.Carrying != "" || body.CarriedBy != "" || !strings.Contains(b.sent["Hero"], "fades from your grip") {
		t.Errorf("dead %v, carrying %q, by %q: %s", body.Dead, hero.Carrying, body.CarriedBy, b.sent["Hero"])
	}
}

// A body travels with a group member who is carrying it, when the leader walks.
func TestFollowerCarriesBody(t *testing.T) {
	b := newBatchEnv(t)
	leader, hero, body := b.player("Leda"), b.player("Hero"), b.player("Zedbody")
	body.Dead = true
	b.e.ProcessCommand(b.ctx, leader, "hold hero")
	b.e.ProcessCommand(b.ctx, hero, "get zedbody")
	b.e.ProcessCommand(b.ctx, leader, "north")
	if hero.RoomNumber != batchIndoor || body.RoomNumber != batchIndoor || hero.Carrying != "Zedbody" {
		t.Errorf("hero in %d, body in %d, carrying %q", hero.RoomNumber, body.RoomNumber, hero.Carrying)
	}
}

// Bend Space II takes along a dead group member, and a body that the caster or
// a group member is carrying; a body nobody holds or carries stays.
func TestBendSpaceIITakesTheDead(t *testing.T) {
	b := newBatchEnv(t)
	caster, mate := b.player("Leda"), b.player("Hero")
	held, carried, matesLoad, stranger := b.player("Aheld"), b.player("Bcarried"), b.player("Cload"), b.player("Dstranger")
	for _, p := range []*Player{held, carried, matesLoad, stranger} {
		p.Dead, p.Position = true, 2
	}
	for _, c := range []struct {
		p   *Player
		cmd string
	}{{caster, "hold hero"}, {caster, "hold aheld"}, {caster, "get bcarried"}, {mate, "get cload"}} {
		b.e.ProcessCommand(b.ctx, c.p, c.cmd)
	}
	caster.Marks = map[int]int{1: batchIndoor}
	b.e.castBendSpaceII(b.ctx, caster, []string{"1"})
	for _, p := range []*Player{caster, mate, held, carried, matesLoad} {
		if p.RoomNumber != batchIndoor {
			t.Errorf("%s was left behind", p.FirstName)
		}
	}
	if stranger.RoomNumber != batchForest {
		t.Error("a body outside the group was taken")
	}
	if !held.Dead || caster.Carrying != "Bcarried" || mate.Carrying != "Cload" {
		t.Errorf("after the move: dead %v, carrying %q and %q", held.Dead, caster.Carrying, mate.Carrying)
	}
	if !strings.Contains(b.sent["Aheld"], "swirl together") {
		t.Error("the dead member wasn't shown the move")
	}
}
