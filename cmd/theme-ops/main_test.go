package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fmind/theme/internal/themeops"
)

func TestCLIHelpAndUsage(t *testing.T) {
	t.Parallel()
	okCases := [][]string{
		{"theme-ops"},
		{"theme-ops", "-h"},
		{"theme-ops", "--help"},
		{"theme-ops", "help"},
		{"theme-ops", "help", "generate"},
		{"theme-ops", "design", "--help"},
		{"theme-ops", "design", "-h"},
		{"theme-ops", "generate", "--help"},
		{"theme-ops", "audit-mise", "--help"},
		{"theme-ops", "artwork", "--help"},
		{"theme-ops", "screenshots", "--help"},
	}
	for _, args := range okCases {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf); code != 0 {
			t.Errorf("%v exit = %d, want 0 (stderr=%q)", args, code, errBuf.String())
		}
		if out.Len() == 0 {
			t.Errorf("%v stdout empty, want help output", args)
		}
	}

	usageCases := []struct {
		args    []string
		wantErr string
	}{
		{args: []string{"theme-ops", "bogus"}, wantErr: "unknown command"},
		{args: []string{"theme-ops", "help", "bogus"}, wantErr: "unknown command"},
		{args: []string{"theme-ops", "help", "a", "b"}, wantErr: "unexpected arguments"},
		{args: []string{"theme-ops", "design", "--bogus"}, wantErr: "not defined"},
		{args: []string{"theme-ops", "generate", "--bogus"}, wantErr: "not defined"},
		{args: []string{"theme-ops", "artwork", "extra"}, wantErr: "unexpected arguments"},
		{args: []string{"theme-ops", "generate", "extra"}, wantErr: "unexpected arguments"},
	}
	for _, tc := range usageCases {
		var out, errBuf bytes.Buffer
		if code := run(tc.args, &out, &errBuf); code != 2 {
			t.Errorf("%v exit = %d, want 2 (stderr=%q)", tc.args, code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), tc.wantErr) {
			t.Errorf("%v stderr = %q, want substring %q", tc.args, errBuf.String(), tc.wantErr)
		}
	}
}

func TestCLIDispatchWriteAndExitCodes(t *testing.T) {
	repoRoot, err := themeops.FindRoot()
	if err != nil {
		t.Fatal(err)
	}

	// Outside any repo root returns exit 1.
	emptyDir := t.TempDir()
	t.Chdir(emptyDir)
	var out, errBuf bytes.Buffer
	if code := run([]string{"theme-ops", "design"}, &out, &errBuf); code != 1 {
		t.Fatalf("outside repo exit = %d, want 1 (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "repository root") {
		t.Fatalf("outside repo stderr = %q, want repository root error", errBuf.String())
	}

	// Temp repo copy tests design lint, stale generate -> exit 1, generate --write -> exit 0, re-check -> exit 0.
	tmpRepo := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpRepo, "go.mod"), []byte("module example.com/tmp\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		"DESIGN.md",
		"artworks/GoogleSans-Bold.ttf",
		"themes/mermaid/fmind.css",
		"themes/zensical/fmind.css",
	} {
		data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(tmpRepo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(tmpRepo)

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"theme-ops", "design"}, &out, &errBuf); code != 0 {
		t.Fatalf("clean design exit = %d, want 0 (stderr=%q)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"theme-ops", "generate"}, &out, &errBuf); code != 1 {
		t.Fatalf("missing outputs generate exit = %d, want 1 (stderr=%q)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"theme-ops", "generate", "--write"}, &out, &errBuf); code != 0 {
		t.Fatalf("generate --write exit = %d, want 0 (stderr=%q)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"theme-ops", "generate"}, &out, &errBuf); code != 0 {
		t.Fatalf("clean generate exit = %d, want 0 (stderr=%q)", code, errBuf.String())
	}
}

func TestCLISignalExitCodes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		cause    error
		wantCode int
	}{
		{name: "sigint", cause: errSIGINT, wantCode: 130},
		{name: "sigterm", cause: errSIGTERM, wantCode: 143},
	}
	for _, tc := range cases {
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(tc.cause)
		var out, errBuf bytes.Buffer
		// audit-mise runs a subprocess that immediately observes the canceled context.
		if code := runWithContext(ctx, []string{"theme-ops", "audit-mise"}, &out, &errBuf); code != tc.wantCode {
			t.Errorf("%s exit = %d, want %d (stderr=%q)", tc.name, code, tc.wantCode, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), tc.cause.Error()) {
			t.Errorf("%s stderr = %q, want %q", tc.name, errBuf.String(), tc.cause.Error())
		}
	}
}
