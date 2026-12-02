package main

import (
	"sync"
	"time"
)

// chatPhase is what the chat window is doing, as shown on the settings page.
type chatPhase string

const (
	chatLoading  chatPhase = "loading"
	chatRetrying chatPhase = "retrying"
	chatReady    chatPhase = "chat"
	chatLogin    chatPhase = "login"
	chatOther    chatPhase = "other"
)

// chatStatus is a snapshot of the chat window's load state.
type chatStatus struct {
	Phase   chatPhase
	Attempt int
	Since   time.Time
}

// chatStatusTracker records load transitions from the watchdog and the page.
type chatStatusTracker struct {
	mu     sync.Mutex
	status chatStatus
	now    func() time.Time
}

func newChatStatusTracker(now func() time.Time) *chatStatusTracker {
	return &chatStatusTracker{status: chatStatus{Phase: chatLoading, Since: now()}, now: now}
}

// Loading records a fresh load the app started.
func (t *chatStatusTracker) Loading() { t.set(chatLoading, 0) }

// Retrying records a watchdog reload.
func (t *chatStatusTracker) Retrying(attempt int) { t.set(chatRetrying, attempt) }

// PageReady records the page-ready state reported by the chat page.
func (t *chatStatusTracker) PageReady(state string) {
	switch chatPhase(state) {
	case chatReady, chatLogin, chatOther:
		t.set(chatPhase(state), 0)
	}
}

func (t *chatStatusTracker) set(phase chatPhase, attempt int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.status = chatStatus{Phase: phase, Attempt: attempt, Since: t.now()}
}

// Snapshot returns the current status.
func (t *chatStatusTracker) Snapshot() chatStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.status
}
