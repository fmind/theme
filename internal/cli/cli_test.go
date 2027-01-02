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

	"github.com/fmind/theme/v16/internal/cli"
)

func TestCLISubcommands(t *testing.T) {
	t.Parallel()

	// Root help, version, and unknown command.
	var out, errBuf bytes.Buffer
	if code := cli.Run(t.Context(), []string{"theme"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 || !strings.Contains(out.String(), "USAGE:") {
		t.Fatalf("root help = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "--version"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 || out.String() != "theme version 16.0.0\n" {
		t.Fatalf("--version = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "--version", "extra"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 2 {
		t.Fatalf("--version extra = %d, want 2", code)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "bogus", "--help"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 2 {
		t.Fatalf("bogus --help = %d, want 2", code)
	}

	// Signal exit codes.
	ctxInt, cancelInt := context.WithCancelCause(t.Context())
	cancelInt(cli.ErrSIGINT)
	if code := cli.Run(ctxInt, []string{"theme"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 130 {
		t.Errorf("SIGINT exit = %d, want 130", code)
	}
	ctxTerm, cancelTerm := context.WithCancelCause(t.Context())
	cancelTerm(cli.ErrSIGTERM)
	if code := cli.Run(ctxTerm, []string{"theme"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 143 {
		t.Errorf("SIGTERM exit = %d, want 143", code)
	}

	// list plain and JSON, show missing and valid.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "list"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 || !strings.Contains(out.String(), "DESIGN.md") {
		t.Fatalf("list = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "show", "missing.txt"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 1 || !strings.Contains(errBuf.String(), "not found") {
		t.Fatalf("show missing = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// sync dry-run, real sync, check drift with diff and JSON, audit with ignore-hex.
	work := t.TempDir()
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "sync", "-C", work, "--json"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 2 || !strings.Contains(errBuf.String(), `"error_code":"usage_error"`) {
		t.Fatalf("sync empty json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "sync", "-C", work, "--dry-run", "--diff", "--file", "themes/vhs/fmind.tape=docs/theme.tape"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 || !strings.Contains(out.String(), "would_create") {
		t.Fatalf("sync dry-run = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "sync", "-C", work, "--json", "--file", "themes/vhs/fmind.tape=docs/theme.tape"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 || !strings.Contains(out.String(), `"changed":1`) {
		t.Fatalf("sync json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// Corrupt synced file and verify check fails with diff and JSON.
	if err := os.WriteFile(filepath.Join(work, "docs/theme.tape"), []byte("bad\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "check", "-C", work, "--diff", "--file", "themes/vhs/fmind.tape=docs/theme.tape"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 1 || !strings.Contains(errBuf.String(), "drift") {
		t.Fatalf("check drift = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "check", "-C", work, "--json", "--file", "themes/vhs/fmind.tape=docs/theme.tape"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 1 || !strings.Contains(out.String(), `"ok":false`) {
		t.Fatalf("check drift json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// Audit with ignore-hex.
	if err := os.WriteFile(filepath.Join(work, "custom.css"), []byte("a { color: #abcdef; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "audit", "-C", work, "custom.css"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 1 || !strings.Contains(errBuf.String(), "#abcdef") {
		t.Fatalf("audit bad = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "audit", "-C", work, "--ignore-hex", "#abcdef", "custom.css"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 {
		t.Fatalf("audit ignored = (%d, %q, %q)", code, out.String(), errBuf.String())
	}

	// Export from stdin to file and JSON.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "show", "DESIGN.md"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 {
		t.Fatalf("show DESIGN.md = %d", code)
	}
	designText := out.String()
	exportDst := filepath.Join(work, "out/tokens.css")
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "export", "--from", "-", "--format", "css", "-o", exportDst}, strings.NewReader(designText), &out, &errBuf, "16.0.0"); code != 0 {
		t.Fatalf("export stdin->file = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	written, err := os.ReadFile(exportDst)
	if err != nil || !strings.Contains(string(written), "--fmind-color-primary: #174ea6;") {
		t.Fatalf("exported css unexpected: err=%v len=%d", err, len(written))
	}

	// JSON error serialization check.
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "list", "--json", "extra"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 2 {
		t.Fatalf("list extra = %d, want 2", code)
	}
	var errPayload map[string]string
	if err := json.Unmarshal(errBuf.Bytes(), &errPayload); err != nil || errPayload["error_code"] != "usage_error" {
		t.Fatalf("bad JSON error payload: err=%v raw=%q", err, errBuf.String())
	}
}

type epipeWriter struct{}

func (epipeWriter) Write([]byte) (int, error) { return 0, syscall.EPIPE }

func TestCLIEpipeAndGenerate(t *testing.T) {
	var errBuf bytes.Buffer
	if code := cli.Run(t.Context(), []string{"theme", "list"}, strings.NewReader(""), epipeWriter{}, &errBuf, "16.0.0"); code != 0 {
		t.Fatalf("EPIPE exit = %d, want 0", code)
	}

	// Test generate --write and check inside temp repo.
	var showOut bytes.Buffer
	if code := cli.Run(t.Context(), []string{"theme", "show", "DESIGN.md"}, strings.NewReader(""), &showOut, &errBuf, "16.0.0"); code != 0 {
		t.Fatalf("show DESIGN.md = %d", code)
	}
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/tmp\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "DESIGN.md"), showOut.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)

	var out bytes.Buffer
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "generate", "--write"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 || !strings.Contains(out.String(), "Generated 3/3") {
		t.Fatalf("generate --write = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := cli.Run(t.Context(), []string{"theme", "generate", "--json"}, strings.NewReader(""), &out, &errBuf, "16.0.0"); code != 0 || !strings.Contains(out.String(), `"ok":true`) {
		t.Fatalf("generate --json = (%d, %q, %q)", code, out.String(), errBuf.String())
	}
}
