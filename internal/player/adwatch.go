package player

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-rod/rod"
)

const (
	adWatchInterval  = 5 * time.Second
	adStuckAfter     = 30 * time.Second
	adWatchMaxErrors = 3

	// adSampleScript looks at the player once. It uses only markers that do not depend on the UI language: the ad
	// link and the ad companion card Blockify itself keys on, and the playback position text.
	adSampleScript = `() => JSON.stringify({
		onAd: !!document.querySelector('a[data-context-item-type="ad"], [data-testid="ad-companion-card"]'),
		position: (document.querySelector('[data-testid="playback-position"]') || {}).textContent || "",
		adIds: document.body ? (document.body.getAttribute("ad_content_id") || "") : "",
		serviceWorker: !!(navigator.serviceWorker && navigator.serviceWorker.controller),
	})`
)

// adSample is what one look at the player shows.
type adSample struct {
	OnAd          bool   `json:"onAd"`
	Position      string `json:"position"`
	AdIDs         string `json:"adIds"`
	ServiceWorker bool   `json:"serviceWorker"`
}

// adWatch decides, sample by sample, whether the player is stuck on an ad. It holds no browser, so tests can feed it
// samples with made-up times.
type adWatch struct {
	position string
	since    time.Time
	reported bool
}

// observe takes the next sample. It returns how long the ad has shown the same position, and true exactly once per
// stuck ad: the moment that duration reaches adStuckAfter. An ad that is paused by the user looks the same as one
// that never loaded, so the report only says "stuck", and the log line names the pause as a possible reason.
func (watch *adWatch) observe(sample adSample, now time.Time) (time.Duration, bool) {
	if !sample.OnAd {
		watch.reset()
		return 0, false
	}
	moved := sample.Position != watch.position
	if moved || watch.since.IsZero() {
		watch.position = sample.Position
		watch.since = now
		watch.reported = false
		return 0, false
	}
	stuck := now.Sub(watch.since)
	if stuck < adStuckAfter {
		return stuck, false
	}
	if watch.reported {
		return stuck, false
	}
	watch.reported = true
	return stuck, true
}

func (watch *adWatch) reset() {
	watch.position = ""
	watch.since = time.Time{}
	watch.reported = false
}

// describeStuckAd is the log line for a stuck ad. It says what the ad blocker had and had not done, which is what
// told the causes apart when this first happened: no ad ids means the detector never saw the ad, ids with a frozen
// position means the replacement did not take effect.
func describeStuckAd(stuck time.Duration, sample adSample) string {
	ids := sample.AdIDs
	if ids == "" {
		ids = "none"
	}
	return fmt.Sprintf("stuck on an ad for %s at position %q (ad ids detected: %s, service worker controls the page: %t);"+
		" the ad blocker is not replacing this ad, or the ad is paused;"+
		" `make e2e` in the spotigo repository checks the chain",
		stuck.Round(time.Second), sample.Position, ids, sample.ServiceWorker)
}

// watchAds looks at the page every few seconds and logs once when an ad does not move on. It only reports, it never
// touches the player. It ends when the page cannot be read several times in a row, which means the window is gone.
func watchAds(page *rod.Page) {
	var watch adWatch
	failures := 0
	for failures < adWatchMaxErrors {
		time.Sleep(adWatchInterval)
		sample, err := readAdSample(page)
		if err != nil {
			failures++
			continue
		}
		failures = 0
		stuck, report := watch.observe(sample, time.Now())
		if report {
			log.Print(describeStuckAd(stuck, sample))
		}
	}
}

func readAdSample(page *rod.Page) (adSample, error) {
	evaluated, err := page.Eval(adSampleScript)
	if err != nil {
		return adSample{}, err
	}
	var sample adSample
	err = json.Unmarshal([]byte(evaluated.Value.Str()), &sample)
	if err != nil {
		return adSample{}, fmt.Errorf("reading the ad sample: %w", err)
	}
	return sample, nil
}
