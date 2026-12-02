// Package platform holds the native hooks that keep Steam's chat page alive
// in a hidden window, read the computer's idle time, and clear web data.
// Most are macOS cgo; the other platforms get no-op stubs, and the purego
// build tag selects the stubs on macOS too.
package platform
