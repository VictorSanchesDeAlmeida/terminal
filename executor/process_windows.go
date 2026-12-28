//go:build windows

package executor

import (
	"os/exec"
	"strconv"
)

// interruptProcessTree does nothing on Windows: the console already delivers
// Ctrl+C to every process attached to it, including the running command.
func interruptProcessTree(cmd *exec.Cmd) {}

// terminateProcessTree does nothing on Windows, which has no SIGTERM.
// The caller follows it with killProcessTree.
func terminateProcessTree(cmd *exec.Cmd) {}

// killProcessTree force-stops the command and everything it started.
func killProcessTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}

	pid := strconv.Itoa(cmd.Process.Pid)
	if err := exec.Command("taskkill", "/T", "/F", "/PID", pid).Run(); err != nil {
		_ = cmd.Process.Kill()
	}
}
