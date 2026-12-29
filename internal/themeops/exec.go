package themeops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	cmdWaitDelay      = 2 * time.Second
	maxDiagnosticLen  = 200
	maxCmdOutputBytes = 16 << 20
)

var (
	errOutputLimit = errors.New("command output exceeded 16 MiB limit")

	baseToolEnvKeys = []string{
		"FONTCONFIG_FILE",
		"FONTCONFIG_PATH",
		"HOME",
		"LANG",
		"LC_ALL",
		"LC_CTYPE",
		"PATH",
		"TMPDIR",
		"TZ",
		"XDG_CACHE_HOME",
		"XDG_CONFIG_HOME",
		"XDG_DATA_HOME",
		"XDG_RUNTIME_DIR",
	}

	miseExtraEnvKeys = []string{
		"GH_TOKEN",
		"GITHUB_TOKEN",
		"HTTPS_PROXY",
		"HTTP_PROXY",
		"NO_PROXY",
		"SSL_CERT_DIR",
		"SSL_CERT_FILE",
		"http_proxy",
		"https_proxy",
		"no_proxy",
	}
)

type cmdResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type cmdRunner func(ctx context.Context, dir string, args []string, timeout time.Duration) (cmdResult, error)

type limitedBuffer struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.limit {
		w.overflow = true
		return 0, errOutputLimit
	}
	return w.buf.Write(p)
}

func filterEnv(environ, allowKeys, allowPrefixes []string) []string {
	out := make([]string, 0, len(allowKeys))
	for _, entry := range environ {
		key, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if slices.Contains(allowKeys, key) {
			out = append(out, entry)
			continue
		}
		for _, prefix := range allowPrefixes {
			if strings.HasPrefix(key, prefix) {
				out = append(out, entry)
				break
			}
		}
	}
	return out
}

func toolEnv() []string {
	return filterEnv(os.Environ(), baseToolEnvKeys, nil)
}

func miseEnv() []string {
	keys := slices.Concat(baseToolEnvKeys, miseExtraEnvKeys)
	return filterEnv(os.Environ(), keys, []string{"MISE_"})
}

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

func runCommandEnv(ctx context.Context, env []string, dir string, args []string, timeout time.Duration) (cmdResult, error) {
	return runCommandEnvWithLimit(ctx, env, dir, args, timeout, maxCmdOutputBytes)
}

func runCommandEnvWithLimit(ctx context.Context, env []string, dir string, args []string, timeout time.Duration, limit int) (cmdResult, error) {
	stdout := &limitedBuffer{limit: limit}
	stderr := &limitedBuffer{limit: limit}
	code, err := execProcessGroup(ctx, env, dir, args, timeout, stdout, stderr)
	if stdout.overflow || stderr.overflow {
		return cmdResult{}, errOutputLimit
	}
	if err == nil {
		return cmdResult{Stdout: stdout.buf.String(), Stderr: stderr.buf.String(), ExitCode: 0}, nil
	}
	if _, ok := errors.AsType[*exec.ExitError](err); ok {
		return cmdResult{Stdout: stdout.buf.String(), Stderr: stderr.buf.String(), ExitCode: code}, nil
	}
	return cmdResult{}, err
}

func runCommand(ctx context.Context, dir string, args []string, timeout time.Duration) (cmdResult, error) {
	return runCommandEnv(ctx, nil, dir, args, timeout)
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
