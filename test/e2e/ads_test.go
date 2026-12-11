//go:build e2e

package e2e

import (
	"os"
	"strings"
	"testing"
)

// maxNoopSeconds is the longest an ad may play once the ad blocker replaced it with the 1 second noop video.
const maxNoopSeconds = 2.0

// TestAdBlockerChain runs the whole chain once and checks each link. Every check reports on its own, so one run
// says which link broke instead of stopping at the first. Run it with `make e2e`.
func TestAdBlockerChain(t *testing.T) {
	extensionDir := os.Getenv(extensionEnv)
	if extensionDir == "" {
		t.Skipf("%s is not set; `make e2e` fetches the extension and sets it", extensionEnv)
	}
	site := newMockSite(t, extensionDir)
	fixture := startChrome(t, site, extensionDir)
	result, err := fixture.runScenario()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("scenario result: %+v", result)
	t.Logf("ad files that reached the ad CDN (none = every ad request was redirected or refused): %v",
		site.adRequests())
	checkScenarioIsValid(t, result)
	checkHooksArePresentBeforeThePage(t, result)
	checkAdsAreDetected(t, result)
	checkDetectedRulesAreActive(t, fixture)
	checkAnnouncedAdIsReplaced(t, result)
	checkUnannouncedAdIsReplaced(t, result)
}

// checkScenarioIsValid guards the test itself: without a controlling service worker the bug cannot show.
func checkScenarioIsValid(t *testing.T, result scenarioResult) {
	if !result.ServiceWorkerControlled {
		t.Fatal("the mock page is not controlled by a service worker, so this run proves nothing")
	}
}

// checkHooksArePresentBeforeThePage: Spotify opens its dealer socket in its first script. A hook that is injected
// after the load event never sees that socket, so no player state ever reaches the detector.
func checkHooksArePresentBeforeThePage(t *testing.T, result scenarioResult) {
	if !result.HookedSocket {
		t.Error("the dealer websocket opened by the page's first script was not hooked: " +
			"the ad blocker must be injected before the page's own scripts (document_start, main world)")
	}
}

// checkAdsAreDetected: both the websocket path and the playback-state fetch path must publish their ad file ids.
func checkAdsAreDetected(t *testing.T, result scenarioResult) {
	if !strings.Contains(result.AdContentIDs, "adfile-ws") {
		t.Errorf("ad id from the dealer websocket was not detected, ad_content_id = %q", result.AdContentIDs)
	}
	if !strings.Contains(result.AdContentIDs, "adfile-fetch") {
		t.Errorf("ad id from the playback-state fetch was not detected, ad_content_id = %q", result.AdContentIDs)
	}
}

// checkDetectedRulesAreActive: ids that were detected must end up as active session rules in the extension's worker.
// A detection written while the worker is still starting produces no storage event for it, so without a catch-up at
// worker start the rules stay stored but never active, and the ad is only saved by the static rules.
func checkDetectedRulesAreActive(t *testing.T, fixture *chromeFixture) {
	state, err := fixture.waitForSessionRules()
	if err != nil {
		t.Errorf("reading the extension's worker: %v", err)
		return
	}
	t.Logf("extension worker state: %+v", state)
	if state.SessionRules == 0 {
		t.Errorf("detected ads were stored as %d rules but no session rule is active", state.StoredRules)
	}
}

// checkAnnouncedAdIsReplaced: an ad whose id the detector read is replaced by a session rule with the noop video.
func checkAnnouncedAdIsReplaced(t *testing.T, result scenarioResult) {
	requireNoopPlays(t, "announced ad", result.AnnouncedAd)
}

// checkUnannouncedAdIsReplaced: an ad the detector never saw must still be replaced, by the static rules. This is the
// link that failed in the field: the static rule redirected to a chrome-extension:// URL, and Chrome refuses that
// redirect (net::ERR_UNSAFE_REDIRECT) for a page controlled by a service worker, so the ad never loaded and the
// player sat on "Advertisement" forever.
func checkUnannouncedAdIsReplaced(t *testing.T, result scenarioResult) {
	requireNoopPlays(t, "unannounced ad", result.UnannouncedAd)
}

func requireNoopPlays(t *testing.T, name string, outcome mediaOutcome) {
	if !outcome.OK {
		t.Errorf("%s did not load: %s", name, outcome.Error)
		return
	}
	if outcome.Duration > maxNoopSeconds {
		t.Errorf("%s was not replaced by the noop video, it lasts %.1fs", name, outcome.Duration)
	}
}
