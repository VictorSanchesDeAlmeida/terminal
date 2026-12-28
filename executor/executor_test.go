package executor

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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

// runAndCapture runs a line through Execute and returns what it printed.
func runAndCapture(t *testing.T, input string) string {
	t.Helper()

	file, err := os.Create(filepath.Join(t.TempDir(), "output.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	original := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = original }()

	Execute(input)

	content, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestExecuteRunsEveryChainedCommand(t *testing.T) {
	output := runAndCapture(t, "echo first && echo second")

	if !strings.Contains(output, "first") || !strings.Contains(output, "second") {
		t.Fatalf("expected both commands to run, got %q", output)
	}
}

func TestExecuteContinuesChainAfterCd(t *testing.T) {
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	if err := os.Mkdir(filepath.Join(parent, "project"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(parent); err != nil {
		t.Fatal(err)
	}
	// Leave the temporary folder before it is removed; Windows requires it.
	t.Cleanup(func() { _ = os.Chdir(original) })

	output := runAndCapture(t, "cd project && echo done")

	if !strings.Contains(output, "done") {
		t.Fatalf("expected the command after cd to run, got %q", output)
	}
	if current, _ := os.Getwd(); filepath.Base(current) != "project" {
		t.Fatalf("expected to stay in project, got %q", current)
	}
}

func TestExecuteStopsChainWhenCdFails(t *testing.T) {
	output := runAndCapture(t, "cd missing-folder && echo done")

	if strings.Contains(output, "done") {
		t.Fatalf("expected the chain to stop, got %q", output)
	}
}

func TestExecuteKeepsQuotedArgumentsTogether(t *testing.T) {
	t.Setenv("DEVSHELL_PRINT_ARGS", "1")

	output := runAndCapture(t, fmt.Sprintf(`"%s" -test.run=TestPrintArgs -- "two words"`, os.Args[0]))

	if !strings.Contains(output, "[two words]") {
		t.Fatalf("expected a single quoted argument, got %q", output)
	}
}

// TestPrintArgs is not a real test: the test above runs it as a child process
// to see which arguments the system shell delivers.
func TestPrintArgs(t *testing.T) {
	if os.Getenv("DEVSHELL_PRINT_ARGS") != "1" {
		t.Skip("helper process")
	}

	for _, arg := range os.Args[1:] {
		fmt.Printf("[%s]\n", arg)
	}
}
