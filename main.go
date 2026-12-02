package main

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// steamChatURL is the Steam chat page loaded in the chat window.
const steamChatURL = "https://steamcommunity.com/chat"

// A hidden chat window that loads a page is shown invisibly ("primed") so
// WebKit lets Steam's page boot: in a window that was never shown,
// requestAnimationFrame is frozen and timers stop after a few seconds.
// Priming ends primeSettle after the page reports ready, or after primeMax.
const (
	primeSettle = time.Second
	primeMax    = 60 * time.Second
)

// chatPageScripts returns the chat page behaviours. Each page script
// guards its own installer so repeat navigations cannot duplicate listeners.
//
// The scripts go in the window's JS option rather than through ExecJS: in Wails
// v3.1.0 ExecJS queues scripts until the page posts wails:runtime:ready, which a
// remote page like Steam's never does, so they would never run. The JS option is
// run natively after every finished navigation.
func chatPageScripts() string {
	return strings.Join([]string{
		steamChromeScript(),
		mouseNavBlockScript(),
		notificationClickScript(),
		linkClickScript(),
		pageReadyScript(),
		personaScript(),
		voiceCompatScript(),
	}, ";\n")
}

// settingsWindowHolder creates the settings window on first use. Closing it
// destroys the window and clears the pointer, so the dock cannot resurface it.
type settingsWindowHolder struct {
	mu     sync.Mutex
	window *application.WebviewWindow
}

func (h *settingsWindowHolder) show(app *application.App, quitting *atomic.Bool, syncDock func()) {
	h.mu.Lock()
	window := h.window
	if window == nil {
		window = app.Window.NewWithOptions(application.WebviewWindowOptions{
			Name:             "settings",
			Title:            "steamchat settings",
			URL:              "/settings",
			Width:            460,
			Height:           640,
			MinWidth:         380,
			MinHeight:        420,
			BackgroundColour: application.NewRGB(0x1b, 0x1d, 0x22),
			Mac: application.MacWindow{
				Appearance: application.NSAppearanceNameDarkAqua,
			},
		})
		window.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
			if quitting.Load() {
				return
			}
			h.mu.Lock()
			if h.window == window {
				h.window = nil
			}
			h.mu.Unlock()
			syncDock()
			// Do not cancel: the default listener destroys this window.
		})
		h.window = window
	}
	h.mu.Unlock()
	window.Show().Focus()
	syncDock()
}

// visible reports whether the settings window currently exists and is shown.
func (h *settingsWindowHolder) visible() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.window != nil && h.window.IsVisible()
}

func main() {
	installWebViewKeepAwakeHook()
	status := newChatStatusTracker(time.Now)
	var applyPref func(key string, value bool) error
	var reloadChat func()
	var applyPersona func(personaState)
	persona := &personaTracker{}
	var lastAlive time.Time
	var applyDockBadge func()
	var aliveMu sync.Mutex
	config := loadSteamchatConfigOrDefault()
	var quitting atomic.Bool
	settings := &settingsWindowHolder{}

	var app *application.App
	var chatWindow *application.WebviewWindow
	var showChat func()
	var syncDockIcon func()
	var chatHidden atomic.Bool
	var primed atomic.Bool
	var primeGen atomic.Uint64
	var primeIfHidden func()
	var endPrime func(gen uint64, keepVisible bool)
	var watchdog *loadWatchdog

	settingsUI := &settingsDeps{
		config:     config,
		platform:   runtime.GOOS,
		configPath: config.path,
		status:     status.Snapshot,
		persona:    persona.Get,
		now:        time.Now,
		onPref:     func(key string, value bool) error { return applyPref(key, value) },
		reloadChat: func() { reloadChat() },
		showChat:   func() { showChat() },
	}
	var signOut func() error
	if websiteDataSupported {
		settingsUI.signOut = func() error { return signOut() }
	}

	notifier := notifications.New()
	dockService := dock.New()

	app = application.New(application.Options{
		Name:        "steamchat",
		Description: "Steam chat in a native window",
		// A second launch (by hand while a login item already runs) exits
		// and brings up the chat window of the running copy instead.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: appID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				log.Printf("steamchat: second launch, showing chat")
				go showChat()
			},
		},
		Assets: application.AssetOptions{
			Middleware: settingsMiddleware(settingsUI),
		},
		Services: []application.Service{
			application.NewService(notifier),
			application.NewService(dockService),
		},
		Mac: application.MacOptions{
			// Leave ActivationPolicy at its regular default so the app keeps a
			// dock icon. Closing a window hides it; only Quit ends the process.
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		RawMessageHandler: func(window application.Window, message string, _ *application.OriginInfo) {
			if window == nil || window.Name() != "chat" {
				return
			}
			switch {
			case message == "steamchat:bridge-ready":
				log.Printf("steamchat: bridge ready")
			case message == aliveMessage:
				aliveMu.Lock()
				gap, stalled := heartbeatGap(lastAlive, time.Now(), time.Minute)
				lastAlive = time.Now()
				aliveMu.Unlock()
				if stalled {
					log.Printf("steamchat: page timers stalled for %s (chat hidden=%v)", gap.Round(time.Second), chatHidden.Load())
				}
			case strings.HasPrefix(message, voiceMessagePrefix):
				if text, ok := parseVoiceDiag(message); ok {
					log.Printf("steamchat: voice: %s", text)
				}
			case strings.HasPrefix(message, personaMessagePrefix):
				p, ok := parsePersona(message)
				if !ok {
					log.Printf("steamchat: persona report rejected")
					return
				}
				if persona.Set(p) {
					log.Printf("steamchat: persona %s, %d unread, connected=%v", personaLabel(p.State), p.Unread, p.Connected)
					// Tray updates hop to the main thread; never block this handler on it.
					go applyPersona(p)
				}
			case strings.HasPrefix(message, pageReadyMessagePrefix):
				state, ok := parsePageReady(message)
				if !ok {
					return
				}
				log.Printf("steamchat: page ready %s", state)
				go chatWindow.ExecJS(steamSoundScript(configChecked(config.Get("steam_notification_sound"))))
				status.PageReady(state)
				watchdog.Ready()
				gen := primeGen.Load()
				time.AfterFunc(primeSettle, func() { endPrime(gen, false) })
			case strings.HasPrefix(message, linkOpenMessagePrefix):
				rawURL := strings.TrimPrefix(message, linkOpenMessagePrefix)
				log.Printf("steamchat: open %s", rawURL)
				action, dest := classifyLink(rawURL)
				switch action {
				case linkActionExternal:
					if err := app.Browser.OpenURL(dest); err != nil {
						log.Printf("open external link: %v", err)
					}
				case linkActionInApp:
					chatWindow.SetURL(dest)
					showChat()
				}
			case strings.HasPrefix(message, notifyMessagePrefix):
				payload, ok := parseNotificationPayload(strings.TrimPrefix(message, notifyMessagePrefix))
				if !ok {
					log.Printf("steamchat: notify rejected")
					return
				}
				log.Printf("steamchat: notify %s (steam sound %v)", payload.Title, payload.SteamSound)
				options := notifications.NotificationOptions{
					ID:    fmt.Sprintf("steamchat-%d", time.Now().UnixNano()),
					Title: payload.Title,
					Body:  payload.Body,
				}
				if payload.SteamSound {
					// The page already played Steam's sound.
					options.Sound = &notifications.NotificationSound{Silent: true}
				}
				err := notifier.SendNotification(options)
				if err != nil {
					log.Printf("send notification: %v", err)
				}
			}
		},
	})

	// The chat window is the native OS WebView loading Steam's chat directly.
	startsHidden := chatStartsHidden(config.Get("start_minimized"))
	chatHidden.Store(startsHidden)
	chatWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                 "chat",
		Title:                "steamchat",
		URL:                  steamChatURL,
		Width:                1280,
		Height:               800,
		Hidden:               startsHidden,
		AllowSimpleEventEmit: true,
		JS:                   chatPageScripts(),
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

	// primeIfHidden shows a hidden chat window invisibly while a page loads.
	// Calling it again while primed restarts the primeMax deadline, so each
	// reload gets the full time to boot.
	primeIfHidden = func() {
		if !chatHidden.Load() {
			return
		}
		if !primed.Load() {
			nativeWindow := chatWindow.NativeWindow()
			if nativeWindow == nil || !primeHiddenWindow(nativeWindow) {
				return
			}
			primed.Store(true)
			log.Printf("steamchat: primed hidden chat window")
		}
		gen := primeGen.Add(1)
		time.AfterFunc(primeMax, func() { endPrime(gen, false) })
	}

	// endPrime restores a primed window. A stale gen from an earlier prime is
	// ignored so its timer cannot cut a later prime short.
	endPrime = func(gen uint64, keepVisible bool) {
		if primeGen.Load() != gen || !primed.CompareAndSwap(true, false) {
			return
		}
		unprimeHiddenWindow(chatWindow.NativeWindow(), keepVisible || !chatHidden.Load())
		if !keepVisible {
			log.Printf("steamchat: unprimed hidden chat window")
		}
	}

	// The watchdog reloads Steam chat when a load the app started never
	// reports ready: offline at launch, an error page, or a stalled boot.
	watchdog = newLoadWatchdog(loadTimeout, func(attempt int) {
		log.Printf("steamchat: chat not ready, reload attempt %d (next wait %s)", attempt, loadTimeout(attempt))
		status.Retrying(attempt)
		primeIfHidden()
		chatWindow.SetURL(steamChatURL)
	})
	watchdog.Arm()

	// Log once when the page heartbeat stops arriving, so a frozen hidden page
	// is visible in the log even before it resumes.
	go func() {
		missing := false
		for range time.Tick(30 * time.Second) {
			aliveMu.Lock()
			last := lastAlive
			aliveMu.Unlock()
			gap, stalled := heartbeatGap(last, time.Now(), 90*time.Second)
			switch {
			case stalled && !missing:
				missing = true
				log.Printf("steamchat: no page heartbeat for %s (chat hidden=%v)", gap.Round(time.Second), chatHidden.Load())
			case !stalled && missing:
				missing = false
				log.Printf("steamchat: page heartbeat back")
			}
		}
	}()

	// Forward the computer's activity to Steam's idle tracker once a minute,
	// so Away follows the user like the Steam client, not the hidden window.
	go func() {
		for range time.Tick(activityThreshold) {
			if userIsActive(systemIdle()) {
				chatWindow.ExecJS(userActivityScript)
			}
		}
	}()

	// reloadChat loads Steam chat again and watches the load.
	reloadChat = func() {
		log.Printf("steamchat: reload chat")
		status.Loading()
		primeIfHidden()
		chatWindow.SetURL(steamChatURL)
		watchdog.Arm()
	}

	// syncDockIcon shows the Dock icon whenever either window is visible and
	// hides it only while both are hidden and the preference is true.
	// syncDockBadge shows the unread count on the Dock icon. macOS drops the
	// badge while the icon is hidden (and Wails refuses to set it then), so it
	// is set again whenever the icon comes back. Wails' setBadge dispatches
	// synchronously to the main thread, so it always runs on its own
	// goroutine; callers may be on the main thread.
	var dockShown atomic.Bool
	var badgeMu sync.Mutex
	syncDockBadge := func() {
		go func() {
			badgeMu.Lock()
			defer badgeMu.Unlock()
			if !dockShown.Load() {
				return
			}
			applyDockBadge()
		}()
	}
	applyDockBadge = func() {
		p, known := persona.Get()
		label := ""
		if known {
			label = dockBadgeLabel(p.Unread)
		}
		var err error
		if label == "" {
			err = dockService.RemoveBadge()
		} else {
			err = dockService.SetBadge(label)
		}
		if err != nil && runtime.GOOS == "darwin" {
			log.Printf("steamchat: dock badge: %v", err)
		}
	}

	syncDockIcon = func() {
		// macOS IsVisible is occlusionState and stays true immediately after
		// orderOut, so use the explicit chat-hidden flag instead. The flag is
		// "hidden", so negate it for dockIconHidden's visible argument.
		if dockIconHidden(config.Get("hide_dock_icon"), !chatHidden.Load(), settings.visible()) {
			dockService.HideAppIcon()
			dockShown.Store(false)
			return
		}
		dockService.ShowAppIcon()
		dockShown.Store(true)
		syncDockBadge()
	}

	// showChat is the explicit request to see the chat window. Clear a
	// minimized state first so reopening cannot surface a minimized window.
	showChat = func() {
		chatHidden.Store(false)
		endPrime(primeGen.Load(), true)
		if configChecked(config.Get("hide_dock_icon")) {
			dockService.ShowAppIcon()
			dockShown.Store(true)
			syncDockBadge()
		}
		if chatWindow.IsMinimised() {
			chatWindow.UnMinimise()
		}
		chatWindow.Show().Focus()
	}

	// Closing the chat window hides it instead of destroying it. The hook runs
	// before the default listener, and cancelling stops that listener from
	// closing the native window. During a real quit the flag lets it proceed.
	chatWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.Load() {
			return
		}
		e.Cancel()
		if !configChecked(config.Get("minimize_on_close")) {
			quitting.Store(true)
			go app.Quit()
			return
		}
		chatHidden.Store(true)
		chatWindow.Hide()
		syncDockIcon()
	})

	// When enabled, minimizing the chat window hides it to the tray instead.
	chatWindow.OnWindowEvent(events.Common.WindowMinimise, func(*application.WindowEvent) {
		if !minimizesToTray(config.Get("minimize_to_tray")) {
			return
		}
		chatHidden.Store(true)
		chatWindow.Hide()
		syncDockIcon()
	})

	// The dock reopens the chat window. Settings is never created here.
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		showChat()
	})

	var notificationAuthOnce sync.Once
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		notificationAuthOnce.Do(func() {
			if _, err := notifier.RequestNotificationAuthorization(); err != nil {
				log.Printf("request notification authorization: %v", err)
			}
		})
		syncDockIcon()
		if runtime.GOOS == "darwin" {
			go func() {
				deadline := time.Now().Add(2 * time.Second)
				for {
					if nativeWindow := chatWindow.NativeWindow(); nativeWindow != nil {
						keepHiddenPageScheduled(nativeWindow)
						primeIfHidden()
						return
					}
					if !time.Now().Before(deadline) {
						log.Printf("steamchat: scheduling policy unavailable")
						return
					}
					time.Sleep(50 * time.Millisecond)
				}
			}()
		}
	})

	notifier.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			log.Printf("notification response: %v", result.Error)
			return
		}
		action := result.Response.ActionIdentifier
		if action == "" || action == notifications.DefaultActionIdentifier {
			// macOS delivers the response on the main thread and Wails calls this
			// synchronously; showChat waits on the main thread itself
			// (IsMinimised), so calling it here deadlocks. Run it afterwards.
			go showChat()
		}
	})

	tray := app.SystemTray.New()
	tray.SetTooltip("steamchat")
	setTrayIcon := func(name string) {
		icon, err := trayIcons.ReadFile("trayicons/" + name)
		if err != nil {
			log.Printf("steamchat: tray icon %s: %v", name, err)
			return
		}
		if runtime.GOOS == "darwin" {
			if padded, err := padTrayIcon(icon, macTrayCanvas); err == nil {
				icon = padded
			} else {
				log.Printf("steamchat: pad tray icon %s: %v", name, err)
			}
			tray.SetTemplateIcon(icon)
		} else {
			tray.SetIcon(icon)
		}
	}
	setTrayIcon(trayIconName(personaState{}, false, runtime.GOOS == "darwin"))

	// The tray is a launcher only. Preferences live on the settings page.
	menu := app.NewMenu()
	menu.Add("Show Chat").OnClick(func(*application.Context) {
		showChat()
	})
	menu.Add("Reload Chat").OnClick(func(*application.Context) {
		reloadChat()
	})
	menu.Add("Settings…").OnClick(func(*application.Context) {
		settings.show(app, &quitting, syncDockIcon)
	})
	menu.AddSeparator()
	statusHeader := menu.Add("Status")
	statusHeader.SetEnabled(false)
	statusItems := map[int]*application.MenuItem{}
	for _, state := range []int{personaOnline, personaAway, personaInvisible} {
		item := menu.AddRadio(personaLabel(state), false)
		item.SetEnabled(false)
		item.OnClick(func(*application.Context) {
			log.Printf("steamchat: set status %s", personaLabel(state))
			chatWindow.ExecJS(setPersonaScript(state))
		})
		statusItems[state] = item
	}
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) {
		quitting.Store(true)
		app.Quit()
	})

	// applyPersona mirrors the persona report into the tray: icon, tooltip,
	// and the checked status. A Steam connection that stays down for
	// disconnectGrace reloads chat, like the Electron app's watchdog.
	var trayMu sync.Mutex
	lastIcon := ""
	var disconnectTimer *time.Timer
	const disconnectGrace = 15 * time.Second
	applyPersona = func(p personaState) {
		trayMu.Lock()
		defer trayMu.Unlock()
		if name := trayIconName(p, true, runtime.GOOS == "darwin"); name != lastIcon {
			setTrayIcon(name)
			lastIcon = name
		}
		tray.SetTooltip(trayTooltip(p, true))
		syncDockBadge()
		for state, item := range statusItems {
			item.SetEnabled(true)
			item.SetChecked(state == p.State)
		}
		menu.Update()
		switch {
		case !p.Connected && disconnectTimer == nil:
			log.Printf("steamchat: steam reports disconnected")
			disconnectTimer = time.AfterFunc(disconnectGrace, func() {
				trayMu.Lock()
				disconnectTimer = nil
				trayMu.Unlock()
				if current, _ := persona.Get(); !current.Connected {
					log.Printf("steamchat: still disconnected after %s, reloading", disconnectGrace)
					reloadChat()
				}
			})
		case p.Connected && disconnectTimer != nil:
			disconnectTimer.Stop()
			disconnectTimer = nil
			log.Printf("steamchat: steam reconnected")
		}
	}

	// clearPersona puts the tray back to "no persona yet", as at launch.
	clearPersona := func() {
		persona.Reset()
		trayMu.Lock()
		defer trayMu.Unlock()
		if disconnectTimer != nil {
			disconnectTimer.Stop()
			disconnectTimer = nil
		}
		if name := trayIconName(personaState{}, false, runtime.GOOS == "darwin"); name != lastIcon {
			setTrayIcon(name)
			lastIcon = name
		}
		tray.SetTooltip(trayTooltip(personaState{}, false))
		for _, item := range statusItems {
			item.SetChecked(false)
			item.SetEnabled(false)
		}
		menu.Update()
		syncDockBadge()
	}

	// signOut wipes all web view data (Steam's login with it), resets the
	// tray, and shows chat on Steam's sign-in page.
	signOut = func() error {
		log.Printf("steamchat: signing out, clearing website data")
		if err := clearWebsiteData(); err != nil {
			return err
		}
		clearPersona()
		reloadChat()
		go showChat()
		return nil
	}

	// applyPref applies settings-page changes that take effect immediately.
	// The others are read when they are needed.
	applyPref = func(key string, value bool) error {
		switch key {
		case "hide_dock_icon":
			syncDockIcon()
		case "launch_on_startup":
			return setLaunchAtLogin(value)
		case "steam_notification_sound":
			chatWindow.ExecJS(steamSoundScript(value))
		}
		return nil
	}

	// Re-register the login item at every start so it follows a moved app,
	// and remove a stale one when the option is off.
	if err := setLaunchAtLogin(configChecked(config.Get("launch_on_startup"))); err != nil {
		log.Printf("steamchat: launch at login: %v", err)
	}
	tray.SetMenu(menu)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
