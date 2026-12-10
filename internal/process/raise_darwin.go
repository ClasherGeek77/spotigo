//go:build darwin

package process

import (
	"fmt"
	"log"
	"os/exec"
)

// BringToFront raises the window of an already running player.
func BringToFront(pid int) {
	script := fmt.Sprintf(
		`tell application "System Events" to set frontmost of (first process whose unix id is %d) to true`,
		pid,
	)
	err := exec.Command("/usr/bin/osascript", "-e", script).Run()
	if err != nil {
		log.Printf("could not raise the window of pid %d: %v", pid, err)
	}
}
