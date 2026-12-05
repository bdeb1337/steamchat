<p align="center">
  <img src="./build/appicon.png" alt="steamchat" width="25%">
</p>

<div align="center">
  <a href="https://github.com/bdeb1337/steamchat/actions/workflows/release.yml">
    <img src="https://github.com/bdeb1337/steamchat/actions/workflows/release.yml/badge.svg" alt="Release">
  </a>
</div>

<h1 align="center">steamchat</h1>

steamchat is a lightweight wrapper for **Steam Chat** (https://steamcommunity.com/chat), built with [Wails](https://v3.wails.io) on your system's web view. It replaces the Steam Chat experience of the official Steam client, primarily on macOS.

Windows and Linux builds are **untested**.

## features

- **Tray app**: chat, settings and your status live in the tray icon. The icon dims while invisible and shows a star for unread messages.
- **Notifications** with Steam's own message sound, and an unread count on the Dock icon.
- **Voice chat** in 1-on-1 calls.
- **Settings page**: start minimized, minimize to tray, keep running when closed, launch at login, and sign out to switch accounts.
- **Automatic reconnection** when Steam chat drops or fails to load.

## installation

Download the latest version from the [releases](https://github.com/bdeb1337/steamchat/releases/latest) page: a universal macOS app, a Windows installer and zips for x64 and Arm, and Linux binaries for x64 and Arm.

### macOS

```shell
brew tap bdeb1337/tap
brew install --cask bdeb1337/tap/steamchat
```

### Windows

Run `steamchat-<version>-windows-setup.exe`. It installs for your user only, without an admin prompt. Or use Scoop:

```shell
scoop bucket add bdeb-bucket https://github.com/bdeb1337/bdeb-bucket
scoop install steamchat
```

## configuration

Settings are saved to `~/.config/steamchat/steamchat.conf` (`%AppData%\steamchat\steamchat.conf` on Windows). Quit steamchat before editing it by hand.

## building

```shell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
go test ./...      # add -tags purego on Linux
wails3 package     # macOS: bin/steamchat.app
wails3 build       # Windows and Linux
```

After changing `internal/settings`, run `wails3 task generate`.

## contributing

Contributions are welcome! Open an issue or submit a pull request.

## license

[MIT](LICENSE)
