package app

import (
	"sync"

	"github.com/bdeb1337/steamchat/internal/steampage"
)

// personaTracker holds the latest persona report from the chat page.
type personaTracker struct {
	mu    sync.Mutex
	p     steampage.Persona
	known bool
}

// Set stores p and reports whether it differs from the previous report.
func (t *personaTracker) Set(p steampage.Persona) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	changed := !t.known || t.p != p
	t.p, t.known = p, true
	return changed
}

// Reset forgets the last report, as after signing out.
func (t *personaTracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.p, t.known = steampage.Persona{}, false
}

// Get returns the latest report and whether there has been one.
func (t *personaTracker) Get() (steampage.Persona, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.p, t.known
}
