// Package chatload tracks the chat window's page load and reloads Steam chat
// when a load never reports ready.
package chatload

import (
	"sync"
	"time"
)

// Phase is what the chat window is doing, as shown on the settings page.
type Phase string

const (
	PhaseLoading  Phase = "loading"
	PhaseRetrying Phase = "retrying"
	PhaseChat     Phase = "chat"
	PhaseLogin    Phase = "login"
	PhaseOther    Phase = "other"
)

// Status is a snapshot of the chat window's load state.
type Status struct {
	Phase   Phase
	Attempt int
	Since   time.Time
}

// Tracker records load transitions from the watchdog and the page.
type Tracker struct {
	mu     sync.Mutex
	status Status
	now    func() time.Time
}

// NewTracker starts in PhaseLoading.
func NewTracker(now func() time.Time) *Tracker {
	return &Tracker{status: Status{Phase: PhaseLoading, Since: now()}, now: now}
}

// Loading records a fresh load the app started.
func (t *Tracker) Loading() { t.set(PhaseLoading, 0) }

// Retrying records a watchdog reload.
func (t *Tracker) Retrying(attempt int) { t.set(PhaseRetrying, attempt) }

// PageReady records the page-ready state reported by the chat page.
func (t *Tracker) PageReady(state string) {
	switch Phase(state) {
	case PhaseChat, PhaseLogin, PhaseOther:
		t.set(Phase(state), 0)
	}
}

func (t *Tracker) set(phase Phase, attempt int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.status = Status{Phase: phase, Attempt: attempt, Since: t.now()}
}

// Snapshot returns the current status.
func (t *Tracker) Snapshot() Status {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.status
}
