//go:build e2e

package e2e

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

const (
	chromeEnv    = "SPOTIGO_E2E_CHROME"
	extensionEnv = "SPOTIGO_E2E_EXTENSION"
	startURL     = "https://open.spotify.com/"
	resultWait   = 60 * time.Second
	resultPoll   = 500 * time.Millisecond
	resultScript = `() => window.mockResult ? JSON.stringify(window.mockResult) : ""`
)

// mediaOutcome is what a media element made of one ad file.
type mediaOutcome struct {
	OK       bool    `json:"ok"`
	Duration float64 `json:"duration"`
	Error    string  `json:"error"`
}

// scenarioResult is what the mock page reports after it ran the whole scenario.
type scenarioResult struct {
	ServiceWorkerControlled bool         `json:"serviceWorkerControlled"`
	HookedSocket            bool         `json:"hookedSocket"`
	WSFrames                int          `json:"wsFrames"`
	AdContentIDs            string       `json:"adContentIds"`
	AnnouncedAd             mediaOutcome `json:"announcedAd"`
	UnannouncedAd           mediaOutcome `json:"unannouncedAd"`
}

// chromeFixture is a headless Chrome with the extension loaded and every host name pointed at the mock.
type chromeFixture struct {
	chrome  *launcher.Launcher
	browser *rod.Browser
}

// close stops Chrome; the temporary profile is removed by t.TempDir.
func (fixture *chromeFixture) close() {
	_ = fixture.browser.Close()
	fixture.chrome.Kill()
}

// startChrome launches headless Chrome (the new headless mode, the one that runs extensions) against the mock.
func startChrome(t *testing.T, site *mockSite, extensionDir string) *chromeFixture {
	chrome := launcher.New()
	chrome.Bin(chromeBinary())
	chrome.UserDataDir(t.TempDir())
	chrome.Headless(false)
	chrome.Set("headless", "new")
	chrome.Leakless(false)
	chrome.Delete("enable-automation")
	chrome.Set("use-mock-keychain")
	chrome.Set("password-store", "basic")
	chrome.Set("disable-gpu")
	chrome.Set("ignore-certificate-errors-spki-list", site.spkiHash())
	chrome.Set("host-resolver-rules", "MAP * 127.0.0.1:"+site.port()+", EXCLUDE 127.0.0.1")
	chrome.Set("load-extension", extensionDir)
	chrome.Set("disable-extensions-except", extensionDir)
	controlURL, err := chrome.Launch()
	if err != nil {
		t.Fatalf("launching Chrome: %v", err)
	}
	browser := rod.New().NoDefaultDevice().ControlURL(controlURL)
	err = browser.Connect()
	if err != nil {
		chrome.Kill()
		t.Fatalf("connecting to Chrome: %v", err)
	}
	fixture := &chromeFixture{chrome: chrome, browser: browser}
	t.Cleanup(fixture.close)
	return fixture
}

func chromeBinary() string {
	configured := os.Getenv(chromeEnv)
	if configured != "" {
		return configured
	}
	found, hasChrome := launcher.LookPath()
	if !hasChrome {
		return ""
	}
	return found
}

// runScenario opens the mock player and waits for the page to finish its checks.
func (fixture *chromeFixture) runScenario() (scenarioResult, error) {
	page, err := fixture.browser.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return scenarioResult{}, fmt.Errorf("opening a page: %w", err)
	}
	err = page.Navigate(startURL)
	if err != nil {
		return scenarioResult{}, fmt.Errorf("opening the mock player: %w", err)
	}
	return waitForResult(page)
}

func waitForResult(page *rod.Page) (scenarioResult, error) {
	deadline := time.Now().Add(resultWait)
	for time.Now().Before(deadline) {
		evaluated, err := page.Eval(resultScript)
		if err == nil && evaluated.Value.Str() != "" {
			return parseResult(evaluated.Value.Str())
		}
		time.Sleep(resultPoll)
	}
	return scenarioResult{}, errors.New("the mock page did not finish its scenario in time")
}

func parseResult(raw string) (scenarioResult, error) {
	var result scenarioResult
	err := json.Unmarshal([]byte(raw), &result)
	if err != nil {
		return scenarioResult{}, fmt.Errorf("reading the scenario result: %w", err)
	}
	return result, nil
}
