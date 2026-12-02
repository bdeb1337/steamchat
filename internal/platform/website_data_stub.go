//go:build !darwin || purego

package platform

import "errors"

const CanClearWebsiteData = false

// ClearWebsiteData is only implemented for the macOS cgo build so far.
func ClearWebsiteData() error {
	return errors.New("signing out is not available on this platform yet")
}
