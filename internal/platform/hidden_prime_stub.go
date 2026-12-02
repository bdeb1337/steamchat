//go:build !darwin || purego

package platform

import "unsafe"

// PrimeWindow is unsupported outside the macOS cgo build.
func PrimeWindow(unsafe.Pointer) bool { return false }

// UnprimeWindow is a no-op outside the macOS cgo build.
func UnprimeWindow(unsafe.Pointer, bool) {}
