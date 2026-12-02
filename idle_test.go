package main

import (
	"strings"
	"testing"
	"time"
)

func TestUserIsActive(t *testing.T) {
	if !userIsActive(5*time.Second, true) {
		t.Error("recent input not active")
	}
	if userIsActive(2*time.Minute, true) {
		t.Error("old input counted as active")
	}
	if userIsActive(0, false) {
		t.Error("unknown idle counted as active")
	}
	if !strings.Contains(userActivityScript, `new MouseEvent("mousemove")`) {
		t.Error("activity script does not send mousemove")
	}
}
