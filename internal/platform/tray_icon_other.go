//go:build !windows

package platform

// TrayIconSize is 0 where the tray scales icons itself.
func TrayIconSize() int { return 0 }
