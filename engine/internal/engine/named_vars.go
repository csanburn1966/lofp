package engine

import "sync"

// The named globals (VARIABLE definitions) are read and written by player
// commands, the CEVENT loop and the Room X pass, each on its own goroutine,
// so every access goes through namedVarsMu. An unguarded map read racing a
// write is a fatal error that takes the whole server down.

func (e *GameEngine) getNamedVar(name string) int {
	e.namedVarsMu.RLock()
	defer e.namedVarsMu.RUnlock()
	return e.NamedVars[name]
}

// setNamedVar stores val and reports whether it changed anything.
func (e *GameEngine) setNamedVar(name string, val int) bool {
	e.namedVarsMu.Lock()
	defer e.namedVarsMu.Unlock()
	if old, ok := e.NamedVars[name]; ok && old == val {
		return false
	}
	if e.NamedVars == nil {
		e.NamedVars = make(map[string]int)
	}
	e.NamedVars[name] = val
	return true
}

// lockPlayer serializes a player's commands with their Room X pass, which
// runs on its own goroutine and changes the same player (and reads their
// IntNums map). Keyed by name, since Player values get copied. Returns the
// unlock function.
func (e *GameEngine) lockPlayer(p *Player) func() {
	if p == nil || p.FirstName == "" {
		return func() {}
	}
	m, _ := e.playerLocks.LoadOrStore(p.FirstName, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
