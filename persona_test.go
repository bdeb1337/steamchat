package main

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"
)

func TestParsePersona(t *testing.T) {
	good, ok := parsePersona(`steamchat:persona:{"state":7,"unread":3,"name":"  bdeb  ","connected":true}`)
	if !ok || good != (personaState{State: 7, Unread: 3, Name: "bdeb", Connected: true}) {
		t.Fatalf("good = %+v, %v", good, ok)
	}
	long, ok := parsePersona(`steamchat:persona:{"state":1,"unread":0,"name":"` + strings.Repeat("é", 80) + `","connected":true}`)
	if !ok || len([]rune(long.Name)) != 64 {
		t.Fatalf("long name = %d runes, %v", len([]rune(long.Name)), ok)
	}
	for _, bad := range []string{
		`steamchat:persona:`,
		`steamchat:persona:{"state":8,"unread":0,"name":"","connected":true}`,
		`steamchat:persona:{"state":-1,"unread":0,"name":"","connected":true}`,
		`steamchat:persona:{"state":1,"unread":-2,"name":"","connected":true}`,
		`steamchat:persona:{"state":1,"unread":0,"name":"","connected":true,"x":1}`,
		`steamchat:persona:[1]`,
		`steamchat:persona:{"state":1,"unread":0,"name":"` + strings.Repeat("a", 1100) + `","connected":true}`,
		`steamchat:other:{}`,
	} {
		if _, ok := parsePersona(bad); ok {
			t.Errorf("parsePersona(%.60q) accepted", bad)
		}
	}
}

func TestTrayIconName(t *testing.T) {
	cases := []struct {
		p      personaState
		known  bool
		darwin bool
		want   string
	}{
		{personaState{}, false, true, "online-mac.png"},
		{personaState{State: personaInvisible, Unread: 2}, false, false, "online-common.png"},
		{personaState{State: personaOnline}, true, true, "online-mac.png"},
		{personaState{State: personaAway, Unread: 1}, true, true, "online-unread-mac.png"},
		{personaState{State: personaInvisible}, true, false, "invisible-common.png"},
		{personaState{State: personaInvisible, Unread: 5}, true, true, "invisible-unread-mac.png"},
	}
	for _, c := range cases {
		got := trayIconName(c.p, c.known, c.darwin)
		if got != c.want {
			t.Errorf("trayIconName(%+v, %v, %v) = %s, want %s", c.p, c.known, c.darwin, got, c.want)
		}
		if _, err := trayIcons.ReadFile("trayicons/" + got); err != nil {
			t.Errorf("icon %s not embedded: %v", got, err)
		}
	}
}

func TestTrayTooltipAndLabels(t *testing.T) {
	if got := trayTooltip(personaState{Name: "bdeb"}, true); got != "bdeb - steamchat" {
		t.Errorf("tooltip = %q", got)
	}
	if got := trayTooltip(personaState{}, true); got != "steamchat" {
		t.Errorf("empty-name tooltip = %q", got)
	}
	if personaLabel(personaInvisible) != "Invisible" || personaLabel(personaAway) != "Away" || personaLabel(personaOnline) != "Online" {
		t.Error("persona labels wrong")
	}
}

func TestPersonaScripts(t *testing.T) {
	script := personaScript()
	for _, f := range []string{
		personaMessagePrefix, "g_FriendsUIApp", "GetUnreadFriendMessageCount", "m_eUserPersonaState",
		"persona_name", "m_bConnected", "steamchat:alive", "json === last", "window.top !== window", "__steamchatPersonaInstalled",
	} {
		if !strings.Contains(script, f) {
			t.Errorf("persona script missing %q", f)
		}
	}
	if !strings.Contains(setPersonaScript(personaAway), "SetUserPersonaState(3)") {
		t.Error("set persona script wrong")
	}
}

func TestPadTrayIcon(t *testing.T) {
	data, err := trayIcons.ReadFile("trayicons/online-mac.png")
	if err != nil {
		t.Fatal(err)
	}
	padded, err := padTrayIcon(data, macTrayCanvas)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(padded))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != macTrayCanvas || b.Dy() != macTrayCanvas {
		t.Fatalf("padded size = %v", b)
	}
	// The 6 px border is transparent; the centre carries the glyph.
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Error("corner not transparent")
	}
	orig, _ := png.Decode(bytes.NewReader(data))
	if got, want := opaquePixels(img), opaquePixels(orig); got != want || want == 0 {
		t.Errorf("opaque pixels = %d, want %d", got, want)
	}
	big, _ := trayIcons.ReadFile("trayicons/online-common.png")
	if same, _ := padTrayIcon(big, macTrayCanvas); !bytes.Equal(same, big) {
		t.Error("64 px icon was changed")
	}
}

func opaquePixels(img image.Image) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				n++
			}
		}
	}
	return n
}

func TestDockBadgeLabel(t *testing.T) {
	for unread, want := range map[int]string{-1: "", 0: "", 1: "1", 42: "42", 99: "99", 100: "99+", 5000: "99+"} {
		if got := dockBadgeLabel(unread); got != want {
			t.Errorf("dockBadgeLabel(%d) = %q, want %q", unread, got, want)
		}
	}
}

func TestHeartbeatGap(t *testing.T) {
	now := time.Unix(1000, 0)
	if _, stalled := heartbeatGap(time.Time{}, now, time.Minute); stalled {
		t.Error("first heartbeat reported a stall")
	}
	if _, stalled := heartbeatGap(now.Add(-25*time.Second), now, time.Minute); stalled {
		t.Error("normal gap reported a stall")
	}
	if gap, stalled := heartbeatGap(now.Add(-5*time.Minute), now, time.Minute); !stalled || gap != 5*time.Minute {
		t.Errorf("5 min gap = %v, %v", gap, stalled)
	}
}
