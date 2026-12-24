// Package themeops implements Fmind theme repository checks, token export, artwork generation, and screenshot capture.
package themeops

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FindRoot walks up from the current working directory until DESIGN.md and go.mod exist.
func FindRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return FindRootFrom(cwd)
}

// FindRootFrom walks up from dir until DESIGN.md and go.mod exist, failing closed otherwise.
func FindRootFrom(dir string) (string, error) {
	cur, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if isRegularFile(filepath.Join(cur, "DESIGN.md")) && isRegularFile(filepath.Join(cur, "go.mod")) {
			return cur, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", errors.New("could not locate repository root (missing DESIGN.md and go.mod)")
		}
		cur = parent
	}
}

// AtomicWriteFile writes data to target via a same-directory temporary file, preserving existing permissions.
func AtomicWriteFile(target string, data []byte, perm os.FileMode) error {
	mode := perm
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm()
	}
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(target)+".*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// AtomicCopyFile streams src into dst atomically via a same-directory temporary file, preserving dst permissions if present.
func AtomicCopyFile(src, dst string) error {
	mode := os.FileMode(0o644)
	if info, err := os.Stat(dst); err == nil {
		mode = info.Mode().Perm()
	}
	in, err := os.Open(src) //nolint:gosec // G304: callers pass controlled repository or staging paths.
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(dst)+".*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func isRegularFile(path string) bool {
	//nolint:gosec // G703: callers pass controlled repository paths or user-selected executable paths.
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

const maxDiagnosticLen = 200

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
