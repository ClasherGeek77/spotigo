//go:build windows

package process

import (
	"fmt"
	"log"
	"os/exec"
)

// raiseScript restores and focuses the main window of a process id through user32.
const raiseScript = `
Add-Type -Namespace Spotigo -Name Native -MemberDefinition '
[DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr window, int command);
[DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr window);'
$window = (Get-Process -Id %d).MainWindowHandle
[Spotigo.Native]::ShowWindow($window, 9) | Out-Null
[Spotigo.Native]::SetForegroundWindow($window) | Out-Null
`

// BringToFront raises the window of an already running player.
func BringToFront(pid int) {
	script := fmt.Sprintf(raiseScript, pid)
	err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script).Run()
	if err != nil {
		log.Printf("could not raise the window of pid %d: %v", pid, err)
	}
}
