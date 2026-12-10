//go:build !windows

package process

import "os/exec"

// listProcesses returns one "pid command" line per process.
func listProcesses() (string, error) {
	output, err := exec.Command("/bin/ps", "-axo", "pid=,command=").Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}
