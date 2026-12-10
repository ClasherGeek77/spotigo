// Package player starts Chrome as the single standalone Spotify window, keeps it that way, and reports what the
// page sees. It is the only package that talks to the browser (through go-rod).
package player

import (
	"log"
	"os"
	"runtime"
	"strconv"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/launcher/flags"

	"github.com/ClasherGeek77/spotigo/internal/bundle"
	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/platform"
	"github.com/ClasherGeek77/spotigo/internal/useragent"
)

const (
	windowSize       = "1100,760"
	baseDisableFlags = "TranslateUI"
	leanDisableFlags = "TranslateUI,OptimizationHints,MediaRouter,AutofillServerCommunication," +
		"InterestFeedContentSuggestions"
)

// leanSwitches are Chrome flags that trade a little polish for memory. All of them can be turned off with
// "lean_flags": false in the config.
//
// enable-low-end-device-mode is deliberately absent: measured on Chrome 128 / Catalina it pins the renderer at
// about 180% CPU and Spotify never paints (blank window, DevTools screenshots hang).
func leanSwitches(cfg config.Config) map[string]string {
	switches := map[string]string{
		"renderer-process-limit": "1",
		"disable-features":       leanDisableFlags,
		"js-flags":               "--max-old-space-size=" + strconv.Itoa(cfg.JSHeapLimitMB),
	}
	if cfg.DisableGPU {
		switches["disable-gpu"] = ""
	}
	return switches
}

// newLauncher builds the Chrome command line: a standalone app window on the start URL with the extension loaded.
func newLauncher(cfg config.Config) *launcher.Launcher {
	chrome := launcher.New()
	chrome.Bin(resolveChrome(cfg))
	chrome.UserDataDir(cfg.ProfileDir)
	chrome.Headless(false)
	chrome.Leakless(false)
	// rod's defaults are made for automation; these three break a music player.
	chrome.Delete("enable-automation")
	chrome.Delete("disable-background-networking")
	chrome.Delete("use-mock-keychain")
	if bundle.BundledChrome() != "" {
		// the cloned app has its own identity, so it must not touch the real Chrome's Keychain item
		chrome.Set("use-mock-keychain")
	}
	injectReopenGuard(chrome)
	if runtime.GOOS == platform.Linux {
		// no desktop keyring prompt: the profile holds only the Spotify cookie, which Chrome stores itself
		chrome.Set("password-store", "basic")
	}
	// the process-wide user agent also covers workers; client hints are layered on top through CDP
	chrome.Set("user-agent", useragent.Build(cfg.SpoofChromeMajor))
	// rod hides the first window and turns site isolation off; this app needs the window and keeps isolation on.
	chrome.Delete("no-startup-window")
	chrome.Delete("disable-site-isolation-trials")
	chrome.Set("disable-features", baseDisableFlags)
	// --app=<start url> gives the standalone PWA-style window (no tab strip, no URL bar). Starting on about:blank
	// and navigating afterwards leaves the app scope, so Chrome pops open a normal tabbed window instead.
	chrome.Set("app", cfg.StartURL)
	chrome.Set("window-size", windowSize)
	chrome.Set("disable-session-crashed-bubble")
	chrome.Set("hide-crash-restore-bubble")
	chrome.Set("no-default-browser-check")
	extension := bundle.ExtensionDir(cfg)
	chrome.Set("load-extension", extension)
	chrome.Set("disable-extensions-except", extension)
	if cfg.LeanFlags {
		for name, value := range leanSwitches(cfg) {
			setFlag(chrome, name, value)
		}
	}
	return chrome
}

// injectReopenGuard loads the Dock-click fix into Chrome when the app bundle ships it. A Dock click on the running
// app would otherwise make Chrome open a New Tab window (see macos/reopenguard). rod replaces Chrome's whole
// environment when it is set, so the current environment is passed along.
func injectReopenGuard(chrome *launcher.Launcher) {
	library := bundle.ReopenGuard()
	if library == "" {
		return
	}
	environment := append(os.Environ(), "DYLD_INSERT_LIBRARIES="+library)
	chrome.Env(environment...)
}

// resolveChrome picks the Chrome to run: the clone inside the app bundle, else the configured path, else whatever
// Chrome or Chromium rod can find on this system (PATH, Program Files, /usr/bin, /Applications).
func resolveChrome(cfg config.Config) string {
	configured := bundle.ChromeBin(cfg)
	_, err := os.Stat(configured)
	if err == nil {
		return configured
	}
	found, hasChrome := launcher.LookPath()
	if !hasChrome {
		return configured
	}
	log.Printf("Chrome not found at %s, using %s", configured, found)
	return found
}

// setFlag sets a Chrome switch; an empty value means a plain boolean switch like --disable-gpu.
func setFlag(chrome *launcher.Launcher, name string, value string) {
	if value == "" {
		chrome.Set(flags.Flag(name))
		return
	}
	chrome.Set(flags.Flag(name), value)
}

// newBrowser connects rod without its default device emulation. By default rod forces every page it touches to a
// 1280x800 laptop viewport, which ignores the real window size: the page is laid out wider than the window and gets
// clipped instead of responding to resizes.
func newBrowser(controlURL string) *rod.Browser {
	return rod.New().NoDefaultDevice().ControlURL(controlURL)
}
