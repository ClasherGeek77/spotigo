//go:build !darwin && !linux && !windows

package process

import "log"

// BringToFront cannot raise a window on this system; the running player just keeps its place.
func BringToFront(pid int) {
	log.Printf("raising the window of pid %d is not implemented on this system", pid)
}
