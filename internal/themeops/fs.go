// Package themeops implements Fmind theme repository checks, token export, artwork generation, and screenshot capture.
package themeops

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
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

func readRegularFileInRoot(repoRoot *os.Root, rel string) ([]byte, error) {
	cleanRel := filepath.FromSlash(rel)
	info, err := repoRoot.Lstat(cleanRel)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: not a regular file", rel)
	}
	return repoRoot.ReadFile(cleanRel)
}

func atomicWriteReaderInRoot(repoRoot *os.Root, rel string, src io.Reader) error {
	cleanRel := filepath.FromSlash(rel)
	mode := os.FileMode(0o644)
	info, err := repoRoot.Lstat(cleanRel)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s: refusing to overwrite symlink", rel)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: refusing to overwrite non-regular file", rel)
		}
		mode = info.Mode().Perm()
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	dir := filepath.Dir(cleanRel)
	if dir != "." {
		if err := repoRoot.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	tmpRel := filepath.Join(dir, "."+filepath.Base(cleanRel)+"."+rand.Text()+".tmp")
	f, err := repoRoot.OpenFile(tmpRel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = repoRoot.Remove(tmpRel)
		}
	}()
	if _, err := io.Copy(f, src); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(mode); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := repoRoot.Rename(tmpRel, cleanRel); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func atomicWriteFileInRoot(repoRoot *os.Root, rel string, data []byte) error {
	return atomicWriteReaderInRoot(repoRoot, rel, bytes.NewReader(data))
}

func atomicCopyToRoot(repoRoot *os.Root, srcPath, dstRel string) error {
	in, err := os.Open(srcPath) //nolint:gosec // G304: callers pass controlled staging paths.
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	return atomicWriteReaderInRoot(repoRoot, dstRel, in)
}

func atomicCopyFromRoot(repoRoot *os.Root, srcRel, dstPath string) error {
	data, err := readRegularFileInRoot(repoRoot, srcRel)
	if err != nil {
		return err
	}
	return atomicWriteFile(dstPath, data)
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
	in, err := os.Open(src) //nolint:gosec // G304: callers pass controlled staging or system font paths.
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
