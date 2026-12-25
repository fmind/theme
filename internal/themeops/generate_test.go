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

	p, err := loadPaletteSpec(root)
	if err != nil {
		t.Fatal(err)
	}
	first, err := buildGeneratedFiles(root, p)
	if err != nil {
		t.Fatal(err)
	}
	second, err := buildGeneratedFiles(root, p)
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
		"checks/palette.yaml",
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
	target := filepath.Join(tmpRoot, "themes/ghostty/fmind")
	if err := atomicWriteFile(target, []byte("background = #000000\n")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if err := RunGenerate(t.Context(), tmpRoot, false, &out, &errBuf); err == nil || !strings.Contains(errBuf.String(), "themes/ghostty/fmind is out of date") {
		t.Fatalf("expected drift error for ghostty, err=%v stderr=%q", err, errBuf.String())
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
	p, err := loadPaletteSpec(root)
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

func TestParseMermaidBlocksEdgeCases(t *testing.T) {
	t.Parallel()
	css := `, , { stroke: #ffffff; }
` + mermaidDarkPrefix + `.mermaid-a, ` + mermaidDarkPrefix + `.mermaid-b { stroke: #202124; }
.mermaid-a { stroke: #ffffff; stroke-width: 2px; }
.mermaid-a, .mermaid-c { stroke: #174ea6; }`
	light, dark := parseMermaidBlocks(css)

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
}
