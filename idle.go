package main

import "time"

// activityThreshold is how recent the computer's last input must be for the
// chat page to be told the user is active.
const activityThreshold = time.Minute

// userActivityScript tells Steam's idle tracker the user is active. Steam
// sets Away after 300 s without mousemove, mousedown, keypress or focus on
// the chat window, which never happen while it is hidden; the Steam client
// uses the computer's idle time instead, so the app forwards that.
const userActivityScript = `(function () {
  try { window.dispatchEvent(new MouseEvent("mousemove")); } catch (e) {}
})();`

// userIsActive reports whether the computer had input within threshold. ok
// is false where the system idle time is unknown.
func userIsActive(idle time.Duration, ok bool) bool {
	return ok && idle < activityThreshold
}
