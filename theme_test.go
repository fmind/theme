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
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"

	"github.com/fmind/theme/v17/internal/theme"
	"github.com/fmind/theme/v17/palette"
)

var (
	semverRe         = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	themePortLinkRe  = regexp.MustCompile(`\]\(themes/([^/]+)/[^)]*\)`)
	headingBoundsRe  = regexp.MustCompile(`\n#{2,3} `)
	cssCommentRe     = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssRuleBlockRe   = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
	typstColorsRe    = regexp.MustCompile(`(?s)#let colors = \((.*?)\n\)`)
	typstColorItemRe = regexp.MustCompile(`([a-z-]+):\s*rgb\("(#[0-9a-fA-F]{6})"\)`)
	ghosttyPaletteRe = regexp.MustCompile(`(?m)^palette\s*=\s*(\d+)=(#[0-9a-fA-F]{6})\s*$`)
	nvimTermColorRe  = regexp.MustCompile(`(?m)^vim\.g\.terminal_color_(\d+)\s*=\s*"(#[0-9a-fA-F]{6})"\s*$`)
	vhsSetThemeRe    = regexp.MustCompile(`(?m)^Set Theme (\{.*\})\s*$`)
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

func TestPaletteMatchesDesignMD(t *testing.T) {
	t.Parallel()
	doc, err := theme.LoadEmbeddedDesign()
	if err != nil {
		t.Fatalf("LoadEmbeddedDesign: %v", err)
	}
	all := palette.All()
	if len(doc.Colors) != len(all) {
		t.Fatalf("DESIGN.md colors = %d, palette.All() = %d", len(doc.Colors), len(all))
	}
	for i, tok := range all {
		got := doc.Colors[i]
		if got.Key != tok.Name || !strings.EqualFold(got.Val, tok.Hex) {
			t.Errorf("color[%d]: DESIGN.md=(%q,%q) palette=(%q,%q)", i, got.Key, got.Val, tok.Name, tok.Hex)
		}
	}
}

func TestTerminalPortsMatchPaletteANSI(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	want := palette.ANSI()
	for i := range want {
		want[i] = strings.ToLower(want[i])
	}

	ghosttyRaw, err := os.ReadFile(filepath.Join(root, "themes/ghostty/fmind"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := parseIndexedANSI(string(ghosttyRaw), ghosttyPaletteRe); err != nil || got != want {
		t.Errorf("themes/ghostty/fmind ANSI mismatch: err=%v\ngot:  %v\nwant: %v", err, got, want)
	}

	nvimRaw, err := os.ReadFile(filepath.Join(root, "themes/nvim/colors/fmind.lua"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := parseIndexedANSI(string(nvimRaw), nvimTermColorRe); err != nil || got != want {
		t.Errorf("themes/nvim/colors/fmind.lua ANSI mismatch: err=%v\ngot:  %v\nwant: %v", err, got, want)
	}

	vhsRaw, err := os.ReadFile(filepath.Join(root, "themes/vhs/fmind.tape"))
	if err != nil {
		t.Fatal(err)
	}
	m := vhsSetThemeRe.FindSubmatch(vhsRaw)
	if len(m) < 2 {
		t.Fatal("themes/vhs/fmind.tape missing Set Theme JSON")
	}
	var vhsMap map[string]string
	if err := json.Unmarshal(m[1], &vhsMap); err != nil {
		t.Fatalf("parse VHS Set Theme JSON: %v", err)
	}
	vhsKeys := [16]string{
		"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
		"brightBlack", "brightRed", "brightGreen", "brightYellow",
		"brightBlue", "brightMagenta", "brightCyan", "brightWhite",
	}
	var vhsANSI [16]string
	for i, k := range vhsKeys {
		vhsANSI[i] = strings.ToLower(vhsMap[k])
	}
	if vhsANSI != want {
		t.Errorf("themes/vhs/fmind.tape ANSI mismatch:\ngot:  %v\nwant: %v", vhsANSI, want)
	}

	starRaw, err := os.ReadFile(filepath.Join(root, "themes/starship/fmind.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var starDoc struct {
		Palettes struct {
			Fmind map[string]string `toml:"fmind"`
		} `toml:"palettes"`
	}
	if err := toml.Unmarshal(starRaw, &starDoc); err != nil {
		t.Fatalf("parse themes/starship/fmind.toml: %v", err)
	}
	starKeys := [16]string{
		"black", "red", "green", "yellow", "blue", "purple", "cyan", "white",
		"bright-black", "bright-red", "bright-green", "bright-yellow",
		"bright-blue", "bright-purple", "bright-cyan", "bright-white",
	}
	var starANSI [16]string
	for i, k := range starKeys {
		starANSI[i] = strings.ToLower(starDoc.Palettes.Fmind[k])
	}
	if starANSI != want {
		t.Errorf("themes/starship/fmind.toml ANSI mismatch:\ngot:  %v\nwant: %v", starANSI, want)
	}
}

func parseIndexedANSI(text string, re *regexp.Regexp) ([16]string, error) {
	var out [16]string
	var seen [16]bool
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		idx, err := strconv.Atoi(m[1])
		if err != nil || idx < 0 || idx > 15 {
			return out, fmt.Errorf("invalid ANSI index %q", m[1])
		}
		out[idx] = strings.ToLower(m[2])
		seen[idx] = true
	}
	for i, ok := range seen {
		if !ok {
			return out, fmt.Errorf("missing ANSI slot %d", i)
		}
	}
	return out, nil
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
	wantMDs := []string{"AGENTS.md", "DESIGN.md", "README.md"}
	if !slices.Equal(wantMDs, rootMDs) {
		t.Fatalf("root markdown files = %v, want %v", rootMDs, wantMDs)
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
	colors := theme.CanonicalPalette()
	raw, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(raw)

	_, afterThemes, ok := strings.Cut(readme, "\n## Native port catalog\n")
	if !ok {
		t.Fatal("README.md missing '## Native port catalog' section")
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
	if !slices.Equal(apps, documented) {
		t.Fatalf("README ## Native port catalog ports = %v, themes/ = %v", documented, apps)
	}

	_, afterPalette, ok := strings.Cut(readme, "\n## Palette\n")
	if !ok {
		t.Fatal("README.md missing '## Palette' section")
	}
	paletteSection := afterPalette
	if loc := headingBoundsRe.FindStringIndex(afterPalette); loc != nil {
		paletteSection = afterPalette[:loc[0]]
	}
	lowPalette := strings.ToLower(paletteSection)
	for color := range colors {
		if !strings.Contains(lowPalette, color) {
			t.Errorf("README.md ## Palette missing canonical color %s", color)
		}
	}

	rep, err := theme.Audit(root, []string{"screenshots/banner.svg", "screenshots/palette.svg"}, theme.AuditOptions{})
	if err != nil || len(rep.Findings) > 0 {
		t.Fatalf("screenshot SVG audit failed: err=%v findings=%+v", err, rep)
	}
	bannerRep, err := theme.Audit(root, []string{"screenshots/banner.svg"}, theme.AuditOptions{Banner: true})
	if err != nil || len(bannerRep.Findings) > 0 {
		t.Fatalf("screenshot banner audit failed: err=%v findings=%+v", err, bannerRep)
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
	colors := theme.CanonicalPalette()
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
	if !slices.Equal(releaseManifests, manifests) {
		t.Errorf("release manifests = %v, want %v", manifests, releaseManifests)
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
	if !maps.Equal(wantColors, gotColors) {
		t.Fatalf("themes/typst/fmind.typ colors mismatch: got=%v want=%v", gotColors, wantColors)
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
