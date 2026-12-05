package app

import (
	"log"
	"runtime"
	"time"

	"github.com/bdeb1337/steamchat/internal/autostart"
	"github.com/bdeb1337/steamchat/internal/chatload"
	"github.com/bdeb1337/steamchat/internal/config"
	"github.com/bdeb1337/steamchat/internal/platform"
	"github.com/bdeb1337/steamchat/internal/steampage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const chatWindowName = "chat"

// A hidden chat window that loads a page is shown invisibly ("primed") so
// WebKit lets Steam's page boot: in a window that was never shown,
// requestAnimationFrame is frozen and timers stop after a few seconds.
// Priming ends primeSettle after the page reports ready, or after primeMax.
const (
	primeSettle = time.Second
	primeMax    = 60 * time.Second
)

// createChatWindow opens Steam chat in the OS web view, hidden when the user
// starts minimized, and wires the close and minimize behaviour.
func (a *App) createChatWindow() {
	startsHidden := a.config.Bool(config.StartMinimized)
	a.chatHidden.Store(startsHidden)
	a.chat = a.wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                 chatWindowName,
		Title:                "steamchat",
		URL:                  steampage.ChatURL,
		Width:                1280,
		Height:               800,
		Hidden:               startsHidden,
		AllowSimpleEventEmit: true,
		JS:                   steampage.Scripts(),
		// Voice chat needs the microphone. The chat window only shows Steam;
		// other sites open in the system browser.
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone: application.PermissionAllow,
			application.PermissionCamera:     application.PermissionDeny,
		},
		Mac: application.MacWindow{
			WebviewPreferences: application.MacWebviewPreferences{
				EnableAutoplayWithoutUserAction: application.Enabled,
			},
		},
	})

	// Wails v3.1.0 on Windows only runs the JS option for inline HTML
	// windows, so the page scripts are run after every finished navigation
	// here, as macOS and Linux do natively. Each script guards its installer.
	// ExecJS waits for wails:runtime:ready, which on Steam's page only our
	// own page script posts, so the app marks the runtime ready first: Wails
	// has injected its runtime core by the time this event fires.
	if runtime.GOOS == "windows" {
		a.chat.OnWindowEvent(events.Windows.WebViewNavigationCompleted, func(*application.WindowEvent) {
			a.chat.HandleMessage("wails:runtime:ready")
			a.chat.ExecJS(steampage.Scripts())
		})
	}

	// Closing hides the window instead of destroying it. The hook runs before
	// the default listener, and cancelling stops that listener from closing
	// the native window. During a real quit the flag lets it through.
	a.chat.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if a.quitting.Load() {
			return
		}
		e.Cancel()
		if !a.config.Bool(config.MinimizeOnClose) {
			a.quitting.Store(true)
			go a.wails.Quit()
			return
		}
		a.hideChat()
	})

	// With minimize-to-tray on, minimizing hides the window instead.
	a.chat.OnWindowEvent(events.Common.WindowMinimise, func(*application.WindowEvent) {
		if a.config.Bool(config.MinimizeToTray) {
			a.hideChat()
		}
	})
}

// keepChatPageAwake applies the macOS keep-awake settings once the native
// window exists, then primes a chat window that starts hidden.
func (a *App) keepChatPageAwake() {
	deadline := time.Now().Add(2 * time.Second)
	for {
		if nativeWindow := a.chat.NativeWindow(); nativeWindow != nil {
			platform.KeepHiddenPageScheduled(nativeWindow)
			a.primeIfHidden()
			return
		}
		if !time.Now().Before(deadline) {
			log.Printf("steamchat: scheduling policy unavailable")
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// showChat is the explicit request to see the chat window. A minimized
// window is restored first so reopening never surfaces it minimized.
func (a *App) showChat() {
	a.chatHidden.Store(false)
	a.endPrime(a.primeGen.Load(), true)
	if a.config.Bool(config.HideDockIcon) {
		a.dock.ShowAppIcon()
		a.dockShown.Store(true)
		a.syncDockBadge()
	}
	if a.chat.IsMinimised() {
		a.chat.UnMinimise()
	}
	a.chat.Show().Focus()
}

func (a *App) hideChat() {
	a.chatHidden.Store(true)
	a.chat.Hide()
	a.syncDockIcon()
}

// reloadChat loads Steam chat again and watches the load.
func (a *App) reloadChat() {
	log.Printf("steamchat: reload chat")
	a.status.Loading()
	a.primeIfHidden()
	a.chat.SetURL(steampage.ChatURL)
	a.watchdog.Arm()
}

// retryLoad is the watchdog's reload after a load never reported ready:
// offline at launch, an error page, or a stalled boot.
func (a *App) retryLoad(attempt int) {
	log.Printf("steamchat: chat not ready, reload attempt %d (next wait %s)", attempt, chatload.Timeout(attempt))
	a.status.Retrying(attempt)
	a.primeIfHidden()
	a.chat.SetURL(steampage.ChatURL)
}

// primeIfHidden shows a hidden chat window invisibly while a page loads.
// Calling it again while primed restarts the primeMax deadline, so each
// reload gets the full time to boot.
func (a *App) primeIfHidden() {
	if !a.chatHidden.Load() {
		return
	}
	if !a.primed.Load() {
		nativeWindow := a.chat.NativeWindow()
		if nativeWindow == nil || !platform.PrimeWindow(nativeWindow) {
			return
		}
		a.primed.Store(true)
		log.Printf("steamchat: primed hidden chat window")
	}
	gen := a.primeGen.Add(1)
	time.AfterFunc(primeMax, func() { a.endPrime(gen, false) })
}

// endPrime restores a primed window. A stale gen from an earlier prime is
// ignored so its timer cannot cut a later prime short.
func (a *App) endPrime(gen uint64, keepVisible bool) {
	if a.primeGen.Load() != gen || !a.primed.CompareAndSwap(true, false) {
		return
	}
	platform.UnprimeWindow(a.chat.NativeWindow(), keepVisible || !a.chatHidden.Load())
	if !keepVisible {
		log.Printf("steamchat: unprimed hidden chat window")
	}
}

// signOut wipes all web view data (Steam's login with it), resets the tray,
// and shows chat on Steam's sign-in page.
func (a *App) signOut() error {
	log.Printf("steamchat: signing out, clearing website data")
	if err := platform.ClearWebsiteData(); err != nil {
		return err
	}
	a.tray.clearPersona()
	a.reloadChat()
	go a.showChat()
	return nil
}

// applyPref applies settings-page changes that take effect at once. The
// other options are read when they are needed.
func (a *App) applyPref(key string, value bool) error {
	switch key {
	case config.HideDockIcon:
		a.syncDockIcon()
	case config.LaunchOnStartup:
		return autostart.Set(ID, value)
	case config.SteamSound:
		a.chat.ExecJS(steampage.SteamSoundScript(value))
	}
	return nil
}
