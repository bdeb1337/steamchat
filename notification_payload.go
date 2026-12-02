package main

import (
	"encoding/json"
	"strings"
)

const notifyMessagePrefix = "steamchat:notify:"

const (
	maxNotificationTitleRunes = 120
	maxNotificationBodyRunes  = 300
)

type notificationPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// SteamSound is true when the page already played Steam's sound, so
	// the native notification must be silent.
	SteamSound bool `json:"steamSound"`
}

// parseNotificationPayload decodes and normalises a page notification payload.
// A non-JSON payload or an empty title is rejected. Titles and bodies are
// trimmed and capped by rune count.
func parseNotificationPayload(raw string) (notificationPayload, bool) {
	var payload notificationPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return notificationPayload{}, false
	}
	payload.Title = strings.TrimSpace(payload.Title)
	if payload.Title == "" {
		return notificationPayload{}, false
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
