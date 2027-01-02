package main_test

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func buildThemeBinary(t *testing.T) string {
	t.Helper()
	name := "theme"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	cmd := exec.CommandContext(t.Context(), "go", "build", "-ldflags=-X main.version=17.0.0-test", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build theme binary: %v\n%s", err, out)
	}
	return bin
}

func runBin(t *testing.T, bin, dir, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), bin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err == nil {
		return 0, out.String(), errBuf.String()
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode(), out.String(), errBuf.String()
	}
	t.Fatalf("run %v: %v", args, err)
	return -1, "", ""
}

func TestBinaryCLI(t *testing.T) {
	t.Parallel()
	bin := buildThemeBinary(t)

	// --version and -V
	for _, flag := range []string{"--version", "-V"} {
		code, out, errOut := runBin(t, bin, "", "", flag)
		if code != 0 || strings.TrimSpace(out) != "theme version 17.0.0-test" {
			t.Errorf("%s = (%d, %q, %q)", flag, code, out, errOut)
		}
	}

	// --help exits 0
	if code, out, _ := runBin(t, bin, "", "", "--help"); code != 0 || !strings.Contains(out, "sync") {
		t.Errorf("--help = (%d, %q)", code, out)
	}

	// unknown command and bad flags exit 2
	for _, args := range [][]string{
		{"bogus"},
		{"bogus", "--help"},
		{"sync", "--bogus"},
		{"export"},
		{"export", "--format", "invalid"},
	} {
		if code, _, _ := runBin(t, bin, "", "", args...); code != 2 {
			t.Errorf("%v exit = %d, want 2", args, code)
		}
	}

	// list --json
	code, out, errOut := runBin(t, bin, "", "", "list", "--json")
	if code != 0 {
		t.Fatalf("list --json = (%d, %q, %q)", code, out, errOut)
	}
	var listRes struct {
		Version string `json:"version"`
		Count   int    `json:"count"`
	}
	if err := json.Unmarshal([]byte(out), &listRes); err != nil || listRes.Version != "17.0.0-test" || listRes.Count < 25 {
		t.Fatalf("unexpected list --json: %v %+v", err, listRes)
	}

	// show DESIGN.md
	code, out, errOut = runBin(t, bin, "", "", "show", "DESIGN.md")
	if code != 0 || !strings.Contains(out, "# Fmind Design") {
		t.Fatalf("show DESIGN.md = (%d, len=%d, %q)", code, len(out), errOut)
	}

	// sync + check via --file and theme.yaml
	work := t.TempDir()
	code, _, errOut = runBin(t, bin, work, "", "sync", "--file", "themes/vhs/fmind.tape=docs/assets/theme.tape")
	if code != 0 {
		t.Fatalf("sync --file failed (%d): %s", code, errOut)
	}
	code, _, errOut = runBin(t, bin, work, "", "check", "--file", "themes/vhs/fmind.tape=docs/assets/theme.tape")
	if code != 0 {
		t.Fatalf("check --file failed (%d): %s", code, errOut)
	}

	// theme.yaml check + audit
	if err := os.WriteFile(filepath.Join(work, "banner.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="#174EA6"/></svg>`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgYAML := "sync:\n  - from: themes/vhs/fmind.tape\n    to: docs/assets/theme.tape\naudit:\n  paths:\n    - banner.svg\n"
	if err := os.WriteFile(filepath.Join(work, "theme.yaml"), []byte(cfgYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runBin(t, bin, work, "", "check", "--json")
	if code != 0 || !strings.Contains(out, `"ok":true`) {
		t.Fatalf("check --json = (%d, %q, %q)", code, out, errOut)
	}

	// Off-palette audit fails with exit 1 and JSON output
	if err := os.WriteFile(filepath.Join(work, "bad.css"), []byte("a { color: #123456; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runBin(t, bin, work, "", "audit", "--json", "bad.css")
	if code != 1 || !strings.Contains(out, `"#123456"`) {
		t.Fatalf("audit --json bad.css = (%d, %q)", code, out)
	}

	// export from embedded and stdin
	code, out, errOut = runBin(t, bin, work, "", "export", "--format", "tailwind")
	if code != 0 || !strings.Contains(out, "--color-primary: #174ea6;") {
		t.Fatalf("export tailwind = (%d, %q, %q)", code, out, errOut)
	}
	code, designOut, _ := runBin(t, bin, work, "", "show", "DESIGN.md")
	if code != 0 {
		t.Fatalf("show DESIGN.md exit = %d", code)
	}
	code, out, errOut = runBin(t, bin, work, designOut, "export", "--from", "-", "--format", "json")
	if code != 0 || !strings.Contains(out, `"primary"`) {
		t.Fatalf("export stdin json = (%d, %q, %q)", code, out, errOut)
	}

	// completion
	for _, sh := range []string{"bash", "zsh", "fish"} {
		code, out, errOut = runBin(t, bin, work, "", "completion", sh)
		if code != 0 || out == "" {
			t.Errorf("completion %s = (%d, len=%d, %q)", sh, code, len(out), errOut)
		}
	}

	// EPIPE on broken stdout pipe exits 0 cleanly (Unix)
	if runtime.GOOS != "windows" {
		cmd := exec.CommandContext(t.Context(), "sh", "-c", `"`+bin+`" list --json | head -c 1 >/dev/null`)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("EPIPE test failed: %v (%s)", err, out)
		}
	}
}
