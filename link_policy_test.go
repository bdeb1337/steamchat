package main

import "testing"

func TestIsSteamDomain(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{name: "exact community host", url: "https://steamcommunity.com/chat", want: true},
		{name: "exact store host", url: "https://steampowered.com/", want: true},
		{name: "www community subdomain", url: "https://www.steamcommunity.com/chat", want: true},
		{name: "store subdomain", url: "https://store.steampowered.com/app/1", want: true},
		{name: "chat subdomain", url: "https://chat.steamcommunity.com/", want: true},
		{name: "uppercase scheme and host", url: "HTTPS://STEAMCOMMUNITY.COM/chat", want: true},
		{name: "mixed case host", url: "https://SteamCommunity.COM/chat", want: true},
		{name: "community trailing dot", url: "https://steamcommunity.com./chat", want: true},
		{name: "store trailing dot", url: "https://store.steampowered.com./app/1", want: true},
		{name: "lookalike host", url: "https://notsteamcommunity.com/", want: false},
		{name: "suffix attack host", url: "https://steamcommunity.com.evil.com/", want: false},
		{name: "lookalike store host", url: "https://evilsteampowered.com/", want: false},
		{name: "unrelated host", url: "https://example.com/", want: false},
		{name: "steam host in query", url: "https://evil.com/?next=https://steamcommunity.com/chat", want: false},
		{name: "userinfo attack", url: "https://steamcommunity.com@evil.com/", want: false},
		{name: "empty", url: "", want: false},
		{name: "not a url", url: "not a url", want: false},
		{name: "javascript", url: "javascript:alert(1)", want: false},
		{name: "file", url: "file:///etc/passwd", want: false},
		{name: "data", url: "data:text/html,hello", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isSteamDomain(test.url); got != test.want {
				t.Fatalf("isSteamDomain(%q) = %v, want %v", test.url, got, test.want)
			}
		})
	}
}

func TestIsAllowedExternalURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{name: "http", url: "http://example.com/path", want: true},
		{name: "https", url: "https://example.com/path", want: true},
		{name: "uppercase https", url: "HTTPS://EXAMPLE.COM/path", want: true},
		{name: "ftp", url: "ftp://example.com/file", want: false},
		{name: "mailto", url: "mailto:someone@example.com", want: false},
		{name: "javascript", url: "javascript:alert(1)", want: false},
		{name: "file", url: "file:///etc/passwd", want: false},
		{name: "data", url: "data:text/html,hello", want: false},
		{name: "empty", url: "", want: false},
		{name: "not a url", url: "not a url", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isAllowedExternalURL(test.url); got != test.want {
				t.Fatalf("isAllowedExternalURL(%q) = %v, want %v", test.url, got, test.want)
			}
		})
	}
}

func TestExtractLinkFilterURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
		ok   bool
	}{
		{
			name: "encoded destination",
			url:  "https://steamcommunity.com/linkfilter/?u=https%3A%2F%2Fexample.com%2Fpath",
			want: "https://example.com/path",
			ok:   true,
		},
		{
			name: "store host without slash",
			url:  "https://store.steampowered.com/linkfilter?u=https%3A%2F%2Fexample.com%2Fpath",
			want: "https://example.com/path",
			ok:   true,
		},
		{
			name: "unencoded destination",
			url:  "https://steamcommunity.com/linkfilter/?u=https://example.com/path",
			want: "https://example.com/path",
			ok:   true,
		},
		{
			name: "unencoded http destination",
			url:  "https://steamcommunity.com/linkfilter?u=http://example.com/",
			want: "http://example.com/",
			ok:   true,
		},
		{
			name: "double encoded destination",
			url:  "https://steamcommunity.com/linkfilter/?u=https%253A%252F%252Fexample.com",
			want: "https://example.com",
			ok:   true,
		},
		{name: "non-steam linkfilter", url: "https://evil.com/linkfilter?u=https://example.com"},
		{name: "lookalike linkfilter", url: "https://notsteamcommunity.com/linkfilter/?u=https://example.com"},
		{name: "javascript destination", url: "https://steamcommunity.com/linkfilter/?u=javascript%3Aalert(1)"},
		{name: "file destination", url: "https://steamcommunity.com/linkfilter/?u=file%3A%2F%2F%2Fetc%2Fpasswd"},
		{name: "data destination", url: "https://steamcommunity.com/linkfilter/?u=data%3Atext%2Fhtml%2Chi"},
		{name: "ftp destination", url: "https://steamcommunity.com/linkfilter/?u=ftp%3A%2F%2Fexample.com"},
		{name: "not linkfilter", url: "https://steamcommunity.com/chat"},
		{name: "query only", url: "https://steamcommunity.com/chat?u=https://example.com"},
		{name: "linkfiltered path", url: "https://steamcommunity.com/linkfiltered/?u=https%3A%2F%2Fexample.com"},
		{name: "missing destination", url: "https://steamcommunity.com/linkfilter/"},
		{name: "empty destination", url: "https://steamcommunity.com/linkfilter/?u="},
		{name: "empty url", url: ""},
		{name: "not a url", url: "not a url"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := extractLinkFilterURL(test.url)
			if ok != test.ok || got != test.want {
				t.Fatalf("extractLinkFilterURL(%q) = (%q, %v), want (%q, %v)", test.url, got, ok, test.want, test.ok)
			}
		})
	}
}

func TestClassifyLink(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantAction string
		wantDest   string
	}{
		{
			name:       "safe linkfilter",
			url:        "https://steamcommunity.com/linkfilter/?u=https%3A%2F%2Fexample.com%2Fpath",
			wantAction: linkActionExternal,
			wantDest:   "https://example.com/path",
		},
		{
			name:       "steam page",
			url:        "https://steamcommunity.com/chat",
			wantAction: linkActionInApp,
			wantDest:   "https://steamcommunity.com/chat",
		},
		{
			name:       "unsafe linkfilter stays in app",
			url:        "https://steamcommunity.com/linkfilter/?u=javascript%3Aalert(1)",
			wantAction: linkActionInApp,
			wantDest:   "https://steamcommunity.com/linkfilter/?u=javascript%3Aalert(1)",
		},
		{
			name:       "external https",
			url:        "https://example.com/path",
			wantAction: linkActionExternal,
			wantDest:   "https://example.com/path",
		},
		{
			name:       "non-steam linkfilter is external",
			url:        "https://evil.com/linkfilter?u=https://example.com",
			wantAction: linkActionExternal,
			wantDest:   "https://evil.com/linkfilter?u=https://example.com",
		},
		{name: "javascript", url: "javascript:alert(1)", wantAction: linkActionDrop},
		{name: "empty", url: "", wantAction: linkActionDrop},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			action, dest := classifyLink(test.url)
			if action != test.wantAction || dest != test.wantDest {
				t.Fatalf("classifyLink(%q) = (%q, %q), want (%q, %q)", test.url, action, dest, test.wantAction, test.wantDest)
			}
		})
	}
}
