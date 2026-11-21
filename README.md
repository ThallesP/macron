# Macron

Play Windows-only Steam games on a Mac. Install Macron, open Steam, and Windows games get a working Install and Play button, like on Linux with Proton.

Apple silicon only. Early: the latest build is a pre-release.

## Install

1. Install [Steam](https://store.steampowered.com/about/) into `/Applications`, open it once and sign in.
2. Download `Macron-<version>.dmg` from [Releases](https://github.com/ThallesP/macron/releases) (latest: [v0.5.0-rc10](https://github.com/ThallesP/macron/releases/tag/v0.5.0-rc10)).
3. The package isn't notarised yet, so macOS won't open it with a double-click. Open the DMG and run:
   ```sh
   sudo installer -pkg "/Volumes/Macron <version>/Macron.pkg" -target /
   ```
4. Open Steam, install a Windows game and press Play.

To remove it: `sudo macron-uninstall`. Steam goes back to exactly how it was.

[docs/install.md](docs/install.md) has the other ways past Gatekeeper, and what to send when something breaks (`macron diagnose`).

## What works

- Steam's own Install, Play and Stop buttons for Windows-only games. Mac games are untouched.
- Games that talk to Steam: achievements and Steam Cloud saves through the Steamworks API.
- Direct3D 9, 10 and 11.
- On a MacBook Air M3: Deadlock at about 70 fps while the Mac is cool, Ultimate Custom Night at 60, and R.E.P.O. plays well.

Not yet: Direct3D 12, controllers, and Steam Auto-Cloud for games that save outside the Steamworks API. Games with kernel anti-cheat (EasyAntiCheat, BattlEye, Vanguard) are not planned.

[docs/games-tried.md](docs/games-tried.md) lists every game tried and how far it got.

## How it works

Macron gives Steam for Mac what Proton gives Steam for Linux:

1. **Steam hook**: Steam for Mac already ships Steam Play, switched off. Macron switches it on and registers itself as the compatibility tool.
2. **Launcher** (`macron`): what Steam runs on Play. It gives each game its own Windows environment and starts it under Wine.
3. **Runtime**: Wine 11.21 with Macron's patches, DXMT for Direct3D 10/11 on Metal, and DXVK. Runs under Rosetta 2.
4. **Steam bridge**: a Mac port of Proton's `lsteamclient`, so games reach the real Steam client.
5. **Fixes**: per-game settings, keyed by Steam app ID (`fixes/games/`).

## Docs

- [Install and troubleshooting](docs/install.md)
- [The launcher and its switches](docs/launcher.md): frame counter, DLSS on MetalFX, Game Mode, environment variables
- [The Steam hook](docs/steam-hook.md) and [the Steam bridge](docs/steam-bridge.md)
- [Wine patches](runtime/wine/patches/README.md), [DXMT patches](runtime/dxmt/README.md), [performance notes](docs/perf/README.md)
- [Development](docs/development.md): building the installer, scenario checks, Mac sandboxes
- [PROGRESS.md](PROGRESS.md): what was done, measured and is next

## Licences

Macron itself has no licence yet. It downloads Wine, DXMT (both LGPL 2.1+) and DXVK (zlib) at install time; Macron's changes to Wine and DXMT are published with their releases.

The Steam bridge (`lsteamclient/`) stays under Valve's Steamworks SDK License, not Macron's, and the repository holds only Macron's patches and the scripts that fetch Valve's source. Valve has not confirmed that redistributing it is allowed ([ValveSoftware/Proton#7801](https://github.com/ValveSoftware/Proton/issues/7801) asks).

[docs/licences.md](docs/licences.md) has every dependency.
