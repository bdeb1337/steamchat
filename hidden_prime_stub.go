//go:build !darwin || purego

package main

import "unsafe"

// primeHiddenWindow is unsupported outside the macOS cgo build.
func primeHiddenWindow(unsafe.Pointer) bool { return false }

// unprimeHiddenWindow is a no-op outside the macOS cgo build.
func unprimeHiddenWindow(unsafe.Pointer, bool) {}
