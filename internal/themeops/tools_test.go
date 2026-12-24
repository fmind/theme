package themeops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestRunDesignPaths(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	cssOut := filepath.Join(root, "themes/css/fmind.css")
	twOut := filepath.Join(root, "themes/tailwind/fmind.css")
	if err := AtomicWriteFile(cssOut, []byte("/* css */\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AtomicWriteFile(twOut, []byte("/* tw */\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AtomicWriteFile(filepath.Join(root, "DESIGN.md"), []byte("---\ncolors: {}\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	makeExec := func(responses ...CmdResult) CmdRunner {
		idx := 0
		return func(context.Context, string, []string, time.Duration) (CmdResult, error) {
			r := responses[idx]
			idx++
			return r, nil
		}
	}

	lintInfo := `{"findings":[{"severity":"info","rule":"summary","message":"ok"}]}`
	lintWarn := `{"findings":[{"severity":"warning","rule":"contrast","message":"low"}]}`
	lintErr := `{"findings":[{"severity":"error","rule":"broken-ref","message":"missing"}]}`

	var errBuf bytes.Buffer
	if err := runDesignWith(t.Context(), root, false, defaultDesignExports, makeExec(
		CmdResult{Stdout: lintInfo, ExitCode: 0},
		CmdResult{Stdout: "/* css */\n", ExitCode: 0},
		CmdResult{Stdout: "/* tw */\n", ExitCode: 0},
	), &errBuf); err != nil {
		t.Fatalf("expected clean design check, got %v", err)
	}

	errBuf.Reset()
	if err := runDesignWith(t.Context(), root, false, defaultDesignExports, makeExec(
		CmdResult{Stdout: lintWarn, ExitCode: 0},
		CmdResult{Stdout: "/* css */\n", ExitCode: 0},
		CmdResult{Stdout: "/* tw */\n", ExitCode: 0},
	), &errBuf); err == nil || !strings.Contains(errBuf.String(), "DESIGN.md warning [contrast]: low") {
		t.Fatalf("expected warning failure, err=%v stderr=%q", err, errBuf.String())
	}

	errBuf.Reset()
	if err := runDesignWith(t.Context(), root, false, defaultDesignExports, makeExec(
		CmdResult{Stdout: lintErr, ExitCode: 1},
		CmdResult{Stdout: "/* stale css */\n", ExitCode: 0},
		CmdResult{Stdout: "/* tw */\n", ExitCode: 0},
	), &errBuf); err == nil || !strings.Contains(errBuf.String(), "DESIGN.md error [broken-ref]: missing") || !strings.Contains(errBuf.String(), "themes/css/fmind.css is out of date") {
		t.Fatalf("expected lint+stale failure, err=%v stderr=%q", err, errBuf.String())
	}

	// Operational exit 1 (non-JSON or info-only or null findings) fails closed.
	for _, bad := range []CmdResult{
		{Stdout: "", Stderr: "ENOENT: missing", ExitCode: 1},
		{Stdout: lintInfo, Stderr: "err", ExitCode: 1},
		{Stdout: `{"findings":null}`, Stderr: "err", ExitCode: 1},
		{Stdout: "", Stderr: "boom", ExitCode: 2},
	} {
		errBuf.Reset()
		err := runDesignWith(t.Context(), root, false, defaultDesignExports, makeExec(bad), &errBuf)
		if err == nil {
			t.Errorf("expected fail-closed error for %+v", bad)
		}
	}

	// --write stages both exports and leaves both files intact if the second export fails.
	err := runDesignWith(t.Context(), root, true, defaultDesignExports, makeExec(
		CmdResult{Stdout: "/* new css */\n", ExitCode: 0},
		CmdResult{Stderr: "export failed", ExitCode: 1},
	), &errBuf)
	if err == nil || !strings.Contains(err.Error(), "export failed") {
		t.Fatalf("expected second export failure, got %v", err)
	}
	gotCSS, _ := os.ReadFile(cssOut)
	if string(gotCSS) != "/* css */\n" {
		t.Fatalf("css file mutated on partial write failure: %q", string(gotCSS))
	}
	err = runDesignWith(t.Context(), root, true, defaultDesignExports, makeExec(
		CmdResult{Stdout: "/* new css */\n", ExitCode: 0},
		CmdResult{Stdout: "/* new tw */\n", ExitCode: 0},
	), &errBuf)
	if err != nil {
		t.Fatalf("expected write success, got %v", err)
	}
	gotCSS, _ = os.ReadFile(cssOut)
	gotTW, _ := os.ReadFile(twOut)
	if string(gotCSS) != "/* new css */\n" || string(gotTW) != "/* new tw */\n" {
		t.Fatalf("written files mismatch: css=%q tw=%q", string(gotCSS), string(gotTW))
	}
}

func TestRunMiseAuditPaths(t *testing.T) {
	t.Parallel()
	makeExec := func(byDir map[string]CmdResult, runErr error) CmdRunner {
		return func(_ context.Context, _ string, args []string, _ time.Duration) (CmdResult, error) {
			if runErr != nil {
				return CmdResult{}, runErr
			}
			return byDir[args[2]], nil
		}
	}

	// Clean exit 0 passes.
	var errBuf bytes.Buffer
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{".", "screenshots"}, makeExec(map[string]CmdResult{
		".":           {Stdout: `{"vulnerabilities":[]}`, ExitCode: 0},
		"screenshots": {Stdout: `{"vulnerabilities":[]}`, ExitCode: 0},
	}, nil), &errBuf); err != nil {
		t.Fatalf("expected clean audit, got %v", err)
	}

	// Exit 1 with empty vulnerabilities fails closed.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]CmdResult{
		".": {Stdout: `{"vulnerabilities":[]}`, Stderr: "rate limited", ExitCode: 1},
	}, nil), &errBuf); err == nil || !strings.Contains(err.Error(), "empty vulnerabilities") {
		t.Fatalf("expected empty-vulns fail-closed error, got %v", err)
	}

	// Invalid JSON preserves exit code and stderr.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]CmdResult{
		".": {Stdout: "", Stderr: "network unreachable", ExitCode: 1},
	}, nil), &errBuf); err == nil || !strings.Contains(err.Error(), "network unreachable") {
		t.Fatalf("expected stderr preserved on invalid JSON, got %v", err)
	}

	// Missing "fixed" key fails closed instead of downgrading to warning.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]CmdResult{
		".": {Stdout: `{"vulnerabilities":[{"tool":"python","version":"3.15.3","id":"CVE-1"}]}`, ExitCode: 1},
	}, nil), &errBuf); err == nil || !strings.Contains(err.Error(), "fixed") {
		t.Fatalf("expected missing fixed key failure, got %v", err)
	}

	// Unfixed advisory warns once when inherited by screenshots.
	unfixedJSON := `{"vulnerabilities":[{"tool":"node","version":"26.15.0","id":"CVE-2026-1","fixed":[],"source":{"path":"/repo/mise.toml"}}]}`
	errBuf.Reset()
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{".", "screenshots"}, makeExec(map[string]CmdResult{
		".":           {Stdout: unfixedJSON, ExitCode: 1},
		"screenshots": {Stdout: unfixedJSON, ExitCode: 1},
	}, nil), &errBuf); err != nil {
		t.Fatalf("expected unfixed advisory to warn and pass, got %v", err)
	}
	if strings.Count(errBuf.String(), "CVE-2026-1") != 1 {
		t.Fatalf("expected deduplicated unfixed warning, got %q", errBuf.String())
	}

	// Fixable advisory fails for both array and string "fixed" forms.
	for _, fixedVal := range []string{`["26.15.1"]`, `"26.15.1"`} {
		errBuf.Reset()
		body := `{"vulnerabilities":[{"tool":"node","version":"26.15.0","id":"CVE-2026-2","fixed":` + fixedVal + `}]}`
		err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]CmdResult{
			".": {Stdout: body, ExitCode: 1},
		}, nil), &errBuf)
		if err == nil || !strings.Contains(errBuf.String(), "fixed in 26.15.1") {
			t.Fatalf("expected fixable failure for %s, err=%v stderr=%q", fixedVal, err, errBuf.String())
		}
	}

	// Subprocess error propagates.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(nil, errors.New("timeout")), &errBuf); err == nil {
		t.Fatal("expected propagated error")
	}
}

func TestArtworkManifestAndVariants(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	artworkDir := filepath.Join(root, "artworks")
	if !isRegularFile(filepath.Join(artworkDir, "OFL.txt")) {
		t.Fatal("artworks/OFL.txt missing")
	}
	raw, err := os.ReadFile(filepath.Join(artworkDir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest ArtworkManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(artworkDir)
	if err != nil {
		t.Fatal(err)
	}
	var expectedInputs []string
	for _, e := range entries {
		if !e.IsDir() && (filepath.Ext(e.Name()) == ".png" || filepath.Ext(e.Name()) == ".ttf") {
			expectedInputs = append(expectedInputs, e.Name())
		}
	}
	gotInputs := make([]string, 0, len(manifest.Inputs))
	for name, digest := range manifest.Inputs {
		gotInputs = append(gotInputs, name)
		data, err := os.ReadFile(filepath.Join(artworkDir, name))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != digest {
			t.Errorf("manifest input %s digest mismatch", name)
		}
	}
	slices.Sort(expectedInputs)
	slices.Sort(gotInputs)
	if diff := cmp.Diff(expectedInputs, gotInputs); diff != "" {
		t.Fatalf("manifest inputs mismatch (-want +got):\n%s", diff)
	}

	if len(manifest.Exports) != len(Variants) {
		t.Fatalf("manifest exports = %d, want %d", len(manifest.Exports), len(Variants))
	}
	manifestAssets := make([]string, 0, len(manifest.Exports)*2)
	for i, rec := range manifest.Exports {
		v := Variants[i]
		if rec.File != v.Name+".png" || rec.SVG != v.Name+".svg" || rec.Width != v.Width || rec.Height != v.Height {
			t.Errorf("variant %d mismatch: got %+v, want %+v", i, rec, v)
		}
		wantPanel := v.PanelGeometry()
		for j := range 4 {
			if math.Abs(rec.Panel[j]-wantPanel[j]) > 1e-6 {
				t.Errorf("%s panel[%d] = %v, want %v", rec.File, j, rec.Panel[j], wantPanel[j])
			}
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rec.File)))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != rec.SHA256 {
			t.Errorf("%s sha256 mismatch", rec.File)
		}
		if len(data) != rec.Bytes {
			t.Errorf("%s bytes = %d, want %d", rec.File, len(data), rec.Bytes)
		}
		svgBytes, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rec.SVG)))
		if err != nil {
			t.Fatal(err)
		}
		dec := xml.NewDecoder(bytes.NewReader(svgBytes))
		var rootTag string
		for {
			tok, err := dec.Token()
			if err != nil {
				t.Fatalf("parse %s: %v", rec.SVG, err)
			}
			if se, ok := tok.(xml.StartElement); ok {
				rootTag = se.Name.Local
				break
			}
		}
		if rootTag != "svg" {
			t.Errorf("%s root tag = %q, want svg", rec.SVG, rootTag)
		}
		manifestAssets = append(manifestAssets, rec.File, rec.SVG)
	}
	var tracked []string
	for _, rel := range gitFiles(t, root, "banners", "wallpapers") {
		if filepath.Base(rel) != "README.md" {
			tracked = append(tracked, rel)
		}
	}
	slices.Sort(manifestAssets)
	if diff := cmp.Diff(tracked, manifestAssets); diff != "" {
		t.Fatalf("tracked banners/wallpapers mismatch (-want +got):\n%s", diff)
	}
}

func TestScreenshotHelpers(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range ThemeFiles {
		if !isRegularFile(filepath.Join(root, "themes", filepath.FromSlash(src))) {
			t.Errorf("themes/%s missing", src)
		}
	}
	if !isRegularFile(filepath.Join(root, "themes", filepath.FromSlash(VHSTheme))) {
		t.Errorf("themes/%s missing", VHSTheme)
	}
	if got := ChromiumRevision("cache/chromium-1200/chrome-linux/chrome"); got != 1200 {
		t.Errorf("ChromiumRevision valid = %d, want 1200", got)
	}
	if got := ChromiumRevision("cache/custom/chrome-linux/chrome"); got != -1 {
		t.Errorf("ChromiumRevision invalid = %d, want -1", got)
	}
	tmp := t.TempDir()
	realBin := filepath.Join(tmp, "snap")
	if err := os.WriteFile(realBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	wrapper := filepath.Join(tmp, "chromium")
	if err := os.Symlink(realBin, wrapper); err != nil {
		t.Fatal(err)
	}
	got, err := ResolveBrowser(wrapper)
	if err != nil || got != wrapper {
		t.Fatalf("ResolveBrowser symlink = (%q, %v), want %q", got, err, wrapper)
	}
}
