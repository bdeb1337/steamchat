package platform

import "time"

// ActivityInterval is how often the app checks for input, and how recent the
// last input must be for the user to count as active.
const ActivityInterval = time.Minute

// UserActive reports whether the computer had keyboard or mouse input within
// ActivityInterval. It is false where the idle time is unknown (Linux).
func UserActive() bool {
	return userIsActive(SystemIdle())
}

func userIsActive(idle time.Duration, ok bool) bool {
	return ok && idle < ActivityInterval
}
