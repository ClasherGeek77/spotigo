package player

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"github.com/ClasherGeek77/spotigo/internal/config"
)

// parseControlURL turns the content of Chrome's DevToolsActivePort file (port on line one, browser path on line
// two) into the websocket URL that rod connects to.
func parseControlURL(content string) (string, error) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) < 2 {
		return "", fmt.Errorf("unexpected DevToolsActivePort content %q", content)
	}
	return "ws://127.0.0.1:" + strings.TrimSpace(lines[0]) + strings.TrimSpace(lines[1]), nil
}

// attachToRunning connects to an already running spotigo Chrome through the DevToolsActivePort file that Chrome
// writes into the profile directory, without starting or restarting anything.
func attachToRunning(cfg config.Config) (*rod.Browser, error) {
	data, err := os.ReadFile(filepath.Join(cfg.ProfileDir, "DevToolsActivePort"))
	if err != nil {
		return nil, fmt.Errorf("spotigo does not seem to be running: %w", err)
	}
	controlURL, err := parseControlURL(string(data))
	if err != nil {
		return nil, err
	}
	browser := newBrowser(controlURL)
	err = browser.Connect()
	if err != nil {
		return nil, err
	}
	return browser, nil
}

// Shot saves a PNG of the running player's window content and prints the window bounds Chrome reports.
func Shot(cfg config.Config, outputPath string, out io.Writer) error {
	browser, err := attachToRunning(cfg)
	if err != nil {
		return err
	}
	pages, err := browser.Pages()
	if err != nil {
		return err
	}
	if len(pages) == 0 {
		return fmt.Errorf("no window open")
	}
	page := pages[0]
	request := &proto.PageCaptureScreenshot{Format: proto.PageCaptureScreenshotFormatPng}
	data, err := page.Screenshot(false, request)
	if err != nil {
		return err
	}
	err = os.WriteFile(outputPath, data, 0o644)
	if err != nil {
		return err
	}
	describePage(page, out)
	fmt.Fprintf(out, "saved %d bytes to %s\n", len(data), outputPath)
	return nil
}

func describePage(page *rod.Page, out io.Writer) {
	info, err := page.Info()
	if err == nil {
		fmt.Fprintf(out, "title: %s\nurl: %s\n", info.Title, info.URL)
	}
	window, err := proto.BrowserGetWindowForTarget{TargetID: page.TargetID}.Call(page)
	if err == nil {
		fmt.Fprintf(out, "window: %dx%d at %d,%d state=%s\n", window.Bounds.Width, window.Bounds.Height,
			window.Bounds.Left, window.Bounds.Top, window.Bounds.WindowState)
	}
}

// focusRunningWindow restores and focuses the app window of the running player. It only attaches and never closes
// the browser: closing a rod connection would quit Chrome.
func focusRunningWindow(cfg config.Config) {
	browser, err := attachToRunning(cfg)
	if err != nil {
		log.Printf("could not attach to the running player: %v", err)
		return
	}
	pages, err := browser.Pages()
	if err != nil {
		log.Printf("could not list the running player's windows: %v", err)
		return
	}
	for _, page := range pages {
		if isAppWindow(page) {
			focusAppWindow(page)
			return
		}
	}
}
