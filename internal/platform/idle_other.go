//go:build !darwin && !windows

package platform

import "time"

// SystemIdle is unknown here, so Steam's own page idle tracking applies.
func SystemIdle() (time.Duration, bool) { return 0, false }
