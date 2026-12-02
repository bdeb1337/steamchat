package autostart

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestAppBundlePath(t *testing.T) {
	cases := map[string]string{
		"/Applications/steamchat.app/Contents/MacOS/steamchat": "/Applications/steamchat.app",
		"/x/bin/steamchat":                      "",
		"/x/Contents/MacOS/steamchat":           "",
		"/x/y.app/Contents/Resources/steamchat": "",
	}
	for exe, want := range cases {
		if got := appBundlePath(exe); got != want {
			t.Errorf("appBundlePath(%q) = %q, want %q", exe, got, want)
		}
	}
}

func TestLaunchAgentArgs(t *testing.T) {
	got := launchAgentArgs("/A/S.app/Contents/MacOS/s")
	if strings.Join(got, "|") != "/usr/bin/open|-a|/A/S.app" {
		t.Fatalf("bundle args = %q", got)
	}
	if got := launchAgentArgs("/bin/s"); len(got) != 1 || got[0] != "/bin/s" {
		t.Fatalf("bare args = %q", got)
	}
}

func TestLaunchAgentPlistIsValidXML(t *testing.T) {
	plist := launchAgentPlist("com.example.app", []string{"/usr/bin/open", "-a", "/Apps/A & <B>.app"})
	dec := xml.NewDecoder(strings.NewReader(plist))
	dec.Strict = true
	var strs []string
	for {
		tok, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("invalid XML: %v\n%s", err, plist)
		}
		if cd, ok := tok.(xml.CharData); ok {
			if s := strings.TrimSpace(string(cd)); s != "" {
				strs = append(strs, s)
			}
		}
	}
	joined := strings.Join(strs, "|")
	for _, want := range []string{"com.example.app", "/Apps/A & <B>.app", "RunAtLoad", "Aqua"} {
		if !strings.Contains(joined, want) {
			t.Errorf("plist text missing %q: %s", want, joined)
		}
	}
	if !strings.Contains(plist, "<true/>") {
		t.Error("RunAtLoad is not true")
	}
}

func TestAutostartDesktopEntry(t *testing.T) {
	entry := autostartDesktopEntry(`/opt/Steam "Chat"/50%/$x\bin`)
	want := `Exec="/opt/Steam \\"Chat\\"/50%%/\\$x\\\bin"`
	if !strings.Contains(entry, want+"\n") {
		t.Fatalf("Exec line wrong, want %s in:\n%s", want, entry)
	}
	for _, line := range []string{"[Desktop Entry]", "Type=Application", "Name=steamchat"} {
		if !strings.Contains(entry, line) {
			t.Errorf("entry missing %q", line)
		}
	}
}

func TestWindowsRunValue(t *testing.T) {
	if got := windowsRunValue(`C:\Program Files\S\s.exe`); got != `"C:\Program Files\S\s.exe"` {
		t.Fatalf("run value = %s", got)
	}
}
