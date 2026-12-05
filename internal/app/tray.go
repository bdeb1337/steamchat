package app

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	"image/png"
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/bdeb1337/steamchat/internal/platform"
	"github.com/bdeb1337/steamchat/internal/steampage"
	"github.com/wailsapp/wails/v3/pkg/application"
	xdraw "golang.org/x/image/draw"
)

// disconnectGrace is how long Steam may report its chat connection down
// before the app reloads chat, like the Electron app's watchdog.
const disconnectGrace = 15 * time.Second

// tray is the menu bar or system tray icon and its menu. The menu is a
// launcher; preferences live on the settings page.
type tray struct {
	app         *App
	icon        *application.SystemTray
	menu        *application.Menu
	statusItems map[int]*application.MenuItem

	mu              sync.Mutex
	lastIcon        string
	disconnectTimer *time.Timer
}

func newTray(a *App) *tray {
	t := &tray{app: a, icon: a.wails.SystemTray.New(), statusItems: map[int]*application.MenuItem{}}
	t.icon.SetTooltip("steamchat")
	t.setIcon(trayIconName(steampage.Persona{}, false, runtime.GOOS == "darwin"))

	t.menu = a.wails.NewMenu()
	t.menu.Add("Show Chat").OnClick(func(*application.Context) { a.showChat() })
	t.menu.Add("Reload Chat").OnClick(func(*application.Context) { a.reloadChat() })
	t.menu.Add("Settings…").OnClick(func(*application.Context) { a.showSettings() })
	t.menu.AddSeparator()
	t.menu.Add("Status").SetEnabled(false)
	for _, state := range []int{steampage.PersonaOnline, steampage.PersonaAway, steampage.PersonaInvisible} {
		item := t.menu.AddRadio(steampage.PersonaLabel(state), false)
		item.SetEnabled(false)
		item.OnClick(func(*application.Context) {
			log.Printf("steamchat: set status %s", steampage.PersonaLabel(state))
			a.chat.ExecJS(steampage.SetPersonaScript(state))
		})
		t.statusItems[state] = item
	}
	t.menu.AddSeparator()
	t.menu.Add("Quit").OnClick(func(*application.Context) { a.quit() })
	t.icon.SetMenu(t.menu)
	// Windows convention (Steam does it too): double-clicking the tray icon
	// opens the window. Only the Windows tray reports double-clicks.
	t.icon.OnDoubleClick(a.showChat)
	return t
}

func (t *tray) setIcon(name string) {
	icon, err := trayIcons.ReadFile("trayicons/" + name)
	if err != nil {
		log.Printf("steamchat: tray icon %s: %v", name, err)
		return
	}
	if runtime.GOOS != "darwin" {
		if size := platform.TrayIconSize(); size > 0 {
			if scaled, err := scaleTrayIcon(icon, size); err == nil {
				icon = scaled
			} else {
				log.Printf("steamchat: scale tray icon %s: %v", name, err)
			}
		}
		t.icon.SetIcon(icon)
		return
	}
	if padded, err := padTrayIcon(icon, macTrayCanvas); err == nil {
		icon = padded
	} else {
		log.Printf("steamchat: pad tray icon %s: %v", name, err)
	}
	t.icon.SetTemplateIcon(icon)
}

// applyPersona mirrors a persona report into the tray (icon, tooltip, the
// checked status) and the Dock badge. A Steam connection that stays down for
// disconnectGrace reloads chat.
func (t *tray) applyPersona(p steampage.Persona) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.show(p, true)
	switch {
	case !p.Connected && t.disconnectTimer == nil:
		log.Printf("steamchat: steam reports disconnected")
		t.disconnectTimer = time.AfterFunc(disconnectGrace, func() {
			t.mu.Lock()
			t.disconnectTimer = nil
			t.mu.Unlock()
			if current, _ := t.app.persona.Get(); !current.Connected {
				log.Printf("steamchat: still disconnected after %s, reloading", disconnectGrace)
				t.app.reloadChat()
			}
		})
	case p.Connected && t.disconnectTimer != nil:
		t.disconnectTimer.Stop()
		t.disconnectTimer = nil
		log.Printf("steamchat: steam reconnected")
	}
}

// clearPersona puts the tray back to "no persona yet", as at launch.
func (t *tray) clearPersona() {
	t.app.persona.Reset()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.disconnectTimer != nil {
		t.disconnectTimer.Stop()
		t.disconnectTimer = nil
	}
	t.show(steampage.Persona{}, false)
}

// show updates the icon, tooltip, status items and Dock badge. t.mu is held.
func (t *tray) show(p steampage.Persona, known bool) {
	if name := trayIconName(p, known, runtime.GOOS == "darwin"); name != t.lastIcon {
		t.setIcon(name)
		t.lastIcon = name
	}
	t.icon.SetTooltip(trayTooltip(p, known))
	for state, item := range t.statusItems {
		item.SetEnabled(known)
		item.SetChecked(known && state == p.State)
	}
	t.menu.Update()
	t.app.syncDockBadge()
}

// trayIcons are the Electron app's tray icons: 32 px macOS template images
// (*-mac.png) and 64 px colour icons (*-common.png).
//
//go:embed trayicons/*.png
var trayIcons embed.FS

// macTrayCanvas is the padded size of the 32 px macOS icons. Wails scales the
// tray image to the full menu bar height (about 22 pt), so a glyph that fills
// its image looks too big. Centering 32 px in 44 px gives the usual 16 pt.
const macTrayCanvas = 44

// padTrayIcon centers a PNG on a transparent square canvas of size pixels.
// Images already at least that large are returned unchanged.
func padTrayIcon(data []byte, size int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	if b.Dx() >= size && b.Dy() >= size {
		return data, nil
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	offset := image.Pt((size-b.Dx())/2, (size-b.Dy())/2)
	draw.Draw(dst, b.Sub(b.Min).Add(offset), src, b.Min, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// scaleTrayIcon resizes a PNG to a square of size pixels with a smooth
// filter. Windows shrinks a larger tray PNG itself, and blurrily.
func scaleTrayIcon(data []byte, size int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if b := src.Bounds(); b.Dx() == size && b.Dy() == size {
		return data, nil
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// trayIconName picks the tray icon like the Electron app: dimmed while
// invisible, with a star while there are unread friend messages. macOS uses
// the 32 px template images, other systems the 64 px colour ones.
func trayIconName(p steampage.Persona, known bool, darwin bool) string {
	name := "online"
	if known && p.State == steampage.PersonaInvisible {
		name = "invisible"
	}
	if known && p.Unread > 0 {
		name += "-unread"
	}
	if darwin {
		return name + "-mac.png"
	}
	return name + "-common.png"
}

// trayTooltip is "<persona> - steamchat" once the name is known.
func trayTooltip(p steampage.Persona, known bool) string {
	if known && p.Name != "" {
		return p.Name + " - steamchat"
	}
	return "steamchat"
}
