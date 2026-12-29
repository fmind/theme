package themeops

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
)

func TestGenerateMatchesCheckedInFiles(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if err := RunGenerate(t.Context(), root, false, &out, &errBuf); err != nil {
		t.Fatalf("RunGenerate check failed: %v\nstderr:\n%s", err, errBuf.String())
	}

	repoRoot, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = repoRoot.Close() }()
	p, err := loadPaletteSpec(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	first, err := buildGeneratedFiles(repoRoot, p)
	if err != nil {
		t.Fatal(err)
	}
	second, err := buildGeneratedFiles(repoRoot, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != len(second) {
		t.Fatalf("generated file count differed: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].relPath != second[i].relPath || !bytes.Equal(first[i].data, second[i].data) {
			t.Errorf("non-deterministic output for %s", first[i].relPath)
		}
	}
}

func TestGenerateDetectsAndFixesDrift(t *testing.T) {
	t.Parallel()
	srcRoot, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	tmpRoot := t.TempDir()
	copyRel := func(rel string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(srcRoot, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if err := atomicWriteFile(filepath.Join(tmpRoot, filepath.FromSlash(rel)), data); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{
		"DESIGN.md",
		"artworks/GoogleSans-Bold.ttf",
		"themes/mermaid/fmind.css",
		"themes/zensical/fmind.css",
	} {
		copyRel(rel)
	}
	var out, errBuf bytes.Buffer
	if err := RunGenerate(t.Context(), tmpRoot, true, &out, &errBuf); err != nil {
		t.Fatalf("initial RunGenerate --write failed: %v", err)
	}
	cssRaw, err := os.ReadFile(filepath.Join(tmpRoot, "themes/css/fmind.css"))
	if err != nil {
		t.Fatal(err)
	}
	twRaw, err := os.ReadFile(filepath.Join(tmpRoot, "themes/tailwind/fmind.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cssRaw), "--fmind-color-separator: #9aa0a6;") || !strings.Contains(string(cssRaw), "--fmind-text-headline-lg: 36px;") {
		t.Fatalf("CSS output missing expected tokens:\n%s", string(cssRaw))
	}
	if !strings.Contains(string(twRaw), "--color-separator: #9aa0a6;") || !strings.Contains(string(twRaw), "--spacing: 4px;") || strings.Contains(string(twRaw), "--spacing-xl:") || !strings.Contains(string(twRaw), "--container-reading-width: 768px;") || !strings.Contains(string(twRaw), "--text-headline-lg--line-height: 1.2;") {
		t.Fatalf("Tailwind output missing expected v4 tokens:\n%s", string(twRaw))
	}
	for _, rel := range []string{
		"themes/daisyui/fmind.css",
		"themes/fzf/fmind.conf",
		"themes/ripgrep/fmind.ripgreprc",
		"themes/starship/fmind.toml",
		"themes/tmux/fmind.conf",
		"screenshots/banner.svg",
	} {
		if !isRegularFile(filepath.Join(tmpRoot, filepath.FromSlash(rel))) {
			t.Errorf("expected generated output %s", rel)
		}
	}
	target := filepath.Join(tmpRoot, "themes/ghostty/fmind")
	if err := atomicWriteFile(target, []byte("background = #000000\n")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if err := RunGenerate(t.Context(), tmpRoot, false, &out, &errBuf); err == nil || !strings.Contains(errBuf.String(), "themes/ghostty/fmind is out of date") || !strings.Contains(errBuf.String(), "-1: background = #000000\n") || !strings.Contains(errBuf.String(), "+1: ") {
		t.Fatalf("expected drift error with diff for ghostty, err=%v stderr=%q", err, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if err := RunGenerate(t.Context(), tmpRoot, true, &out, &errBuf); err != nil {
		t.Fatalf("second RunGenerate --write failed: %v", err)
	}
	out.Reset()
	errBuf.Reset()
	if err := RunGenerate(t.Context(), tmpRoot, false, &out, &errBuf); err != nil {
		t.Fatalf("expected clean RunGenerate after rewrite, err=%v stderr=%q", err, errBuf.String())
	}
}

func TestChartSeriesOrderConsistent(t *testing.T) {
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
	p, err := loadPaletteSpec(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		p.c("primary"),
		p.c("information"),
		p.c("warning"),
		p.c("type"),
		p.c("success"),
		p.c("error"),
	}

	// Matplotlib prop_cycle
	mplBytes, err := os.ReadFile(filepath.Join(root, "themes/matplotlib/fmind.mplstyle"))
	if err != nil {
		t.Fatal(err)
	}
	mplRe := regexp.MustCompile(`axes\.prop_cycle:\s*cycler\('color',\s*\[([^\]]+)\]\)`)
	mplMatch := mplRe.FindStringSubmatch(string(mplBytes))
	if mplMatch == nil {
		t.Fatal("matplotlib missing axes.prop_cycle")
	}
	var gotMPL []string
	for item := range strings.SplitSeq(mplMatch[1], ",") {
		gotMPL = append(gotMPL, "#"+strings.ToLower(strings.Trim(strings.TrimSpace(item), "'\"")))
	}
	if diff := cmp.Diff(want, gotMPL); diff != "" {
		t.Errorf("matplotlib chart order mismatch (-want +got):\n%s", diff)
	}

	// Streamlit chartCategoricalColors
	stBytes, err := os.ReadFile(filepath.Join(root, "themes/streamlit/fmind.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var stCfg struct {
		Theme struct {
			ChartCategoricalColors []string `toml:"chartCategoricalColors"`
		} `toml:"theme"`
	}
	if err := toml.Unmarshal(stBytes, &stCfg); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, stCfg.Theme.ChartCategoricalColors); diff != "" {
		t.Errorf("streamlit chart order mismatch (-want +got):\n%s", diff)
	}

	// Typst chart-series
	typBytes, err := os.ReadFile(filepath.Join(root, "themes/typst/fmind.typ"))
	if err != nil {
		t.Fatal(err)
	}
	typRe := regexp.MustCompile(`(?s)#let chart-series = \((.*?)\n\)`)
	typMatch := typRe.FindStringSubmatch(string(typBytes))
	if typMatch == nil {
		t.Fatal("typst missing chart-series")
	}
	typMatches := regexp.MustCompile(`colors\.([a-z-]+)`).FindAllStringSubmatch(typMatch[1], -1)
	gotTyp := make([]string, 0, len(typMatches))
	for _, m := range typMatches {
		gotTyp = append(gotTyp, p.c(m[1]))
	}
	if diff := cmp.Diff(want, gotTyp); diff != "" {
		t.Errorf("typst chart-series mismatch (-want +got):\n%s", diff)
	}

	// Mermaid pie1..6, cScale0..5, git0..5, xyChart.plotColorPalette
	mBytes, err := os.ReadFile(filepath.Join(root, "themes/mermaid/fmind.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mDoc struct {
		ThemeVariables struct {
			Pie1    string `json:"pie1"`
			Pie2    string `json:"pie2"`
			Pie3    string `json:"pie3"`
			Pie4    string `json:"pie4"`
			Pie5    string `json:"pie5"`
			Pie6    string `json:"pie6"`
			CScale0 string `json:"cScale0"`
			CScale1 string `json:"cScale1"`
			CScale2 string `json:"cScale2"`
			CScale3 string `json:"cScale3"`
			CScale4 string `json:"cScale4"`
			CScale5 string `json:"cScale5"`
			Git0    string `json:"git0"`
			Git1    string `json:"git1"`
			Git2    string `json:"git2"`
			Git3    string `json:"git3"`
			Git4    string `json:"git4"`
			Git5    string `json:"git5"`
			XYChart struct {
				PlotColorPalette string `json:"plotColorPalette"`
			} `json:"xyChart"`
		} `json:"themeVariables"`
	}
	if err := json.Unmarshal(mBytes, &mDoc); err != nil {
		t.Fatal(err)
	}
	tv := mDoc.ThemeVariables
	for label, got := range map[string][]string{
		"mermaid pie1..6":                  {tv.Pie1, tv.Pie2, tv.Pie3, tv.Pie4, tv.Pie5, tv.Pie6},
		"mermaid cScale0..5":               {tv.CScale0, tv.CScale1, tv.CScale2, tv.CScale3, tv.CScale4, tv.CScale5},
		"mermaid git0..5":                  {tv.Git0, tv.Git1, tv.Git2, tv.Git3, tv.Git4, tv.Git5},
		"mermaid xyChart.plotColorPalette": strings.Split(tv.XYChart.PlotColorPalette, ","),
	} {
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s mismatch (-want +got):\n%s", label, diff)
		}
	}

	// k9s charts
	kBytes, err := os.ReadFile(filepath.Join(root, "themes/k9s/fmind.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var kDoc struct {
		K9s struct {
			Views struct {
				Charts struct {
					DefaultDialColors  []string `yaml:"defaultDialColors"`
					DefaultChartColors []string `yaml:"defaultChartColors"`
					ResourceColors     struct {
						CPU []string `yaml:"cpu"`
						Mem []string `yaml:"mem"`
					} `yaml:"resourceColors"`
				} `yaml:"charts"`
			} `yaml:"views"`
		} `yaml:"k9s"`
	}
	if err := yaml.Unmarshal(kBytes, &kDoc); err != nil {
		t.Fatal(err)
	}
	charts := kDoc.K9s.Views.Charts
	for label, got := range map[string][]string{
		"k9s defaultDialColors":  charts.DefaultDialColors,
		"k9s defaultChartColors": charts.DefaultChartColors,
		"k9s resourceColors.cpu": charts.ResourceColors.CPU,
	} {
		if diff := cmp.Diff(want[:2], got); diff != "" {
			t.Errorf("%s mismatch (-want +got):\n%s", label, diff)
		}
	}
	if diff := cmp.Diff(want[2:4], charts.ResourceColors.Mem); diff != "" {
		t.Errorf("k9s resourceColors.mem mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateRejectsSymlinkEscape(t *testing.T) {
	t.Parallel()
	srcRoot, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	tmpRoot := t.TempDir()
	outside := t.TempDir()
	secretPath := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secretPath, []byte("TOP_SECRET_MARKER\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		"DESIGN.md",
		"artworks/GoogleSans-Bold.ttf",
		"themes/mermaid/fmind.css",
		"themes/zensical/fmind.css",
	} {
		data, err := os.ReadFile(filepath.Join(srcRoot, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if err := atomicWriteFile(filepath.Join(tmpRoot, filepath.FromSlash(rel)), data); err != nil {
			t.Fatal(err)
		}
	}
	var out, errBuf bytes.Buffer
	if err := RunGenerate(t.Context(), tmpRoot, true, &out, &errBuf); err != nil {
		t.Fatalf("seed RunGenerate --write failed: %v", err)
	}

	// File symlink escaping root must fail closed in check mode without leaking target contents, and fail in write mode.
	ghosttyPath := filepath.Join(tmpRoot, "themes/ghostty/fmind")
	if err := os.Remove(ghosttyPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretPath, ghosttyPath); err != nil {
		t.Fatal(err)
	}
	errBuf.Reset()
	if err := RunGenerate(t.Context(), tmpRoot, false, &out, &errBuf); err == nil {
		t.Fatal("expected check mode to reject file symlink")
	}
	if strings.Contains(errBuf.String(), "TOP_SECRET_MARKER") {
		t.Fatalf("check mode leaked symlink target contents in stderr: %q", errBuf.String())
	}
	if err := RunGenerate(t.Context(), tmpRoot, true, &out, &errBuf); err == nil {
		t.Fatal("expected write mode to reject file symlink")
	}
	gotSecret, _ := os.ReadFile(secretPath)
	if string(gotSecret) != "TOP_SECRET_MARKER\n" {
		t.Fatalf("write mode mutated outside symlink target: %q", string(gotSecret))
	}

	// Directory symlink escaping root must fail closed in write mode.
	ghosttyDir := filepath.Join(tmpRoot, "themes/ghostty")
	if err := os.RemoveAll(ghosttyDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, ghosttyDir); err != nil {
		t.Fatal(err)
	}
	if err := RunGenerate(t.Context(), tmpRoot, true, &out, &errBuf); err == nil {
		t.Fatal("expected write mode to reject directory symlink escaping root")
	}
	if _, err := os.Stat(filepath.Join(outside, "fmind")); err == nil {
		t.Fatal("write mode created file outside repo root via directory symlink")
	}
}

func TestParseMermaidBlocksEdgeCases(t *testing.T) {
	t.Parallel()
	css := `:is(
  [data-theme="dark"],
  [data-md-color-scheme="slate"],
  .dark
) .mermaid-a, ` + mermaidDarkPrefix + `.mermaid-b { stroke: #202124; }
.mermaid-a { stroke: #ffffff; stroke-width: 2px; }
.mermaid-a, .mermaid-c { stroke: #174ea6; }`
	light, dark, err := parseMermaidBlocks(css)
	if err != nil {
		t.Fatalf("parseMermaidBlocks valid CSS failed: %v", err)
	}

	// Light rules must never contain unstripped dark-prefix selectors.
	for _, rule := range light {
		for _, sel := range rule.selectors {
			if strings.Contains(sel, ":is(") {
				t.Errorf("dark selector leaked into light rules: %q", sel)
			}
		}
	}

	// Dark rules must emit .mermaid-a exactly once with dark stroke winning over later light rules.
	var aCount int
	var aDecls []cssDecl
	for _, rule := range dark {
		for _, sel := range rule.selectors {
			if sel == ".mermaid-a" {
				aCount++
				aDecls = rule.decls
			}
		}
	}
	if aCount != 1 {
		t.Fatalf("expected .mermaid-a once in dark rules, got %d", aCount)
	}
	wantA := []cssDecl{{prop: "stroke", val: "#202124"}, {prop: "stroke-width", val: "2px"}}
	if !slices.Equal(wantA, aDecls) {
		t.Errorf(".mermaid-a dark decls = %+v, want %+v", aDecls, wantA)
	}

	// Malformed or unrecognized CSS fails closed.
	for _, tc := range []struct {
		name string
		src  string
	}{
		{name: "empty", src: "/* comment only */"},
		{name: "unclosed brace", src: ".mermaid-a { stroke: #ffffff;"},
		{name: "nested brace", src: ".mermaid-a { .mermaid-b { stroke: #ffffff; } }"},
		{name: "stray closing brace", src: ".mermaid-a { stroke: #ffffff; } }"},
		{name: "unrecognized dark prefix", src: `:is(.dark) .mermaid-a { stroke: #202124; }`},
		{name: "non-mermaid selector", src: `.card { stroke: #ffffff; }`},
		{name: "empty selector list", src: `, , { stroke: #ffffff; }`},
	} {
		if _, _, err := parseMermaidBlocks(tc.src); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}
