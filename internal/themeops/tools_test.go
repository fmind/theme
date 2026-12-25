package themeops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/harfbuzz"
	"github.com/google/go-cmp/cmp"
)

func TestRunDesignPaths(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	cssOut := filepath.Join(root, "themes/css/fmind.css")
	twOut := filepath.Join(root, "themes/tailwind/fmind.css")
	if err := atomicWriteFile(cssOut, []byte("/* css */\n")); err != nil {
		t.Fatal(err)
	}
	if err := atomicWriteFile(twOut, []byte("/* tw */\n")); err != nil {
		t.Fatal(err)
	}
	if err := atomicWriteFile(filepath.Join(root, "DESIGN.md"), []byte("---\ncolors: {}\n---\n")); err != nil {
		t.Fatal(err)
	}

	makeExec := func(responses ...cmdResult) cmdRunner {
		idx := 0
		return func(context.Context, string, []string, time.Duration) (cmdResult, error) {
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
		cmdResult{Stdout: lintInfo, ExitCode: 0},
		cmdResult{Stdout: "/* css */\n", ExitCode: 0},
		cmdResult{Stdout: "/* tw */\n", ExitCode: 0},
	), &errBuf); err != nil {
		t.Fatalf("expected clean design check, got %v", err)
	}

	errBuf.Reset()
	if err := runDesignWith(t.Context(), root, false, defaultDesignExports, makeExec(
		cmdResult{Stdout: lintWarn, ExitCode: 0},
		cmdResult{Stdout: "/* css */\n", ExitCode: 0},
		cmdResult{Stdout: "/* tw */\n", ExitCode: 0},
	), &errBuf); err == nil || !strings.Contains(errBuf.String(), "DESIGN.md warning [contrast]: low") {
		t.Fatalf("expected warning failure, err=%v stderr=%q", err, errBuf.String())
	}

	errBuf.Reset()
	if err := runDesignWith(t.Context(), root, false, defaultDesignExports, makeExec(
		cmdResult{Stdout: lintErr, ExitCode: 1},
		cmdResult{Stdout: "/* stale css */\n", ExitCode: 0},
		cmdResult{Stdout: "/* tw */\n", ExitCode: 0},
	), &errBuf); err == nil || !strings.Contains(errBuf.String(), "DESIGN.md error [broken-ref]: missing") || !strings.Contains(errBuf.String(), "themes/css/fmind.css is out of date") {
		t.Fatalf("expected lint+stale failure, err=%v stderr=%q", err, errBuf.String())
	}

	// Operational exit 1 (non-JSON or info-only or null findings) fails closed.
	for _, bad := range []cmdResult{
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
		cmdResult{Stdout: "/* new css */\n", ExitCode: 0},
		cmdResult{Stderr: "export failed", ExitCode: 1},
	), &errBuf)
	if err == nil || !strings.Contains(err.Error(), "export failed") {
		t.Fatalf("expected second export failure, got %v", err)
	}
	gotCSS, _ := os.ReadFile(cssOut)
	if string(gotCSS) != "/* css */\n" {
		t.Fatalf("css file mutated on partial write failure: %q", string(gotCSS))
	}
	err = runDesignWith(t.Context(), root, true, defaultDesignExports, makeExec(
		cmdResult{Stdout: "/* new css */\n", ExitCode: 0},
		cmdResult{Stdout: "/* new tw */\n", ExitCode: 0},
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
	makeExec := func(byDir map[string]cmdResult, runErr error) cmdRunner {
		return func(_ context.Context, _ string, args []string, _ time.Duration) (cmdResult, error) {
			if runErr != nil {
				return cmdResult{}, runErr
			}
			return byDir[args[2]], nil
		}
	}

	// Clean exit 0 passes.
	var errBuf bytes.Buffer
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{".", "screenshots"}, makeExec(map[string]cmdResult{
		".":           {Stdout: `{"vulnerabilities":[]}`, ExitCode: 0},
		"screenshots": {Stdout: `{"vulnerabilities":[]}`, ExitCode: 0},
	}, nil), &errBuf); err != nil {
		t.Fatalf("expected clean audit, got %v", err)
	}

	// Exit 1 with empty vulnerabilities fails closed.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]cmdResult{
		".": {Stdout: `{"vulnerabilities":[]}`, Stderr: "rate limited", ExitCode: 1},
	}, nil), &errBuf); err == nil || !strings.Contains(err.Error(), "empty vulnerabilities") {
		t.Fatalf("expected empty-vulns fail-closed error, got %v", err)
	}

	// Invalid JSON preserves exit code and stderr.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]cmdResult{
		".": {Stdout: "", Stderr: "network unreachable", ExitCode: 1},
	}, nil), &errBuf); err == nil || !strings.Contains(err.Error(), "network unreachable") {
		t.Fatalf("expected stderr preserved on invalid JSON, got %v", err)
	}

	// Missing "fixed" key fails closed instead of downgrading to warning.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]cmdResult{
		".": {Stdout: `{"vulnerabilities":[{"tool":"python","version":"3.15.3","id":"CVE-1"}]}`, ExitCode: 1},
	}, nil), &errBuf); err == nil || !strings.Contains(err.Error(), "fixed") {
		t.Fatalf("expected missing fixed key failure, got %v", err)
	}

	// Unfixed advisory warns once when inherited by screenshots.
	unfixedJSON := `{"vulnerabilities":[{"tool":"node","version":"26.15.0","id":"CVE-2026-1","fixed":[],"source":{"path":"/repo/mise.toml"}}]}`
	errBuf.Reset()
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{".", "screenshots"}, makeExec(map[string]cmdResult{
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
		err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]cmdResult{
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
	var manifest artworkManifest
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

	if len(manifest.Exports) != len(variants) {
		t.Fatalf("manifest exports = %d, want %d", len(manifest.Exports), len(variants))
	}
	manifestAssets := make([]string, 0, len(manifest.Exports)*2)
	for i, rec := range manifest.Exports {
		v := variants[i]
		if rec.File != v.Name+".png" || rec.SVG != v.Name+".svg" || rec.Width != v.Width || rec.Height != v.Height {
			t.Errorf("variant %d mismatch: got %+v, want %+v", i, rec, v)
		}
		wantPanel := v.panelGeometry()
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
		rootTag, err := parseXMLRoot(svgBytes)
		if err != nil {
			t.Fatalf("parse %s: %v", rec.SVG, err)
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
	for _, src := range themeFiles {
		if !isRegularFile(filepath.Join(root, "themes", filepath.FromSlash(src))) {
			t.Errorf("themes/%s missing", src)
		}
	}
	if !isRegularFile(filepath.Join(root, "themes", filepath.FromSlash(vhsTheme))) {
		t.Errorf("themes/%s missing", vhsTheme)
	}
}

func TestQuantizeToPaletted256Deterministic(t *testing.T) {
	t.Parallel()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			switch {
			case x < 4 && y < 4:
				// Near-artworkBG pixels exercise background snapping.
				img.SetRGBA(x, y, color.RGBA{R: 0xfb, G: 0xfc, B: 0xfd, A: 0xff})
			case (x+y)%2 == 0:
				img.SetRGBA(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 4), B: 0xa6, A: 0xff})
			default:
				img.SetRGBA(x, y, color.RGBA{R: uint8(y * 4), G: uint8(x * 4), B: 0x4e, A: 0xff})
			}
		}
	}
	var baseline []byte
	for i := range 5 {
		pal := quantizeToPaletted256(img)
		if len(pal.Palette) > 256 {
			t.Fatalf("palette length = %d, want <= 256", len(pal.Palette))
		}
		encoded, err := encodeOpaquePNG(pal)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			baseline = encoded
			continue
		}
		if !bytes.Equal(baseline, encoded) {
			t.Fatalf("quantizeToPaletted256 output differed on run %d", i+1)
		}
	}
}

func TestLetteringProducesValidSVG(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	fontBytes, err := os.ReadFile(filepath.Join(root, "artworks/GoogleSans-Bold.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.ParseTTF(bytes.NewReader(fontBytes))
	if err != nil {
		t.Fatal(err)
	}
	out, err := lettering("fmind.dev", 0, 0, 400, artworkBlue, face, harfbuzz.NewFont(face))
	if err != nil {
		t.Fatal(err)
	}
	rootTag, err := parseXMLRoot([]byte(out))
	if err != nil {
		t.Fatalf("parseXMLRoot lettering: %v", err)
	}
	if rootTag != "g" {
		t.Errorf("lettering root tag = %q, want g", rootTag)
	}
	if !strings.Contains(out, `<path d="M`) {
		t.Errorf("lettering output missing path outline: %.80s", out)
	}
}

func TestRunCommandTimeoutReturnsDeadlineExceeded(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "child.pid")
	start := time.Now()
	_, err := runCommand(t.Context(), dir, []string{"sh", "-c", "sleep 10 & echo $! > child.pid; wait"}, 150*time.Millisecond)
	elapsed := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("runCommand timeout err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed >= time.Second {
		t.Fatalf("runCommand timeout elapsed = %s, want < 1s (process group kill should not wait for WaitDelay)", elapsed)
	}
	rawPID, rerr := os.ReadFile(pidFile)
	if rerr != nil {
		t.Fatalf("read child pid: %v", rerr)
	}
	pid, perr := strconv.Atoi(strings.TrimSpace(string(rawPID)))
	if perr != nil {
		t.Fatalf("parse child pid %q: %v", string(rawPID), perr)
	}
	deadline := time.Now().Add(300 * time.Millisecond)
	for {
		kerr := syscall.Kill(pid, 0)
		if errors.Is(kerr, syscall.ESRCH) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("child sleep pid %d still alive after timeout (err=%v)", pid, kerr)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestFSAndDiagnosticHelpers(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	dst := filepath.Join(tmp, "secret.txt")
	if err := os.WriteFile(dst, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := atomicWriteFile(dst, []byte("new")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("atomicWriteFile perm = %o, want 600", info.Mode().Perm())
	}

	copied := filepath.Join(tmp, "copied.txt")
	if err := os.WriteFile(copied, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := atomicCopyFile(dst, copied); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(copied)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Errorf("atomicCopyFile content = %q, want %q", string(got), "new")
	}
	info, err = os.Stat(copied)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("atomicCopyFile perm = %o, want 600", info.Mode().Perm())
	}

	if _, err := findRootFrom(tmp); err == nil {
		t.Error("expected findRootFrom on empty temp dir to fail")
	}
	long := "  hello\n\t" + strings.Repeat("a", maxDiagnosticLen+20) + "  "
	diag := diagnosticLine(long)
	if !strings.HasPrefix(diag, "hello ") || !strings.HasSuffix(diag, "...") || len(diag) != maxDiagnosticLen+3 {
		t.Errorf("diagnosticLine unexpected result: len=%d val=%.40s...%s", len(diag), diag, diag[len(diag)-10:])
	}
}
