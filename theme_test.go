package theme_test

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"

	theme "github.com/fmind/theme/v16"
)

var (
	semverRe         = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	themePortLinkRe  = regexp.MustCompile(`\]\(themes/([^/]+)/[^)]*\)`)
	headingBoundsRe  = regexp.MustCompile(`\n#{2,3} `)
	cssCommentRe     = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssRuleBlockRe   = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
	typstColorsRe    = regexp.MustCompile(`(?s)#let colors = \((.*?)\n\)`)
	typstColorItemRe = regexp.MustCompile(`([a-z-]+):\s*rgb\("(#[0-9a-fA-F]{6})"\)`)
	releaseManifests = []string{"themes/antigravity/plugin.json"}
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err := theme.FindRepoRoot(wd)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func gitFiles(t *testing.T, root string, pathspecs ...string) []string {
	t.Helper()
	args := append([]string{"ls-files", "--cached", "--others", "--exclude-standard", "-z", "--"}, pathspecs...)
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	seen := make(map[string]struct{})
	var res []string
	for raw := range strings.SplitSeq(string(out), "\x00") {
		if raw == "" {
			continue
		}
		if _, ok := seen[raw]; ok {
			continue
		}
		seen[raw] = struct{}{}
		if info, lerr := os.Lstat(filepath.Join(root, filepath.FromSlash(raw))); lerr == nil && info.Mode().IsRegular() {
			res = append(res, raw)
		}
	}
	slices.Sort(res)
	return res
}

func TestEmbeddedAssetsAndParity(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	assets, err := theme.ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) < 25 {
		t.Fatalf("expected >= 25 embedded assets, got %d", len(assets))
	}
	for _, a := range assets {
		embedded, err := theme.ReadAsset(a.Path)
		if err != nil {
			t.Fatalf("ReadAsset(%q): %v", a.Path, err)
		}
		onDisk, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(a.Path)))
		if err != nil {
			t.Fatalf("read disk %s: %v", a.Path, err)
		}
		if !bytes.Equal(embedded, onDisk) {
			t.Errorf("embedded %s differs from repository file", a.Path)
		}
	}
	if _, err := theme.ReadAsset("../etc/passwd"); err == nil {
		t.Error("expected traversal path error")
	}
	if _, err := theme.ReadAsset("themes/does-not-exist"); err == nil {
		t.Error("expected missing asset error")
	}
}

func TestDesignLintAndExport(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	doc, err := theme.LoadEmbeddedDesign()
	if err != nil {
		t.Fatalf("LoadEmbeddedDesign: %v", err)
	}
	if len(doc.Colors) != len(theme.CanonicalColorKeys()) {
		t.Fatalf("expected %d canonical colors, got %d", len(theme.CanonicalColorKeys()), len(doc.Colors))
	}

	jsonOut, err := theme.ExportJSON(doc)
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(jsonOut, &parsed); err != nil {
		t.Fatalf("ExportJSON invalid JSON: %v", err)
	}
	if parsed["name"] != "Fmind" {
		t.Errorf("ExportJSON name = %v, want Fmind", parsed["name"])
	}

	repoDesign, err := os.ReadFile(filepath.Join(root, "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	crlfDoc, crlfHeadings, err := theme.ParseDesign([]byte(strings.ReplaceAll(string(repoDesign), "\n", "\r\n")))
	if err != nil {
		t.Fatalf("ParseDesign CRLF: %v", err)
	}
	if findings := theme.LintDesign(crlfDoc, crlfHeadings); len(findings) > 0 {
		t.Fatalf("LintDesign CRLF failed: %v", findings)
	}

	cases := []struct {
		name    string
		mutate  func(string) string
		wantErr string
	}{
		{
			name:    "broken token ref",
			mutate:  func(s string) string { return strings.Replace(s, `"{colors.primary}"`, `"{colors.missing}"`, 1) },
			wantErr: "unresolved token reference",
		},
		{
			name: "low contrast",
			mutate: func(s string) string {
				return strings.Replace(s,
					"  button-primary:\n    backgroundColor: \"{colors.primary}\"\n    textColor: \"{colors.canvas}\"",
					"  button-primary:\n    backgroundColor: \"{colors.canvas}\"\n    textColor: \"{colors.hairline}\"",
					1)
			},
			wantErr: "contrast(",
		},
		{
			name:    "missing section",
			mutate:  func(s string) string { return strings.Replace(s, "## Do's and Don'ts", "## Extra", 1) },
			wantErr: "missing required section",
		},
		{
			name:    "duplicate section",
			mutate:  func(s string) string { return s + "\n## Colors\n" },
			wantErr: "duplicate section heading",
		},
		{
			name: "out of order sections",
			mutate: func(s string) string {
				s = strings.Replace(s, "## Shapes", "## TEMP_SWAP", 1)
				s = strings.Replace(s, "## Layout", "## Shapes", 1)
				return strings.Replace(s, "## TEMP_SWAP", "## Layout", 1)
			},
			wantErr: "out of canonical order",
		},
		{
			name:    "missing canonical color",
			mutate:  func(s string) string { return strings.Replace(s, "  information: \"#00636D\"\n", "", 1) },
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
			name:    "duplicate top-level block",
			mutate:  func(s string) string { return s + "\n```yaml\nrounded:\n  sm: 4px\n```\n" },
			wantErr: "duplicate top-level key",
		},
		{
			name:    "invalid motion duration",
			mutate:  func(s string) string { return strings.Replace(s, "duration: 150ms", "duration: 150s", 1) },
			wantErr: "duration",
		},
		{
			name:    "empty typography fontSize",
			mutate:  func(s string) string { return strings.Replace(s, "fontSize: 48px", `fontSize: ""`, 1) },
			wantErr: "fontSize",
		},
		{
			name: "unknown typography key",
			mutate: func(s string) string {
				return strings.Replace(s, "fontSize: 48px", "fontSize: 48px\n    bogus: 1px", 1)
			},
			wantErr: `unknown key "bogus"`,
		},
		{
			name: "unknown component property",
			mutate: func(s string) string {
				return strings.Replace(s, "  cursor:\n    backgroundColor: \"{colors.focus}\"", "  cursor:\n    backgroundColor: \"{colors.focus}\"\n    borderColor: \"{colors.hairline}\"", 1)
			},
			wantErr: `unknown key "borderColor"`,
		},
		{
			name: "color-only component raw hex",
			mutate: func(s string) string {
				return strings.Replace(s, "  cursor:\n    backgroundColor: \"{colors.focus}\"", "  cursor:\n    backgroundColor: \"#123456\"", 1)
			},
			wantErr: `component "cursor".backgroundColor`,
		},
		{
			name: "color-only component wrong token group",
			mutate: func(s string) string {
				return strings.Replace(s, "  cursor:\n    backgroundColor: \"{colors.focus}\"", "  cursor:\n    backgroundColor: \"{typography.display}\"", 1)
			},
			wantErr: "expected {colors.<name>}",
		},
		{
			name:    "invalid rounded value",
			mutate:  func(s string) string { return strings.Replace(s, "  md: 8px", `  md: ""`, 1) },
			wantErr: `rounded "md"`,
		},
	}
	for _, tc := range cases {
		d, h, perr := theme.ParseDesign([]byte(tc.mutate(string(repoDesign))))
		if perr != nil {
			if !strings.Contains(perr.Error(), tc.wantErr) {
				t.Errorf("%s: parse error = %q, want %q", tc.name, perr, tc.wantErr)
			}
			continue
		}
		findings := theme.LintDesign(d, h)
		joined := strings.Join(findings, "\n")
		if !strings.Contains(joined, tc.wantErr) {
			t.Errorf("%s: findings = %q, want %q", tc.name, joined, tc.wantErr)
		}
	}
}

func TestSyncAndConfig(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfgText := `
sync:
  - from: themes/vhs/fmind.tape
    to: docs/assets/theme.tape
  - from: artworks/logo.png
    to: static/logo.png
audit:
  paths:
    - docs/assets/theme.tape
  ignore_hex:
    - "#123456"
`
	cfg, err := theme.ParseConfig([]byte(cfgText))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if len(cfg.Sync) != 2 || len(cfg.Audit.Paths) != 1 {
		t.Fatalf("unexpected parsed config: %+v", cfg)
	}
	if _, err := theme.ParseConfig([]byte("bogus: true\n")); err == nil {
		t.Error("expected unknown config key rejection")
	}
	if _, err := theme.ParseConfig([]byte("a: &x\n  from: DESIGN.md\n  to: a\nsync:\n  - *x\n")); err == nil {
		t.Error("expected YAML alias rejection")
	}

	// Dry run creates nothing.
	dry, err := theme.Sync(dir, cfg.Sync, theme.SyncOptions{DryRun: true, Diff: true})
	if err != nil {
		t.Fatalf("Sync dry-run: %v", err)
	}
	if dry.Changed != 2 {
		t.Fatalf("dry-run changed = %d, want 2", dry.Changed)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs/assets/theme.tape")); err == nil {
		t.Fatal("dry-run must not write files")
	}

	// Check reports missing files.
	chk, err := theme.Sync(dir, cfg.Sync, theme.SyncOptions{CheckOnly: true, Diff: true})
	if err != nil {
		t.Fatalf("Sync check missing: %v", err)
	}
	if chk.Drifted != 2 {
		t.Fatalf("missing drifted = %d, want 2", chk.Drifted)
	}

	// Real sync writes atomically.
	rep, err := theme.Sync(dir, cfg.Sync, theme.SyncOptions{})
	if err != nil {
		t.Fatalf("Sync write: %v", err)
	}
	if rep.Changed != 2 {
		t.Fatalf("sync changed = %d, want 2", rep.Changed)
	}

	// Clean check passes.
	chk, err = theme.Sync(dir, cfg.Sync, theme.SyncOptions{CheckOnly: true})
	if err != nil || chk.Drifted != 0 || chk.Unchanged != 2 {
		t.Fatalf("clean check = (%+v, %v), want 0 drifted, 2 unchanged", chk, err)
	}

	// Drift detected with line diff.
	if err := os.WriteFile(filepath.Join(dir, "docs/assets/theme.tape"), []byte("Set Theme {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	chk, err = theme.Sync(dir, cfg.Sync, theme.SyncOptions{CheckOnly: true, Diff: true})
	if err != nil || chk.Drifted != 1 || chk.Results[0].Diff == "" {
		t.Fatalf("drift check = (%+v, %v), want 1 drifted with diff", chk, err)
	}

	// Traversal and symlink targets are rejected.
	if _, err := theme.Sync(dir, []theme.FileMapping{{From: "DESIGN.md", To: "../escape.md"}}, theme.SyncOptions{}); err == nil {
		t.Error("expected path traversal rejection")
	}
	linkPath := filepath.Join(dir, "link.tape")
	if err := os.Symlink(filepath.Join(dir, "docs/assets/theme.tape"), linkPath); err != nil {
		t.Fatal(err)
	}
	if _, err := theme.Sync(dir, []theme.FileMapping{{From: "themes/vhs/fmind.tape", To: "link.tape"}}, theme.SyncOptions{}); err == nil {
		t.Error("expected symlink overwrite rejection")
	}
}

func TestAuditScanners(t *testing.T) {
	t.Parallel()
	palette, err := theme.CanonicalPalette()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		rel     string
		text    string
		wantBad bool
	}{
		{
			name:    "valid palette hex and rgba alpha",
			rel:     "themes/css/fmind.css",
			text:    "color: #174ea6; background: #174ea61a; shadow: rgb(32 33 36 / 12%);",
			wantBad: false,
		},
		{
			name:    "reject off-palette hex",
			rel:     "themes/css/fmind.css",
			text:    "color: #123456;",
			wantBad: true,
		},
		{
			name:    "reject AARRGGBB hex disguised as RRGGBBAA",
			rel:     "themes/css/fmind.css",
			text:    "color: #ff174ea6;",
			wantBad: true,
		},
		{
			name:    "reject uppercase CSS RGB",
			rel:     "themes/css/fmind.css",
			text:    "color: RGB(1, 2, 3);",
			wantBad: true,
		},
		{
			name:    "reject off-palette fish bare hex",
			rel:     "themes/fish/fmind.theme",
			text:    "fish_color_normal 123456\n",
			wantBad: true,
		},
		{
			name:    "ignore 6-hex substring inside fish comment word",
			rel:     "themes/fish/fmind.theme",
			text:    "# embedded colors stay valid\nfish_color_normal 202124\n",
			wantBad: false,
		},
		{
			name:    "reject off-palette ripgrep RGB",
			rel:     "themes/ripgrep/fmind.ripgreprc",
			text:    "--colors=path:fg:1,2,3\n",
			wantBad: true,
		},
		{
			name:    "reject off-palette GREP_COLORS SGR",
			rel:     "README.md",
			text:    `export GREP_COLORS='fn=01;38;2;1;2;3'`,
			wantBad: true,
		},
		{
			name:    "reject invalid ANSI SGR code",
			rel:     "README.md",
			text:    `export LESS_TERMCAP_so=$'\e[999m'`,
			wantBad: true,
		},
	}
	for _, tc := range cases {
		got := theme.AuditText(tc.rel, tc.text, palette)
		if (len(got) > 0) != tc.wantBad {
			t.Errorf("%s: AuditText(%q) = %v, wantBad=%v", tc.name, tc.rel, got, tc.wantBad)
		}
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ok.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="#174EA6"/></svg>`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.css"), []byte("a { color: #123456; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, err := theme.Audit(dir, []string{"."}, theme.AuditOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.CheckedFiles != 2 || len(rep.Findings) != 1 || rep.Findings[0].Value != "#123456" {
		t.Fatalf("unexpected audit report: %+v", rep)
	}
	repIgnored, err := theme.Audit(dir, []string{"."}, theme.AuditOptions{IgnoreHex: []string{"#123456"}})
	if err != nil || len(repIgnored.Findings) != 0 {
		t.Fatalf("ignore_hex audit failed: rep=%+v err=%v", repIgnored, err)
	}
}

func TestGenerateCleanOnRepo(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	rep, err := theme.Generate(root, false)
	if err != nil {
		t.Fatalf("theme.Generate check failed: %v (rep=%+v)", err, rep)
	}
}

func TestMarkdownLayout(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	var rootMDs []string
	for _, rel := range gitFiles(t, root, "*.md") {
		if filepath.Dir(filepath.FromSlash(rel)) == "." {
			rootMDs = append(rootMDs, rel)
		}
	}
	if diff := cmp.Diff([]string{"AGENTS.md", "DESIGN.md", "README.md"}, rootMDs); diff != "" {
		t.Fatalf("root markdown files mismatch (-want +got):\n%s", diff)
	}
	for _, rel := range gitFiles(t, root, "themes", "artworks", "banners", "wallpapers") {
		if filepath.Base(rel) == "README.md" {
			t.Errorf("unexpected nested README: %s", rel)
		}
	}
}

func TestCatalogAndPaletteDocumented(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	colors, err := theme.CanonicalPalette()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(raw)

	_, afterThemes, ok := strings.Cut(readme, "\n### Themes\n")
	if !ok {
		t.Fatal("README.md missing '### Themes' section")
	}
	catalog := afterThemes
	if loc := headingBoundsRe.FindStringIndex(afterThemes); loc != nil {
		catalog = afterThemes[:loc[0]]
	}
	portSet := make(map[string]bool)
	for _, m := range themePortLinkRe.FindAllStringSubmatch(catalog, -1) {
		portSet[m[1]] = true
	}
	documented := slices.Sorted(maps.Keys(portSet))

	entries, err := os.ReadDir(filepath.Join(root, "themes"))
	if err != nil {
		t.Fatal(err)
	}
	var apps []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			apps = append(apps, e.Name())
		}
	}
	slices.Sort(apps)
	if diff := cmp.Diff(apps, documented); diff != "" {
		t.Fatalf("README ### Themes ports mismatch (-themes/ +README.md):\n%s", diff)
	}

	_, afterPalette, ok := strings.Cut(readme, "\n### Palette\n")
	if !ok {
		t.Fatal("README.md missing '### Palette' section")
	}
	paletteSection := afterPalette
	if loc := headingBoundsRe.FindStringIndex(afterPalette); loc != nil {
		paletteSection = afterPalette[:loc[0]]
	}
	lowPalette := strings.ToLower(paletteSection)
	for color := range colors {
		if !strings.Contains(lowPalette, color) {
			t.Errorf("README.md ### Palette missing canonical color %s", color)
		}
	}

	rep, err := theme.Audit(root, []string{"screenshots/banner.svg", "screenshots/palette.svg"}, theme.AuditOptions{})
	if err != nil || len(rep.Findings) > 0 {
		t.Fatalf("screenshot SVG audit failed: err=%v findings=%+v", err, rep)
	}
	palData, err := os.ReadFile(filepath.Join(root, "screenshots/palette.svg"))
	if err != nil {
		t.Fatal(err)
	}
	low := strings.ToLower(string(palData))
	for color := range colors {
		if !strings.Contains(low, color) {
			t.Errorf("screenshots/palette.svg missing canonical color %s", color)
		}
	}
}

func TestStructuredThemeFilesAndColors(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	colors, err := theme.CanonicalPalette()
	if err != nil {
		t.Fatal(err)
	}
	themeFiles := gitFiles(t, root, "themes")
	var manifests []string
	offPalette := make([]theme.AuditFinding, 0, len(themeFiles))

	for _, rel := range themeFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if !utf8.Valid(data) {
			t.Fatalf("%s contains invalid UTF-8 bytes", rel)
		}
		text := string(data)
		ext := strings.ToLower(filepath.Ext(rel))
		switch {
		case ext == ".toml":
			var doc any
			if err := toml.Unmarshal(data, &doc); err != nil {
				t.Errorf("%s TOML parse error: %v", rel, err)
			}
		case ext == ".yaml" || ext == ".yml":
			var doc any
			if err := yaml.Unmarshal(data, &doc); err != nil {
				t.Errorf("%s YAML parse error: %v", rel, err)
			}
		case ext == ".json":
			var doc map[string]any
			if err := json.Unmarshal(data, &doc); err != nil {
				t.Errorf("%s JSON parse error: %v", rel, err)
			} else if ver, ok := doc["version"].(string); ok && semverRe.MatchString(ver) {
				manifests = append(manifests, rel)
			}
		case ext == ".svg" || ext == ".tmtheme" || strings.HasPrefix(strings.TrimSpace(text), "<?xml"):
			if _, err := theme.ParseXMLRoot(data); err != nil {
				t.Errorf("%s XML parse error: %v", rel, err)
			}
		}
		offPalette = append(offPalette, theme.AuditText(rel, text, colors)...)
	}
	if diff := cmp.Diff(releaseManifests, manifests); diff != "" {
		t.Errorf("release manifests mismatch (-want +got):\n%s", diff)
	}
	readmeBytes, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	offPalette = append(offPalette, theme.AuditText("README.md", string(readmeBytes), colors)...)
	if len(offPalette) > 0 {
		t.Fatalf("off-palette colors found: %+v", offPalette)
	}
}

func splitTopLevelCommas(s string) []string {
	var parts []string
	depth := 0
	start := 0
	for i := range len(s) {
		switch s[i] {
		case '(', '[':
			depth++
		case ')', ']':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

func parseFlatCSSRules(css string) map[string]map[string]string {
	cleaned := cssCommentRe.ReplaceAllString(css, "")
	rules := make(map[string]map[string]string)
	for _, m := range cssRuleBlockRe.FindAllStringSubmatch(cleaned, -1) {
		decls := make(map[string]string)
		for entry := range strings.SplitSeq(m[2], ";") {
			prop, val, ok := strings.Cut(entry, ":")
			if !ok {
				continue
			}
			prop = strings.TrimSpace(prop)
			val = strings.Join(strings.Fields(val), " ")
			if prop != "" {
				decls[prop] = val
			}
		}
		for _, sel := range splitTopLevelCommas(m[1]) {
			norm := strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(sel), "&")), " ")
			if norm == "" {
				continue
			}
			if rules[norm] == nil {
				rules[norm] = make(map[string]string, len(decls))
			}
			maps.Copy(rules[norm], decls)
		}
	}
	return rules
}

func extractSchemeBlock(css, scheme string) (string, error) {
	marker := fmt.Sprintf(`[data-md-color-scheme=%q]`, scheme)
	idx := strings.Index(css, marker)
	if idx < 0 {
		return "", fmt.Errorf("missing %s block", marker)
	}
	open := strings.IndexByte(css[idx:], '{')
	if open < 0 {
		return "", fmt.Errorf("missing opening brace for %s", marker)
	}
	start := idx + open + 1
	depth := 1
	for i := start; i < len(css); i++ {
		switch css[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[start:i], nil
			}
		}
	}
	return "", fmt.Errorf("unclosed %s block", marker)
}

func TestZensicalMermaidParity(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	mermaidRaw, err := os.ReadFile(filepath.Join(root, "themes/mermaid/fmind.css"))
	if err != nil {
		t.Fatal(err)
	}
	zensicalRaw, err := os.ReadFile(filepath.Join(root, "themes/zensical/fmind.css"))
	if err != nil {
		t.Fatal(err)
	}
	zensicalClean := cssCommentRe.ReplaceAllString(string(zensicalRaw), "")
	defaultBlock, err := extractSchemeBlock(zensicalClean, "default")
	if err != nil {
		t.Fatalf("zensical default block: %v", err)
	}
	slateBlock, err := extractSchemeBlock(zensicalClean, "slate")
	if err != nil {
		t.Fatalf("zensical slate block: %v", err)
	}
	defaultRules := parseFlatCSSRules(defaultBlock)
	slateRules := parseFlatCSSRules(slateBlock)

	const darkPrefix = `:is([data-theme="dark"], [data-md-color-scheme="slate"], .dark) `
	mermaidRules := parseFlatCSSRules(string(mermaidRaw))
	if len(mermaidRules) == 0 {
		t.Fatal("themes/mermaid/fmind.css yielded no CSS rules")
	}
	for sel, decls := range mermaidRules {
		target := defaultRules
		targetName := "default"
		wantSel := sel
		if trimmed, isDark := strings.CutPrefix(sel, darkPrefix); isDark {
			target = slateRules
			targetName = "slate"
			wantSel = trimmed
		}
		gotDecls := target[wantSel]
		for prop, wantVal := range decls {
			if gotVal := gotDecls[prop]; gotVal != wantVal {
				t.Errorf("themes/zensical/fmind.css [%s] %q %s = %q, want %q (from themes/mermaid/fmind.css)",
					targetName, wantSel, prop, gotVal, wantVal)
			}
		}
	}
}

func TestTypstCompileAndColors(t *testing.T) {
	t.Parallel()
	typstBin, err := exec.LookPath("typst")
	if err != nil {
		t.Fatalf("typst not found on PATH (run `mise install`): %v", err)
	}
	root := repoRoot(t)
	doc, err := theme.LoadEmbeddedDesign()
	if err != nil {
		t.Fatal(err)
	}
	wantColors := make(map[string]string, len(doc.ColorMap))
	for k, v := range doc.ColorMap {
		wantColors[k] = strings.ToLower(v)
	}
	rawTypst, err := os.ReadFile(filepath.Join(root, "themes/typst/fmind.typ"))
	if err != nil {
		t.Fatal(err)
	}
	block := typstColorsRe.FindStringSubmatch(string(rawTypst))
	if block == nil {
		t.Fatal("themes/typst/fmind.typ missing #let colors = (...) block")
	}
	gotColors := make(map[string]string)
	for _, m := range typstColorItemRe.FindAllStringSubmatch(block[1], -1) {
		gotColors[m[1]] = strings.ToLower(m[2])
	}
	if diff := cmp.Diff(wantColors, gotColors); diff != "" {
		t.Fatalf("themes/typst/fmind.typ colors mismatch (-DESIGN.md +fmind.typ):\n%s", diff)
	}

	work := t.TempDir()
	for _, pair := range [][2]string{
		{"themes/typst/fmind.typ", "fmind.typ"},
		{"themes/bat/fmind.tmTheme", "fmind.tmTheme"},
	} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pair[0])))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, pair[1]), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	diagramSrc := `#import "fmind.typ": *
#show: fmind-diagram.with(margin: 12pt)
#frame[#diagram-group("Platform", [#diagram-actor[User] #flow-arrow(step: 1, caption: "call") #diagram-container[#tile("API", "HTTP/2")]])]
`
	if err := os.WriteFile(filepath.Join(work, "diagram.typ"), []byte(diagramSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), typstBin, "compile", "--format", "svg", "diagram.typ", "diagram.svg")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("typst diagram compile failed: %v\n%s", err, out)
	}
	svgData, err := os.ReadFile(filepath.Join(work, "diagram.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if tag, err := theme.ParseXMLRoot(svgData); err != nil || tag != "svg" {
		t.Fatalf("compiled diagram.svg invalid XML: tag=%q err=%v", tag, err)
	}

	docSrc := `#import "fmind.typ": *
#show: fmind-doc.with(code-theme: read("fmind.tmTheme", encoding: none))
= Heading 1
Inline ` + "`code`" + ` and #link("https://fmind.dev")[link].
` + "```python\ndef ok() -> bool:\n    return True\n```\n"
	if err := os.WriteFile(filepath.Join(work, "doc.typ"), []byte(docSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd = exec.CommandContext(t.Context(), typstBin, "compile", "doc.typ", "doc.pdf")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("typst doc compile failed: %v\n%s", err, out)
	}
	pdfData, err := os.ReadFile(filepath.Join(work, "doc.pdf"))
	if err != nil || !bytes.HasPrefix(pdfData, []byte("%PDF-")) {
		t.Fatalf("compiled doc.pdf invalid: err=%v len=%d", err, len(pdfData))
	}
}
