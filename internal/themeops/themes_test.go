package themeops

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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
	"time"
	"unicode/utf8"

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
	"howett.net/plist"
)

var (
	semverRe         = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	typstColorsRe    = regexp.MustCompile(`(?s)#let colors = \((.*?)\n\)`)
	typstColorItemRe = regexp.MustCompile(`([a-z-]+):\s*rgb\("(#[0-9a-fA-F]{6})"\)`)
	releaseManifests = []string{"themes/antigravity/plugin.json", "themes/vscode/package.json"}
)

func parseAllThemeTexts(t *testing.T, root string) map[string]string {
	t.Helper()
	texts := make(map[string]string)
	for _, rel := range gitFiles(t, root, "themes") {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if !utf8.Valid(data) {
			t.Fatalf("%s contains invalid UTF-8 bytes", rel)
		}
		texts[rel] = string(data)
	}
	return texts
}

func isJSONTheme(rel, text string) bool {
	ext := strings.ToLower(filepath.Ext(rel))
	if ext == ".jsonc" || ext == ".toml" || ext == ".yaml" || ext == ".yml" {
		return false
	}
	trimmed := strings.TrimSpace(text)
	return ext == ".json" || (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}"))
}

func resolveDesignColor(raw any, palette map[string]string) (string, error) {
	s, ok := raw.(string)
	if !ok || s == "" {
		return "", fmt.Errorf("color reference must be a non-empty string, got %T", raw)
	}
	if name, ok := strings.CutPrefix(s, "{colors."); ok {
		name, ok = strings.CutSuffix(name, "}")
		if !ok {
			return "", fmt.Errorf("malformed color reference %q", s)
		}
		hexVal, found := palette[name]
		if !found {
			return "", fmt.Errorf("unknown color reference %q", s)
		}
		return strings.ToLower(hexVal), nil
	}
	return "", fmt.Errorf("unexpected literal color %q (expected {colors.<name>})", s)
}

func TestPaletteContrastAndCoverage(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	fm := loadDesignFrontmatter(t, root)
	colors := make(map[string]bool, len(fm.Colors))
	for name, hexVal := range fm.Colors {
		low := strings.ToLower(hexVal)
		if !hex6Re.MatchString(low) {
			t.Fatalf("DESIGN.md color %q value %q is not valid #rrggbb hex", name, hexVal)
		}
		colors[low] = true
	}
	if len(fm.Colors) != 23 || len(colors) != 23 {
		t.Fatalf("DESIGN.md must define 23 unique colors, got %d entries / %d unique", len(fm.Colors), len(colors))
	}

	var checkedComponents int
	for name, spec := range fm.Components {
		rawFG, hasFG := spec["textColor"]
		if !hasFG {
			continue
		}
		fg, err := resolveDesignColor(rawFG, fm.Colors)
		if err != nil {
			t.Errorf("DESIGN.md component %q textColor: %v", name, err)
			continue
		}
		rawBG, hasBG := spec["backgroundColor"]
		if !hasBG {
			rawBG = "{colors.canvas}"
		}
		bg, err := resolveDesignColor(rawBG, fm.Colors)
		if err != nil {
			t.Errorf("DESIGN.md component %q backgroundColor: %v", name, err)
			continue
		}
		if ratio := wcagContrast(fg, bg); ratio < 4.5 {
			t.Errorf("DESIGN.md component %q contrast(%s, %s) = %.2f, want >= 4.5", name, fg, bg, ratio)
		}
		checkedComponents++
	}
	if checkedComponents < 20 {
		t.Fatalf("expected >= 20 text-bearing components checked in DESIGN.md, got %d", checkedComponents)
	}

	canvas := strings.ToLower(fm.Colors["canvas"])
	for i, token := range canonicalANSITokens {
		rawHex, ok := fm.Colors[token]
		if !ok {
			t.Errorf("ANSI slot %d references unknown DESIGN.md token %q", i, token)
			continue
		}
		low := strings.ToLower(rawHex)
		if ratio := wcagContrast(low, canvas); ratio < 4.5 {
			t.Errorf("ANSI slot %d contrast(%s, %s) = %.2f, want >= 4.5", i, low, canvas, ratio)
		}
	}
}

func TestReleaseManifestVersions(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	texts := parseAllThemeTexts(t, root)
	var checked []string
	for _, rel := range slices.Sorted(maps.Keys(texts)) {
		text := texts[rel]
		if !isJSONTheme(rel, text) {
			continue
		}
		var doc map[string]any
		if err := json.Unmarshal([]byte(text), &doc); err != nil {
			continue
		}
		val, ok := doc["version"].(string)
		if !ok || !semverRe.MatchString(val) {
			continue
		}
		checked = append(checked, rel)
	}
	if diff := cmp.Diff(releaseManifests, checked); diff != "" {
		t.Fatalf("release manifests mismatch (-want +got):\n%s", diff)
	}
}

func TestStructuredThemeFiles(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	texts := parseAllThemeTexts(t, root)
	for rel, text := range texts {
		ext := strings.ToLower(filepath.Ext(rel))
		switch {
		case ext == ".toml":
			var doc any
			if err := toml.Unmarshal([]byte(text), &doc); err != nil {
				t.Errorf("%s TOML parse error: %v", rel, err)
			}
		case ext == ".yaml" || ext == ".yml":
			var doc any
			if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
				t.Errorf("%s YAML parse error: %v", rel, err)
			}
		case isJSONTheme(rel, text):
			var doc any
			if err := json.Unmarshal([]byte(text), &doc); err != nil {
				t.Errorf("%s JSON parse error: %v", rel, err)
			}
		case ext == ".icls" || ext == ".itermcolors" || ext == ".svg" || ext == ".terminal" || ext == ".tmtheme" || ext == ".xml" || strings.HasPrefix(strings.TrimSpace(text), "<?xml"):
			rootTag, err := parseXMLRoot([]byte(text))
			if err != nil {
				t.Errorf("%s XML parse error: %v", rel, err)
				continue
			}
			if rootTag == "plist" {
				var doc any
				if _, err := plist.Unmarshal([]byte(text), &doc); err != nil {
					t.Errorf("%s plist parse error: %v", rel, err)
				}
			}
		}
	}
}

func TestTypstCompile(t *testing.T) {
	t.Parallel()
	typstBin, err := exec.LookPath("typst")
	if err != nil {
		t.Fatalf("typst not found on PATH (run `mise install`): %v", err)
	}
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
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
#show: fmind-diagram.with(margin: 12pt, palette: (primary: colors.primary))
#frame[
  #section-label[Overview]
  #stack(spacing: 8pt,
    diagram-group("Platform",
      grid(
        columns: (auto, auto, auto),
        align: horizon,
        diagram-actor[User],
        flow-arrow(step: 1, caption: "call"),
        diagram-container[
          #diagram-component[#tile("API", "HTTP/2")]
          #chip[chip]
        ],
      ),
    ),
    grid(
      columns: (auto, auto, auto, auto),
      gutter: 8pt,
      diagram-step[Step 1],
      diagram-external[External],
      diagram-terminal[End],
      status-badge(role: "success")[OK],
    ),
    muted[Note] + [ ] + mono("cmd") + [ ] + step-badge(2),
  )
]
`
	if err := os.WriteFile(filepath.Join(work, "diagram.typ"), []byte(diagramSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := runCommandEnv(t.Context(), toolEnv(), work, []string{typstBin, "compile", "--format", "svg", "diagram.typ", "diagram.svg"}, 30*time.Second)
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("typst diagram compile failed: err=%v exit=%d stderr=%q", err, res.ExitCode, res.Stderr)
	}
	svgData, err := os.ReadFile(filepath.Join(work, "diagram.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if tag, err := parseXMLRoot(svgData); err != nil || tag != "svg" {
		t.Fatalf("compiled diagram.svg invalid XML: tag=%q err=%v", tag, err)
	}

	docSrc := `#import "fmind.typ": *
#show: fmind-doc.with(code-theme: read("fmind.tmTheme", encoding: none))
= Heading 1
== Heading 2
=== Heading 3
Inline ` + "`code`" + ` and #link("https://fmind.dev")[link].
#quote(attribution: [Fmind])[Keep interfaces simple.]
#table(columns: 2, [Key], [Value], [Canvas], [#colors.canvas])
` + "```python\ndef ok() -> bool:\n    return True\n```\n"
	if err := os.WriteFile(filepath.Join(work, "doc.typ"), []byte(docSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err = runCommandEnv(t.Context(), toolEnv(), work, []string{typstBin, "compile", "doc.typ", "doc.pdf"}, 30*time.Second)
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("typst doc compile failed: err=%v exit=%d stderr=%q", err, res.ExitCode, res.Stderr)
	}
	pdfData, err := os.ReadFile(filepath.Join(work, "doc.pdf"))
	if err != nil || !bytes.HasPrefix(pdfData, []byte("%PDF-")) {
		t.Fatalf("compiled doc.pdf invalid: err=%v len=%d", err, len(pdfData))
	}
}

func TestTypstColorsMatchDesignMD(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	fm := loadDesignFrontmatter(t, root)
	want := make(map[string]string, len(fm.Colors))
	for k, v := range fm.Colors {
		want[k] = strings.ToLower(v)
	}
	rawTypst, err := os.ReadFile(filepath.Join(root, "themes/typst/fmind.typ"))
	if err != nil {
		t.Fatal(err)
	}
	block := typstColorsRe.FindStringSubmatch(string(rawTypst))
	if block == nil {
		t.Fatal("themes/typst/fmind.typ missing #let colors = (...) block")
	}
	got := make(map[string]string)
	for _, m := range typstColorItemRe.FindAllStringSubmatch(block[1], -1) {
		got[m[1]] = strings.ToLower(m[2])
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("themes/typst/fmind.typ colors mismatch (-DESIGN.md +fmind.typ):\n%s", diff)
	}
}

func TestPortsDoNotShareIdenticalFiles(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	byHash := make(map[string]map[string]bool)
	for _, rel := range gitFiles(t, root, "themes") {
		if filepath.Base(rel) == "LICENSE" {
			continue
		}
		parts := strings.SplitN(rel, "/", 3)
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		h := hex.EncodeToString(sum[:])
		if byHash[h] == nil {
			byHash[h] = make(map[string]bool)
		}
		byHash[h][parts[1]] = true
	}
	for h, ports := range byHash {
		if len(ports) > 1 {
			t.Errorf("shared identical file (sha256=%s) across ports: %v", h[:12], ports)
		}
	}
}
