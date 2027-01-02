package cli_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/fmind/theme/v17/internal/cli"
)

func TestCLISubcommands(t *testing.T) {
	t.Parallel()

	// Root help hides internal generate and help commands, documents theme.yaml, and supports -h.
	var out, errBuf bytes.Buffer
	if code := cli.Run(t.Context(), []string{"theme"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "USAGE:") {
		t.Fatalf("root help = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	if strings.Contains(out.String(), "generate") {
		t.Fatalf("root help unexpectedly exposed internal generate command:\n%s", out.String())
	}
	if strings.Contains(out.String(), "help, h") {
		t.Fatalf("root help unexpectedly exposed help/h subcommand:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Config (theme.yaml):") || !strings.Contains(out.String(), "ignore_hex:") {
		t.Fatalf("root help missing theme.yaml schema:\n%s", out.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "-h"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "USAGE:") {
		t.Fatalf("-h = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	for _, unknown := range []string{"h", "help"} {
		out.Reset()
		errBuf.Reset()
		if code := cli.Run(t.Context(), []string{"theme", unknown}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
			t.Fatalf("%s = %d, want 2", unknown, code)
		}
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "--version"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || out.String() != "theme version 17.0.0\n" {
		t.Fatalf("--version = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "--version", "extra"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
		t.Fatalf("--version extra = %d, want 2", code)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "bogus", "--help"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
		t.Fatalf("bogus --help = %d, want 2", code)
	}
	// Unknown command with --json emits JSON error payload.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "bogus", "--json"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
		t.Fatalf("bogus --json = %d, want 2", code)
	}
	var bogusPayload map[string]string
	if err := json.Unmarshal(errBuf.Bytes(), &bogusPayload); err != nil || bogusPayload["error_code"] != "usage_error" {
		t.Fatalf("bogus --json stderr = %q (err=%v)", errBuf.String(), err)
	}

	// Signal exit codes.
	ctxInt, cancelInt := context.WithCancelCause(t.Context())
	cancelInt(cli.ErrSIGINT)
	if code := cli.Run(ctxInt, []string{"theme"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 130 {
		t.Errorf("SIGINT exit = %d, want 130", code)
	}
	ctxTerm, cancelTerm := context.WithCancelCause(t.Context())
	cancelTerm(cli.ErrSIGTERM)
	if code := cli.Run(ctxTerm, []string{"theme"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 143 {
		t.Errorf("SIGTERM exit = %d, want 143", code)
	}

	// list plain, filtered alias, show alias, show missing.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "list"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "DESIGN.md\tdesign\t") {
		t.Fatalf("list = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "list", "mermaid"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "themes/mermaid/fmind.json") {
		t.Fatalf("list mermaid = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "show", "design"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "# Fmind Design") {
		t.Fatalf("show design = (%d, len=%d, %q)", code, out.Len(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "show", "missing.txt"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "not found") {
		t.Fatalf("show missing = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// sync dry-run, alias + directory sync, check drift with diff and JSON, --config base dir.
	work := t.TempDir()
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "sync", "-C", work, "--json"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 || !strings.Contains(errBuf.String(), `"error_code":"usage_error"`) {
		t.Fatalf("sync empty json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "sync", "-C", work, "--dry-run", "--diff", "--file", "vhs=docs/theme.tape"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "would_create") {
		t.Fatalf("sync dry-run = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "sync", "-C", work, "--json", "--file", "vhs=docs/theme.tape", "--file", "mermaid=docs/mermaid"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), `"changed":3`) {
		t.Fatalf("sync json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// --config resolves relative to config file directory when -C is unset.
	subDir := filepath.Join(work, "nested")
	if err := os.MkdirAll(subDir, 0o750); err != nil {
		t.Fatal(err)
	}
	subCfg := filepath.Join(subDir, "theme.yaml")
	if err := os.WriteFile(subCfg, []byte("sync:\n  - from: vhs\n    to: local.tape\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "sync", "--config", subCfg}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 {
		t.Fatalf("sync --config sub = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(subDir, "local.tape")); err != nil {
		t.Fatalf("expected --config to write inside config dir: %v", err)
	}

	// Corrupt synced file and verify check fails with diff and JSON.
	if err := os.WriteFile(filepath.Join(work, "docs/theme.tape"), []byte("bad\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "check", "-C", work, "--diff", "--file", "vhs=docs/theme.tape"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "drift") {
		t.Fatalf("check drift = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "check", "-C", work, "--json", "--file", "vhs=docs/theme.tape"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(out.String(), `"ok":false`) {
		t.Fatalf("check drift json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// Audit with absolute path, short hex, filter: brightness, ignore-hex, and theme:ignore.
	badCSS := filepath.Join(work, "custom.css")
	if err := os.WriteFile(badCSS, []byte("a { color: #abcdef; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "check", "-C", work, "--audit", "custom.css"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "1 audit finding(s)") {
		t.Fatalf("check audit fail = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "audit", badCSS}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "#abcdef") {
		t.Fatalf("audit abs bad = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "audit", "-C", work, "--ignore-hex", "#abcdef", "custom.css"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 {
		t.Fatalf("audit ignored = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// Export missing required --format exits 2 (usage_error), and symlinked --from works.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "export"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 || !strings.Contains(errBuf.String(), "--format") {
		t.Fatalf("export missing --format = (%d, %q, %q), want 2", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "show", "DESIGN.md"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 {
		t.Fatalf("show DESIGN.md = %d", code)
	}
	designText := out.String()
	extDir := t.TempDir()
	designFile := filepath.Join(extDir, "DESIGN.md")
	if err := os.WriteFile(designFile, []byte(designText), 0o600); err != nil {
		t.Fatal(err)
	}
	designLink := filepath.Join(work, "linked-DESIGN.md")
	if err := os.Symlink(designFile, designLink); err != nil {
		t.Fatal(err)
	}
	exportDst := filepath.Join(work, "out/tokens.css")
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "export", "--from", designLink, "--format", "css", "--prefix", "", "-o", exportDst}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 {
		t.Fatalf("export symlink->file = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	written, err := os.ReadFile(exportDst)
	if err != nil || !strings.Contains(string(written), "--color-primary: #174ea6;") {
		t.Fatalf("exported unprefixed css unexpected: err=%v body=%q", err, string(written))
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "export", "--format", "tailwind", "--prefix", "x-"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
		t.Fatalf("export tailwind --prefix = %d, want 2", code)
	}

	// JSON error serialization check on extra list arguments.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "list", "--json", "a", "b"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
		t.Fatalf("list extra = %d, want 2", code)
	}
	var errPayload map[string]string
	if err := json.Unmarshal(errBuf.Bytes(), &errPayload); err != nil || errPayload["error_code"] != "usage_error" {
		t.Fatalf("bad JSON error payload: err=%v raw=%q", err, errBuf.String())
	}

	// Audit combines paths and --banner flags in one call, and reads both audit.paths and audit.banners from theme.yaml.
	auditWork := t.TempDir()
	okCSS := filepath.Join(auditWork, "ok.css")
	badBanner := filepath.Join(auditWork, "banner.svg")
	if err := os.WriteFile(okCSS, []byte("a { color: #174ea6; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(badBanner, []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50"><text>x</text></svg>`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(auditWork, "theme.yaml"), []byte("audit:\n  paths:\n    - ok.css\n  banners:\n    - banner.svg\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "audit", "-C", auditWork}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "1988x536") {
		t.Fatalf("audit theme.yaml both paths+banners = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "audit", "--banner", badBanner, okCSS}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "outlined vector") || strings.Contains(errBuf.String(), "ok.css") {
		t.Fatalf("audit mixed --banner and path = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	// Overlapping directory path and --banner counts each file once without duplicating findings.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "audit", "--banner", badBanner, auditWork, "--json"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 {
		t.Fatalf("audit overlapping dir and --banner = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	var overlapRep struct {
		CheckedFiles int `json:"checked_files"`
	}
	if err := json.Unmarshal(out.Bytes(), &overlapRep); err != nil || overlapRep.CheckedFiles != 3 {
		t.Fatalf("overlapping audit checked_files = %+v (err=%v raw=%q), want 3", overlapRep, err, out.String())
	}

	// Contrast accepts token names and hex values, formats text and JSON, and enforces --min and usage errors.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "contrast", "primary", "canvas"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "AAA:PASS") {
		t.Fatalf("contrast primary canvas = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "contrast", "--min", "4.5", "focus", "selection"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(out.String(), "AA:FAIL") || !strings.Contains(errBuf.String(), "below minimum") {
		t.Fatalf("contrast below --min = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "contrast", "#174ea6", "#ffffff", "--json"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), `"token":"primary"`) {
		t.Fatalf("contrast hex json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "contrast", "not-a-color", "canvas"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
		t.Fatalf("contrast invalid color = %d, want 2", code)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "contrast", "--min", "-1", "primary", "canvas"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 2 {
		t.Fatalf("contrast negative --min = %d, want 2", code)
	}
}

type epipeWriter struct{}

func (epipeWriter) Write([]byte) (int, error) { return 0, syscall.EPIPE }

func TestCLIEpipeAndGenerate(t *testing.T) {
	var errBuf bytes.Buffer
	if code := cli.Run(t.Context(), []string{"theme", "list"}, strings.NewReader(""), epipeWriter{}, &errBuf, "17.0.0"); code != 0 {
		t.Fatalf("EPIPE exit = %d, want 0", code)
	}

	// Test generate --write and check inside temp fmind/theme repo, and rejection on unrelated go.mod.
	var showOut bytes.Buffer
	if code := cli.Run(t.Context(), []string{"theme", "show", "DESIGN.md"}, strings.NewReader(""), &showOut, &errBuf, "17.0.0"); code != 0 {
		t.Fatalf("show DESIGN.md = %d", code)
	}
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/unrelated\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "DESIGN.md"), showOut.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)

	var out bytes.Buffer
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "generate"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 {
		t.Fatalf("generate in unrelated repo = (%d, %q, %q), want 1", code, out.String(), errBuf.String())
	}

	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module github.com/fmind/theme/v17\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "generate", "--write"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), "Generated 3/3") {
		t.Fatalf("generate --write = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "generate", "--json"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 0 || !strings.Contains(out.String(), `"ok":true`) {
		t.Fatalf("generate --json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	// Drift detection in generate.
	if err := os.WriteFile(filepath.Join(tmp, "themes/css/fmind.css"), []byte(":root {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "generate"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "out of date") {
		t.Fatalf("generate drift = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	// Lint finding detection in generate.
	if err := os.WriteFile(filepath.Join(tmp, "DESIGN.md"), []byte("---\nversion: alpha\n---\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "generate"}, strings.NewReader(""), &out, &errBuf, "17.0.0"); code != 1 || !strings.Contains(errBuf.String(), "DESIGN.md:") {
		t.Fatalf("generate lint fail = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
}
