# Architecture

spotigo is one binary that starts Chrome as a standalone app window on Spotify and keeps it that way.

## Flow of `spotigo run`

1. `cmd/spotigo` sets up logging and calls `cli.Execute`.
2. `cli` loads the config, refreshes the presented Chrome version (at most every 12 h) and calls `player.Run`.
3. `player.Run` takes the instance lock (`internal/instance`). A second launch never starts a second Chrome: it restores
   and focuses the running window (`internal/process`) and exits.
4. `profile.Prepare` clears saved sessions, sets the browser prefs and copies the Widevine CDM into the dedicated profile.
5. `player` starts Chrome with `--app=<start url>` and the extension, connects over the DevTools protocol, applies the
   spoofed user agent and client hints to every page, and starts the window guard.

## Package rules

- `cmd/` holds wiring only. All behaviour lives in `internal/` so it can be tested.
- One concern per package, small public surface, doc comment on every package.
- Anything that differs per operating system goes through `internal/platform` or a build-tagged file
  (`*_darwin.go`, `*_linux.go`, `*_windows.go`, `*_unix.go`). Platform functions take the OS as an argument so every
  platform is testable on any machine.
- Only `internal/player` imports go-rod's browser control.

## Decisions

| decision | why |
|---|---|
| `--app=<url>` window instead of installing a PWA | a PWA lives inside the user's everyday browser, so restarting the browser restarts the player; spotigo runs its own Chrome and profile and is independent of it. It also works the same on every platform, needs no UI action, keeps the extension and the user agent control. `PWA.install` exists in Chrome's protocol but is not served over the WebSocket debug port in Chrome 128, and an installed PWA would be a separate app without the extension. |
| standard library `flag` and a command table, not cobra | six small subcommands; no extra dependency in a tool that loads a browser and an ad blocker. |
| go-rod `NoDefaultDevice()` | by default rod forces a 1280x800 viewport on every page, so the page ignores the real window size and is clipped. |
| no `--enable-low-end-device-mode` | measured on Chrome 128 / Catalina: the renderer spins at about 180% CPU and Spotify never paints. |
| Dock-click fix as an injected library (`macos/reopenguard`) | Chrome's reopen handler opens a New Tab window whenever no visible tabbed window exists, and the app window does not count. Chrome has no setting for it, and closing the stray window afterwards still shows it. The library replaces that one handler in memory; no Chrome file on disk is modified. |
| window guard for Cmd+T / Cmd+N / menu "New Window" | these commands cannot be disabled without patching Chrome further, so any tabbed window is closed again. Windows a page opened itself (login popups) are kept. |
| Blockify is fetched at a pinned commit and patched, not copied into this repository | it is PolyForm Noncommercial code owned by its authors; spotigo's own code stays separate, and pinning the commit keeps builds reproducible. `scripts/fetch-extension.sh` clones upstream, checks out the pin, and applies `patches/blockify-spotify-only.patch`. |
| the ad blocker's hooks run at `document_start` in the main world, and its static rules redirect ad audio to an `https://` file | Spotify's service worker controls the page, and Chrome refuses a redirect to a `chrome-extension://` URL there; hooks injected after the load event miss the dealer socket the page opens first. `make e2e` reproduces both against a mock. |
| incognito disabled by preference | greys out "New Incognito Window" in Chrome's menus. |

## Spoofed identity

`internal/platform.IdentityFor` returns the user agent token, client-hints platform and `navigator.platform` for the
running OS, so the user agent, `Sec-CH-UA-*` headers and `navigator.userAgentData` always agree. The version number is
spoofed (Spotify judges the browser by it); the engine stays what is installed.

## macOS app bundle

`scripts/build-app.sh` makes an APFS clone of the installed Chrome, rebrands it (name, icon, bundle id), puts the Go
launcher at `Contents/MacOS/Spotigo`, bundles the extension and `libspotigo_reopenguard.dylib`, and re-signs the outer
executables ad hoc. Constraints that shaped it: Widevine verifies only `Google Chrome Framework` and
`libwidevinecdm.dylib` (never touched), and any Info.plist edit invalidates Chrome's own signature, hence the ad hoc
re-sign without the hardened runtime (which is also what lets the Dock-click library load).
