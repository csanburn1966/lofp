package api

import (
	"strings"
	"testing"

	"github.com/jonradoff/lofp/internal/engine"
	"github.com/jonradoff/lofp/internal/gameworld"
	"github.com/jonradoff/lofp/internal/hub"
)

type recordConn struct{ got []string }

func (c *recordConn) SendResult(*engine.CommandResult) error     { return nil }
func (c *recordConn) SendBroadcast(m []string) error             { c.got = append(c.got, m...); return nil }
func (c *recordConn) SendTypedMessage(string, interface{}) error { return nil }
func (c *recordConn) Close() error                               { return nil }
func (c *recordConn) RemoteAddr() string                         { return "" }

// A spell cast under @invis is seen by other GMs only, even with
// ConcealedBroadcastOK; any other cast is seen as before.
func TestGMOnlyEcho(t *testing.T) {
	s := &Server{hub: &hub.Hub{}, engine: engine.NewGameEngine(nil, &gameworld.ParsedData{}), sessions: map[string]*Session{}}
	conns := map[string]*recordConn{}
	add := func(name string, gm bool, room int) {
		conns[name] = &recordConn{}
		s.sessions[name] = &Session{Conn: conns[name], Player: &engine.Player{FirstName: name, IsGM: gm, RoomNumber: room}}
	}
	add("Caster", true, 1)
	add("Victim", false, 1)
	add("Watcher", false, 1)
	add("Othergm", true, 1)
	add("Fargm", true, 2)
	send := func(target string, silent bool) {
		for _, c := range conns {
			c.got = nil
		}
		s.sessions["Caster"].Player.GMInvis = silent
		s.dispatchCommandResult(s.sessions["Caster"], &engine.CommandResult{
			RoomBroadcast: []string{"room"}, TargetName: target, TargetMsg: []string{"target"},
			ConcealedBroadcastOK: true, GMOnlyEcho: silent,
		})
	}
	check := func(label string, want map[string]string) {
		for name, c := range conns {
			if got := strings.Join(c.got, "|"); got != want[name] {
				t.Errorf("%s: %s got %q, want %q", label, name, got, want[name])
			}
		}
	}
	send("Victim", true)
	check("player target", map[string]string{"Othergm": "room"})
	send("Othergm", true)
	check("GM target", map[string]string{"Othergm": "target"})
	send("Victim", false)
	check("visible", map[string]string{"Victim": "target", "Watcher": "room", "Othergm": "room"})
}
