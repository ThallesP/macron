# The Steam hook (`macron steam`)

How Macron switches on Steam Play in Steam for Mac, and how new Steam builds get supported. Back to the [README](../README.md).

The Mac Steam client ships Linux Steam's compatibility-tool code (Steam Play), switched off. The hook switches it on and registers Macron the way Steam expects.

```sh
macron steam status    # which Steam build this is, whether Macron is registered and Steam Play is on
macron steam enable    # switch Steam Play on and make Macron the default tool for every app (AppID 0)
macron steam disable   # put Steam.app and config.vdf back and remove Macron's tool folder
```

All three take `--steam-dir <dir>` (default `~/Library/Application Support/Steam`), `--steam-app <Steam.app>` (default `/Applications/Steam.app`) and `--json`. Quit Steam first: it rewrites `config.vdf` when it exits, so `enable` and `disable` refuse (`STEAM_RUNNING`) while `steam_osx` runs. `steam_osx -shutdown` quits it from a script.

`enable` does two things:

- **Registers the tool.** It writes `compatibilitytools.d/macron/` (`compatibilitytool.vdf`, a version 2 `toolmanifest.vdf` whose command line is `/macron %verb%`, and a link to the `macron` binary, so Steam calls `macron waitforexitandrun <game>`), backs `config.vdf` up to `config.vdf.before-macron`, and maps AppID 0 to `macron`.
- **Switches Steam Play on** (`steamplay/README.md` has the whole story). It copies the switch library to `Steam.app/Contents/MacOS/macron-steamplay.dylib`, sets `DYLD_INSERT_LIBRARIES` and `STEAM_EXTRA_COMPAT_TOOLS_PATHS` in `LSEnvironment` of Steam.app's `Info.plist`, and signs Steam.app ad hoc, because macOS ignores that variable under Valve's hardened-runtime signature. Valve's `Info.plist`, `steam_osx` and `CodeResources` are kept in `~/Library/Application Support/Macron/steam-app-backup`. In the running client the library changes two instructions of `steamclient.dylib` in memory: the one that decides Steam Play is off on a Mac, and the one that makes Steam's Stop button give up on a game that is not a Mac application. It refuses (`STEAM_APP_CHANGED`) a Steam.app into which another tool already loads a library.

`disable` puts Valve's three files back byte for byte when Steam.app is as `enable` left it (Valve's notarised signature then verifies again). If something else changed Steam.app since, it takes only its own settings and library out and signs ad hoc again, and says that Valve's signature needs a reinstall of Steam; if Steam replaced the bundle itself, there is nothing to undo. Because the signature changes, both reset Steam's Accessibility and input-monitoring permissions, so macOS asks again instead of silently refusing.

`enable` only runs on a Steam build it knows: the SHA-256 of `steamclient.dylib` and `steam_osx` in `Steam.AppBundle/Steam/Contents/MacOS/` must match a row of `KnownBuilds` in `internal/steamhook/builds.go`. Anything else exits 125 with `UNKNOWN_STEAM_BUILD`, the observed build id and hashes, and changes nothing. `disable` works on any build, so it still undoes the hook after Steam updates itself. The switch library checks again every time Steam starts, by the build id inside the loaded `steamclient.dylib` (its `LC_UUID`): when Steam has updated itself to a build without a row, it logs `UNKNOWN_STEAM_BUILD` to `~/Library/Application Support/Macron/logs/steamplay.log`, changes nothing, and Steam runs as stock Steam until a Macron that knows the build is installed.

Steam updates itself, so the table has to follow Valve's builds. `cmd/steam-builds` makes the rows from Valve's own update manifest, with no Mac and no account:

```sh
go run ./cmd/steam-builds           # print the KnownBuilds rows of Valve's current Mac build
go run ./cmd/steam-builds --check --write internal/steamhook/builds.go
                                    # exit 1 when a row is missing, and add the missing rows to the table
```

It reads `steam_client_osx` on Valve's update CDN (`client-update.akamai.steamstatic.com`), the manifest Mac clients update from. It downloads `bins_client_osx` and every `steam_osx` package listed there, refuses a zip whose SHA-256 differs from the manifest's `sha2`, and hashes `steamclient.dylib` and each package's `steam_osx`: one row per variant. In the arm64 half of `steamclient.dylib` it also finds the two instructions the switch changes, by what surrounds them (the `"linux"` string and the enabled flag's offset for the first, the `terminate` selector's one caller for the second), and refuses a binary where either is missing or ambiguous (`UNKNOWN_STEAM_CLIENT_CODE`): then a person has to look at what Valve changed. `--header steamplay/builds.h` regenerates the library's table from the rows. Each row names its variant and the package file each hash came from, so anyone can download `https://client-update.akamai.steamstatic.com/<package>` and check it. Only the stable manifest is read; beta clients (`steam_client_publicbeta_osx`) are not covered.

How a new build gets supported:

1. The `Steam builds` workflow runs the tool every day, and on demand. When Valve's current build has a row missing, the run fails, pushes branch `steam-build-<id>` (`main` plus the new rows and the regenerated `steamplay/builds.h`), opens or updates its pull request, and starts the `Steam hook` workflow on that branch. GitHub lets a workflow open pull requests only while Settings > Actions > General > "Allow GitHub Actions to create and approve pull requests" is on; while it is off, the run still pushes the branch and its error links to the page that opens the pull request in one click.
2. The `Steam hook` run installs Steam from Valve's DMG, applies the hook to the new build, restarts Steam and checks that the library switched Steam Play on in the running client, that Steam registered the tool and reached its login window, that a library built without the build's row refuses it, and that `disable` leaves Steam.app byte for byte as Valve shipped it. It also runs on any pull request that changes `builds.go`. It needs no account.
3. Merge the pull request when that run is green. Nothing merges by itself. Old rows stay: people who have not updated yet still run them. The `Steam Play` workflow presses Steam's real Install and Play buttons with the test account (`ci/steam-play/gate2.sh`) every morning on `main` and on demand; run it before cutting the release that carries the new row to people's Macs.

A build Valve no longer lists can still be added by hand: `macron steam status` on a Mac running it prints its build id and hashes.

Valve's manifest lists three `steam_osx` packages for each build, and which one a client runs depends on how it was installed:

- `macos-signed-2` (`steam_osx_macos-signed-2.zip`): what a Steam started from the notarised `/Applications/Steam.app` runs, which is how Valve's DMG installs it. GitHub's runner and Thalles's Mac both had it. The `Steam hook` workflow checks this row on a running client.
- `plain` (`steam_osx.zip`): a different binary for the same build (`c15565c6...` at 1794536281, against `99cc0889...` for the signed one). Its row is in the table, because the evidence is the same as for the signed row short of a running client: Valve's manifest for that build id names it as the build's `steam_osx`, the zip matches the manifest's `sha2`, and it ships with the same `steamclient.dylib`, which holds the compatibility-tool code the hook registers with. What `enable` does does not depend on which `steam_osx` runs: the registration is files outside Steam's bundle, and both instructions the switch changes are in `steamclient.dylib`, which is the same file for both variants. CI cannot check it on a client, because the runner always gets the signed variant (also after Steam.app is signed ad hoc), so this row rests on Valve's manifest alone. Which clients run it is not established.
- `steamchina` (`steam_osx_steamchina.zip`): holds `steamchina_osx` and no `steam_osx`, so it gets no row. A client on it would have no `steam_osx` for the hook to hash, so `enable` stops at `STEAM_NOT_FOUND` and changes nothing (inferred from the package, not seen on a client).

Known builds: `1794536281` (stable, 2026-11-13), variants `macos-signed-2` and `plain`.

