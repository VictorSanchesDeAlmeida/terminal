//go:build windows

package executor

import (
	"os/exec"
	"strconv"
	"syscall"
)

// shellCommand passes the line to cmd untouched. Go's default escaping turns
// quotes into \", which cmd does not understand, so git commit -m "two words"
// would reach git as two separate arguments.
func shellCommand(input string) *exec.Cmd {
	cmd := exec.Command("cmd")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd /S /C "` + input + `"`}
	return cmd
}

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
