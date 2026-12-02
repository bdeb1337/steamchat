package main

import (
	"testing"
	"time"
)

func TestChatStatusTracker(t *testing.T) {
	clock := time.Unix(1000, 0)
	tracker := newChatStatusTracker(func() time.Time { return clock })

	if got := tracker.Snapshot(); got.Phase != chatLoading || !got.Since.Equal(clock) {
		t.Fatalf("initial = %+v, want loading at start", got)
	}

	clock = clock.Add(30 * time.Second)
	tracker.Retrying(2)
	if got := tracker.Snapshot(); got.Phase != chatRetrying || got.Attempt != 2 || !got.Since.Equal(clock) {
		t.Fatalf("after retry = %+v", got)
	}

	tracker.PageReady("chat")
	if got := tracker.Snapshot(); got.Phase != chatReady || got.Attempt != 0 {
		t.Fatalf("after ready = %+v", got)
	}

	tracker.PageReady("bogus")
	if got := tracker.Snapshot(); got.Phase != chatReady {
		t.Fatalf("bogus state changed phase to %q", got.Phase)
	}

	tracker.Loading()
	if got := tracker.Snapshot(); got.Phase != chatLoading {
		t.Fatalf("after Loading = %+v", got)
	}
}
