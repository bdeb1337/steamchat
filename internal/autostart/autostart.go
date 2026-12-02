// Package autostart starts steamchat at login: a LaunchAgent on macOS, an XDG
// autostart entry on Linux, and a Run registry value on Windows. Set takes the
// app ID, which names the entry on every platform.
package autostart

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// currentExecutable returns the running binary with symlinks resolved.
func currentExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// appBundlePath returns the .app bundle containing exe, or "" when exe is
// not inside a bundle's Contents/MacOS directory.
func appBundlePath(exe string) string {
	macOS := filepath.Dir(exe)
	contents := filepath.Dir(macOS)
	bundle := filepath.Dir(contents)
	if filepath.Base(macOS) == "MacOS" && filepath.Base(contents) == "Contents" && strings.HasSuffix(bundle, ".app") {
		return bundle
	}
	return ""
}

// launchAgentArgs starts a bundled app through LaunchServices so it gets its
// bundle identity; a bare binary is run directly.
func launchAgentArgs(exe string) []string {
	if bundle := appBundlePath(exe); bundle != "" {
		return []string{"/usr/bin/open", "-a", bundle}
	}
	return []string{exe}
}

// launchAgentPlist is a per-user LaunchAgent that runs args once at login.
func launchAgentPlist(label string, args []string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>`)
	b.WriteString(xmlEscape(label))
	b.WriteString(`</string>
	<key>ProgramArguments</key>
	<array>
`)
	for _, arg := range args {
		fmt.Fprintf(&b, "\t\t<string>%s</string>\n", xmlEscape(arg))
	}
	b.WriteString(`	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
</dict>
</plist>
`)
	return b.String()
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(s)
}

// autostartDesktopEntry is an XDG autostart entry that runs exe at login.
func autostartDesktopEntry(exe string) string {
	return "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=steamchat\n" +
		"Comment=Steam chat in a native window\n" +
		"Exec=" + desktopExecQuote(exe) + "\n" +
		"Terminal=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
}

// desktopExecQuote quotes a path for a desktop entry Exec key: double quotes
// around the argument, with ", `, $ and \ backslash-escaped, and % doubled.
func desktopExecQuote(arg string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range arg {
		switch r {
		case '"', '`', '$', '\\':
			b.WriteString(`\\`)
			b.WriteRune(r)
		case '%':
			b.WriteString("%%")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// windowsRunValue is the HKCU Run value data that starts exe at login.
func windowsRunValue(exe string) string {
	return `"` + exe + `"`
}
