package main

import (
	"net/url"
	"strings"
)

const linkOpenMessagePrefix = "steamchat:open:"

const (
	linkActionExternal = "external"
	linkActionInApp    = "inapp"
	linkActionDrop     = "drop"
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

// classifyLink decides what to do with a link or popup URL.
func classifyLink(rawURL string) (action, dest string) {
	if unwrapped, ok := extractLinkFilterURL(rawURL); ok {
		return linkActionExternal, unwrapped
	}
	if isSteamDomain(rawURL) {
		return linkActionInApp, rawURL
	}
	if isAllowedExternalURL(rawURL) {
		return linkActionExternal, rawURL
	}
	return linkActionDrop, ""
}
