package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Steam persona states (ISteamFriends EPersonaState).
const (
	personaOffline   = 0
	personaOnline    = 1
	personaBusy      = 2
	personaAway      = 3
	personaSnooze    = 4
	personaTrade     = 5
	personaPlay      = 6
	personaInvisible = 7
)

// personaMessagePrefix starts the chat page's persona report.
const personaMessagePrefix = "steamchat:persona:"

// personaState is what the chat page reports about the signed-in user.
type personaState struct {
	State     int    `json:"state"`
	Unread    int    `json:"unread"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
}

// parsePersona validates a persona report. Steam's page is not trusted to
// stay well-formed, so sizes and ranges are bounded.
func parsePersona(message string) (personaState, bool) {
	payload, ok := strings.CutPrefix(message, personaMessagePrefix)
	if !ok || len(payload) > 1024 {
		return personaState{}, false
	}
	var p personaState
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return personaState{}, false
	}
	if p.State < personaOffline || p.State > personaInvisible || p.Unread < 0 || p.Unread > 100000 {
		return personaState{}, false
	}
	p.Name = strings.TrimSpace(p.Name)
	if utf8.RuneCountInString(p.Name) > 64 {
		p.Name = string([]rune(p.Name)[:64])
	}
	return p, true
}

// personaLabel names a persona state for menus and the settings page.
func personaLabel(state int) string {
	switch state {
	case personaOffline:
		return "Offline"
	case personaBusy:
		return "Busy"
	case personaAway:
		return "Away"
	case personaSnooze:
		return "Snooze"
	case personaTrade:
		return "Looking to trade"
	case personaPlay:
		return "Looking to play"
	case personaInvisible:
		return "Invisible"
	default:
		return "Online"
	}
}

// trayIconName picks the tray icon like the Electron app: dimmed while
// invisible, with a star while there are unread friend messages. macOS uses
// the 32 px template images, other systems the 64 px colour ones.
func trayIconName(p personaState, known bool, darwin bool) string {
	name := "online"
	if known && p.State == personaInvisible {
		name = "invisible"
	}
	if known && p.Unread > 0 {
		name += "-unread"
	}
	if darwin {
		return name + "-mac.png"
	}
	return name + "-common.png"
}

// trayTooltip is "<persona> - steamchat" once the name is known.
func trayTooltip(p personaState, known bool) string {
	if known && p.Name != "" {
		return p.Name + " - steamchat"
	}
	return "steamchat"
}

// personaScript reports the signed-in user's state from Steam's friends UI
// every second, posting only when something changed. It reads the same
// g_FriendsUIApp fields as the Electron app.
func personaScript() string {
	return `(function () {
  ` + steamchatBridgeJS + `

  if (window.top !== window || window.__steamchatPersonaInstalled) return;
  window.__steamchatPersonaInstalled = true;

  var last = "";
  function read() {
    var app = window.g_FriendsUIApp;
    if (!app || !app.ChatStore || !app.FriendStore || !app.m_UserStore || !app.m_CMInterface) return null;
    var unread = app.ChatStore.FriendChatStore.GetUnreadFriendMessageCount();
    var cm = app.m_UserStore.m_CMInterface;
    return {
      state: Number(app.FriendStore.m_eUserPersonaState) | 0,
      unread: Number(unread) | 0,
      name: String((cm && cm.persona_name) || ""),
      connected: !!app.m_CMInterface.m_bConnected
    };
  }
  // Heartbeat: lets the app see when WebKit stalls this page's timers.
  setInterval(function () { window.__steamchatPost("` + "steamchat:alive" + `"); }, 20000);

  setInterval(function () {
    var p;
    try { p = read(); } catch (e) { p = null; }
    if (!p) return;
    var json = JSON.stringify(p);
    if (json === last) return;
    last = json;
    window.__steamchatPost("` + personaMessagePrefix + `" + json);
  }, 1000);
})();`
}

// setPersonaScript asks Steam's friends UI to change the user's state.
func setPersonaScript(state int) string {
	return `(function () {
  try { window.g_FriendsUIApp.FriendStore.SetUserPersonaState(` + strconv.Itoa(state) + `); }
  catch (e) { console.error("steamchat: set persona state", e); }
})();`
}

// personaTracker holds the latest persona report.
type personaTracker struct {
	mu    sync.Mutex
	p     personaState
	known bool
}

// Set stores p and reports whether it differs from the previous report.
func (t *personaTracker) Set(p personaState) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	changed := !t.known || t.p != p
	t.p, t.known = p, true
	return changed
}

// Reset forgets the last report, as after signing out.
func (t *personaTracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.p, t.known = personaState{}, false
}

// Get returns the latest report and whether there has been one.
func (t *personaTracker) Get() (personaState, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.p, t.known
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

// aliveMessage is the chat page's 20 s heartbeat.
const aliveMessage = "steamchat:alive"

// heartbeatGap reports a stall when the heartbeat gap exceeds limit.
func heartbeatGap(last, now time.Time, limit time.Duration) (time.Duration, bool) {
	if last.IsZero() {
		return 0, false
	}
	gap := now.Sub(last)
	return gap, gap > limit
}
