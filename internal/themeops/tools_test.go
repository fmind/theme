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

	// Real repository DESIGN.md and generated CSS/Tailwind files are valid and up to date.
	repoRoot, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	var errBuf bytes.Buffer
	if err := RunDesign(t.Context(), repoRoot, false, &errBuf); err != nil {
		t.Fatalf("repo DESIGN.md check failed: %v stderr=%q", err, errBuf.String())
	}

	repoDesign, err := os.ReadFile(filepath.Join(repoRoot, "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	newTempRepo := func(designContent []byte) (string, string, string) {
		t.Helper()
		dir := t.TempDir()
		cssPath := filepath.Join(dir, "themes/css/fmind.css")
		twPath := filepath.Join(dir, "themes/tailwind/fmind.css")
		if err := atomicWriteFile(filepath.Join(dir, "DESIGN.md"), designContent); err != nil {
			t.Fatal(err)
		}
		if err := atomicWriteFile(cssPath, []byte("/* stale */\n")); err != nil {
			t.Fatal(err)
		}
		if err := atomicWriteFile(twPath, []byte("/* stale */\n")); err != nil {
			t.Fatal(err)
		}
		return dir, cssPath, twPath
	}

	// Clean --write generates deterministic CSS custom properties and idiomatic Tailwind v4 tokens.
	dir, cssPath, twPath := newTempRepo(repoDesign)
	errBuf.Reset()
	if err := RunDesign(t.Context(), dir, true, &errBuf); err != nil {
		t.Fatalf("expected --write success, got %v stderr=%q", err, errBuf.String())
	}
	firstCSS, _ := os.ReadFile(cssPath)
	firstTW, _ := os.ReadFile(twPath)
	if !strings.Contains(string(firstCSS), "--fmind-font-sans:") || !strings.Contains(string(firstCSS), "--fmind-text-headline-lg: 36px;") {
		t.Fatalf("CSS output missing expected typography vars:\n%s", string(firstCSS))
	}
	if !strings.Contains(string(firstTW), "--spacing: 4px;") || strings.Contains(string(firstTW), "--spacing-xl:") || !strings.Contains(string(firstTW), "--container-reading-width: 768px;") || !strings.Contains(string(firstTW), "--text-headline-lg--line-height: 1.2;") {
		t.Fatalf("Tailwind output missing expected v4 tokens:\n%s", string(firstTW))
	}
	// Check passes after --write, and second --write is byte-identical.
	errBuf.Reset()
	if err := RunDesign(t.Context(), dir, false, &errBuf); err != nil {
		t.Fatalf("expected check pass after --write, got %v stderr=%q", err, errBuf.String())
	}
	if err := RunDesign(t.Context(), dir, true, &errBuf); err != nil {
		t.Fatalf("expected second --write success, got %v", err)
	}
	secondCSS, _ := os.ReadFile(cssPath)
	secondTW, _ := os.ReadFile(twPath)
	if !bytes.Equal(firstCSS, secondCSS) || !bytes.Equal(firstTW, secondTW) {
		t.Fatal("RunDesign --write output is not deterministic")
	}

	// Stale output is reported with diff and fails check.
	if err := atomicWriteFile(cssPath, []byte("/* stale css */\n")); err != nil {
		t.Fatal(err)
	}
	errBuf.Reset()
	if err := RunDesign(t.Context(), dir, false, &errBuf); err == nil || !strings.Contains(errBuf.String(), "themes/css/fmind.css is out of date") {
		t.Fatalf("expected stale CSS failure, err=%v stderr=%q", err, errBuf.String())
	}

	// Broken token reference, low contrast, missing section, missing canonical color, and duplicate key fail lint.
	cases := []struct {
		name    string
		mutate  func(string) string
		wantErr string
	}{
		{
			name: "broken token ref",
			mutate: func(s string) string {
				return strings.Replace(s, `backgroundColor: "{colors.primary}"`, `backgroundColor: "{colors.missing}"`, 1)
			},
			wantErr: "token-ref",
		},
		{
			name: "low contrast",
			mutate: func(s string) string {
				return strings.Replace(s, "  button-primary:\n    backgroundColor: \"{colors.primary}\"\n    textColor: \"{colors.canvas}\"", "  button-primary:\n    backgroundColor: \"{colors.canvas}\"\n    textColor: \"{colors.hairline}\"", 1)
			},
			wantErr: "contrast",
		},
		{
			name: "missing section",
			mutate: func(s string) string {
				return strings.Replace(s, "## Do's and Don'ts", "## Extra Notes", 1)
			},
			wantErr: "sections",
		},
		{
			name: "missing canonical color",
			mutate: func(s string) string {
				return strings.Replace(s, "  information: \"#00636D\"\n", "", 1)
			},
			wantErr: "missing canonical color",
		},
		{
			name: "duplicate yaml key",
			mutate: func(s string) string {
				return strings.Replace(s, "  information: \"#00636D\"\n", "  information: \"#00636D\"\n  information: \"#00636D\"\n", 1)
			},
			wantErr: "duplicate key",
		},
		{
			name: "literal hex textColor",
			mutate: func(s string) string {
				return strings.Replace(s, `textColor: "{colors.canvas}"`, `textColor: "#DADCE0"`, 1)
			},
			wantErr: "token-ref",
		},
		{
			name: "empty textColor",
			mutate: func(s string) string {
				return strings.Replace(s, `textColor: "{colors.canvas}"`, `textColor: ""`, 1)
			},
			wantErr: "token-ref",
		},
		{
			name: "non-color backgroundColor ref",
			mutate: func(s string) string {
				return strings.Replace(s, `backgroundColor: "{colors.primary}"`, `backgroundColor: "{spacing.sm}"`, 1)
			},
			wantErr: "token-ref",
		},
		{
			name: "css injection in fontSize",
			mutate: func(s string) string {
				return strings.Replace(s, "fontSize: 48px", `fontSize: "48px; color: red}"`, 1)
			},
			wantErr: "is invalid",
		},
		{
			name: "html breakout in fontFamily",
			mutate: func(s string) string {
				return strings.Replace(s, "fontFamily: Google Sans", `fontFamily: "Google Sans</style><script>"`, 1)
			},
			wantErr: "is invalid",
		},
		{
			name: "whitespace letterSpacing",
			mutate: func(s string) string {
				return strings.Replace(s, "letterSpacing: -0.02em", `letterSpacing: "   "`, 1)
			},
			wantErr: "is invalid",
		},
		{
			name: "unknown frontmatter key",
			mutate: func(s string) string {
				return strings.Replace(s, "version: alpha\n", "version: alpha\ncomponent: {}\n", 1)
			},
			wantErr: "unknown frontmatter key",
		},
		{
			name: "unknown typography key",
			mutate: func(s string) string {
				return strings.Replace(s, "letterSpacing: -0.02em", "letterspacing: -0.02em", 1)
			},
			wantErr: "unknown key",
		},
		{
			name: "non-string yaml key",
			mutate: func(s string) string {
				return strings.Replace(s, "  md: 8px\n", "  12: 8px\n", 1)
			},
			wantErr: "non-empty strings",
		},
		{
			name: "background-only literal hex",
			mutate: func(s string) string {
				return strings.Replace(s, "  cursor:\n    backgroundColor: \"{colors.focus}\"", "  cursor:\n    backgroundColor: \"#4285F4\"", 1)
			},
			wantErr: "token-ref",
		},
		{
			name: "quoted newline typography key",
			mutate: func(s string) string {
				return strings.Replace(s, "  display:\n", "  \"bad\\nkey\":\n", 1)
			},
			wantErr: `"bad\nkey"`,
		},
	}
	for _, tc := range cases {
		badDir, badCSS, _ := newTempRepo([]byte(tc.mutate(string(repoDesign))))
		errBuf.Reset()
		err := RunDesign(t.Context(), badDir, true, &errBuf)
		if err == nil || (!strings.Contains(errBuf.String(), tc.wantErr) && !strings.Contains(err.Error(), tc.wantErr)) {
			t.Errorf("%s: want %q, got err=%v stderr=%q", tc.name, tc.wantErr, err, errBuf.String())
		}
		gotCSS, _ := os.ReadFile(badCSS)
		if string(gotCSS) != "/* stale */\n" {
			t.Errorf("%s: --write mutated CSS on lint failure: %q", tc.name, string(gotCSS))
		}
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

	// Exit 1 with stderr warning and schema-invalid JSON preserves both errors.
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{"."}, makeExec(map[string]cmdResult{
		".": {Stdout: `{"vulnerabilities":[{"tool":"python","version":"3.15.3","id":"CVE-1"}]}`, Stderr: "mise WARN rate limit", ExitCode: 1},
	}, nil), &errBuf); err == nil || !strings.Contains(err.Error(), "fixed") || !strings.Contains(err.Error(), "mise WARN rate limit") {
		t.Fatalf("expected schema error and stderr preserved, got %v", err)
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
		if !e.IsDir() && e.Type()&os.ModeSymlink == 0 && (filepath.Ext(e.Name()) == ".png" || filepath.Ext(e.Name()) == ".ttf") {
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

func TestFmtCoord(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   float64
		want string
	}{
		{25, "25"},
		{139.5, "139.5"},
		{-1e-9, "0"},
		{293.2713102776425, "293.27131"},
		{293.27131027764244, "293.27131"},
	}
	for _, tc := range cases {
		if got := fmtCoord(tc.in); got != tc.want {
			t.Errorf("fmtCoord(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWriteArtworkManifestDeterministic(t *testing.T) {
	t.Parallel()
	artworkDir := t.TempDir()
	for name, content := range map[string]string{
		"z.png": "z",
		"a.ttf": "a",
		"m.png": "m",
	} {
		if err := os.WriteFile(filepath.Join(artworkDir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(artworkDir, "a.ttf"), filepath.Join(artworkDir, "skip.png")); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "manifest.json")
	var baseline []byte
	for i := range 5 {
		if err := writeArtworkManifest(artworkDir, nil, dst); err != nil {
			t.Fatalf("run %d writeArtworkManifest: %v", i+1, err)
		}
		data, err := os.ReadFile(dst)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			baseline = data
			if bytes.Contains(data, []byte(`"skip.png"`)) {
				t.Fatalf("manifest inputs must omit symlink skip.png:\n%s", string(data))
			}
			idxA := bytes.Index(data, []byte(`"a.ttf"`))
			idxM := bytes.Index(data, []byte(`"m.png"`))
			idxZ := bytes.Index(data, []byte(`"z.png"`))
			if idxA < 0 || idxM < 0 || idxZ < 0 || idxA >= idxM || idxM >= idxZ {
				t.Fatalf("manifest inputs not sorted by key:\n%s", string(data))
			}
			continue
		}
		if !bytes.Equal(baseline, data) {
			t.Fatalf("writeArtworkManifest output differed on run %d:\nwant:\n%s\ngot:\n%s", i+1, string(baseline), string(data))
		}
	}
}

func TestRunCommandTimeoutReturnsDeadlineExceeded(t *testing.T) {
	t.Parallel()
	_, err := runCommand(t.Context(), t.TempDir(), []string{"sh", "-c", "sleep 10"}, 100*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("runCommand timeout err = %v, want context.DeadlineExceeded", err)
	}
}

func TestRunCommandCancelReapsProcessGroup(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "child.pid")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := runCommand(ctx, dir, []string{"sh", "-c", "sleep 10 & echo $! > child.pid.tmp && mv child.pid.tmp child.pid; wait"}, 10*time.Second)
		done <- err
	}()

	var pid int
	startDeadline := time.Now().Add(5 * time.Second)
	for {
		rawPID, err := os.ReadFile(pidFile)
		if err == nil {
			pid, err = strconv.Atoi(strings.TrimSpace(string(rawPID)))
			if err != nil {
				t.Fatalf("parse child pid %q: %v", string(rawPID), err)
			}
			break
		}
		if time.Now().After(startDeadline) {
			cancel()
			t.Fatalf("child.pid not written before deadline (last err=%v)", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("runCommand cancel err = %v, want context.Canceled", err)
	}
	reapDeadline := time.Now().Add(2 * time.Second)
	for {
		kerr := syscall.Kill(pid, 0)
		if errors.Is(kerr, syscall.ESRCH) {
			break
		}
		if time.Now().After(reapDeadline) {
			t.Fatalf("child sleep pid %d still alive after cancel (err=%v)", pid, kerr)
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
