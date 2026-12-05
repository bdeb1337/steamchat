package app

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/bdeb1337/steamchat/internal/steampage"
)

func TestTrayIconName(t *testing.T) {
	cases := []struct {
		p      steampage.Persona
		known  bool
		darwin bool
		want   string
	}{
		{steampage.Persona{}, false, true, "online-mac.png"},
		{steampage.Persona{State: steampage.PersonaInvisible, Unread: 2}, false, false, "online-common.png"},
		{steampage.Persona{State: steampage.PersonaOnline}, true, true, "online-mac.png"},
		{steampage.Persona{State: steampage.PersonaAway, Unread: 1}, true, true, "online-unread-mac.png"},
		{steampage.Persona{State: steampage.PersonaInvisible}, true, false, "invisible-common.png"},
		{steampage.Persona{State: steampage.PersonaInvisible, Unread: 5}, true, true, "invisible-unread-mac.png"},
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

func TestTrayTooltip(t *testing.T) {
	if got := trayTooltip(steampage.Persona{Name: "bdeb"}, true); got != "bdeb - steamchat" {
		t.Errorf("tooltip = %q", got)
	}
	if got := trayTooltip(steampage.Persona{}, true); got != "steamchat" {
		t.Errorf("empty-name tooltip = %q", got)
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

func TestDockIconHidden(t *testing.T) {
	tests := []struct {
		name            string
		preference      bool
		chatVisible     bool
		settingsVisible bool
		want            bool
	}{
		{name: "true when both hidden", preference: true, want: true},
		{name: "false when chat visible", preference: true, chatVisible: true, want: false},
		{name: "false when settings visible", preference: true, settingsVisible: true, want: false},
		{name: "false when both visible", preference: true, chatVisible: true, settingsVisible: true, want: false},
		{name: "false preference false", preference: false, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := dockIconHidden(test.preference, test.chatVisible, test.settingsVisible)
			if got != test.want {
				t.Fatalf("dockIconHidden(%v, %v, %v) = %v, want %v",
					test.preference, test.chatVisible, test.settingsVisible, got, test.want)
			}
		})
	}
}

func TestScaleTrayIcon(t *testing.T) {
	for _, name := range []string{"online-common.png", "invisible-unread-common.png"} {
		data, err := trayIcons.ReadFile("trayicons/" + name)
		if err != nil {
			t.Fatal(err)
		}
		for _, size := range []int{16, 20, 24, 32} {
			out, err := scaleTrayIcon(data, size)
			if err != nil {
				t.Fatalf("%s at %d: %v", name, size, err)
			}
			img, err := png.Decode(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
				t.Errorf("%s at %d: got %v", name, size, b)
			}
		}
		if out, _ := scaleTrayIcon(data, 64); !bytes.Equal(out, data) {
			t.Errorf("%s: a 64 px icon should be returned unchanged", name)
		}
	}
}
