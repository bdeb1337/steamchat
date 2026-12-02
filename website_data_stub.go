//go:build !darwin || purego

package main

import "errors"

const websiteDataSupported = false

// clearWebsiteData is only implemented for the macOS cgo build so far.
func clearWebsiteData() error {
	return errors.New("signing out is not available on this platform yet")
}
