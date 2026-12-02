<p align="center">
  <img src="./build/appicon.png" alt="steamchat" width="25%">
</p>

<div align="center">
  <a href="https://github.com/bdeb1337/steamchat/actions/workflows/release.yml">
    <img src="https://github.com/bdeb1337/steamchat/actions/workflows/release.yml/badge.svg" alt="Release">
  </a>
</div>

<h1 align="center">steamchat</h1>

steamchat puts [Steam Chat](https://steamcommunity.com/chat) in a small native
window that lives in your tray. You get friends, group chats, notifications
and voice calls without running the full Steam client.

steamchat is built with [Wails v3](https://v3.wails.io) and uses your
system's web view: WKWebView on macOS, WebView2 on Windows, WebKitGTK on Linux.
The macOS app takes about 10 MB on disk. Versions up to 0.2.2 were an Electron
app of about 480 MB.

## Platform status

| OS | Status |
| --- | --- |
| macOS | Tested daily, voice chat included. |
| Windows | Builds, **untested**. Sign out is missing. |
| Linux | Builds, **untested**. Sign out is missing. |

## Features

- **Tray icon:** Show Chat, Reload Chat, Settings…, your status (Online, Away,
  Invisible) and Quit. The icon dims while you are invisible, shows a star for
  unread messages, and its tooltip shows your persona name.
- **Notifications:** friend messages arrive as native notifications, with
  Steam's own message sound or your system sound. Click one to open chat.
- **Unread count** on the macOS Dock icon.
- **Voice chat** in 1-on-1 calls. macOS asks once for microphone access. Your
  friend needs the Steam desktop client or the web chat in Chrome; Steam's
  mobile app has no voice. Group voice channels are untested.
- **Runs hidden:** close or minimize the window and chat keeps receiving
  messages in the tray. Your status goes Away when you leave the computer, the
  same as with the Steam client.
- **Stays connected:** if Steam chat fails to load, steamchat retries after
  30 s, 30 s, 60 s, 120 s, 240 s, then every 5 minutes. It reloads chat when
  Steam drops the connection for 15 s.
- **Settings page** with a live connection card, every preference, and
  **Sign out**, which clears steamchat's cookies, storage and cache so you can
  switch Steam accounts (macOS).
- **Launch at login** and a single running copy: launching steamchat again
  brings up the open window.
- Links outside Steam open in your browser. Steam's page header is trimmed to
  a logo that takes you back to chat.

## Installation

Download the latest build from the
[releases](https://github.com/bdeb1337/steamchat/releases/latest) page.

### macOS (Homebrew)

```shell
brew tap bdeb1337/tap
brew install --cask bdeb1337/tap/steamchat
```

### Windows (Scoop)

```shell
scoop bucket add bdeb-bucket https://github.com/bdeb1337/bdeb-bucket
scoop install steamchat
```

### Linux

The release archive holds a single `steamchat` binary. It needs GTK 4 and
WebKitGTK 6.0 (`libwebkitgtk-6.0-4` on Debian and Ubuntu).

## Configuration

The settings page saves each change as you make it. You can also edit the YAML
file by hand:

| OS | Path |
| --- | --- |
| macOS | `$XDG_CONFIG_HOME/steamchat/steamchat.conf` (default `~/.config`) |
| Windows | `%AppData%\steamchat\steamchat.conf` |
| Linux | `$XDG_CONFIG_HOME/steamchat/steamchat.conf` (default `~/.config`) |

| Key | Default | Meaning |
| --- | --- | --- |
| `start_minimized` | `false` | Start in the tray. Chat loads in the background, so notifications still arrive. |
| `minimize_to_tray` | `false` | The minimize button sends the window to the tray, out of the Dock or taskbar. |
| `minimize_on_close` | `true` | The close button hides the window to the tray. With `false`, it quits steamchat. |
| `hide_dock_icon` | `true` | macOS: drop the Dock icon while the chat window is hidden. |
| `launch_on_startup` | `false` | Start at login (see below). |
| `steam_notification_sound` | `true` | Play Steam's message sound with notifications. With `false`, you hear the system sound. |
| `link_os_do_not_disturb` | `false` | Unused. |

Only the boolean `true` turns an option on. steamchat creates a missing file
with the defaults and replaces a file that is not valid YAML. It fills in
missing keys and keeps keys it does not know.

Quit steamchat before you edit the file. steamchat reads it once at startup,
and the next change on the settings page overwrites your edits.

Launch at login writes:

- macOS: `~/Library/LaunchAgents/com.bdeb1337.steamchat.plist`
- Linux: `~/.config/autostart/com.bdeb1337.steamchat.desktop`
- Windows: a `com.bdeb1337.steamchat` value under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

steamchat rewrites the entry at every start, so it follows the app if you move
it.

On macOS, the Electron versions kept their settings in
`~/Library/Application Support/steamchat/`. On its first start, steamchat
copies that file to the new path. Windows and Linux use the same path as
before.

## Building

You need Go (see `go.mod`) and the Wails CLI:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

```sh
go vet ./...
go test ./...                 # on Linux: go test -tags purego ./...
wails3 package                # macOS: bin/steamchat.app
wails3 build                  # Windows and Linux: bin/steamchat(.exe)
```

On macOS, `wails3 build` leaves the `.app` bundle stale; use `wails3 package`.
Run `bin/steamchat.app/Contents/MacOS/steamchat` to see the log in your
terminal.

Linux builds use Wails' `purego` backend by default, which works with
GTK 4.8 (Debian 12). Pass `EXTRA_TAGS=` to build with cgo, which needs
GTK 4.10 or newer.

The settings page uses `templ` and htmx 2.0.11, styled with Tailwind and
daisyUI. Generated code and CSS are committed. After you change
`settings.templ`, `settings.go` or `settings.input.css`, run:

```sh
wails3 task generate          # templ + CSS; downloads tailwindcss-extra into .tools/
```

### Source layout

- `main.go`: windows, tray, notifications, close and minimize handling, the
  load watchdog.
- `config.go`: the YAML config file.
- `autostart*.go`: launch at login.
- `settings.go`, `settings.templ`, `settings.input.css`, `static/`: the
  settings page. `chat_status.go` feeds its connection card.
- `persona.go`, `tray_icons.go`, `trayicons/`: tray icon and status.
- `steam_chrome.go`, `mouse_nav.go`, `notification_click.go`,
  `link_script.go`, `page_ready.go`, `page_bridge.go`: scripts that steamchat
  injects into Steam's chat page.
- `voice_compat.go`: Steam's web voice chat accepts Chrome only and calls
  Chrome-era APIs. This script reports a Chrome user agent and fills in the
  APIs WebKit lacks.
- `hidden_prime_darwin.go`, `keep_awake_darwin.go`: macOS keeps a hidden
  web page asleep. These files boot chat in an invisible window and set WebKit
  flags so macOS does not suspend the page about four minutes after you hide
  it.
- `idle*.go`: passes your computer's idle time to Steam (macOS and Windows).
- `website_data_darwin.go`: clears WebKit's data for Sign out.

## Contributing

Open an issue for bugs and feature requests, or send a pull request.
