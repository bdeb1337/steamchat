package settings

import (
	"errors"
	"github.com/bdeb1337/steamchat/internal/chatload"
	"github.com/bdeb1337/steamchat/internal/config"
	"github.com/bdeb1337/steamchat/internal/steampage"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type settingsHarness struct {
	t        *testing.T
	deps     *Deps
	handler  http.Handler
	next     bool
	applied  map[string]bool
	reloads  int
	shows    int
	status   chatload.Status
	clock    time.Time
	confPath string
	applyErr error
}

func newSettingsHarness(t *testing.T, platform string) *settingsHarness {
	t.Helper()
	h := &settingsHarness{t: t, applied: map[string]bool{}, clock: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	h.confPath = filepath.Join(t.TempDir(), "steamchat.conf")
	cfg, err := config.Load(h.confPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	h.status = chatload.Status{Phase: chatload.PhaseChat, Since: h.clock}
	h.deps = &Deps{
		Config:   cfg,
		Platform: platform,
		Version:  "9.9.9",
		Status:   func() chatload.Status { return h.status },
		OnPref: func(k string, v bool) error {
			if h.applyErr != nil {
				return h.applyErr
			}
			h.applied[k] = v
			return nil
		},
		ReloadChat: func() { h.reloads++ },
		ShowChat:   func() { h.shows++ },
		Now:        func() time.Time { return h.clock },
	}
	h.handler = Middleware(h.deps)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.next = true
		w.WriteHeader(http.StatusTeapot)
	}))
	return h
}

func (h *settingsHarness) do(method, path string, form url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	rec := httptest.NewRecorder()
	h.next = false
	h.handler.ServeHTTP(rec, req)
	return rec
}

func TestSettingsPageRendersPrefsAndStatus(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	for _, path := range []string{"/settings", "/settings/"} {
		rec := h.do(http.MethodGet, path, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", path, rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`data-theme="steam"`,
			`/settings/static/htmx.min.js`,
			`/settings/static/settings.css`,
			`hx-post="/settings/pref/launch_on_startup"`,
			`hx-post="/settings/pref/start_minimized"`,
			`hx-post="/settings/pref/minimize_to_tray"`,
			`hx-post="/settings/pref/minimize_on_close"`,
			`hx-post="/settings/pref/hide_dock_icon"`,
			`hx-get="/settings/status"`,
			"Connected",
			h.confPath,
			"9.9.9",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s missing %q", path, want)
			}
		}
		if strings.Contains(body, "unpkg.com") {
			t.Errorf("GET %s still loads from a CDN", path)
		}
	}
}

func TestSettingsPageHidesDarwinOnlyPrefs(t *testing.T) {
	h := newSettingsHarness(t, "linux")
	body := h.do(http.MethodGet, "/settings", nil).Body.String()
	if strings.Contains(body, "hide_dock_icon") {
		t.Fatal("linux settings page shows the Dock preference")
	}
	if rec := h.do(http.MethodPost, "/settings/pref/hide_dock_icon", url.Values{"value": {"on"}}); rec.Code != http.StatusNotFound {
		t.Fatalf("POST darwin-only pref on linux = %d, want 404", rec.Code)
	}
}

func TestSettingsPrefSavesAndApplies(t *testing.T) {
	h := newSettingsHarness(t, "darwin")

	rec := h.do(http.MethodPost, "/settings/pref/start_minimized", url.Values{"value": {"on"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST on = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `id="pref-start_minimized"`) || !strings.Contains(rec.Body.String(), "checked") {
		t.Fatalf("fragment not a checked row:\n%s", rec.Body.String())
	}
	if h.deps.Config.Get("start_minimized") != true || h.applied["start_minimized"] != true {
		t.Fatal("start_minimized not saved and applied as true")
	}
	data, err := os.ReadFile(h.confPath)
	if err != nil || !strings.Contains(string(data), "start_minimized: true") {
		t.Fatalf("config file not updated: %v\n%s", err, data)
	}

	// An unchecked checkbox sends no value.
	rec = h.do(http.MethodPost, "/settings/pref/start_minimized", url.Values{})
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "checked") {
		t.Fatalf("POST off = %d:\n%s", rec.Code, rec.Body.String())
	}
	if h.deps.Config.Get("start_minimized") != false || h.applied["start_minimized"] != false {
		t.Fatal("start_minimized not saved and applied as false")
	}
}

func TestSettingsPrefRejectsUnknownKeys(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	for _, key := range []string{"link_os_do_not_disturb", "nope", "../x"} {
		if rec := h.do(http.MethodPost, "/settings/pref/"+key, url.Values{"value": {"on"}}); rec.Code != http.StatusNotFound {
			t.Errorf("POST %s = %d, want 404", key, rec.Code)
		}
	}
	if len(h.applied) != 0 {
		t.Fatalf("unknown keys applied: %v", h.applied)
	}
}

func TestSettingsPrefSaveFailureShowsRealValue(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	// Replace the config file with a directory so atomic save fails even as root.
	if err := os.Remove(h.confPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(h.confPath, 0o700); err != nil {
		t.Fatal(err)
	}

	rec := h.do(http.MethodPost, "/settings/pref/start_minimized", url.Values{"value": {"on"}})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("POST = %d, want 500", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Could not save") || strings.Contains(body, "checked") {
		t.Fatalf("error fragment wrong:\n%s", body)
	}
	if _, ok := h.applied["start_minimized"]; ok {
		t.Fatal("failed save was applied")
	}
}

func TestSettingsStatusFragments(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	cases := []struct {
		status chatload.Status
		want   []string
	}{
		{chatload.Status{Phase: chatload.PhaseChat, Since: h.clock}, []string{"Connected", "badge-success", "since 10:00", "Reload chat"}},
		{chatload.Status{Phase: chatload.PhaseLoading, Since: h.clock}, []string{"Loading", "loading-spinner"}},
		{chatload.Status{Phase: chatload.PhaseRetrying, Attempt: 2, Since: h.clock.Add(-10 * time.Second)}, []string{"Retrying (attempt 2)", "the next starts in 50s"}},
		{chatload.Status{Phase: chatload.PhaseLogin, Since: h.clock}, []string{"Sign in required"}},
		{chatload.Status{Phase: chatload.PhaseOther, Since: h.clock}, []string{"Browsing", "Return to chat"}},
	}
	for _, c := range cases {
		h.status = c.status
		rec := h.do(http.MethodGet, "/settings/status", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET status = %d", rec.Code)
		}
		for _, want := range c.want {
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("%s status missing %q:\n%s", c.status.Phase, want, rec.Body.String())
			}
		}
	}
}

func TestSettingsChatActions(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	if rec := h.do(http.MethodPost, "/settings/chat/reload", nil); rec.Code != http.StatusOK || h.reloads != 1 {
		t.Fatalf("reload = %d, reloads %d", rec.Code, h.reloads)
	}
	if rec := h.do(http.MethodPost, "/settings/chat/show", nil); rec.Code != http.StatusNoContent || h.shows != 1 {
		t.Fatalf("show = %d, shows %d", rec.Code, h.shows)
	}
	if rec := h.do(http.MethodGet, "/settings/chat/reload", nil); !h.next || rec.Code != http.StatusTeapot {
		t.Fatal("GET reload was handled instead of passed on")
	}
}

func TestSettingsStaticAssets(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	for path, want := range map[string]string{
		"/settings/static/htmx.min.js":  `version:"2.0.11"`,
		"/settings/static/settings.css": "tailwindcss v4",
	} {
		rec := h.do(http.MethodGet, path, nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET %s = %d, missing %q", path, rec.Code, want)
		}
	}
	if rec := h.do(http.MethodGet, "/settings/static/nope.js", nil); rec.Code != http.StatusNotFound {
		t.Errorf("missing asset = %d, want 404", rec.Code)
	}
}

func TestSettingsOtherPathsReachNext(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	h.do(http.MethodGet, "/", nil)
	if !h.next {
		t.Fatal("GET / did not reach the next handler")
	}
}

func TestSettingsPrefApplyFailureReverts(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	h.applyErr = errors.New("no LaunchAgents")
	rec := h.do(http.MethodPost, "/settings/pref/launch_on_startup", url.Values{"value": {"on"}})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("POST = %d, want 500", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Could not apply: no LaunchAgents") || strings.Contains(body, "checked") {
		t.Fatalf("error fragment wrong:\n%s", body)
	}
	if got := h.deps.Config.Get("launch_on_startup"); got != false {
		t.Fatalf("launch_on_startup = %v after failed apply, want false", got)
	}
}

func TestSettingsStatusShowsPersona(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	p := steampage.Persona{State: steampage.PersonaAway, Unread: 2, Name: "bdeb", Connected: true}
	h.deps.Persona = func() (steampage.Persona, bool) { return p, true }
	body := h.do(http.MethodGet, "/settings/status", nil).Body.String()
	for _, want := range []string{"bdeb · Away · 2 unread messages", "bg-info/50", "Connected"} {
		if !strings.Contains(body, want) {
			t.Errorf("status missing %q:\n%s", want, body)
		}
	}
	p.Connected = false
	body = h.do(http.MethodGet, "/settings/status", nil).Body.String()
	if !strings.Contains(body, "Reconnecting") || !strings.Contains(body, "badge-warning") {
		t.Errorf("disconnected status wrong:\n%s", body)
	}
}

func TestPersonaLine(t *testing.T) {
	cases := map[steampage.Persona]string{
		{State: steampage.PersonaOnline, Name: "a"}:             "a · Online",
		{State: steampage.PersonaInvisible, Unread: 1}:          "Invisible · 1 unread message",
		{State: steampage.PersonaOnline, Name: "a", Unread: 12}: "a · Online · 12 unread messages",
	}
	for p, want := range cases {
		if got := personaLine(p); got != want {
			t.Errorf("personaLine(%+v) = %q, want %q", p, got, want)
		}
	}
}

func TestSettingsSignOut(t *testing.T) {
	h := newSettingsHarness(t, "darwin")
	if body := h.do(http.MethodGet, "/settings", nil).Body.String(); strings.Contains(body, `id="account"`) {
		t.Fatal("account panel shown without a sign-out hook")
	}
	if rec := h.do(http.MethodPost, "/settings/account/signout", nil); !h.next {
		t.Fatalf("sign out handled without a hook: %d", rec.Code)
	}

	calls := 0
	var signOutErr error
	h.deps.SignOut = func() error { calls++; return signOutErr }
	if body := h.do(http.MethodGet, "/settings", nil).Body.String(); !strings.Contains(body, `hx-post="/settings/account/signout"`) {
		t.Fatal("account panel missing")
	}
	if rec := h.do(http.MethodPost, "/settings/account/signout", nil); rec.Code != http.StatusOK || calls != 1 {
		t.Fatalf("sign out = %d, calls %d", rec.Code, calls)
	}
	signOutErr = errors.New("boom")
	rec := h.do(http.MethodPost, "/settings/account/signout", nil)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Could not sign out: boom") {
		t.Fatalf("failed sign out = %d %q", rec.Code, rec.Body.String())
	}
	if rec := h.do(http.MethodGet, "/settings/account/signout", nil); !h.next || rec.Code != http.StatusTeapot {
		t.Fatal("GET sign out was handled instead of passed on")
	}
}
