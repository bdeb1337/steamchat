package main

import (
	"sync"
	"time"
)

// loadTimeout is how long a chat load may take before it is retried. The
// first two attempts wait 30 s, then the wait doubles up to five minutes, so
// an offline machine is polled gently until the network returns.
func loadTimeout(attempt int) time.Duration {
	const (
		base     = 30 * time.Second
		maxDelay = 5 * time.Minute
	)
	d := base
	for i := 1; i < attempt && d < maxDelay; i++ {
		d *= 2
	}
	return min(d, maxDelay)
}

// loadWatchdog retries a page load that never reports ready. Arm starts or
// restarts the deadline for a load the app started; Ready cancels it.
type loadWatchdog struct {
	mu      sync.Mutex
	timer   *time.Timer
	attempt int
	gen     uint64
	timeout func(attempt int) time.Duration
	retry   func(attempt int)
}

func newLoadWatchdog(timeout func(int) time.Duration, retry func(int)) *loadWatchdog {
	return &loadWatchdog{timeout: timeout, retry: retry}
}

// Arm starts the deadline for a fresh load the app initiated.
func (w *loadWatchdog) Arm() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.attempt = 0
	w.armLocked()
}

func (w *loadWatchdog) armLocked() {
	if w.timer != nil {
		w.timer.Stop()
	}
	w.gen++
	gen := w.gen
	w.timer = time.AfterFunc(w.timeout(w.attempt), func() { w.expire(gen) })
}

func (w *loadWatchdog) expire(gen uint64) {
	w.mu.Lock()
	if gen != w.gen {
		w.mu.Unlock()
		return
	}
	w.attempt++
	attempt := w.attempt
	w.armLocked()
	w.mu.Unlock()
	w.retry(attempt)
}

// Ready stops the deadline. It reports whether a load was being watched.
func (w *loadWatchdog) Ready() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timer == nil {
		return false
	}
	w.timer.Stop()
	w.timer = nil
	w.gen++
	w.attempt = 0
	return true
}
