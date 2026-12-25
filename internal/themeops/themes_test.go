package themeops

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
	"howett.net/plist"
)

var (
	semverRe         = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	pygmentsColorRe  = regexp.MustCompile(`^\s+[a-z_]+_color\s*=\s*"#[0-9a-fA-F]{6}"$`)
	pygmentsEntryRe  = regexp.MustCompile(`^\s+[A-Z][A-Za-z.]*:\s*"([^"]+)",$`)
	pygmentsTokenRe  = regexp.MustCompile(`^(?:no)?(?:bold|italic|underline)$|^(?:bg:|border:)?#[0-9a-fA-F]{6}$`)
	typstColorsRe    = regexp.MustCompile(`(?s)#let colors = \((.*?)\n\)`)
	typstColorItemRe = regexp.MustCompile(`([a-z-]+):\s*rgb\("(#[0-9a-fA-F]{6})"\)`)
	releaseManifests = []string{"themes/antigravity/plugin.json", "themes/chrome/manifest.json", "themes/vscode/package.json"}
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

	rawPal, err := os.ReadFile(filepath.Join(root, "checks/palette.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var pal struct {
		Ground string            `yaml:"ground"`
		Text   string            `yaml:"text"`
		Gutter string            `yaml:"gutter"`
		Roles  map[string]string `yaml:"roles"`
		ANSI   map[string]string `yaml:"ansi"`
	}
	if err := yaml.Unmarshal(rawPal, &pal); err != nil {
		t.Fatal(err)
	}
	fgSet := map[string]bool{pal.Text: true, pal.Gutter: true}
	for _, v := range pal.Roles {
		fgSet[v] = true
	}
	for _, v := range pal.ANSI {
		fgSet[v] = true
	}
	groundLow := strings.ToLower(pal.Ground)
	if !hex6Re.MatchString(groundLow) || !colors[groundLow] {
		t.Fatalf("checks/palette.yaml ground %q must be a valid DESIGN.md #rrggbb color", pal.Ground)
	}
	for c := range fgSet {
		low := strings.ToLower(c)
		if !hex6Re.MatchString(low) {
			t.Errorf("checks/palette.yaml color %q is not valid #rrggbb hex", c)
			continue
		}
		if !colors[low] {
			t.Errorf("checks/palette.yaml color %s not in DESIGN.md", c)
			continue
		}
		if ratio := wcagContrast(low, groundLow); ratio < 4.5 {
			t.Errorf("contrast(%s, %s) = %.2f, want >= 4.5", c, pal.Ground, ratio)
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

func validatePygmentsStyle(text string) error {
	for _, marker := range []string{"class FmindStyle(Style):", `name = "Fmind"`, "background_color = "} {
		if !strings.Contains(text, marker) {
			return fmt.Errorf("missing %q", marker)
		}
	}
	beforeStyles, after, ok := strings.Cut(text, "styles = {")
	if !ok {
		return errors.New("missing styles block")
	}
	for line := range strings.SplitSeq(beforeStyles, "\n") {
		if strings.Contains(line, "_color") && !pygmentsColorRe.MatchString(line) {
			return fmt.Errorf("invalid Pygments color attribute line %q", line)
		}
	}
	body, _, ok := strings.Cut(after, "\n    }")
	if !ok {
		return errors.New("unclosed styles block")
	}
	var count int
	for line := range strings.SplitSeq(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		m := pygmentsEntryRe.FindStringSubmatch(line)
		if m == nil {
			return fmt.Errorf("invalid Pygments style entry %q", line)
		}
		tokens := strings.Fields(m[1])
		if len(tokens) == 0 {
			return fmt.Errorf("empty Pygments style value in %q", line)
		}
		for _, tok := range tokens {
			if !pygmentsTokenRe.MatchString(tok) {
				return fmt.Errorf("invalid Pygments style token %q in %q", tok, m[1])
			}
		}
		count++
	}
	if count == 0 {
		return errors.New("no style entries found")
	}
	return nil
}

func TestValidatePygmentsStyleRejectsBroken(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "missing trailing comma",
			src:  "class FmindStyle(Style):\n    name = \"Fmind\"\n    background_color = \"#f1f3f4\"\n    styles = {\n        Text: \"#202124\"\n    }\n",
		},
		{
			name: "empty value",
			src:  "class FmindStyle(Style):\n    name = \"Fmind\"\n    background_color = \"#f1f3f4\"\n    styles = {\n        Keyword: \"\",\n    }\n",
		},
		{
			name: "bad color attribute",
			src:  "class FmindStyle(Style):\n    name = \"Fmind\"\n    background_color = \"#nothex\"\n    styles = {\n        Text: \"#202124\",\n    }\n",
		},
		{
			name: "invalid key",
			src:  "class FmindStyle(Style):\n    name = \"Fmind\"\n    background_color = \"#f1f3f4\"\n    styles = {\n        123 bad: \"#202124\",\n    }\n",
		},
	}
	for _, tc := range cases {
		if err := validatePygmentsStyle(tc.src); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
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
		case ext == ".py":
			if err := validatePygmentsStyle(text); err != nil {
				t.Errorf("%s Pygments style error: %v", rel, err)
			}
		}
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
