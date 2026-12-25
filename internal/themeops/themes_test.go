package themeops

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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
	hexRunRe         = regexp.MustCompile(`(?i)#([0-9a-f]{8}|[0-9a-f]{6})`)
	bareHex6Re       = regexp.MustCompile(`[0-9a-fA-F]{6}`)
	sgrRGBRe         = regexp.MustCompile(`(?:38|48|58)(?:;2;|:2::?)(\d{1,3})[;:](\d{1,3})[;:](\d{1,3})`)
	sgrANSIRe        = regexp.MustCompile(`(?:\\e|\\E|\\033|\\x1[bB])\[([0-9;:]+)m`)
	sgrEnvRe         = regexp.MustCompile(`\b(LS_COLORS|GREP_COLORS|JQ_COLORS)=\$?['"]([^'"]+)['"]`)
	ripgrepRGB       = regexp.MustCompile(`(?:fg|bg):(\d{1,3}),(\d{1,3}),(\d{1,3})`)
	cssRGBRe         = regexp.MustCompile(`rgba?\(\s*(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*[,/][^)]*)?\)`)
	pygmentsColorRe  = regexp.MustCompile(`^\s+[a-z_]+_color\s*=\s*"#[0-9a-fA-F]{6}"$`)
	pygmentsEntryRe  = regexp.MustCompile(`^\s+[A-Z][A-Za-z.]*:\s*"([^"]+)",$`)
	pygmentsTokenRe  = regexp.MustCompile(`^(?:no)?(?:bold|italic|underline)$|^(?:bg:|border:)?#[0-9a-fA-F]{6}$`)
	typstColorsRe    = regexp.MustCompile(`(?s)#let colors = \((.*?)\n\)`)
	typstColorItemRe = regexp.MustCompile(`([a-z-]+):\s*rgb\("(#[0-9a-fA-F]{6})"\)`)
	bareHexFile      = map[string]bool{
		"themes/base16/fmind.yaml":         true,
		"themes/fish/fmind.theme":          true,
		"themes/jetbrains/fmind.icls":      true,
		"themes/matplotlib/fmind.mplstyle": true,
	}
	releaseManifests = []string{"themes/antigravity/plugin.json", "themes/chrome/manifest.json", "themes/vscode/package.json"}
	dircolorsKW      = map[string]bool{"COLOR": true, "COLORTERM": true, "EIGHTBIT": true, "OPTIONS": true, "TERM": true}
	sgrCodes         = buildSGRCodes()
)

func buildSGRCodes() map[int]bool {
	codes := map[int]bool{0: true, 1: true, 2: true, 3: true, 4: true, 5: true, 7: true, 8: true, 9: true, 39: true, 49: true}
	for _, rng := range [][2]int{{22, 29}, {30, 37}, {40, 47}, {90, 97}, {100, 107}} {
		for c := rng[0]; c <= rng[1]; c++ {
			codes[c] = true
		}
	}
	return codes
}

func isWordOrHexChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func findHexColors(text string) []string {
	var hits []string
	for _, loc := range hexRunRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := loc[0], loc[1]
		if start > 0 {
			prev := text[start-1]
			if isWordOrHexChar(prev) || prev == '&' || prev == '#' || prev == '/' {
				continue
			}
		}
		if end < len(text) {
			next := text[end]
			if isWordOrHexChar(next) || next == '-' {
				continue
			}
		}
		hits = append(hits, text[loc[2]:loc[3]])
	}
	return hits
}

func findBareHex6(text string) []string {
	isHex := func(b byte) bool {
		return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
	}
	var hits []string
	for _, loc := range bareHex6Re.FindAllStringIndex(text, -1) {
		start, end := loc[0], loc[1]
		if start > 0 && (isHex(text[start-1]) || text[start-1] == '#') {
			continue
		}
		if end < len(text) && isHex(text[end]) {
			continue
		}
		hits = append(hits, text[start:end])
	}
	return hits
}

func isValidRGB(r, g, b int, colors map[string]bool) bool {
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
		return false
	}
	return colors[fmt.Sprintf("#%02x%02x%02x", r, g, b)]
}

func parseIntToken(tok string) (int, bool) {
	if tok == "" {
		return 0, false
	}
	for i := range len(tok) {
		if tok[i] < '0' || tok[i] > '9' {
			return 0, false
		}
	}
	v, err := strconv.Atoi(tok)
	if err != nil {
		return 0, false
	}
	return v, true
}

func checkColonTruecolor(seq string, colors map[string]bool) []string {
	parts := strings.Split(seq, ":")
	if len(parts) < 5 {
		return []string{seq}
	}
	code, okCode := parseIntToken(parts[0])
	mode, okMode := parseIntToken(parts[1])
	if !okCode || !okMode || (code != 38 && code != 48 && code != 58) || mode != 2 {
		return []string{seq}
	}
	idx := 2
	if len(parts) == 6 {
		// ISO-8613-6 colorspace slot (e.g. 38:2::R:G:B or 38:2:0:R:G:B).
		idx = 3
	} else if len(parts) != 5 {
		return []string{seq}
	}
	r, okR := parseIntToken(parts[idx])
	g, okG := parseIntToken(parts[idx+1])
	b, okB := parseIntToken(parts[idx+2])
	if !okR || !okG || !okB || !isValidRGB(r, g, b, colors) {
		return []string{fmt.Sprintf("%s;%s;%s", parts[idx], parts[idx+1], parts[idx+2])}
	}
	return nil
}

func badSGR(seq string, colors map[string]bool) []string {
	if seq == "" {
		return nil
	}
	parts := strings.Split(seq, ";")
	var invalid []string
	for i := 0; i < len(parts); {
		part := parts[i]
		if strings.Contains(part, ":") {
			invalid = append(invalid, checkColonTruecolor(part, colors)...)
			i++
			continue
		}
		code, ok := parseIntToken(part)
		if !ok {
			return []string{seq}
		}
		if (code == 38 || code == 48 || code == 58) && i+4 < len(parts) && parts[i+1] == "2" {
			r, okR := parseIntToken(parts[i+2])
			g, okG := parseIntToken(parts[i+3])
			b, okB := parseIntToken(parts[i+4])
			if okR && okG && okB {
				if !isValidRGB(r, g, b, colors) {
					invalid = append(invalid, fmt.Sprintf("%d;%d;%d", r, g, b))
				}
				i += 5
				continue
			}
		}
		if sgrCodes[code] {
			i++
			continue
		}
		invalid = append(invalid, seq)
		break
	}
	return invalid
}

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

func checkFloatTriplet(rel, label string, r, g, b float64, colors map[string]bool) []string {
	ri := int(math.Round(r * 255))
	gi := int(math.Round(g * 255))
	bi := int(math.Round(b * 255))
	if !isValidRGB(ri, gi, bi, colors) {
		return []string{fmt.Sprintf("%s: %s=#%02x%02x%02x", rel, label, ri, gi, bi)}
	}
	return nil
}

func fileOffPaletteColors(rel, text string, colors map[string]bool) ([]string, int, bool) {
	var bad []string
	for _, val := range findHexColors(text) {
		low := strings.ToLower(val)
		if !colors["#"+low[:6]] && !colors["#"+low[len(low)-6:]] {
			bad = append(bad, fmt.Sprintf("%s: #%s", rel, val))
		}
	}
	if bareHexFile[rel] {
		for _, val := range findBareHex6(text) {
			if !colors["#"+strings.ToLower(val)] {
				bad = append(bad, fmt.Sprintf("%s: %s", rel, val))
			}
		}
	}
	for _, m := range sgrRGBRe.FindAllStringSubmatch(text, -1) {
		r, _ := strconv.Atoi(m[1])
		g, _ := strconv.Atoi(m[2])
		b, _ := strconv.Atoi(m[3])
		if !isValidRGB(r, g, b, colors) {
			bad = append(bad, fmt.Sprintf("%s: %s;%s;%s", rel, m[1], m[2], m[3]))
		}
	}
	ansiHits := sgrANSIRe.FindAllStringSubmatch(text, -1)
	for _, m := range ansiHits {
		for _, item := range badSGR(m[1], colors) {
			bad = append(bad, fmt.Sprintf("%s: %s", rel, item))
		}
	}
	if filepath.Base(rel) == ".dircolors" {
		for line := range strings.SplitSeq(text, "\n") {
			if idx := strings.IndexByte(line, '#'); idx >= 0 {
				line = line[:idx]
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) < 2 {
				bad = append(bad, fmt.Sprintf("%s: malformed dircolors line %q", rel, line))
				continue
			}
			if !dircolorsKW[fields[0]] {
				for _, item := range badSGR(fields[1], colors) {
					bad = append(bad, fmt.Sprintf("%s: %s", rel, item))
				}
			}
		}
	}
	envMatches := sgrEnvRe.FindAllStringSubmatch(text, -1)
	for _, m := range envMatches {
		varName, raw := m[1], m[2]
		for entry := range strings.SplitSeq(raw, ":") {
			if entry == "" {
				continue
			}
			sgr := entry
			if varName != "JQ_COLORS" {
				if _, after, ok := strings.Cut(entry, "="); ok {
					sgr = after
				}
			}
			for _, item := range badSGR(sgr, colors) {
				bad = append(bad, fmt.Sprintf("%s: %s", rel, item))
			}
		}
	}
	if rel == "themes/chrome/manifest.json" {
		var manifest struct {
			Theme struct {
				Colors map[string][]int `json:"colors"`
			} `json:"theme"`
		}
		if err := json.Unmarshal([]byte(text), &manifest); err != nil {
			bad = append(bad, fmt.Sprintf("%s: invalid json: %v", rel, err))
		} else {
			for k, rgb := range manifest.Theme.Colors {
				if len(rgb) != 3 || !isValidRGB(rgb[0], rgb[1], rgb[2], colors) {
					bad = append(bad, fmt.Sprintf("%s: theme.colors.%s=%v", rel, k, rgb))
				}
			}
		}
	}
	if rel == "themes/ripgrep/fmind.ripgreprc" {
		for _, m := range ripgrepRGB.FindAllStringSubmatch(text, -1) {
			r, _ := strconv.Atoi(m[1])
			g, _ := strconv.Atoi(m[2])
			b, _ := strconv.Atoi(m[3])
			if !isValidRGB(r, g, b, colors) {
				bad = append(bad, fmt.Sprintf("%s: %s,%s,%s", rel, m[1], m[2], m[3]))
			}
		}
	}
	if strings.HasSuffix(rel, ".css") {
		for _, m := range cssRGBRe.FindAllStringSubmatch(text, -1) {
			r, _ := strconv.Atoi(m[1])
			g, _ := strconv.Atoi(m[2])
			b, _ := strconv.Atoi(m[3])
			if !isValidRGB(r, g, b, colors) {
				bad = append(bad, fmt.Sprintf("%s: rgb(%s,%s,%s)", rel, m[1], m[2], m[3]))
			}
		}
	}
	if rel == "themes/iterm2/fmind.itermcolors" {
		var doc map[string]map[string]any
		if _, err := plist.Unmarshal([]byte(text), &doc); err != nil {
			bad = append(bad, fmt.Sprintf("%s: invalid plist: %v", rel, err))
		} else {
			for k, entry := range doc {
				r, okR := entry["Red Component"].(float64)
				g, okG := entry["Green Component"].(float64)
				b, okB := entry["Blue Component"].(float64)
				if !okR || !okG || !okB {
					bad = append(bad, fmt.Sprintf("%s: %s missing RGB floats", rel, k))
					continue
				}
				bad = append(bad, checkFloatTriplet(rel, k, r, g, b, colors)...)
			}
		}
	}
	if rel == "themes/terminal-app/fmind.terminal" {
		var doc map[string]any
		if _, err := plist.Unmarshal([]byte(text), &doc); err != nil {
			bad = append(bad, fmt.Sprintf("%s: invalid plist: %v", rel, err))
		} else {
			for k, v := range doc {
				blob, ok := v.([]byte)
				if !ok || !bytes.HasPrefix(blob, []byte("bplist00")) {
					continue
				}
				var inner map[string]any
				if _, err := plist.Unmarshal(blob, &inner); err != nil {
					bad = append(bad, fmt.Sprintf("%s: %s inner bplist: %v", rel, k, err))
					continue
				}
				objs, _ := inner["$objects"].([]any)
				for _, obj := range objs {
					om, ok := obj.(map[string]any)
					if !ok {
						continue
					}
					nsrgb, ok := om["NSRGB"].([]byte)
					if !ok {
						continue
					}
					parts := strings.Fields(strings.Trim(string(nsrgb), "\x00 "))
					if len(parts) < 3 {
						continue
					}
					r, errR := strconv.ParseFloat(parts[0], 64)
					g, errG := strconv.ParseFloat(parts[1], 64)
					b, errB := strconv.ParseFloat(parts[2], 64)
					if errR != nil || errG != nil || errB != nil {
						bad = append(bad, fmt.Sprintf("%s: %s invalid NSRGB %q", rel, k, string(nsrgb)))
						continue
					}
					bad = append(bad, checkFloatTriplet(rel, k, r, g, b, colors)...)
				}
			}
		}
	}
	return bad, len(ansiHits), len(envMatches) > 0
}

func wcagContrast(a, b string) float64 {
	lum := func(hexStr string) float64 {
		weights := [3]float64{0.2126, 0.7152, 0.0722}
		var total float64
		for i, w := range weights {
			v, _ := strconv.ParseUint(hexStr[1+i*2:3+i*2], 16, 8)
			c := float64(v) / 255.0
			lin := c / 12.92
			if c > 0.04045 {
				lin = math.Pow((c+0.055)/1.055, 2.4)
			}
			total += lin * w
		}
		return total
	}
	l1, l2 := lum(a), lum(b)
	if l1 > l2 {
		l1, l2 = l2, l1
	}
	return (l2 + 0.05) / (l1 + 0.05)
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
	rawDesign, err := os.ReadFile(filepath.Join(root, "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(string(rawDesign), "---\n", 3)
	var fm struct {
		Colors     map[string]string         `yaml:"colors"`
		Components map[string]map[string]any `yaml:"components"`
	}
	if err := yaml.Unmarshal([]byte(parts[1]), &fm); err != nil {
		t.Fatal(err)
	}
	colors := loadCanonicalColors(t, root)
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
	for c := range fgSet {
		low := strings.ToLower(c)
		if !colors[low] {
			t.Errorf("checks/palette.yaml color %s not in DESIGN.md", c)
		}
		if ratio := wcagContrast(low, strings.ToLower(pal.Ground)); ratio < 4.5 {
			t.Errorf("contrast(%s, %s) = %.2f, want >= 4.5", c, pal.Ground, ratio)
		}
	}
}

func TestReleaseVersionsConsistent(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	texts := parseAllThemeTexts(t, root)
	var checked []string
	var expected string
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
		if expected == "" {
			expected = val
		} else if val != expected {
			t.Errorf("%s version = %q, want %q", rel, val, expected)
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
		case ext == ".icls" || ext == ".svg" || ext == ".xml" || strings.HasPrefix(strings.TrimSpace(text), "<?xml"):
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
	rawDesign, err := os.ReadFile(filepath.Join(root, "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(string(rawDesign), "---\n", 3)
	var fm struct {
		Colors map[string]string `yaml:"colors"`
	}
	if err := yaml.Unmarshal([]byte(parts[1]), &fm); err != nil {
		t.Fatal(err)
	}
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

func TestThemeColorsArePaletteColors(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	colors := loadCanonicalColors(t, root)
	texts := parseAllThemeTexts(t, root)
	bareChecked := make(map[string]bool)
	sgrEnvFiles := make(map[string]bool)
	var sgrANSIHits int
	var offPalette []string
	for rel, text := range texts {
		if bareHexFile[rel] {
			bareChecked[rel] = true
		}
		bad, hits, hasEnv := fileOffPaletteColors(rel, text, colors)
		offPalette = append(offPalette, bad...)
		sgrANSIHits += hits
		if hasEnv {
			sgrEnvFiles[rel] = true
		}
	}
	if diff := cmp.Diff(bareHexFile, bareChecked); diff != "" {
		t.Errorf("bare hex file coverage mismatch (-want +got):\n%s", diff)
	}
	if sgrANSIHits == 0 {
		t.Error("expected at least one SGR ANSI sequence hit")
	}
	for _, want := range []string{"themes/grep/fmind.sh", "themes/jq/fmind.sh"} {
		if !sgrEnvFiles[want] {
			t.Errorf("expected SGR env check on %s", want)
		}
	}
	if len(offPalette) > 0 {
		t.Fatalf("off-palette theme colors found:\n%s", strings.Join(offPalette, "\n"))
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

func TestHexAndSGRValidators(t *testing.T) {
	t.Parallel()
	colors := map[string]bool{
		"#174ea6": true,
		"#202124": true,
		"#d2e3fc": true,
		"#feefc3": true,
		"#fbbc04": true,
	}

	sample := "[Add the theme](#add-the-theme), [Decade](#decade-notes), issue #123, #feed, `#174EA6`, '#80fbbc04'"
	if diff := cmp.Diff([]string{"174EA6", "80fbbc04"}, findHexColors(sample)); diff != "" {
		t.Errorf("findHexColors mismatch (-want +got):\n%s", diff)
	}

	// Valid semicolon and ISO-8613-6 colon truecolor SGR pass.
	for _, valid := range []string{"01;04;31", "01;38;2;23;78;166;48;2;254;239;195", "38:2::23:78:166", "48:2:0:210:227:252"} {
		if got := badSGR(valid, colors); len(got) != 0 {
			t.Errorf("badSGR(%q) = %v, want empty", valid, got)
		}
	}
	// Invalid SGR codes and off-palette RGB fail.
	for _, invalid := range []string{"23;78;166", "38;5;196", "01;38;2;1;2;3", "38:2::1:2:3"} {
		if got := badSGR(invalid, colors); len(got) == 0 {
			t.Errorf("badSGR(%q) = empty, want failure", invalid)
		}
	}

	// \033[ and \x1b[ escapes are caught.
	for _, esc := range []string{`export A=$'\033[38;5;196m'`, `export A=$'\x1b[38;5;196m'`, `export A=$'\e[38;5;196m'`} {
		bad, hits, _ := fileOffPaletteColors("themes/man-pages/fmind.sh", esc, colors)
		if hits != 1 || len(bad) == 0 {
			t.Errorf("expected ANSI escape failure for %q, got bad=%v hits=%d", esc, bad, hits)
		}
	}

	// .dircolors strips inline comments and rejects malformed single-token lines.
	if bad, _, _ := fileOffPaletteColors("themes/dircolors/.dircolors", "DIR 01;34 # directories\n", colors); len(bad) != 0 {
		t.Errorf("expected valid dircolors inline comment to pass, got %v", bad)
	}
	if bad, _, _ := fileOffPaletteColors("themes/dircolors/.dircolors", "ORPHAN\n", colors); len(bad) == 0 {
		t.Error("expected malformed single-token dircolors line to fail")
	}

	// Non-hex encodings fail closed on off-palette values.
	if bad, _, _ := fileOffPaletteColors("themes/chrome/manifest.json", `{"theme":{"colors":{"frame":[1,2,3]}}}`, colors); len(bad) == 0 {
		t.Error("expected off-palette Chrome RGB array to fail")
	}
	if bad, _, _ := fileOffPaletteColors("themes/ripgrep/fmind.ripgreprc", "--colors=path:fg:1,2,3\n", colors); len(bad) == 0 {
		t.Error("expected off-palette ripgrep RGB triplet to fail")
	}
	if bad, _, _ := fileOffPaletteColors("themes/jupyterlab/custom.css", "body { color: rgba(1, 2, 3, 0.5); }\n", colors); len(bad) == 0 {
		t.Error("expected off-palette CSS rgba() triplet to fail")
	}
	for _, css := range []string{"body { color: rgb(1 2 3); }\n", "body { color: rgb(1 2 3 / 50%); }\n"} {
		if bad, _, _ := fileOffPaletteColors("themes/css/fmind.css", css, colors); len(bad) == 0 {
			t.Errorf("expected off-palette CSS Color 4 %q to fail", css)
		}
	}
	if _, err := parseXMLRoot([]byte("<svg><rect></svg>")); err == nil {
		t.Error("expected malformed XML to fail parseXMLRoot")
	}
}
