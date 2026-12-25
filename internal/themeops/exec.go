package themeops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	cmdWaitDelay     = 2 * time.Second
	maxDiagnosticLen = 200
)

type cmdResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type cmdRunner func(ctx context.Context, dir string, args []string, timeout time.Duration) (cmdResult, error)

func execProcessGroup(
	ctx context.Context,
	env []string,
	dir string,
	args []string,
	timeout time.Duration,
	stdout, stderr io.Writer,
) (int, error) {
	if len(args) == 0 {
		return -1, errors.New("empty command")
	}
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(tctx, args[0], args[1:]...) //nolint:gosec // G204: callers pass fixed repository or pinned commands.
	if env != nil {
		cmd.Env = env
	}
	cmd.Dir = dir
	cmd.Stdin = nil
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// Kill the process group while the leader PID is still unreaped to avoid post-wait PGID reuse races.
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = cmdWaitDelay
	err := cmd.Run()
	if tctx.Err() != nil {
		return -1, fmt.Errorf("%s: %w", filepath.Base(args[0]), tctx.Err())
	}
	if err == nil {
		return 0, nil
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode(), err
	}
	return -1, err
}

func runCommand(ctx context.Context, dir string, args []string, timeout time.Duration) (cmdResult, error) {
	var stdout, stderr bytes.Buffer
	code, err := execProcessGroup(ctx, nil, dir, args, timeout, &stdout, &stderr)
	if err == nil {
		return cmdResult{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: 0}, nil
	}
	if _, ok := errors.AsType[*exec.ExitError](err); ok {
		return cmdResult{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: code}, nil
	}
	return cmdResult{}, err
}

func diagnosticLine(raw string) string {
	line := strings.Join(strings.Fields(raw), " ")
	if len(line) > maxDiagnosticLen {
		return line[:maxDiagnosticLen] + "..."
	}
	return line
}

func formatCmdFailure(name string, args []string, code int, stderr, stdout string) error {
	parts := make([]string, 0, 2)
	if s := strings.TrimSpace(stderr); s != "" {
		parts = append(parts, s)
	}
	if s := strings.TrimSpace(stdout); s != "" {
		parts = append(parts, s)
	}
	detail := strings.Join(parts, "\n")
	if detail == "" {
		return fmt.Errorf("%s %s failed (exit %d)", name, strings.Join(args, " "), code)
	}
	return fmt.Errorf("%s %s failed (exit %d): %s", name, strings.Join(args, " "), code, detail)
}
