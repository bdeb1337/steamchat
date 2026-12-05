package steampage

import (
	"encoding/json"
	"strings"
)

const notifyMessagePrefix = "steamchat:notify:"

const (
	maxNotificationTitleRunes = 120
	maxNotificationBodyRunes  = 300
)

type Notification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// SteamSound is true when the page already played Steam's sound.
	SteamSound bool `json:"steamSound"`
	// Silent is true when the native notification must not play a sound:
	// Steam's sound already played, or it is a friend state change.
	Silent bool `json:"silent"`
}

// parseNotificationPayload decodes and normalises a page notification payload.
// A non-JSON payload or an empty title is rejected. Titles and bodies are
// trimmed and capped by rune count.
func parseNotificationPayload(raw string) (Notification, bool) {
	var payload Notification
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return Notification{}, false
	}
	payload.Title = strings.TrimSpace(payload.Title)
	if payload.Title == "" {
		return Notification{}, false
	}
	payload.Body = strings.TrimSpace(payload.Body)
	payload.Title = capRunes(payload.Title, maxNotificationTitleRunes)
	payload.Body = capRunes(payload.Body, maxNotificationBodyRunes)
	return payload, true
}

func capRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
