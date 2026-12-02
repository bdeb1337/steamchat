package app

import (
	"log"
	"runtime"
	"strconv"

	"github.com/bdeb1337/steamchat/internal/config"
)

// syncDockIcon shows the Dock icon whenever either window is visible and
// hides it only while both are hidden and the preference is on.
func (a *App) syncDockIcon() {
	// macOS IsVisible is the occlusion state and stays true right after
	// orderOut, so the explicit chat-hidden flag is used instead.
	if dockIconHidden(a.config.Bool(config.HideDockIcon), !a.chatHidden.Load(), a.settings.visible()) {
		a.dock.HideAppIcon()
		a.dockShown.Store(false)
		return
	}
	a.dock.ShowAppIcon()
	a.dockShown.Store(true)
	a.syncDockBadge()
}

// dockIconHidden reports whether the Dock icon should go: only when the
// preference is on and neither window is visible.
func dockIconHidden(preference, chatVisible, settingsVisible bool) bool {
	return preference && !chatVisible && !settingsVisible
}

// syncDockBadge shows the unread count on the Dock icon. macOS drops the
// badge while the icon is hidden (and Wails refuses to set it then), so it
// is set again whenever the icon comes back. Wails' setBadge waits on the
// main thread, so it always runs on its own goroutine; callers may be on the
// main thread.
func (a *App) syncDockBadge() {
	go func() {
		a.badgeMu.Lock()
		defer a.badgeMu.Unlock()
		if !a.dockShown.Load() {
			return
		}
		label := ""
		if p, known := a.persona.Get(); known {
			label = dockBadgeLabel(p.Unread)
		}
		var err error
		if label == "" {
			err = a.dock.RemoveBadge()
		} else {
			err = a.dock.SetBadge(label)
		}
		if err != nil && runtime.GOOS == "darwin" {
			log.Printf("steamchat: dock badge: %v", err)
		}
	}()
}

// dockBadgeLabel is the Dock badge for unread friend messages: empty for
// none, the count up to 99, then "99+".
func dockBadgeLabel(unread int) string {
	switch {
	case unread <= 0:
		return ""
	case unread > 99:
		return "99+"
	default:
		return strconv.Itoa(unread)
	}
}
