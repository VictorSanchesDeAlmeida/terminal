package executor

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func Execute(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}

	// cd has to change DevShell's own directory, so it runs here and only the
	// rest of the chain goes to the system shell.
	if first, rest, chained := strings.Cut(input, "&&"); chained {
		if parts := strings.Fields(first); len(parts) > 0 && parts[0] == "cd" {
			if changeDirectory(parts) {
				Execute(rest)
			}
			return
		}
	}

	if handleBuiltin(input) {
		return
	}

	cmd := shellCommand(input)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := runWithInterruptSupport(cmd); err != nil {
		fmt.Println("Erro:", err)
	}
}

func runWithInterruptSupport(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}

	sigCh := make(chan os.Signal, 4)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigCh)

	stopForward := make(chan struct{})
	interruptCount := 0
	go func() {
		for {
			select {
			case sig := <-sigCh:
				if sig == os.Interrupt {
					interruptCount++
					interruptProcessTree(cmd)
					if interruptCount > 1 {
						killProcessTree(cmd)
					}
					continue
				}

				terminateProcessTree(cmd)
				time.Sleep(300 * time.Millisecond)
				killProcessTree(cmd)
			case <-stopForward:
				return
			}
		}
	}()

	err := cmd.Wait()
	close(stopForward)

	return err
}

func PromptPrefix() string {
	currentDir, err := os.Getwd()
	if err != nil {
		return "devshell >> "
	}

	return currentDir + " >> "
}

func handleBuiltin(input string) bool {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return true
	}

	switch parts[0] {
	case "exit", "quit":
		os.Exit(0)
		return true
	case "pwd":
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Println("Erro:", err)
			return true
		}
		fmt.Println(cwd)
		return true
	case "cd":
		changeDirectory(parts)
		return true
	case "clear":
		fmt.Print("\033[H\033[2J")
		return true
	}

	return false
}

func changeDirectory(parts []string) bool {
	target, err := resolveCdTarget(parts)
	if err == nil {
		err = os.Chdir(target)
	}
	if err != nil {
		fmt.Println("Erro:", err)
		return false
	}

	return true
}

func resolveCdTarget(parts []string) (string, error) {
	if len(parts) == 1 || parts[1] == "~" {
		return os.UserHomeDir()
	}

	target := parts[1]

	if strings.HasPrefix(target, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		target = filepath.Join(home, strings.TrimPrefix(target, "~/"))
	}

	return target, nil
}
