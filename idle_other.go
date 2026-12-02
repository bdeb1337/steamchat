//go:build !darwin && !windows

package main

import "time"

// systemIdle is unknown here, so Steam's own page idle tracking applies.
func systemIdle() (time.Duration, bool) { return 0, false }
