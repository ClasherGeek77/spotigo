//go:build windows

package process

import (
	"fmt"
	"os/exec"
)

// listCommand prints one "pid command line" row per process through PowerShell, in the same shape ps uses.
const listCommand = `Get-CimInstance Win32_Process | ForEach-Object { "$($_.ProcessId) $($_.CommandLine)" }`

// listProcesses returns one "pid command" line per process.
func listProcesses() (string, error) {
	output, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", listCommand).Output()
	if err != nil {
		return "", fmt.Errorf("running powershell: %w", err)
	}
	return string(output), nil
}
