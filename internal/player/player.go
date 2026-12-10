package player

import (
	"fmt"
	"io"
	"log"
	"time"

	"github.com/go-rod/rod/lib/proto"

	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/instance"
	"github.com/ClasherGeek77/spotigo/internal/process"
)

// Run starts the player and blocks until its window is closed. A second launch never starts a second Chrome: it
// raises the window of the one that is already running.
func Run(cfg config.Config) error {
	dir, err := config.Dir()
	if err != nil {
		return err
	}
	lock, err := instance.Acquire(dir)
	if err != nil {
		log.Printf("instance lock unavailable, continuing without it: %v", err)
	}
	if err == nil && lock == nil {
		log.Printf("another spotigo is starting or running, not starting a second one")
		raiseExisting(cfg, true)
		return nil
	}
	defer lock.Release()
	existing := process.RunningChromePID(cfg.ProfileDir)
	if existing != 0 {
		log.Printf("spotigo is already running (Chrome pid %d), bringing it to the front", existing)
		raiseExisting(cfg, false)
		return nil
	}
	current, err := startSession(cfg)
	if err != nil {
		return err
	}
	log.Printf("spotigo running, Chrome pid %d, spoofing Chrome %d", current.chrome.PID(), cfg.SpoofChromeMajor)
	waitUntilWindowsClosed(current.browser)
	current.close()
	return nil
}

// raiseExisting shows the window of the player that is already running: it restores the window if it was
// minimized and focuses it through the running Chrome, then raises the application at the OS level. waitForStart is
// true when the other instance may still be starting Chrome.
func raiseExisting(cfg config.Config, waitForStart bool) {
	if waitForStart {
		process.RaiseRunning(cfg.ProfileDir)
	}
	focusRunningWindow(cfg)
	pid := process.RunningChromePID(cfg.ProfileDir)
	if pid != 0 {
		process.BringToFront(pid)
	}
}

// Check starts the player, waits, prints what the page sees and what extension targets exist, then exits.
func Check(cfg config.Config, wait time.Duration, out io.Writer) error {
	current, err := startSession(cfg)
	if err != nil {
		return err
	}
	defer current.close()
	time.Sleep(wait)
	fmt.Fprintf(out, "chrome pid: %d\n", current.chrome.PID())
	err = current.page.WaitLoad()
	if err != nil {
		fmt.Fprintf(out, "wait load: %v\n", err)
	}
	result, err := current.page.Eval(pageReportScript)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, result.Value.Str())
	targets, err := proto.TargetGetTargets{}.Call(current.browser)
	if err != nil {
		return err
	}
	for _, target := range targets.TargetInfos {
		fmt.Fprintf(out, "target %-15s %s\n", target.Type, target.URL)
	}
	return nil
}

// pageReportScript returns what the page sees about the browser identity, as one JSON line.
const pageReportScript = `() => JSON.stringify({
	url: location.href,
	title: document.title,
	userAgent: navigator.userAgent,
	brands: navigator.userAgentData ? navigator.userAgentData.brands : null,
	platform: navigator.platform,
	widevine: typeof navigator.requestMediaKeySystemAccess,
})`
