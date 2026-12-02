//go:build darwin

package main

/*
#cgo LDFLAGS: -framework CoreGraphics
#include <CoreGraphics/CoreGraphics.h>

static double secondsSinceInput(void) {
    return CGEventSourceSecondsSinceLastEventType(kCGEventSourceStateCombinedSessionState, kCGAnyInputEventType);
}
*/
import "C"

import "time"

// systemIdle is the time since the last keyboard or mouse input on the Mac.
func systemIdle() (time.Duration, bool) {
	s := float64(C.secondsSinceInput())
	if s < 0 {
		return 0, false
	}
	return time.Duration(s * float64(time.Second)), true
}
