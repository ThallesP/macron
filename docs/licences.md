# Licences

Every dependency, its licence, and how Macron uses it. Back to the [README](../README.md).

| Dependency | Licence | Used as |
|---|---|---|
| Wine (Gcenx/macOS_Wine_builds 11.21) | LGPL 2.1+ | downloaded at install time, unmodified |
| Wine 11.21 `wineserver`, `winemac.so`, `opengl32.so`, `winecoreaudio.so`, `wined3d.dll`, `opengl32.dll`, `wow64cpu.dll`, `wineboot.exe` and `avrt.dll` with Macron's patches (this repository's `runtime-wine-11.21-macron.16` release, built by `runtime/wine/build-overlay.sh`) | LGPL 2.1+ | downloaded at install time: `winemac.so` into the DXMT tree, the others into both trees; source and patches are published with the release (runtime/wine/patches/README.md says what each patch is for) |
| DXMT 0.80 (3Shain/dxmt) | LGPL 2.1+ | downloaded at install time; the modules Macron patches are then replaced by the ones below |
| DXMT 0.80 `d3d11.dll`, `winemetal.dll` and `dxgi.dll` (i386 and x86_64), `nvngx.dll` (x86_64) and `winemetal.so` with Macron's patches (this repository's `runtime-dxmt-0.80-macron.2` release, built by `runtime/dxmt/build.sh`; two of the patches are from mavrik-engine, LGPL 2.1+, and one follows Mullion, LGPL 2.1) | LGPL 2.1+ | downloaded at install time into the DXMT tree only; the patches, the patched source files and DXMT's licence are in the archive and the release. They stop DXMT from keeping every shader a game creates in its parsed form (docs/overwatch-memory.md), shorten the queue of frames between a game's input and the screen (docs/perf/latency.md), and let a game's DLSS reach MetalFX (runtime/dxmt/README.md) |
| LLVM 15.0.7 (llvm/llvm-project), linked statically into `winemetal.so` as DXMT's own build does | Apache 2.0 with LLVM exceptions | built from source by `runtime/dxmt/build.sh`; its licence is in the archive as `LLVM-LICENSE.TXT` |
| DXVK-macOS 1.10.3-20230507 (Gcenx/DXVK-macOS) | zlib | downloaded at install time, unmodified (the `dxvk` backend) |
| Mesa 26.1.8 for Windows (pal1000/mesa-dist-win) | MIT | downloaded on Windows runners for OpenGL references, and by macron when `MACRON_OPENGL=llvmpipe` |
| Go standard library | BSD 3-Clause | built into macron and macron-check |
| Steam for Mac (Valve) | proprietary | installed by the `Steam hook` and `Steam Play` workflows to test against; never redistributed, the repo keeps only file hashes, build ids and the addresses of two instructions |
| NotProton (NotProtonNot/NotProton) | GPL-3.0 | read as the reference for how Steam Play is switched on in Steam for Mac; none of its source is in this repository (`steamplay/` is Macron's own code) |
| Proton's `lsteamclient` (ValveSoftware/Proton, tag `proton-11.0-2e`, commit `bc896217ffcd67f892f952b010f898fe7bd0f0a1`), ported in `lsteamclient/` | Steamworks SDK License (`lsteamclient/LICENSE`, Valve's file), not the BSD 3-Clause of Proton's top level. The `lsteamclient/` folder and everything built from it stay under Valve's licence, not Macron's. As NotProton does, the repository keeps only Macron's patches and the scripts that fetch Valve's source and the Steamworks SDK headers it carries at build time, checked by digest; Valve's source is never committed. Valve has not confirmed that redistribution is allowed: ValveSoftware/Proton issue #7801 asks and is open | built from source at build time; the built DLLs and Unix library are to ship as their own release asset (`steam-bridge-*`), not in the LGPL Wine overlay |
| Proton's `steam_helper` (same commit), ported in `steam_helper/` | BSD 3-Clause (`steam_helper/LICENSE`, Proton's `LICENSE.proton`) | fetched and patched at build time like `lsteamclient`; `steam.exe` ships in the same asset |
| Steamworks SDK 1.65 `steam_api.dll` and `steam_api64.dll` (Valve's `redistributable_bin`, taken from Steamworks.NET at commit `ea51b029`) | Steamworks SDK License, which allows redistributing `redistributable_bin` | downloaded by `tools/steam-api-probe/build.sh` to test the bridge, checked by SHA-256; never committed |

Macron itself has no licence yet (see PROGRESS.md, "Needs Thalles").

