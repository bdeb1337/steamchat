# Changelog

All notable changes to this project are listed here.

## [0.3.3](https://github.com/bdeb1337/steamchat/compare/v0.3.2...v0.3.3) (2026-12-30)


### Bug Fixes

* **deps:** bump Go to 1.27.5, Wails to v3.2.0, and dependencies ([75649ce](https://github.com/bdeb1337/steamchat/commit/75649ce79ce7faac5bb74e870c7d04d5cb427ea5))

## [0.3.2](https://github.com/bdeb1337/steamchat/compare/v0.3.1...v0.3.2) (2026-12-14)


### Bug Fixes

* **deps:** bump golang.org/x/image to 0.49.0 and golang.org/x/sys to 0.51.0 ([40ffc3c](https://github.com/bdeb1337/steamchat/commit/40ffc3c37bd2e3def04b2d12eccad3dd40af450c))
* **macos:** keep the Steam sign-in by storing cross-site cookies ([b80967d](https://github.com/bdeb1337/steamchat/commit/b80967d5cd2000d4448d6bbb427279050cdec535))

## [0.3.1](https://github.com/bdeb1337/steamchat/compare/v0.3.0...v0.3.1) (2026-12-05)


### Bug Fixes

* open steam:// links in the Steam client ([0f1e18a](https://github.com/bdeb1337/steamchat/commit/0f1e18ab9d341030b31cc51f0971bfd2d410a611))
* play Steam's message sound only for chat message notifications ([176012b](https://github.com/bdeb1337/steamchat/commit/176012b566aa7dd3ca50e9bb014927fd4984ea94))
* **windows:** double-click the tray icon to open chat ([447fbc4](https://github.com/bdeb1337/steamchat/commit/447fbc4249af48cc6f635fc8582e3395927f1890))
* **windows:** run the page scripts in the chat window ([1a91726](https://github.com/bdeb1337/steamchat/commit/1a9172631e1881168b08b3cded207beacb19b453))
* **windows:** scale the tray icon to the system size ([9a2c82b](https://github.com/bdeb1337/steamchat/commit/9a2c82b80ca32e69a0057b28c7aaa95b749c5248))

## [0.3.0](https://github.com/bdeb1337/steamchat/compare/v0.2.2...v0.3.0) (2026-12-02)


### Features

* notifications with Steam's message sound and a Dock unread count ([03553d1](https://github.com/bdeb1337/steamchat/commit/03553d13631a25f02abbfd22e42eb464f4bdc178))
* replace the Electron app with a Wails app ([03553d1](https://github.com/bdeb1337/steamchat/commit/03553d13631a25f02abbfd22e42eb464f4bdc178))
* settings page with sign out, launch at login and a live connection status ([03553d1](https://github.com/bdeb1337/steamchat/commit/03553d13631a25f02abbfd22e42eb464f4bdc178))
* tray status menu with unread and invisible icons ([03553d1](https://github.com/bdeb1337/steamchat/commit/03553d13631a25f02abbfd22e42eb464f4bdc178))
* voice chat in 1-on-1 calls ([03553d1](https://github.com/bdeb1337/steamchat/commit/03553d13631a25f02abbfd22e42eb464f4bdc178))


### Bug Fixes

* **deps:** bump deps ([52e31fd](https://github.com/bdeb1337/steamchat/commit/52e31fdc558e33f501f15dfaf06f79fbdbfab842))
* **deps:** bump electron to v43 and js-yaml to v5 ([f75e3fc](https://github.com/bdeb1337/steamchat/commit/f75e3fc9a59a5781663bd54170fa37b267e8b5ee))
* harden steam URL navigation and preload cleanup ([ec3948e](https://github.com/bdeb1337/steamchat/commit/ec3948e6f2f5a9f6f682fbbc99d2b700b60a0a93))
* keep a hidden chat window connected and follow system idle for Away ([03553d1](https://github.com/bdeb1337/steamchat/commit/03553d13631a25f02abbfd22e42eb464f4bdc178))
* reload Steam chat when it fails to load or disconnects ([03553d1](https://github.com/bdeb1337/steamchat/commit/03553d13631a25f02abbfd22e42eb464f4bdc178))

## [0.2.2](https://github.com/bdeb1337/steamchat/compare/v0.2.1...v0.2.2) (2026-06-16)


### Bug Fixes

* **deps:** bump electron and runtime dependencies ([3ebd314](https://github.com/bdeb1337/steamchat/commit/3ebd314a26085b709c9d7ed4754e5122afc281a3))

## [0.2.1] - 2025-12-22
- Updated dependencies.
- Fixed tray icons so status is represented correctly.
- Signed the macOS build.

## [0.2.0] - 2025-11-26
- Refactored status handling, Steam API handling, and link navigation.
- Improved error handling and disconnected-state behavior.
- Added cleanup for tray and interval handling.
- Updated build and dependency tooling.
- Dropped 32-bit Windows support and added arm64 Windows/Linux builds.

## [0.1.3] - 2024-10-13
- Added extended macOS build info.
- Included the self-signing information needed to resolve macOS permissions issues.

## [0.1.2] - 2024-05-07
- Switched macOS arch-specific builds to universal builds for better Homebrew support.

## [0.1.1] - 2024-05-05
- Improved link handling, tray behavior, and notification click handling.
- Added fixes for several window and connectivity issues.
- Updated Electron packaging dependencies.

## [0.0.9] - 2024-03-24
- Updated Electron to 29.1.5.
- Added early fixes for notification and link handling.

## [0.0.8] - 2024-02-27
- Improved tray behavior and shutdown handling.
- Added auto-launch support and other stability fixes.
- Updated Electron and dependency packaging.
