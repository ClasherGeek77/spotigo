package player

import (
	"strings"
	"testing"
	"time"
)

var watchStart = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func onAd(position string) adSample {
	return adSample{OnAd: true, Position: position}
}

func music() adSample {
	return adSample{OnAd: false, Position: "1:23"}
}

// sampleAt is one sample taken the given number of seconds after the start of the timeline.
type sampleAt struct {
	seconds int
	sample  adSample
}

func feed(watch *adWatch, timeline []sampleAt) (reports []time.Duration) {
	for _, step := range timeline {
		now := watchStart.Add(time.Duration(step.seconds) * time.Second)
		stuck, report := watch.observe(step.sample, now)
		if report {
			reports = append(reports, stuck)
		}
	}
	return reports
}

func TestAdWatchReportsAFrozenAdOnceAfterTheLimit(t *testing.T) {
	var watch adWatch
	timeline := []sampleAt{
		{0, onAd("0:00")}, {5, onAd("0:00")}, {10, onAd("0:00")}, {25, onAd("0:00")},
		{30, onAd("0:00")}, {35, onAd("0:00")}, {60, onAd("0:00")},
	}
	reports := feed(&watch, timeline)
	if len(reports) != 1 {
		t.Fatalf("reports = %v, want exactly one", reports)
	}
	if reports[0] != 30*time.Second {
		t.Fatalf("reported after %s, want 30s", reports[0])
	}
}

func TestAdWatchIgnoresAnAdThatKeepsMoving(t *testing.T) {
	var watch adWatch
	timeline := []sampleAt{
		{0, onAd("0:00")}, {5, onAd("0:05")}, {10, onAd("0:10")}, {15, onAd("0:15")},
		{20, onAd("0:20")}, {25, onAd("0:25")}, {40, onAd("0:40")},
	}
	reports := feed(&watch, timeline)
	if len(reports) != 0 {
		t.Fatalf("reports = %v, want none for a playing ad", reports)
	}
}

func TestAdWatchIgnoresMusic(t *testing.T) {
	var watch adWatch
	timeline := []sampleAt{{0, music()}, {40, music()}, {80, music()}}
	reports := feed(&watch, timeline)
	if len(reports) != 0 {
		t.Fatalf("reports = %v, want none while music plays", reports)
	}
}

func TestAdWatchRestartsTheClockWhenTheAdEnds(t *testing.T) {
	var watch adWatch
	timeline := []sampleAt{
		{0, onAd("0:00")}, {20, onAd("0:00")}, {25, music()}, {30, onAd("0:00")}, {50, onAd("0:00")},
	}
	reports := feed(&watch, timeline)
	if len(reports) != 0 {
		t.Fatalf("reports = %v, the second ad has only been frozen for 20s", reports)
	}
}

func TestAdWatchReportsASecondStuckAdSeparately(t *testing.T) {
	var watch adWatch
	timeline := []sampleAt{
		{0, onAd("0:00")}, {30, onAd("0:00")}, {35, music()}, {40, onAd("0:00")}, {70, onAd("0:00")},
	}
	reports := feed(&watch, timeline)
	if len(reports) != 2 {
		t.Fatalf("reports = %v, want one for each stuck ad", reports)
	}
}

func TestDescribeStuckAdNamesWhatTheBlockerSaw(t *testing.T) {
	blind := describeStuckAd(30*time.Second, adSample{OnAd: true, Position: "0:00", ServiceWorker: true})
	if !strings.Contains(blind, "ad ids detected: none") {
		t.Errorf("a detector that saw nothing must say so: %s", blind)
	}
	if !strings.Contains(blind, "service worker controls the page: true") {
		t.Errorf("the service worker state must be in the line: %s", blind)
	}
	seen := describeStuckAd(30*time.Second, adSample{OnAd: true, Position: "0:00", AdIDs: `["abc"]`})
	if !strings.Contains(seen, `ad ids detected: ["abc"]`) {
		t.Errorf("detected ids must be in the line: %s", seen)
	}
}
