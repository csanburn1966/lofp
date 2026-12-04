package engine

import (
	"context"
	"sync"
	"testing"
)

// TestRoomXConcurrent runs Room X passes alongside CEVENTs and player
// commands, as the server does, for the race detector (go test -race). An
// unguarded named variable here was a fatal "concurrent map read and map
// write" that took the server down.
func TestRoomXConcurrent(t *testing.T) {
	e := newRoomXTestEngine(t)
	ctx := context.Background()
	e.SetSendToPlayer(func(string, []string) {})
	p := e.CreateNewPlayer(ctx, "Racer", "T", RaceHuman, GenderMale, nil)
	p.RoomNumber = e.startRoom
	e.SetSessionProvider(portalTestSessions{p})

	var wg sync.WaitGroup
	run := func(f func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 30; i++ {
				f()
			}
		}()
	}
	run(e.roomXTick)
	run(func() {
		for _, ce := range e.cevents {
			e.runCEvent(ce)
		}
	})
	run(func() { e.ProcessCommand(ctx, p, "look") })
	wg.Wait()
}

// TestNamedVarsConcurrent: script reads and writes of a named global from
// separate goroutines, with nothing else ordering them.
func TestNamedVarsConcurrent(t *testing.T) {
	e := &GameEngine{NamedVars: map[string]int{}, namedVarNames: map[string]bool{"RACEVAR": true, "OTHERVAR": true}}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			sc := &ScriptContext{Engine: e, Player: &Player{}}
			for i := 0; i < 500; i++ {
				if g%2 == 0 {
					e.setNamedVar("RACEVAR", i)
				} else {
					_ = sc.getVar("RACEVAR")
				}
			}
		}(g)
	}
	wg.Wait()
}
