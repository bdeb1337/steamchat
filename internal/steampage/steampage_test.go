package steampage

import (
	"errors"
	"strings"
	"testing"
)

func TestChatURL(t *testing.T) {
	if ChatURL != "https://steamcommunity.com/chat" {
		t.Fatalf("ChatURL = %q", ChatURL)
	}
}

func TestScriptsIncludeEveryBehaviour(t *testing.T) {
	all := Scripts()
	for _, part := range []string{steamChromeScript(), mouseNavBlockScript(), notificationClickScript(),
		linkClickScript(), pageReadyScript(), personaScript(), voiceCompatScript()} {
		if !strings.Contains(all, part) {
			t.Fatalf("Scripts() is missing a script starting %.60q", part)
		}
	}
	if !strings.Contains(UserActivityScript, `new MouseEvent("mousemove")`) {
		t.Error("activity script does not send mousemove")
	}
}

func TestParse(t *testing.T) {
	cases := []struct {
		raw  string
		want Message
	}{
		{"steamchat:bridge-ready", BridgeReady{}},
		{"steamchat:alive", Alive{}},
		{"steamchat:voice:ice connected", VoiceLog{Text: "ice connected"}},
		{"steamchat:page-ready:login", PageReady{State: "login"}},
		{`steamchat:persona:{"state":1,"unread":2,"name":"bdeb","connected":true}`, Persona{State: 1, Unread: 2, Name: "bdeb", Connected: true}},
		{`steamchat:notify:{"title":"hi","body":"there"}`, Notification{Title: "hi", Body: "there"}},
		{"steamchat:open:https://example.com/", OpenLink{URL: "https://example.com/", Action: LinkExternal, Dest: "https://example.com/"}},
		{"steamchat:open:javascript:alert(1)", OpenLink{URL: "javascript:alert(1)", Action: LinkDrop}},
	}
	for _, c := range cases {
		got, err := Parse(c.raw)
		if err != nil || got != c.want {
			t.Errorf("Parse(%q) = %#v, %v; want %#v", c.raw, got, err, c.want)
		}
	}
	for _, bad := range []string{"steamchat:voice:", "steamchat:page-ready:x", "steamchat:persona:{}x", `steamchat:notify:{"title":""}`} {
		if _, err := Parse(bad); !errors.Is(err, ErrMalformed) {
			t.Errorf("Parse(%q) error = %v, want ErrMalformed", bad, err)
		}
	}
	if got, err := Parse("wails:runtime:ready"); got != nil || err != nil {
		t.Errorf("foreign message = %#v, %v", got, err)
	}
}
