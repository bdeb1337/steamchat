// Package steampage is everything steamchat does inside Steam's chat page:
// the scripts injected into it and the messages they post back to the app.
package steampage

import (
	"errors"
	"strings"
)

// ChatURL is the Steam chat page loaded in the chat window.
const ChatURL = "https://steamcommunity.com/chat"

// Scripts returns the chat page behaviours. Each script guards its own
// installer so repeat navigations cannot duplicate listeners.
//
// They belong in the window's JS option rather than ExecJS: Wails v3.1.0
// queues ExecJS until the page posts wails:runtime:ready, and the JS option
// runs natively after every finished navigation.
func Scripts() string {
	return strings.Join([]string{
		steamChromeScript(),
		mouseNavBlockScript(),
		notificationClickScript(),
		linkClickScript(),
		pageReadyScript(),
		personaScript(),
		voiceCompatScript(),
	}, ";\n")
}

// UserActivityScript tells Steam's idle tracker the user is active. Steam
// sets Away after 300 s without mousemove, mousedown, keypress or focus on
// the chat window, which never happen while it is hidden. The Steam client
// uses the computer's idle time instead, so the app forwards that.
const UserActivityScript = `(function () {
  try { window.dispatchEvent(new MouseEvent("mousemove")); } catch (e) {}
})();`

const bridgeReadyMessage = "steamchat:bridge-ready"

// Message is a report the chat page posts to the app.
type Message interface{ message() }

// BridgeReady: the page scripts can post messages.
type BridgeReady struct{}

// Alive is the page's 20 s heartbeat.
type Alive struct{}

// VoiceLog is a voice chat diagnostic line.
type VoiceLog struct{ Text string }

// PageReady: the page knows what it shows: "chat", "login" or "other".
type PageReady struct{ State string }

// OpenLink is a link the user clicked, already classified.
type OpenLink struct {
	URL    string
	Action LinkAction
	Dest   string
}

func (BridgeReady) message()  {}
func (Alive) message()        {}
func (VoiceLog) message()     {}
func (PageReady) message()    {}
func (OpenLink) message()     {}
func (Persona) message()      {}
func (Notification) message() {}

// ErrMalformed reports a message with a known prefix and a bad payload.
var ErrMalformed = errors.New("malformed page message")

// Parse decodes a message from the chat page. It returns nil, nil for
// messages that are not steamchat's. Steam's page is untrusted, so every
// payload is validated and bounded.
func Parse(raw string) (Message, error) {
	switch {
	case raw == bridgeReadyMessage:
		return BridgeReady{}, nil
	case raw == aliveMessage:
		return Alive{}, nil
	case strings.HasPrefix(raw, voiceMessagePrefix):
		if text, ok := parseVoiceDiag(raw); ok {
			return VoiceLog{Text: text}, nil
		}
	case strings.HasPrefix(raw, personaMessagePrefix):
		if p, ok := parsePersona(raw); ok {
			return p, nil
		}
	case strings.HasPrefix(raw, pageReadyMessagePrefix):
		if state, ok := parsePageReady(raw); ok {
			return PageReady{State: state}, nil
		}
	case strings.HasPrefix(raw, linkOpenMessagePrefix):
		url := strings.TrimPrefix(raw, linkOpenMessagePrefix)
		action, dest := classifyLink(url)
		return OpenLink{URL: url, Action: action, Dest: dest}, nil
	case strings.HasPrefix(raw, notifyMessagePrefix):
		if n, ok := parseNotificationPayload(strings.TrimPrefix(raw, notifyMessagePrefix)); ok {
			return n, nil
		}
	default:
		return nil, nil
	}
	return nil, ErrMalformed
}
