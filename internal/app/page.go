package app

import (
	"fmt"
	"log"
	"time"

	"github.com/bdeb1337/steamchat/internal/config"
	"github.com/bdeb1337/steamchat/internal/platform"
	"github.com/bdeb1337/steamchat/internal/steampage"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// handlePageMessage acts on a message from Steam's chat page. It runs on a
// Wails callback, so anything that waits on the main thread goes to its own
// goroutine.
func (a *App) handlePageMessage(raw string) {
	msg, err := steampage.Parse(raw)
	if err != nil {
		log.Printf("steamchat: page message rejected: %.40q", raw)
		return
	}
	switch m := msg.(type) {
	case steampage.BridgeReady:
		log.Printf("steamchat: bridge ready")
	case steampage.Alive:
		a.aliveMu.Lock()
		gap, stalled := heartbeatGap(a.lastAlive, time.Now(), time.Minute)
		a.lastAlive = time.Now()
		a.aliveMu.Unlock()
		if stalled {
			log.Printf("steamchat: page timers stalled for %s (chat hidden=%v)", gap.Round(time.Second), a.chatHidden.Load())
		}
	case steampage.VoiceLog:
		log.Printf("steamchat: voice: %s", m.Text)
	case steampage.Persona:
		if a.persona.Set(m) {
			log.Printf("steamchat: persona %s, %d unread, connected=%v", steampage.PersonaLabel(m.State), m.Unread, m.Connected)
			go a.tray.applyPersona(m)
		}
	case steampage.PageReady:
		log.Printf("steamchat: page ready %s", m.State)
		go a.chat.ExecJS(steampage.SteamSoundScript(a.config.Bool(config.SteamSound)))
		a.status.PageReady(m.State)
		a.watchdog.Ready()
		gen := a.primeGen.Load()
		time.AfterFunc(primeSettle, func() { a.endPrime(gen, false) })
	case steampage.OpenLink:
		log.Printf("steamchat: open %s", m.URL)
		switch m.Action {
		case steampage.LinkExternal:
			if err := a.wails.Browser.OpenURL(m.Dest); err != nil {
				log.Printf("open external link: %v", err)
			}
		case steampage.LinkSteam:
			if err := a.wails.Browser.OpenURL(m.Dest); err != nil {
				log.Printf("open steam link: %v", err)
			}
		case steampage.LinkInApp:
			a.chat.SetURL(m.Dest)
			a.showChat()
		}
	case steampage.Notification:
		a.notify(m)
	}
}

func (a *App) notify(n steampage.Notification) {
	log.Printf("steamchat: notify %s (steam sound %v, silent %v)", n.Title, n.SteamSound, n.Silent)
	options := notifications.NotificationOptions{
		ID:    fmt.Sprintf("steamchat-%d", time.Now().UnixNano()),
		Title: n.Title,
		Body:  n.Body,
	}
	if n.Silent {
		options.Sound = &notifications.NotificationSound{Silent: true}
	}
	if err := a.notifier.SendNotification(options); err != nil {
		log.Printf("send notification: %v", err)
	}
}

// watchHeartbeat logs once when the page heartbeat stops arriving, so a
// frozen hidden page shows in the log even before it resumes.
func (a *App) watchHeartbeat() {
	missing := false
	for range time.Tick(30 * time.Second) {
		a.aliveMu.Lock()
		last := a.lastAlive
		a.aliveMu.Unlock()
		gap, stalled := heartbeatGap(last, time.Now(), 90*time.Second)
		switch {
		case stalled && !missing:
			missing = true
			log.Printf("steamchat: no page heartbeat for %s (chat hidden=%v)", gap.Round(time.Second), a.chatHidden.Load())
		case !stalled && missing:
			missing = false
			log.Printf("steamchat: page heartbeat back")
		}
	}
}

// heartbeatGap reports a stall when the heartbeat gap exceeds limit.
func heartbeatGap(last, now time.Time, limit time.Duration) (time.Duration, bool) {
	if last.IsZero() {
		return 0, false
	}
	gap := now.Sub(last)
	return gap, gap > limit
}

// forwardActivity tells Steam's idle tracker about the computer's activity
// once a minute, so Away follows the user like the Steam client instead of
// the hidden window.
func (a *App) forwardActivity() {
	for range time.Tick(platform.ActivityInterval) {
		if platform.UserActive() {
			a.chat.ExecJS(steampage.UserActivityScript)
		}
	}
}
