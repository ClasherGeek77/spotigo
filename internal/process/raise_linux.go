//go:build linux

package process

import (
	"log"
	"os/exec"
	"strconv"
)

// BringToFront raises the window of an already running player with xdotool or wmctrl, whichever is installed.
// Pure Wayland sessions do not allow one program to raise another's window, so there it only logs.
func BringToFront(pid int) {
	pidText := strconv.Itoa(pid)
	xdotool, err := exec.LookPath("xdotool")
	if err == nil {
		err = exec.Command(xdotool, "search", "--onlyvisible", "--pid", pidText, "windowactivate").Run()
		if err != nil {
			log.Printf("xdotool could not raise the window of pid %d: %v", pid, err)
		}
		return
	}
	wmctrl, err := exec.LookPath("wmctrl")
	if err == nil {
		err = exec.Command(wmctrl, "-a", "Spotify").Run()
		if err != nil {
			log.Printf("wmctrl could not raise the Spotify window: %v", err)
		}
		return
	}
	log.Printf("install xdotool or wmctrl to let spotigo raise the running window (pid %d)", pid)
}
