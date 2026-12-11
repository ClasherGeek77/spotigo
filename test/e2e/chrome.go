//go:build e2e

package e2e

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

const (
	chromeEnv       = "SPOTIGO_E2E_CHROME"
	extensionEnv    = "SPOTIGO_E2E_EXTENSION"
	startURL        = "https://open.spotify.com/"
	resultWait      = 60 * time.Second
	resultPoll      = 500 * time.Millisecond
	sessionRuleWait = 15 * time.Second
	resultScript    = `() => window.mockResult ? JSON.stringify(window.mockResult) : ""`

	// extensionStateScript runs in the extension's service worker and reports what the detector handed over to it.
	extensionStateScript = `(async () => {
		const sessionRules = await chrome.declarativeNetRequest.getSessionRules();
		const stored = await chrome.storage.local.get(["newRules"]);
		return JSON.stringify({sessionRules: sessionRules.length, storedRules: (stored.newRules || []).length});
	})()`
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

// extensionState is what the extension's service worker holds: the rules the detector stored and the session rules
// that are active.
type extensionState struct {
	SessionRules int `json:"sessionRules"`
	StoredRules  int `json:"storedRules"`
}

// workerState asks the extension's service worker which rules it holds. It only reads.
func (fixture *chromeFixture) workerState() (extensionState, error) {
	targets, err := proto.TargetGetTargets{}.Call(fixture.browser)
	if err != nil {
		return extensionState{}, fmt.Errorf("listing targets: %w", err)
	}
	for _, target := range targets.TargetInfos {
		if isExtensionWorker(target) {
			return fixture.evaluateIn(target.TargetID)
		}
	}
	return extensionState{}, errors.New("the extension's service worker is not running")
}

func isExtensionWorker(target *proto.TargetTargetInfo) bool {
	if target.Type != proto.TargetTargetInfoTypeServiceWorker {
		return false
	}
	return strings.HasPrefix(target.URL, "chrome-extension://")
}

func (fixture *chromeFixture) evaluateIn(targetID proto.TargetTargetID) (extensionState, error) {
	worker, err := fixture.browser.PageFromTarget(targetID)
	if err != nil {
		return extensionState{}, fmt.Errorf("attaching to the worker: %w", err)
	}
	evaluated, err := proto.RuntimeEvaluate{
		Expression:    extensionStateScript,
		AwaitPromise:  true,
		ReturnByValue: true,
	}.Call(worker)
	if err != nil {
		return extensionState{}, fmt.Errorf("evaluating in the worker: %w", err)
	}
	var state extensionState
	err = json.Unmarshal([]byte(evaluated.Result.Value.Str()), &state)
	if err != nil {
		return extensionState{}, fmt.Errorf("reading the worker state: %w", err)
	}
	return state, nil
}

// waitForSessionRules polls until the worker has active session rules or the wait is over, and returns the last state.
func (fixture *chromeFixture) waitForSessionRules() (extensionState, error) {
	deadline := time.Now().Add(sessionRuleWait)
	var state extensionState
	var err error
	for time.Now().Before(deadline) {
		state, err = fixture.workerState()
		if err == nil && state.SessionRules > 0 {
			return state, nil
		}
		time.Sleep(resultPoll)
	}
	return state, err
}
