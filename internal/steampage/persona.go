package steampage

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Steam persona states (ISteamFriends EPersonaState).
const (
	PersonaOffline   = 0
	PersonaOnline    = 1
	PersonaBusy      = 2
	PersonaAway      = 3
	PersonaSnooze    = 4
	PersonaTrade     = 5
	PersonaPlay      = 6
	PersonaInvisible = 7
)

// personaMessagePrefix starts the chat page's persona report.
const personaMessagePrefix = "steamchat:persona:"

// Persona is what the chat page reports about the signed-in user.
type Persona struct {
	State     int    `json:"state"`
	Unread    int    `json:"unread"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
}

// parsePersona validates a persona report. Steam's page is not trusted to
// stay well-formed, so sizes and ranges are bounded.
func parsePersona(message string) (Persona, bool) {
	payload, ok := strings.CutPrefix(message, personaMessagePrefix)
	if !ok || len(payload) > 1024 {
		return Persona{}, false
	}
	var p Persona
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil || dec.More() {
		return Persona{}, false
	}
	if p.State < PersonaOffline || p.State > PersonaInvisible || p.Unread < 0 || p.Unread > 100000 {
		return Persona{}, false
	}
	p.Name = strings.TrimSpace(p.Name)
	if utf8.RuneCountInString(p.Name) > 64 {
		p.Name = string([]rune(p.Name)[:64])
	}
	return p, true
}

// PersonaLabel names a persona state for menus and the settings page.
func PersonaLabel(state int) string {
	switch state {
	case PersonaOffline:
		return "Offline"
	case PersonaBusy:
		return "Busy"
	case PersonaAway:
		return "Away"
	case PersonaSnooze:
		return "Snooze"
	case PersonaTrade:
		return "Looking to trade"
	case PersonaPlay:
		return "Looking to play"
	case PersonaInvisible:
		return "Invisible"
	default:
		return "Online"
	}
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

// SetPersonaScript asks Steam's friends UI to change the user's state.
func SetPersonaScript(state int) string {
	return `(function () {
  try { window.g_FriendsUIApp.FriendStore.SetUserPersonaState(` + strconv.Itoa(state) + `); }
  catch (e) { console.error("steamchat: set persona state", e); }
})();`
}

// aliveMessage is the chat page's 20 s heartbeat.
const aliveMessage = "steamchat:alive"
