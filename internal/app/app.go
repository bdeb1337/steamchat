// Package app is the steamchat application: the chat window, the settings
// window, the tray, the Dock, and the glue between Steam's page and the OS.
package app

import (
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bdeb1337/steamchat/internal/autostart"
	"github.com/bdeb1337/steamchat/internal/chatload"
	"github.com/bdeb1337/steamchat/internal/config"
	"github.com/bdeb1337/steamchat/internal/platform"
	"github.com/bdeb1337/steamchat/internal/settings"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// ID identifies steamchat to the OS: the single-instance lock and the login
// item. It matches the bundle identifier in build/config.yml.
const ID = "com.bdeb1337.steamchat"

// App holds the running application's state. Wails calls back into it from
// the main thread and from its own goroutines, so every field is either set
// once in Run or guarded.
type App struct {
	wails    *application.App
	config   *config.Config
	status   *chatload.Tracker
	watchdog *chatload.Watchdog
	persona  personaTracker
	notifier *notifications.NotificationService
	dock     *dock.DockService
	chat     *application.WebviewWindow
	settings settingsWindow
	tray     *tray

	quitting   atomic.Bool
	chatHidden atomic.Bool // explicit flag: macOS IsVisible lags behind orderOut

	// Priming: see primeIfHidden.
	primed   atomic.Bool
	primeGen atomic.Uint64

	dockShown atomic.Bool
	badgeMu   sync.Mutex

	aliveMu   sync.Mutex
	lastAlive time.Time
}

// Run starts steamchat and blocks until it quits.
func Run() error {
	// WebKit reads the keep-awake flags when a web view is created, so the
	// hook goes in before Wails creates any window.
	platform.InstallKeepAwakeHook()

	a := &App{
		config:   config.LoadUser(),
		status:   chatload.NewTracker(time.Now),
		notifier: notifications.New(),
		dock:     dock.New(),
	}
	a.wails = application.New(a.options())
	a.createChatWindow()
	a.watchdog = chatload.NewWatchdog(chatload.Timeout, a.retryLoad)
	a.watchdog.Arm()
	a.tray = newTray(a)
	a.registerAppEvents()
	go a.watchHeartbeat()
	go a.forwardActivity()

	// Re-register the login item at every start so it follows a moved app,
	// and remove a stale one when the option is off.
	if err := autostart.Set(ID, a.config.Bool(config.LaunchOnStartup)); err != nil {
		log.Printf("steamchat: launch at login: %v", err)
	}
	return a.wails.Run()
}

func (a *App) options() application.Options {
	deps := &settings.Deps{
		Config:     a.config,
		Platform:   runtime.GOOS,
		Version:    Version,
		Status:     a.status.Snapshot,
		Persona:    a.persona.Get,
		OnPref:     a.applyPref,
		ReloadChat: a.reloadChat,
		ShowChat:   a.showChat,
		Now:        time.Now,
	}
	if platform.CanClearWebsiteData {
		deps.SignOut = a.signOut
	}
	return application.Options{
		Name:        "steamchat",
		Description: "Steam chat in a native window",
		// A second launch (by hand while a login item already runs) exits
		// and brings up the chat window of the running copy instead.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: ID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				log.Printf("steamchat: second launch, showing chat")
				go a.showChat()
			},
		},
		Assets: application.AssetOptions{
			Middleware: settings.Middleware(deps),
		},
		Services: []application.Service{
			application.NewService(a.notifier),
			application.NewService(a.dock),
		},
		Mac: application.MacOptions{
			// Keep the regular activation policy so the app has a Dock icon.
			// Closing a window hides it; only Quit ends the process.
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		RawMessageHandler: func(window application.Window, message string, _ *application.OriginInfo) {
			if window == nil || window.Name() != chatWindowName {
				return
			}
			a.handlePageMessage(message)
		},
	}
}

func (a *App) registerAppEvents() {
	// The Dock reopens the chat window. Settings is never created here.
	a.wails.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		a.showChat()
	})

	var notificationAuthOnce sync.Once
	a.wails.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		notificationAuthOnce.Do(func() {
			if _, err := a.notifier.RequestNotificationAuthorization(); err != nil {
				log.Printf("request notification authorization: %v", err)
			}
		})
		a.syncDockIcon()
		if runtime.GOOS == "darwin" {
			go a.keepChatPageAwake()
		}
	})

	a.notifier.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			log.Printf("notification response: %v", result.Error)
			return
		}
		action := result.Response.ActionIdentifier
		if action == "" || action == notifications.DefaultActionIdentifier {
			// macOS delivers the response on the main thread and Wails calls
			// this synchronously. showChat waits on the main thread itself
			// (IsMinimised), so calling it here would deadlock.
			go a.showChat()
		}
	})
}

// quit ends the app, letting the close hooks through.
func (a *App) quit() {
	a.quitting.Store(true)
	a.wails.Quit()
}
