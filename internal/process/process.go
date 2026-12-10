// Package process finds the running player's Chrome and raises its window instead of starting a second copy.
package process

import (
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	raiseAttempts = 10
	raiseWait     = time.Second
)

// RunningChromePID returns the main Chrome process that owns the given profile, or 0 when none is running.
func RunningChromePID(profileDir string) int {
	listing, err := listProcesses()
	if err != nil {
		log.Printf("could not list processes: %v", err)
		return 0
	}
	return FindProfileOwner(listing, profileDir)
}

// FindProfileOwner picks the main Chrome process (not a --type= helper) that was started with the profile, from
// "pid command" lines as printed by ps. It returns 0 when there is none.
func FindProfileOwner(listing string, profileDir string) int {
	marker := "--user-data-dir=" + profileDir
	for _, line := range strings.Split(listing, "\n") {
		if !strings.Contains(line, marker) {
			continue
		}
		if strings.Contains(line, "--type=") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err == nil {
			return pid
		}
	}
	return 0
}

// RaiseRunning brings the already running player to the front, waiting briefly because the other instance may
// still be starting Chrome.
func RaiseRunning(profileDir string) {
	for attempt := 0; attempt < raiseAttempts; attempt++ {
		pid := RunningChromePID(profileDir)
		if pid != 0 {
			BringToFront(pid)
			return
		}
		time.Sleep(raiseWait)
	}
}
