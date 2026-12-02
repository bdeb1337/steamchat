// Package settings serves the settings page from the Wails asset server:
// templ markup, htmx, and a Tailwind + daisyUI stylesheet, all embedded.
package settings

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/bdeb1337/steamchat/internal/chatload"
	"github.com/bdeb1337/steamchat/internal/config"
	"github.com/bdeb1337/steamchat/internal/steampage"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed static/htmx.min.js static/settings.css
var settingsStatic embed.FS

// prefSpec is one boolean preference shown on the settings page.
type prefSpec struct {
	Key       string
	Label     string
	Help      string
	Platforms []string // nil means every platform
}

// settingsPrefs lists the page's preferences in display order. Only these keys
// can be written through the settings routes.
var settingsPrefs = []prefSpec{
	{
		Key:   config.LaunchOnStartup,
		Label: "Launch at login",
		Help:  "Start steamchat when you log in to your computer.",
	},
	{
		Key:   config.StartMinimized,
		Label: "Start minimized",
		Help:  "Launch into the tray and load chat in the background.",
	},
	{
		Key:   config.MinimizeToTray,
		Label: "Minimize to tray",
		Help:  "The minimize button sends the window to the tray, out of the Dock or taskbar.",
	},
	{
		Key:   config.MinimizeOnClose,
		Label: "Keep running when closed",
		Help:  "The close button hides the window to the tray. Off, it quits steamchat.",
	},
	{
		Key:   config.SteamSound,
		Label: "Steam notification sound",
		Help:  "Play Steam's message sound with notifications. Off uses the system sound.",
	},
	{
		Key:       config.HideDockIcon,
		Label:     "Hide Dock icon while in tray",
		Help:      "While chat is hidden, steamchat lives in the menu bar alone.",
		Platforms: []string{"darwin"},
	},
}

// Deps connects the settings page to the running app.
type Deps struct {
	Config     *config.Config
	Platform   string // runtime.GOOS
	Version    string
	Status     func() chatload.Status
	Persona    func() (steampage.Persona, bool)
	OnPref     func(key string, value bool) error // applies a saved change; an error reverts it
	ReloadChat func()
	ShowChat   func()
	SignOut    func() error // nil when the platform cannot sign out
	Now        func() time.Time
}

func (d *Deps) prefs() []prefSpec {
	var out []prefSpec
	for _, p := range settingsPrefs {
		if p.Platforms == nil || slices.Contains(p.Platforms, d.Platform) {
			out = append(out, p)
		}
	}
	return out
}

func (d *Deps) pref(key string) (prefSpec, bool) {
	for _, p := range d.prefs() {
		if p.Key == key {
			return p, true
		}
	}
	return prefSpec{}, false
}

func (d *Deps) row(p prefSpec, errText string) prefRowView {
	return prefRowView{
		Key:     p.Key,
		Label:   p.Label,
		Help:    p.Help,
		Checked: d.Config.Bool(p.Key),
		Error:   errText,
	}
}

func (d *Deps) view() settingsView {
	var rows []prefRowView
	for _, p := range d.prefs() {
		rows = append(rows, d.row(p, ""))
	}
	return settingsView{
		Prefs:      rows,
		Status:     d.statusView(),
		ConfigPath: d.Config.Path(),
		Version:    d.Version,
		SignOut:    d.SignOut != nil,
	}
}

func (d *Deps) statusView() statusView {
	s := d.Status()
	since := "since " + s.Since.Format("15:04")
	switch s.Phase {
	case chatload.PhaseChat:
		v := statusView{Badge: "badge-success", Label: "Connected", Detail: "Receiving messages " + since + "."}
		if d.Persona != nil {
			if p, ok := d.Persona(); ok {
				v.Persona = personaLine(p)
				v.PersonaDot = personaDot(p.State)
				if !p.Connected {
					v.Badge, v.Label = "badge-warning", "Reconnecting"
					v.Detail = "Steam lost the chat connection. steamchat reloads chat if it stays down for 15 s."
				}
			}
		}
		return v
	case chatload.PhaseLogin:
		return statusView{Badge: "badge-warning", Label: "Sign in required", Detail: "Open the chat window to sign in to Steam."}
	case chatload.PhaseOther:
		return statusView{Badge: "badge-neutral", Label: "Browsing", Detail: "The chat window shows another Steam page.", OfferReturn: true}
	case chatload.PhaseRetrying:
		next := max(chatload.Timeout(s.Attempt)-d.Now().Sub(s.Since), 0).Round(time.Second)
		return statusView{
			Badge:   "badge-warning",
			Label:   fmt.Sprintf("Retrying (attempt %d)", s.Attempt),
			Detail:  fmt.Sprintf("Steam chat failed to load. Attempt %d is running; the next starts in %s.", s.Attempt, next),
			Loading: true,
		}
	default:
		return statusView{Badge: "badge-info", Label: "Loading", Detail: "Loading Steam chat…", Loading: true}
	}
}

// Middleware serves the settings UI from the Wails asset server.
// Every path it does not own is handed to the next handler.
func Middleware(deps *Deps) application.Middleware {
	static, _ := fs.Sub(settingsStatic, "static")
	staticHandler := http.StripPrefix("/settings/static/", http.FileServerFS(static))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			isGet := r.Method == http.MethodGet || r.Method == http.MethodHead
			switch {
			case isGet && (path == "/settings" || path == "/settings/"):
				writeHTML(w, r, http.StatusOK, settingsPage(deps.view()))
			case isGet && strings.HasPrefix(path, "/settings/static/"):
				w.Header().Set("Cache-Control", "no-cache")
				staticHandler.ServeHTTP(w, r)
			case isGet && path == "/settings/status":
				writeHTML(w, r, http.StatusOK, statusCard(deps.statusView()))
			case r.Method == http.MethodPost && strings.HasPrefix(path, "/settings/pref/"):
				deps.handlePref(w, r, strings.TrimPrefix(path, "/settings/pref/"))
			case r.Method == http.MethodPost && path == "/settings/chat/reload":
				deps.ReloadChat()
				writeHTML(w, r, http.StatusOK, statusCard(deps.statusView()))
			case r.Method == http.MethodPost && path == "/settings/account/signout" && deps.SignOut != nil:
				if err := deps.SignOut(); err != nil {
					log.Printf("sign out: %v", err)
					writeHTML(w, r, http.StatusInternalServerError, accountPanel("Could not sign out: "+err.Error()))
					return
				}
				writeHTML(w, r, http.StatusOK, accountPanel(""))
			case r.Method == http.MethodPost && path == "/settings/chat/show":
				deps.ShowChat()
				w.WriteHeader(http.StatusNoContent)
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}

func (d *Deps) handlePref(w http.ResponseWriter, r *http.Request, key string) {
	p, ok := d.pref(key)
	if !ok {
		http.NotFound(w, r)
		return
	}
	value := r.FormValue("value") == "on"
	if err := d.Config.Set(key, value); err != nil {
		log.Printf("save %s: %v", key, err)
		writeHTML(w, r, http.StatusInternalServerError, prefRow(d.row(p, "Could not save: "+err.Error())))
		return
	}
	if d.OnPref != nil {
		if err := d.OnPref(key, value); err != nil {
			log.Printf("apply %s: %v", key, err)
			if rerr := d.Config.Set(key, !value); rerr != nil {
				log.Printf("revert %s: %v", key, rerr)
			}
			writeHTML(w, r, http.StatusInternalServerError, prefRow(d.row(p, "Could not apply: "+err.Error())))
			return
		}
	}
	writeHTML(w, r, http.StatusOK, prefRow(d.row(p, "")))
}

func writeHTML(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// WebKit may otherwise answer the status poll from its cache.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}

// personaLine is "name · status · n unread" for the chat card.
func personaLine(p steampage.Persona) string {
	parts := []string{}
	if p.Name != "" {
		parts = append(parts, p.Name)
	}
	parts = append(parts, steampage.PersonaLabel(p.State))
	switch {
	case p.Unread == 1:
		parts = append(parts, "1 unread message")
	case p.Unread > 1:
		parts = append(parts, fmt.Sprintf("%d unread messages", p.Unread))
	}
	return strings.Join(parts, " · ")
}

// personaDot colours the status dot like Steam: blue online, dim blue away,
// grey invisible or offline.
func personaDot(state int) string {
	switch state {
	case steampage.PersonaOffline, steampage.PersonaInvisible:
		return "bg-neutral-content/40"
	case steampage.PersonaAway, steampage.PersonaSnooze:
		return "bg-info/50"
	default:
		return "bg-info"
	}
}
