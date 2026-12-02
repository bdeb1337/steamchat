package steampage

import (
	"strings"
	"testing"
)

func TestPageReadyScript(t *testing.T) {
	script := pageReadyScript()
	for _, fragment := range []string{
		pageReadyMessagePrefix,
		"friendslist-container",
		"childElementCount",
		"window.top !== window",
		"__steamchatReadyInstalled",
		`__steamchatPost("wails:runtime:ready")`,
		"/^\\/login(\\/|$)/",
		"/^\\/chat(\\/|$)/",
	} {
		if !strings.Contains(script, fragment) {
			t.Errorf("page ready script missing %q", fragment)
		}
	}
}

func TestParsePageReady(t *testing.T) {
	cases := []struct {
		message string
		state   string
		ok      bool
	}{
		{"steamchat:page-ready:chat", "chat", true},
		{"steamchat:page-ready:login", "login", true},
		{"steamchat:page-ready:other", "other", true},
		{"steamchat:page-ready:", "", false},
		{"steamchat:page-ready:evil", "", false},
		{"steamchat:bridge-ready", "", false},
	}
	for _, c := range cases {
		state, ok := parsePageReady(c.message)
		if state != c.state || ok != c.ok {
			t.Errorf("parsePageReady(%q) = %q, %v; want %q, %v", c.message, state, ok, c.state, c.ok)
		}
	}
}
