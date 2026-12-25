// Package themeops implements Fmind theme repository checks, token export, artwork generation, and screenshot capture.
package themeops

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// FindRoot walks up from the current working directory until DESIGN.md and go.mod exist.
func FindRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return findRootFrom(cwd)
}

func findRootFrom(dir string) (string, error) {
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

func atomicWrite(target string, src io.Reader) error {
	mode := os.FileMode(0o644)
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
	if _, err := io.Copy(tmp, src); err != nil {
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

func atomicWriteFile(target string, data []byte) error {
	return atomicWrite(target, bytes.NewReader(data))
}

func atomicCopyFile(src, dst string) error {
	in, err := os.Open(src) //nolint:gosec // G304: callers pass controlled repository or staging paths.
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	return atomicWrite(dst, in)
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
