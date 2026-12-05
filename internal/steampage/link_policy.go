package steampage

import (
	"net/url"
	"strings"
)

const linkOpenMessagePrefix = "steamchat:open:"

// LinkAction is what the app does with a link the user clicked.
type LinkAction string

const (
	LinkExternal LinkAction = "external" // open in the system browser
	LinkInApp    LinkAction = "inapp"    // load in the chat window
	LinkDrop     LinkAction = "drop"     // ignore
	LinkSteam    LinkAction = "steam"    // hand to the Steam client
)

// steamHostname returns the normalised hostname for a URL, ignoring one
// trailing dot, or an empty string when the URL is invalid or has no host.
func steamHostname(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	hostname := strings.ToLower(parsed.Hostname())
	if hostname == "" {
		return ""
	}
	return strings.TrimSuffix(hostname, ".")
}

// isSteamDomain reports whether the URL is a Steam Community or Steam Store
// host, or a subdomain of either.
func isSteamDomain(rawURL string) bool {
	hostname := steamHostname(rawURL)
	if hostname == "" {
		return false
	}
	return hostname == "steamcommunity.com" ||
		hostname == "steampowered.com" ||
		strings.HasSuffix(hostname, ".steamcommunity.com") ||
		strings.HasSuffix(hostname, ".steampowered.com")
}

// isAllowedExternalURL reports whether the URL is an absolute http(s) URL.
func isAllowedExternalURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	return (scheme == "http" || scheme == "https") && parsed.Host != ""
}

// extractLinkFilterURL unwraps a safe Steam linkfilter destination. It returns
// false for non-Steam URLs, other paths, missing destinations, and unsafe
// destinations. A double-encoded destination is decoded once more.
func extractLinkFilterURL(rawURL string) (string, bool) {
	if !isSteamDomain(rawURL) {
		return "", false
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", false
	}
	if parsed.Path != "/linkfilter" && parsed.Path != "/linkfilter/" {
		return "", false
	}
	target := parsed.Query().Get("u")
	if target == "" {
		return "", false
	}
	if isAllowedExternalURL(target) {
		return target, true
	}
	decoded, err := url.PathUnescape(target)
	if err == nil && isAllowedExternalURL(decoded) {
		return decoded, true
	}
	return "", false
}

// maxSteamURLLength bounds a steam:// link handed to the OS.
const maxSteamURLLength = 512

// steamClientCommands are the steam:// commands Steam's web chat generates,
// with how many path segments after the command must be decimal IDs and how
// many extra free-form segments may follow. Anything else is dropped: Steam's
// URL protocol can do more than chat needs, and some commands have been used
// to pass launch options to games.
var steamClientCommands = map[string]struct{ ids, extra int }{
	"joinlobby":       {ids: 3},           // appid/lobbyid/steamid
	"joinparty":       {ids: 2},           // appid/beaconid
	"rungame":         {ids: 2, extra: 1}, // appid/steamid[/connect string]
	"run":             {ids: 1},           // appid
	"rungameid":       {ids: 1},           // appid
	"store":           {ids: 1},           // appid, opened as the web store page
	"viewfriendsgame": {ids: 1},           // steamid
	"broadcast":       {ids: 1},           // watch/steamid, opened as the web page
	"remoteplay":      {ids: 1},           // connect/steamid?appid=..., checked below
}

// classifySteamURL accepts a steam:// link for the Steam client. Store and
// broadcast links become their web pages in the chat window, and
// steam://openurl/ and steam://openurl_external/ unwrap to their web link.
func classifySteamURL(rawURL string) (LinkAction, string) {
	if len(rawURL) > maxSteamURLLength || strings.ContainsFunc(rawURL, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return LinkDrop, ""
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(parsed.Scheme, "steam") || parsed.User != nil || parsed.Fragment != "" {
		return LinkDrop, ""
	}
	command := strings.ToLower(parsed.Host)
	rest := strings.TrimPrefix(parsed.EscapedPath(), "/")
	if command == "openurl" || command == "openurl_external" {
		target := strings.TrimPrefix(rawURL[len("steam://")+len(command):], "/")
		if isAllowedExternalURL(target) {
			return classifyLink(target)
		}
		return LinkDrop, ""
	}
	rule, ok := steamClientCommands[command]
	if !ok {
		return LinkDrop, ""
	}
	segments := strings.Split(rest, "/")
	switch command {
	case "broadcast":
		if len(segments) == 0 || segments[0] != "watch" {
			return LinkDrop, ""
		}
		segments = segments[1:]
	case "remoteplay":
		if len(segments) == 0 || segments[0] != "connect" {
			return LinkDrop, ""
		}
		segments = segments[1:]
	default:
		if parsed.RawQuery != "" {
			return LinkDrop, ""
		}
	}
	if len(segments) < rule.ids || len(segments) > rule.ids+rule.extra {
		return LinkDrop, ""
	}
	for _, id := range segments[:rule.ids] {
		if !isDecimalID(id) {
			return LinkDrop, ""
		}
	}
	for _, extra := range segments[rule.ids:] {
		if extra == "" {
			return LinkDrop, ""
		}
	}
	switch command {
	case "store":
		return LinkInApp, "https://store.steampowered.com/app/" + segments[0]
	case "broadcast":
		return LinkInApp, "https://steamcommunity.com/broadcast/watch/" + segments[0]
	}
	return LinkSteam, rawURL
}

func isDecimalID(s string) bool {
	if s == "" || len(s) > 20 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// classifyLink decides what to do with a link or popup URL.
func classifyLink(rawURL string) (action LinkAction, dest string) {
	if len(rawURL) >= len("steam:") && strings.EqualFold(rawURL[:len("steam:")], "steam:") {
		return classifySteamURL(rawURL)
	}
	if unwrapped, ok := extractLinkFilterURL(rawURL); ok {
		return LinkExternal, unwrapped
	}
	if isSteamDomain(rawURL) {
		return LinkInApp, rawURL
	}
	if isAllowedExternalURL(rawURL) {
		return LinkExternal, rawURL
	}
	return LinkDrop, ""
}
