package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadTimeout(t *testing.T) {
	want := []time.Duration{
		30 * time.Second, 30 * time.Second, 60 * time.Second, 120 * time.Second,
		240 * time.Second, 5 * time.Minute, 5 * time.Minute,
	}
	for attempt, w := range want {
		if got := loadTimeout(attempt); got != w {
			t.Errorf("loadTimeout(%d) = %v, want %v", attempt, got, w)
		}
	}
}

func TestLoadWatchdogRetriesUntilReady(t *testing.T) {
	var retries atomic.Int32
	w := newLoadWatchdog(func(int) time.Duration { return 10 * time.Millisecond }, func(attempt int) {
		if int(retries.Add(1)) != attempt {
			t.Errorf("retry attempt %d out of order", attempt)
		}
	})
	w.Arm()
	time.Sleep(55 * time.Millisecond)
	if !w.Ready() {
		t.Fatal("Ready reported no watched load")
	}
	n := retries.Load()
	if n < 2 {
		t.Fatalf("retries = %d, want at least 2", n)
	}
	time.Sleep(40 * time.Millisecond)
	if retries.Load() != n {
		t.Fatal("retried after Ready")
	}
	if w.Ready() {
		t.Fatal("second Ready reported a watched load")
	}
}

func TestLoadWatchdogReadyBeforeTimeout(t *testing.T) {
	var retries atomic.Int32
	w := newLoadWatchdog(func(int) time.Duration { return 20 * time.Millisecond }, func(int) { retries.Add(1) })
	w.Arm()
	w.Ready()
	time.Sleep(50 * time.Millisecond)
	if retries.Load() != 0 {
		t.Fatalf("retries = %d, want 0", retries.Load())
	}
}

func TestLoadWatchdogRearmResetsAttempts(t *testing.T) {
	var last atomic.Int32
	w := newLoadWatchdog(func(int) time.Duration { return 10 * time.Millisecond }, func(a int) { last.Store(int32(a)) })
	w.Arm()
	time.Sleep(35 * time.Millisecond)
	w.Arm()
	time.Sleep(15 * time.Millisecond)
	w.Ready()
	if last.Load() != 1 {
		t.Fatalf("attempt after re-arm = %d, want 1", last.Load())
	}
}
