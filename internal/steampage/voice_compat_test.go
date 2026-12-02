package steampage

import (
	"strings"
	"testing"
)

func TestVoiceCompatScript(t *testing.T) {
	script := voiceCompatScript()
	for _, f := range []string{
		chromeUserAgent, `Navigator.prototype, "userAgent"`, "onaddstream", "onremovestream",
		`addEventListener("track"`, "new MediaStream([ev.track])", "removetrack", "setSinkId",
		"iceconnectionstatechange", "getUserMedia", "navigator.getUserMedia = function (constraints, ok, fail)",
		"googEchoCancellation", "googNoiseSupression", "googAutoGainControl", "sourceId", "(VoiceChat)", "(WebRTC)", `"audio/mp4"`, "microphone unlocked for device list", voiceMessagePrefix, "__steamchatVoiceInstalled",
	} {
		if !strings.Contains(script, f) {
			t.Errorf("voice script missing %q", f)
		}
	}
	if !strings.Contains(chromeUserAgent, "Chrome/") || strings.Contains(chromeUserAgent, "Electron") {
		t.Error("user agent would not pass Steam's Chrome check")
	}
}

func TestParseVoiceDiag(t *testing.T) {
	if got, ok := parseVoiceDiag("steamchat:voice:ice connected"); !ok || got != "ice connected" {
		t.Fatalf("got %q, %v", got, ok)
	}
	if got, _ := parseVoiceDiag("steamchat:voice:a\nb\x1b"); got != "a b " {
		t.Fatalf("control characters not replaced: %q", got)
	}
	for _, bad := range []string{"steamchat:voice:", "steamchat:voice:" + strings.Repeat("x", 301), "other"} {
		if _, ok := parseVoiceDiag(bad); ok {
			t.Errorf("accepted %.40q", bad)
		}
	}
}
