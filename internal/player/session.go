package player

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"

	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/profile"
)

const (
	firstPageTimeout = 20 * time.Second
	identifyTimeout  = 10 * time.Second
	pollInterval     = 500 * time.Millisecond
	closeCheckPeriod = 3 * time.Second
	killDelay        = 500 * time.Millisecond
)

// session is a running Chrome plus the rod handle that controls it.
type session struct {
	chrome  *launcher.Launcher
	browser *rod.Browser
	page    *rod.Page
}

// startSession prepares the profile, starts Chrome as the standalone app window and begins guarding it.
func startSession(cfg config.Config) (*session, error) {
	err := profile.Prepare(cfg)
	if err != nil {
		return nil, err
	}
	chrome := newLauncher(cfg)
	controlURL, err := chrome.Launch()
	if err != nil {
		return nil, fmt.Errorf("launching Chrome: %w", err)
	}
	browser := newBrowser(controlURL)
	err = browser.Connect()
	if err != nil {
		return nil, err
	}
	err = spoofEveryPage(browser, cfg)
	if err != nil {
		return nil, err
	}
	_, err = waitForFirstPage(browser, firstPageTimeout)
	if err != nil {
		abort(browser, chrome)
		return nil, err
	}
	first := keepOnlyAppWindow(browser, identifyTimeout)
	applyUserAgent(browser, first.TargetID, cfg)
	go keepSingleWindow(browser, chrome.PID())
	go watchAds(first)
	err = first.Navigate(cfg.StartURL)
	if err != nil {
		abort(browser, chrome)
		return nil, err
	}
	return &session{chrome: chrome, browser: browser, page: first}, nil
}

func abort(browser *rod.Browser, chrome *launcher.Launcher) {
	_ = browser.Close()
	stopChrome(chrome)
}

// close ends the session and Chrome.
func (current *session) close() {
	abort(current.browser, current.chrome)
}

// waitForFirstPage polls until Chrome has created its app window, which can lag behind the debugger connection.
func waitForFirstPage(browser *rod.Browser, limit time.Duration) (*rod.Page, error) {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		pages, err := browser.Pages()
		if err == nil && len(pages) > 0 {
			return pages[0], nil
		}
		time.Sleep(pollInterval)
	}
	return nil, fmt.Errorf("chrome opened no window within %s; targets: %s", limit, describeTargets(browser))
}

func describeTargets(browser *rod.Browser) string {
	targets, err := proto.TargetGetTargets{}.Call(browser)
	if err != nil {
		return "unavailable: " + err.Error()
	}
	var parts []string
	for _, target := range targets.TargetInfos {
		parts = append(parts, string(target.Type)+" "+target.URL)
	}
	return strings.Join(parts, " | ")
}

// waitUntilWindowsClosed returns once no page is open for two checks in a row, so closing the Spotify window
// also ends Chrome instead of leaving it idling in memory.
func waitUntilWindowsClosed(browser *rod.Browser) {
	emptyChecks := 0
	for emptyChecks < 2 {
		time.Sleep(closeCheckPeriod)
		pages, err := browser.Pages()
		if err != nil {
			return
		}
		if len(pages) == 0 {
			emptyChecks++
		} else {
			emptyChecks = 0
		}
	}
}

// stopChrome ends the Chrome process but, unlike rod's Cleanup, keeps the profile directory (login, Widevine).
func stopChrome(chrome *launcher.Launcher) {
	time.Sleep(killDelay)
	chrome.Kill()
	log.Printf("chrome stopped")
}
