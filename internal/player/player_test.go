package player

import (
	"strings"
	"testing"

	"github.com/ClasherGeek77/spotigo/internal/config"
)

func TestLeanSwitchesDefault(t *testing.T) {
	switches := leanSwitches(config.Config{JSHeapLimitMB: 256})
	if switches["renderer-process-limit"] != "1" {
		t.Fatalf("renderer limit = %q", switches["renderer-process-limit"])
	}
	if switches["js-flags"] != "--max-old-space-size=256" {
		t.Fatalf("js flags = %q", switches["js-flags"])
	}
	_, hasGPU := switches["disable-gpu"]
	if hasGPU {
		t.Fatal("the GPU must stay on unless the config turns it off")
	}
}

func TestLeanSwitchesDisableGPUWhenAsked(t *testing.T) {
	switches := leanSwitches(config.Config{JSHeapLimitMB: 512, DisableGPU: true})
	_, hasGPU := switches["disable-gpu"]
	if !hasGPU {
		t.Fatal("disable-gpu missing although the config asked for it")
	}
}

// TestLeanSwitchesNeverEnableLowEndMode guards a measured regression: on Chrome 128 that mode pins the renderer
// at about 180% CPU and Spotify never paints.
func TestLeanSwitchesNeverEnableLowEndMode(t *testing.T) {
	switches := leanSwitches(config.Config{JSHeapLimitMB: 512})
	for name := range switches {
		if strings.Contains(name, "low-end") {
			t.Fatalf("%s must not be set", name)
		}
	}
}

func TestParseControlURL(t *testing.T) {
	got, err := parseControlURL("49645\n/devtools/browser/cab42307\n")
	if err != nil {
		t.Fatal(err)
	}
	want := "ws://127.0.0.1:49645/devtools/browser/cab42307"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseControlURLRejectsShortFile(t *testing.T) {
	_, err := parseControlURL("49645")
	if err == nil {
		t.Fatal("expected an error for a file with one line")
	}
}

func TestPlanWindows(t *testing.T) {
	app := pageState{isApp: true}
	tab := pageState{}
	popup := pageState{hasOpener: true}
	cases := []struct {
		name      string
		pages     []pageState
		wantApp   int
		wantClose []int
	}{
		{name: "single app window", pages: []pageState{app}, wantApp: 0},
		{name: "stray tab is closed", pages: []pageState{app, tab}, wantApp: 0, wantClose: []int{1}},
		{name: "stray tab before the app", pages: []pageState{tab, app}, wantApp: 1, wantClose: []int{0}},
		{name: "login popup is kept", pages: []pageState{app, popup}, wantApp: 0},
		{name: "popup kept, tab closed", pages: []pageState{popup, app, tab}, wantApp: 1, wantClose: []int{2}},
		{name: "no confirmed app closes nothing", pages: []pageState{tab, tab}, wantApp: -1},
		{name: "no pages", pages: nil, wantApp: -1},
	}
	for _, testCase := range cases {
		plan := planWindows(testCase.pages)
		if plan.app != testCase.wantApp {
			t.Errorf("%s: app = %d, want %d", testCase.name, plan.app, testCase.wantApp)
		}
		if len(plan.close) != len(testCase.wantClose) {
			t.Errorf("%s: close = %v, want %v", testCase.name, plan.close, testCase.wantClose)
			continue
		}
		for index, want := range testCase.wantClose {
			if plan.close[index] != want {
				t.Errorf("%s: close = %v, want %v", testCase.name, plan.close, testCase.wantClose)
			}
		}
	}
}
