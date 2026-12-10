package player

import (
	"log"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"github.com/ClasherGeek77/spotigo/internal/process"
)

const (
	evalTimeout      = 3 * time.Second
	identifyInterval = 500 * time.Millisecond
	guardInterval    = 700 * time.Millisecond
)

// pageState is what the window guard needs to know about one page.
type pageState struct {
	isApp     bool
	hasOpener bool
}

// windowPlan says which page is the app window and which pages must be closed.
type windowPlan struct {
	app   int
	close []int
}

// planWindows decides what to do with the open pages. The first standalone page is the app window. Every other
// page is closed unless another page opened it itself (Spotify's Google/Facebook/Apple login popups must keep
// working); windows the user opens by hand (Cmd+T, Cmd+N, Dock menu, File menu) have no opener. When no page is
// confirmed to be the app window nothing is closed, so a slow page can never take the player down with it.
func planWindows(pages []pageState) windowPlan {
	plan := windowPlan{app: -1}
	var others []int
	for index, page := range pages {
		if plan.app == -1 && page.isApp {
			plan.app = index
			continue
		}
		if page.hasOpener {
			continue
		}
		others = append(others, index)
	}
	if plan.app == -1 {
		return plan
	}
	plan.close = others
	return plan
}

// isAppWindow tells the standalone app window (opened by --app, no tab strip) from a normal tabbed browser window.
func isAppWindow(page *rod.Page) bool {
	result, err := page.Timeout(evalTimeout).Eval(`() => window.matchMedia("(display-mode: standalone)").matches`)
	if err != nil {
		return false
	}
	return result.Value.Bool()
}

// openedByAnotherPage is true for popups a page opened itself.
func openedByAnotherPage(page *rod.Page) bool {
	info, err := page.Info()
	if err != nil {
		return false
	}
	return info.OpenerID != ""
}

// closeOtherWindows closes every page the plan marks as stray. It returns the app page (nil when no page is
// confirmed to be the app window) and how many pages it closed.
func closeOtherWindows(browser *rod.Browser) (*rod.Page, int) {
	pages, err := browser.Pages()
	if err != nil {
		return nil, 0
	}
	states := make([]pageState, 0, len(pages))
	for _, page := range pages {
		state := pageState{isApp: isAppWindow(page), hasOpener: openedByAnotherPage(page)}
		states = append(states, state)
	}
	plan := planWindows(states)
	if plan.app == -1 {
		return nil, 0
	}
	for _, index := range plan.close {
		closePage(pages[index])
	}
	return pages[plan.app], len(plan.close)
}

func closePage(page *rod.Page) {
	log.Printf("closing extra window %s", page.TargetID)
	err := page.Close()
	if err != nil {
		log.Printf("could not close extra window: %v", err)
	}
}

// keepOnlyAppWindow waits until the app window is identified, closing any tabbed window next to it, and falls back
// to the first page when that never works within the limit.
func keepOnlyAppWindow(browser *rod.Browser, limit time.Duration) *rod.Page {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		appPage, _ := closeOtherWindows(browser)
		if appPage != nil {
			return appPage
		}
		time.Sleep(identifyInterval)
	}
	pages, _ := browser.Pages()
	return pages[0]
}

// focusAppWindow restores the app window if it is minimized and brings it to the front.
//
// Chrome only counts normal tabbed windows as "visible", so a Dock click on the running app makes it open a new
// window even though the app window is open. That window is closed by the guard; this is what the user wanted.
func focusAppWindow(page *rod.Page) {
	window, err := proto.BrowserGetWindowForTarget{TargetID: page.TargetID}.Call(page)
	if err == nil && window.Bounds.WindowState == proto.BrowserWindowStateMinimized {
		restore := proto.BrowserSetWindowBounds{
			WindowID: window.WindowID,
			Bounds:   &proto.BrowserBounds{WindowState: proto.BrowserWindowStateNormal},
		}
		err = restore.Call(page)
		if err != nil {
			log.Printf("could not restore the minimized window: %v", err)
		}
	}
	_, err = page.Activate()
	if err != nil {
		log.Printf("could not focus the app window: %v", err)
	}
}

// newTabURL is what Chrome opens for a Dock click on the running app, Cmd+T, Cmd+N and the Dock menu.
const newTabURL = "chrome://newtab/"

// guardWaker reacts to pages the moment Chrome creates them.
//
// Chrome only counts visible tabbed windows as "real", so a Dock click on the running app makes its reopen handler
// open a New Tab window even though the app window is open. Chrome 128 gives no way to stop that, so the window is
// closed straight from the page-created event (one DevTools call, no page listing or evaluation first), which keeps
// it on screen for a fraction of a second at most. The guard loop is then woken to focus the real window.
type guardWaker struct {
	browser *rod.Browser
	wake    chan bool
}

func (waker guardWaker) onTargetCreated(event *proto.TargetTargetCreated) {
	if event.TargetInfo.Type != proto.TargetTargetInfoTypePage {
		return
	}
	handled := false
	if event.TargetInfo.URL == newTabURL && event.TargetInfo.OpenerID == "" {
		handled = closeNewTab(waker.browser, event.TargetInfo.TargetID)
	}
	select {
	case waker.wake <- handled:
	default:
	}
}

// closeNewTab closes a New Tab page by its target id and reports whether Chrome accepted it.
func closeNewTab(browser *rod.Browser, targetID proto.TargetTargetID) bool {
	_, err := proto.TargetCloseTarget{TargetID: targetID}.Call(browser)
	if err != nil {
		log.Printf("could not close the new tab window right away: %v", err)
		return false
	}
	log.Printf("closed new tab window %s", targetID)
	return true
}

// keepSingleWindow runs for the whole session and closes every normal Chrome window or tab that is not the
// standalone app window: New Tab / New Window from the keyboard, menu bar or Dock menu, a Dock click on the running
// app, a restored session, an extension. New Tab pages are closed from the page-created event; anything else is
// found when a page is created and by a 700 ms safety-net check. It ends when Chrome goes away. After a stray window
// was closed the real window is restored and focused, and Chrome (chromePID) is raised at the OS level too: closing
// the key window makes macOS hand focus back to the app the user came from.
func keepSingleWindow(browser *rod.Browser, chromePID int) {
	waker := guardWaker{browser: browser, wake: make(chan bool, 1)}
	waitForEvents := browser.EachEvent(waker.onTargetCreated)
	go waitForEvents()
	for {
		strayHandled := false
		select {
		case strayHandled = <-waker.wake:
		case <-time.After(guardInterval):
		}
		_, err := browser.Pages()
		if err != nil {
			return
		}
		appPage, closed := closeOtherWindows(browser)
		if appPage != nil && (closed > 0 || strayHandled) {
			focusAppWindow(appPage)
			process.BringToFront(chromePID)
		}
	}
}
