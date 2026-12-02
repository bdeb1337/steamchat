package main

import "testing"

func TestSteamChatURL(t *testing.T) {
	const want = "https://steamcommunity.com/chat"
	if steamChatURL != want {
		t.Fatalf("steamChatURL = %q, want %q", steamChatURL, want)
	}
}
