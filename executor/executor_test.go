package executor

import (
	"bytes"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

// The child process inherits the output pipe, so Wait only returns once the
// whole tree is gone, not just the shell that started it.
func TestKillProcessTreeStopsChildren(t *testing.T) {
	cmd := exec.Command("sh", "-c", "sleep 60 & wait")
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", "ping -n 60 127.0.0.1")
	}

	var output bytes.Buffer
	cmd.Stdout = &output

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	time.Sleep(500 * time.Millisecond) // let the shell start its child
	killProcessTree(cmd)

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("process tree still running after killProcessTree")
	}
}
