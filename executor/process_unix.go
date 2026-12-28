//go:build !windows

package executor

import (
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

func shellCommand(input string) *exec.Cmd {
	return exec.Command("sh", "-c", input)
}

func interruptProcessTree(cmd *exec.Cmd) {
	sendSignalToProcessTree(cmd, syscall.SIGINT)
}

func terminateProcessTree(cmd *exec.Cmd) {
	sendSignalToProcessTree(cmd, syscall.SIGTERM)
}

func killProcessTree(cmd *exec.Cmd) {
	sendSignalToProcessTree(cmd, syscall.SIGKILL)
}

func sendSignalToProcessTree(cmd *exec.Cmd, sig syscall.Signal) {
	if cmd == nil || cmd.Process == nil {
		return
	}

	pids := []int{cmd.Process.Pid}
	pids = append(pids, listDescendantPIDs(cmd.Process.Pid)...)

	for i := len(pids) - 1; i >= 0; i-- {
		_ = syscall.Kill(pids[i], sig)
	}
}

func listDescendantPIDs(rootPID int) []int {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return nil
	}

	visited := map[int]struct{}{}
	var result []int
	queue := []int{rootPID}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		children := listDirectChildren(current)
		for _, child := range children {
			if _, ok := visited[child]; ok {
				continue
			}

			visited[child] = struct{}{}
			result = append(result, child)
			queue = append(queue, child)
		}
	}

	return result
}

func listDirectChildren(pid int) []int {
	cmd := exec.Command("pgrep", "-P", strconv.Itoa(pid))
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Fields(string(output))
	children := make([]int, 0, len(lines))
	for _, line := range lines {
		childPID, convErr := strconv.Atoi(strings.TrimSpace(line))
		if convErr != nil {
			continue
		}
		children = append(children, childPID)
	}

	return children
}
