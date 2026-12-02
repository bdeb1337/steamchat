//go:build !darwin || purego

package platform

import "unsafe"

// KeepHiddenPageScheduled is a no-op outside the macOS cgo build.
func KeepHiddenPageScheduled(unsafe.Pointer) {}

// InstallKeepAwakeHook is a no-op outside the macOS cgo build.
func InstallKeepAwakeHook() {}
