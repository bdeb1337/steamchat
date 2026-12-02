//go:build !darwin || purego

package main

import "unsafe"

// keepHiddenPageScheduled is a no-op outside the macOS cgo build.
func keepHiddenPageScheduled(unsafe.Pointer) {}

// installWebViewKeepAwakeHook is a no-op outside the macOS cgo build.
func installWebViewKeepAwakeHook() {}
