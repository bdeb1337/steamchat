package app

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// settingsWindow creates the settings window on first use. Closing it
// destroys the window and clears the pointer, so the Dock cannot bring it
// back.
type settingsWindow struct {
	mu     sync.Mutex
	window *application.WebviewWindow
}

func (a *App) showSettings() {
	h := &a.settings
	h.mu.Lock()
	window := h.window
	if window == nil {
		window = a.wails.Window.NewWithOptions(application.WebviewWindowOptions{
			Name:             "settings",
			Title:            "steamchat settings",
			URL:              "/settings",
			Width:            460,
			Height:           640,
			MinWidth:         380,
			MinHeight:        420,
			BackgroundColour: application.NewRGB(0x1b, 0x1d, 0x22),
			Mac: application.MacWindow{
				Appearance: application.NSAppearanceNameDarkAqua,
			},
		})
		window.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
			if a.quitting.Load() {
				return
			}
			h.mu.Lock()
			if h.window == window {
				h.window = nil
			}
			h.mu.Unlock()
			a.syncDockIcon()
			// Do not cancel: the default listener destroys this window.
		})
		h.window = window
	}
	h.mu.Unlock()
	window.Show().Focus()
	a.syncDockIcon()
}

// visible reports whether the settings window exists and is shown.
func (h *settingsWindow) visible() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.window != nil && h.window.IsVisible()
}
