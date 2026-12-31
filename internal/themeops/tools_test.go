package themeops

import (
	"bufio"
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

	// Real repository DESIGN.md is valid.
	repoRoot, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	var errBuf bytes.Buffer
	if err := RunDesign(t.Context(), repoRoot, &errBuf); err != nil {
		t.Fatalf("repo DESIGN.md check failed: %v stderr=%q", err, errBuf.String())
	}

	repoDesign, err := os.ReadFile(filepath.Join(repoRoot, "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	newTempRepo := func(designContent []byte) string {
		t.Helper()
		dir := t.TempDir()
		if err := atomicWriteFile(filepath.Join(dir, "DESIGN.md"), designContent); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	// Clean temp DESIGN.md passes.
	if err := RunDesign(t.Context(), newTempRepo(repoDesign), &errBuf); err != nil {
		t.Fatalf("expected clean RunDesign pass, got %v stderr=%q", err, errBuf.String())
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
		{
			name: "unknown component property typo",
			mutate: func(s string) string {
				return strings.Replace(s, `textColor: "{colors.canvas}"`, `textcolor: "{colors.canvas}"`, 1)
			},
			wantErr: "unknown key",
		},
		{
			name: "invalid component key",
			mutate: func(s string) string {
				return strings.Replace(s, "  button-primary:\n", "  Button_Primary:\n", 1)
			},
			wantErr: "component key",
		},
		{
			name: "yaml alias in DESIGN.md",
			mutate: func(s string) string {
				return strings.Replace(s, "  canvas: \"#FFFFFF\"\n  surface: \"#F8F9FA\"\n", "  canvas: &c \"#FFFFFF\"\n  surface: *c\n", 1)
			},
			wantErr: "alias",
		},
	}
	for _, tc := range cases {
		badDir := newTempRepo([]byte(tc.mutate(string(repoDesign))))
		errBuf.Reset()
		err := RunDesign(t.Context(), badDir, &errBuf)
		if err == nil || (!strings.Contains(errBuf.String(), tc.wantErr) && !strings.Contains(err.Error(), tc.wantErr)) {
			t.Errorf("%s: want %q, got err=%v stderr=%q", tc.name, tc.wantErr, err, errBuf.String())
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
	if err := runMiseAuditWith(t.Context(), t.TempDir(), []string{".", "artworks", "screenshots"}, makeExec(map[string]cmdResult{
		".":           {Stdout: `{"vulnerabilities":[]}`, ExitCode: 0},
		"artworks":    {Stdout: `{"vulnerabilities":[]}`, ExitCode: 0},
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

	repoRoot, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = repoRoot.Close() }()
	art, _, _, err := buildArtworkComposition(repoRoot)
	if err != nil {
		t.Fatalf("buildArtworkComposition: %v", err)
	}
	wantComp := []byte(svgDocument(artworkWidth, artworkHeight, art))
	gotComp, err := readRegularFileInRoot(repoRoot, "artworks/composition.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotComp, wantComp) {
		t.Error("artworks/composition.svg is out of date; run `mise run artwork`")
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
		svgBytes, err := readRegularFileInRoot(repoRoot, rec.SVG)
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
		if !bytes.Equal(svgBytes, v.renderSVG(art)) {
			t.Errorf("%s is out of date; run `mise run artwork`", rec.SVG)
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

func TestScreenshotStagingAndToolResolution(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	repoRoot, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = repoRoot.Close() }()

	fakeFontDir := t.TempDir()
	fontPath := filepath.Join(fakeFontDir, "GoogleSansCode-Regular.ttf")
	siblingPath := filepath.Join(fakeFontDir, "GoogleSansCode-Bold.ttf")
	if err := os.WriteFile(fontPath, []byte("regular"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(siblingPath, []byte("bold"), 0o600); err != nil {
		t.Fatal(err)
	}

	fakeBinDir := t.TempDir()
	binaries := make(map[string]string, len(screenshotTools))
	for _, tool := range screenshotTools {
		p := filepath.Join(fakeBinDir, tool)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		binaries[tool] = p
	}

	work := t.TempDir()
	env, err := stageScreenshotWorkspace(repoRoot, work, binaries, fontPath)
	if err != nil {
		t.Fatalf("stageScreenshotWorkspace failed: %v", err)
	}
	for _, rel := range []string{
		"demo.tape",
		"editor.lua",
		"theme.tape",
		"sample.py",
		"sample.md",
		"config.kdl",
		"layout.kdl",
		"shell.fish",
		"home/.config/nvim/colors/fmind.lua",
		"home/.config/fish/themes/fmind.theme",
		"home/.config/bat/themes/fmind.tmTheme",
		"home/.config/zellij/themes/fmind.kdl",
		"home/.local/share/fonts/GoogleSansCode-Regular.ttf",
		"home/.local/share/fonts/GoogleSansCode-Bold.ttf",
	} {
		if !isRegularFile(filepath.Join(work, filepath.FromSlash(rel))) {
			t.Errorf("staged workspace missing %s", rel)
		}
	}
	for _, tool := range screenshotTools {
		link, err := os.Readlink(filepath.Join(work, "bin", tool))
		if err != nil || link != binaries[tool] {
			t.Errorf("staged bin/%s symlink = (%q, %v), want %q", tool, link, err, binaries[tool])
		}
	}
	if !slices.Contains(env, "HOME="+filepath.Join(work, "home")) {
		t.Errorf("staged env missing isolated HOME: %v", env)
	}

	// Symlink sample inside repo root fails closed during staging.
	badRepo := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.py")
	if err := os.WriteFile(outside, []byte("secret = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"screenshots/editor.lua", "screenshots/demo.tape", "themes/" + vhsTheme} {
		if err := atomicWriteFile(filepath.Join(badRepo, filepath.FromSlash(rel)), []byte("ok\n")); err != nil {
			t.Fatal(err)
		}
	}
	for _, src := range themeFiles {
		if err := atomicWriteFile(filepath.Join(badRepo, "themes", filepath.FromSlash(src)), []byte("ok\n")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(badRepo, "screenshots/samples"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(badRepo, "screenshots/samples/sample.py")); err != nil {
		t.Fatal(err)
	}
	badRoot, err := os.OpenRoot(badRepo)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = badRoot.Close() }()
	if _, err := stageScreenshotWorkspace(badRoot, t.TempDir(), binaries, fontPath); err == nil {
		t.Fatal("expected symlink sample.py to fail staging")
	}
}

func TestResolveScreenshotToolsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := resolveScreenshotTools(t.Context(), t.TempDir()); err == nil || !strings.Contains(err.Error(), "install ") {
		t.Fatalf("resolveScreenshotTools with empty PATH = %v, want install hint", err)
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
	artworkRoot, err := os.OpenRoot(artworkDir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = artworkRoot.Close() }()
	dst := filepath.Join(t.TempDir(), "manifest.json")
	var baseline []byte
	for i := range 5 {
		if err := writeArtworkManifest(artworkRoot, nil, dst); err != nil {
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
	pidFIFO := filepath.Join(dir, "child.pid.fifo")
	if err := syscall.Mkfifo(pidFIFO, 0o600); err != nil {
		t.Fatal(err)
	}
	fifo, err := os.OpenFile(pidFIFO, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fifo.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := runCommand(ctx, dir, []string{"sh", "-c", "sleep 10 & echo $! > child.pid.fifo; wait"}, 10*time.Second)
		done <- err
	}()

	type pidRead struct {
		raw string
		err error
	}
	readDone := make(chan pidRead, 1)
	go func() {
		raw, rerr := bufio.NewReader(fifo).ReadString('\n')
		readDone <- pidRead{raw: raw, err: rerr}
	}()
	waitTimer := time.NewTimer(5 * time.Second)
	defer waitTimer.Stop()
	var rawPID string
	select {
	case res := <-readDone:
		if res.err != nil {
			cancel()
			t.Fatalf("child.pid.fifo not written before deadline: %v", res.err)
		}
		rawPID = res.raw
	case <-waitTimer.C:
		_ = fifo.Close()
		cancel()
		t.Fatal("child.pid.fifo not written before deadline: timed out waiting for fifo")
	}
	pid, err := strconv.Atoi(strings.TrimSpace(rawPID))
	if err != nil {
		cancel()
		t.Fatalf("parse child pid %q: %v", rawPID, err)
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

	// atomicWriteFileInRoot preserves permissions and rejects traversal and symlinks.
	rootDir := t.TempDir()
	outsideFile := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outsideFile, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootDir, "perm.txt"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(rootDir, "link.txt")); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	if err := atomicWriteFileInRoot(r, "perm.txt", []byte("new")); err != nil {
		t.Fatalf("atomicWriteFileInRoot perm.txt: %v", err)
	}
	pInfo, err := r.Lstat("perm.txt")
	if err != nil || pInfo.Mode().Perm() != 0o600 {
		t.Errorf("atomicWriteFileInRoot perm = (%v, %v), want 600", pInfo, err)
	}
	if err := atomicWriteFileInRoot(r, "link.txt", []byte("evil")); err == nil {
		t.Error("expected atomicWriteFileInRoot to reject symlink")
	}
	if err := atomicWriteFileInRoot(r, "../escape.txt", []byte("evil")); err == nil {
		t.Error("expected atomicWriteFileInRoot to reject parent traversal")
	}

	// limitedBuffer enforces output cap even when subprocess exits on SIGPIPE/EPIPE.
	lb := &limitedBuffer{limit: 4}
	if _, err := lb.Write([]byte("ok")); err != nil {
		t.Fatalf("limitedBuffer small write failed: %v", err)
	}
	if _, err := lb.Write([]byte("123")); !errors.Is(err, errOutputLimit) || !lb.overflow {
		t.Fatalf("limitedBuffer overflow = (%v, overflow=%v), want errOutputLimit", err, lb.overflow)
	}
	if _, err := runCommandEnvWithLimit(t.Context(), toolEnv(), tmp, []string{"sh", "-c", "printf '0123456789abcdef'"}, 5*time.Second, 8); !errors.Is(err, errOutputLimit) {
		t.Fatalf("runCommandEnvWithLimit overflow err = %v, want errOutputLimit", err)
	}
	filtered := filterEnv(
		[]string{"PATH=/bin", "AWS_SECRET_ACCESS_KEY=leak", "MISE_LOCKED=1", "HOME=/tmp"},
		[]string{"PATH", "HOME"},
		[]string{"MISE_"},
	)
	if diff := cmp.Diff([]string{"PATH=/bin", "MISE_LOCKED=1", "HOME=/tmp"}, filtered); diff != "" {
		t.Errorf("filterEnv mismatch (-want +got):\n%s", diff)
	}
	if msg := formatCmdFailure("tool", []string{"--flag"}, 2, "err line", "out line").Error(); !strings.Contains(msg, "exit 2") || !strings.Contains(msg, "err line") || !strings.Contains(msg, "out line") {
		t.Errorf("formatCmdFailure = %q, want exit code, stderr, and stdout", msg)
	}
	if msg := formatCmdFailure("tool", []string{"--flag"}, 1, "", "").Error(); msg != "tool --flag failed (exit 1)" {
		t.Errorf("formatCmdFailure empty = %q", msg)
	}
}
