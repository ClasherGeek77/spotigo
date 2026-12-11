# spotigo

Spotify web player as a single standalone Chrome window: no tab strip, no address bar, one window. A small Go program
([go-rod](https://github.com/go-rod/rod)) starts Chrome in app mode with the
[Blockify](https://github.com/dhanur2/spotify-ad-blocker-extension-blockify) ad blocker loaded, and presents a current
Chrome version so Spotify does not nag about an outdated browser.

[![ci](https://github.com/ClasherGeek77/spotigo/actions/workflows/ci.yml/badge.svg)](https://github.com/ClasherGeek77/spotigo/actions/workflows/ci.yml)
[![licence: MIT](https://img.shields.io/badge/licence-MIT-blue.svg)](LICENSE)

![spotigo running on macOS 10.15: one standalone window, no tabs, no address bar](docs/images/spotigo-window.png)

*A real window from the author's machine (logged out, so only Spotify's public home page shows).*

| platform | status |
|---|---|
| macOS 10.15, Intel | **tested end to end** (details below) |
| macOS, Apple Silicon | builds; unit tests pass in CI on GitHub's macOS runner; app **not run** |
| Linux (amd64, arm64) | builds; unit tests pass in CI on Ubuntu; installer written; app **not run** |
| Windows (amd64) | builds; unit tests pass in CI on Windows; installer written; app **not run** |

It needs Google Chrome (or Chromium). Go is only needed to build; see `go.mod` (Go 1.22 is the last Go that runs on
macOS 10.15).

## Why not just install it as a PWA?

Chrome can install open.spotify.com as an app (a PWA), and that is the obvious way to get a window without tabs. The
author tried it and went another way, for one practical reason: **a PWA is tied to your browser.** It runs inside the
same browser and profile you browse with, so when the browser needs a restart (an update, a crash, a stuck tab) the
Spotify PWA restarts too, and the music stops.

spotigo is built to be one self-contained launch instead:

- It starts its **own Chrome process with its own profile** (`~/.spotigo/profile`). Restarting, updating or killing your
  everyday browser does not touch the player, and the player never touches your browser's tabs or logins.
- Everything the player needs comes up together in that one launch: the single standalone window, the Blockify ad
  blocker, the presented Chrome version, and the rules that keep it one window. Nothing depends on how your browser is
  set up.
- It stays cross-platform and scriptable: no clicking through an install dialog, and no extra app shim to keep in sync.
  (Chrome 128, the last version for macOS 10.15, also does not serve the DevTools `PWA.install` command that would
  automate it.)

## Ad blocking: Blockify

The ads are blocked by **[Blockify](https://github.com/dhanur2/spotify-ad-blocker-extension-blockify)**
([getblockify.com](https://getblockify.com/)), an open-source Manifest V3 ad blocker for Spotify's web player. spotigo
loads it into its own Chrome profile. The author uses spotigo with Blockify every day and finds that it blocks the ads on
the web player well. That is daily use, not a benchmark: nothing here measures how many real ads get through. All credit
for the ad blocking goes to the Blockify authors.

spotigo does not redistribute Blockify. `make extension` (also run by `make app` and by both installers when needed)
downloads it from its own repository at a pinned commit and applies one small patch,
[`patches/blockify-spotify-only.patch`](patches/blockify-spotify-only.patch), which:

- limits it to Spotify's hosts (upstream asks for access to every site);
- switches off the path that applies rules fetched from Blockify's CDN, so only the rules shipped in the package run;
- stops it opening a tab on install or update (spotigo has its own single window);
- fixes what stopped it working on Spotify's current web player, found when a stuck "Advertisement" never moved on
  (see [Why an ad could get stuck](#why-an-ad-could-get-stuck)).

Blockify is under the PolyForm Noncommercial License 1.0.0 (the `LICENSE` in the downloaded copy), so using it is for
noncommercial purposes only.

### Why an ad could get stuck

The player sat on "Advertisement" at 0:00 and never moved on. Three defects together caused it, a fourth took away the
safety net, and `make e2e` (below) checks the first three:

1. **Ad replacement used a redirect Chrome refuses.** Blockify's generic rules redirect ad audio to a file inside the
   extension. Spotify's service worker controls the page, and for such a page Chrome rejects a redirect to a
   `chrome-extension://` URL (`net::ERR_UNSAFE_REDIRECT`). The ad file never loaded, so the player waited for it
   forever. spotigo adds static rules that redirect Spotify's ad audio to the `https://` noop file instead, which
   Chrome accepts.
2. **The detector was blind.** Blockify read the player state through hooks on `WebSocket` and `fetch`, injected after the
   page's load event plus 1.5 s. Spotify opens its dealer socket and takes its own `fetch` earlier, so the hooks saw
   nothing and no ad was ever detected. The hooks now run at `document_start` in the page's own world, ahead of every
   Spotify script, and they also see messages of a page that subscribes with `addEventListener`.
3. **A detection could be stored but never applied.** The detector hands the ad ids to the extension's service worker
   through a storage change. A change written while the worker is still starting produces no event for it, so the rules
   stayed in storage. The worker now installs the stored rules when it starts, and in one atomic call.
4. **The fallback blocker died silently.** Spotify moved from webpack to rspack (`window.rspackChunk`), so the fallback
   threw on a missing `window.webpackChunkclient_web`. It now looks for either, and on rspack, which exposes no module
   cache, it stays off instead of running the first 500 module factories. The fallback therefore does not work on the
   current player yet; the three fixes above are what keep ads out.

spotigo also watches for this at run time. Every 5 s it looks at the player; when an ad shows the same playback position
for 30 s it writes one line to `~/.spotigo/spotigo.log` that says what the ad blocker had seen, for example
`stuck on an ad for 30s at position "0:00" (ad ids detected: none, service worker controls the page: true)`. It only
reports; it never touches the player. A paused ad looks the same, and the line says so.

## Licence

spotigo's own code is released under the [MIT License](LICENSE). Blockify is a separate work under its own licence (above)
and is not part of this repository. The one exception inside this repository is
[`patches/blockify-spotify-only.patch`](patches/blockify-spotify-only.patch): it quotes small excerpts of Blockify's code
as context, so it falls under Blockify's licence, not MIT.

## Does it really work? A real run

Everything in this section was run on the author's machine, not written from memory.

| | |
|---|---|
| machine | MacBook Air (Intel, `x86_64`), 8 GB RAM |
| OS | macOS 10.15.7 Catalina (end of life) |
| engine | Google Chrome 128.0.6613.138, the last Chrome that runs on macOS 10.15 |
| Go | go1.22.12 |

### `spotigo check`: what the page itself sees

`check` starts the player, waits, then asks the page about its browser identity. This was run in an isolated folder
(`SPOTIGO_HOME`, see below) so it did not touch the author's normal profile:

```console
$ SPOTIGO_HOME=$(mktemp -d) spotigo check 25
copying Widevine CDM into the spotigo profile
chrome pid: 24649
{"url":"https://open.spotify.com/",
 "title":"Spotify - Web Player: Listen to Music, Podcasts, and Audiobooks Online",
 "userAgent":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/160.0.0.0 Safari/537.36",
 "brands":[{"brand":"Not;A=Brand","version":"99"},{"brand":"Chromium","version":"160"},{"brand":"Google Chrome","version":"160"}],
 "platform":"MacIntel",
 "widevine":"function"}
target service_worker  https://open.spotify.com/service-worker.js
target service_worker  chrome-extension://dbkcdpoofpangfcfbnipgkfglhkggffe/background.js
target page            https://open.spotify.com/
target iframe          https://www.google.com/recaptcha/enterprise/anchor?ar=1&k=...
chrome stopped
```

(The JSON is wrapped here for reading and the log timestamps are left out; the tool prints the JSON on one line.)

What each part shows:

- **The real engine is Chrome 128** (`Google Chrome 128.0.6613.138`), but the page is told **Chrome 160** in the user
  agent, in the `Sec-CH-UA` brands and in `navigator.userAgentData`, and all three agree. That is what stops Spotify's
  "unsupported browser" nag.
- **`widevine: "function"`**: the Widevine DRM module Spotify needs for audio is available.
- **`chrome-extension://…/background.js`**: the ad-blocker extension is loaded (the id differs per install).
- **Exactly one `page` target**: one window, no stray tabs.
- The `recaptcha` iframe is Spotify's own.
- `chrome stopped` and no leftover processes afterwards (checked with `pgrep`).

### What was verified by hand, and how to repeat it

| behaviour | what was done on the author's machine |
|---|---|
| one standalone window, no tab strip or address bar | screenshot above; `check` reports one page target |
| layout follows the window size | the page's `innerWidth` equalled the window width and followed a resize from 1100 to 800 px (the DevTools viewport override that go-rod applies by default is turned off) |
| "macOS 11 or later" banner hidden | present before the fix, absent in the screenshot |
| a second launch never starts a second Chrome | `open Spotigo.app` twice plus a direct `spotigo` start, all at once: one Chrome, one window |
| **Dock click on the running app opens nothing** | six real Dock clicks (via `System Events`) with another app in front: **no `chrome://newtab/` target was created** in any of them, and Spotigo came to the front in five (in the first click of the first round the previous app stayed in front; that did not recur); with the window minimized, one click restored it, still one window |
| incognito disabled | "New Incognito Window" is greyed out in Chrome's File menu (`enabled` = false) |
| `Cmd+T`, `Cmd+N`, File ▸ New Window | these cannot be switched off in Chrome 128, so the window guard closes the stray window again; it can be on screen for a moment |
| loaded only where needed | the Dock-click library is mapped in Chrome's browser process only, and is not inherited by Chrome's helper processes |

### Automated checks

```console
$ make check
vet darwin/amd64 ok   vet darwin/arm64 ok   vet linux/amd64 ok   vet linux/arm64 ok   vet windows/amd64 ok
go test ./...         63 tests, 0 failures
```

Statement coverage per package: useragent 91%, platform 88%, profile 85%, instance 80%, config 78%, bundle 77%,
cli 60%, process 38%, logging 42%, **player 7%**. The `player` package drives a real browser, so what can be tested
without one is a pure function (`planWindows`, `parseControlURL`, `leanSwitches`); the rest of it is covered by the real
runs above, not by unit tests.

### `make e2e`: the ad blocker against a mock Spotify

```console
$ make e2e
extension ready in /var/folders/.../extension
    ads_test.go:27: scenario result: {ServiceWorkerControlled:true HookedSocket:true WSFrames:1 AdContentIDs:["adfile-fetch","adfile-ws"] AnnouncedAd:{OK:true Duration:1.06 ...} UnannouncedAd:{OK:true Duration:1.06 ...}}
    ads_test.go:73: extension worker state: {SessionRules:14 StoredRules:14}
--- PASS: TestAdBlockerChain
```

It fetches the pinned Blockify with the patch, loads it into headless Chrome and opens a mock `open.spotify.com` that
has what mattered in the field: a service worker controlling the page, a dealer websocket and a playback-state request
opened by the page's first script, and ad audio that only plays when the ad blocker replaces it. It needs a Chrome
(`SPOTIGO_E2E_CHROME`, otherwise the one rod finds). Run against the patch before this fix it fails on every link;
taking out the static rules, the early hooks, the websocket-listener fix or the worker's start-up catch-up each makes the
matching check fail. It proves the mechanism against a mock, not against real ads. The rspack guard of the fallback is
not covered by it.

### What was not verified

- On Linux, Windows and Apple Silicon the app itself was never started. GitHub Actions runs the unit tests and the
  lint on Ubuntu, Windows and macOS (Apple Silicon) and they pass, but that does not exercise Chrome, the installers or
  the window handling. Reports from those systems are welcome.
- `golangci-lint` runs in CI only; it cannot be installed on the macOS 10.15 machine, so `make lint` skips it locally.
- Ad blocking on real Spotify is the author's experience from daily use of Blockify; nothing here measures how many real
  ads get through. `make e2e` checks the mechanism against a mock only.

### Repeat it yourself

`SPOTIGO_HOME` moves spotigo's whole folder (config, profile, log, lock) somewhere else, so a test run never touches
your normal login:

```sh
git clone https://github.com/ClasherGeek77/spotigo && cd spotigo
make build
export SPOTIGO_HOME=$(mktemp -d)
make extension
bin/spotigo check 25
```

Do not fake this by overriding `HOME`: on macOS Chrome then cannot find your login keychain and shows a
"Keychain Not Found" dialog.

## Install

| platform | command | result |
|---|---|---|
| any | `make build` then `make extension` | `bin/spotigo`, and Blockify fetched into `~/.spotigo/extension` |
| macOS | `make app` (`scripts/build-app.sh`) | `~/Applications/Spotigo.app` (Launchpad, Spotlight, Dock) |
| Linux | `scripts/install-linux.sh` | `~/.local/bin/spotigo`, icon, application-menu entry |
| Windows | `powershell -ExecutionPolicy Bypass -File scripts\install-windows.ps1` | `%LOCALAPPDATA%\Spotigo`, Start Menu shortcut |

`make app` and both installers fetch Blockify themselves (they need `git` and a network connection once). `make cross`
builds binaries for macOS, Linux and Windows into `dist/`. `make app` needs Chrome in `/Applications` and, for the
Dock-click fix, `clang` (Xcode command line tools).

## Use

```sh
spotigo              # start the player (a second start raises the running window)
spotigo check 25     # show what the page sees (user agent, client hints, extension), then exit
spotigo upgrade-ua   # present the newest stable Chrome version now
spotigo shot out.png # screenshot the running window
spotigo version
spotigo help
```

Config is `~/.spotigo/config.json`, created on first run (`spotigo config` prints it). Paths for Chrome and the Widevine
CDM default per operating system; the extension defaults to `~/.spotigo/extension` (`make extension` puts Blockify
there). Set `"extension_dir"` to use another folder, or leave it empty to run without the ad blocker. The profile (your login) lives in
`~/.spotigo/profile`, the log in `~/.spotigo/spotigo.log`. `SPOTIGO_HOME` replaces `~/.spotigo`.

The presented Chrome version follows Google's newest stable release (asked at most every 12 hours, offline keeps the
last one). `"disable_auto_ua": true` freezes it.

## Develop

```sh
make help     # every target
make check    # gofmt, 120-column limit, go vet on all five platforms, golangci-lint if installed, tests
make e2e      # the real ad blocker in a real Chrome against a mock Spotify (needs Chrome)
make cover    # coverage summary
```

Layout (details in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)):

```
cmd/spotigo/        the binary: wiring only
internal/cli/       command table and dispatch
internal/player/    Chrome launch, window guard, check and shot
internal/config/    ~/.spotigo/config.json
internal/useragent/ the presented browser identity and its auto-refresh
internal/platform/  everything that differs between macOS, Windows and Linux
internal/profile/   profile preparation, Chrome prefs
internal/instance/  single-instance lock
internal/process/   find and raise the running window
internal/bundle/    files inside Spotigo.app
internal/logging/   log file
internal/version/   build version (set with -ldflags)
patches/            the patch applied to Blockify
test/e2e/           end-to-end check of the ad blocker against a mock Spotify (build tag e2e)
macos/reopenguard/  Objective-C fix for the Dock click (macOS only)
scripts/            installers
tools/icon/         draws the app icon
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [docs/CODE-STYLE.md](docs/CODE-STYLE.md). Report security problems as
described in [SECURITY.md](SECURITY.md).
