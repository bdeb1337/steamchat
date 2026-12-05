package steampage

import (
	"strings"
	"testing"
)

func TestParseNotificationPayload(t *testing.T) {
	t.Run("missing title is rejected", func(t *testing.T) {
		for _, raw := range []string{
			`{"body":"hello"}`,
			`{"title":"","body":"hello"}`,
			`{"title":"   ","body":"hello"}`,
			`{}`,
			`null`,
		} {
			if _, ok := parseNotificationPayload(raw); ok {
				t.Fatalf("parseNotificationPayload(%q) accepted a payload without a title", raw)
			}
		}
	})

	t.Run("non-json payload is rejected", func(t *testing.T) {
		for _, raw := range []string{"not json", `"a string"`, "[1,2,3]", ""} {
			if _, ok := parseNotificationPayload(raw); ok {
				t.Fatalf("parseNotificationPayload(%q) accepted a non-object payload", raw)
			}
		}
	})

	t.Run("values are trimmed", func(t *testing.T) {
		p, ok := parseNotificationPayload(`{"title":"  hi  ","body":"  there  "}`)
		title, body := p.Title, p.Body
		if !ok {
			t.Fatal("parseNotificationPayload rejected a valid payload")
		}
		if title != "hi" || body != "there" {
			t.Fatalf("got title %q body %q, want %q and %q", title, body, "hi", "there")
		}
	})

	t.Run("overlong title and body are capped by rune", func(t *testing.T) {
		longTitle := strings.Repeat("é", maxNotificationTitleRunes+10)
		longBody := strings.Repeat("ü", maxNotificationBodyRunes+10)

		p, ok := parseNotificationPayload(`{"title":"` + longTitle + `","body":"` + longBody + `"}`)
		title, body := p.Title, p.Body
		if !ok {
			t.Fatal("parseNotificationPayload rejected a valid payload")
		}
		if len([]rune(title)) != maxNotificationTitleRunes {
			t.Fatalf("title has %d runes, want %d", len([]rune(title)), maxNotificationTitleRunes)
		}
		if len([]rune(body)) != maxNotificationBodyRunes {
			t.Fatalf("body has %d runes, want %d", len([]rune(body)), maxNotificationBodyRunes)
		}
		if title != strings.Repeat("é", maxNotificationTitleRunes) {
			t.Fatal("title was not capped at the expected prefix")
		}
		if body != strings.Repeat("ü", maxNotificationBodyRunes) {
			t.Fatal("body was not capped at the expected prefix")
		}
	})
}

func TestNotificationPayloadSteamSound(t *testing.T) {
	p, ok := parseNotificationPayload(`{"title":"a","body":"b","steamSound":true,"silent":true}`)
	if !ok || !p.SteamSound || !p.Silent {
		t.Fatalf("steamSound/silent not parsed: %+v, %v", p, ok)
	}
	p, ok = parseNotificationPayload(`{"title":"a"}`)
	if !ok || p.SteamSound || p.Silent {
		t.Fatalf("steamSound and silent should default to false: %+v", p)
	}
}

func TestNotificationScriptPlaysSteamSound(t *testing.T) {
	script := notificationClickScript()
	for _, f := range []string{steamMessageSoundURL, "__steamchatSteamSound !== true", "steamSound: !!steamSound", "silent: !!silent", "1500",
		"/^(message|groupmsg)_/", "sendNotification(title, body, false, true)"} {
		if !strings.Contains(script, f) {
			t.Errorf("notification script missing %q", f)
		}
	}
	if SteamSoundScript(true) != "window.__steamchatSteamSound = true;" || SteamSoundScript(false) != "window.__steamchatSteamSound = false;" {
		t.Error("SteamSoundScript wrong")
	}
}
