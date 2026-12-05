//go:build windows

package platform

import "github.com/wailsapp/wails/v3/pkg/w32"

// TrayIconSize is the pixel size Windows draws tray icons at (16 at 100%
// scaling, 20 at 125%, 24 at 150%).
func TrayIconSize() int {
	return w32.GetSystemMetrics(w32.SM_CXSMICON)
}
