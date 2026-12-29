package themeops

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"howett.net/plist"
)

var (
	hexRunRe        = regexp.MustCompile(`(?i)#([0-9a-f]{8}|[0-9a-f]{6})`)
	bareHex6Re      = regexp.MustCompile(`[0-9a-fA-F]{6}`)
	sgrRGBRe        = regexp.MustCompile(`(?:38|48|58);2;(\d{1,3});(\d{1,3});(\d{1,3})`)
	sgrColonTokenRe = regexp.MustCompile(`(?:38|48|58):2(?::\d*){3,4}`)
	sgrANSIRe       = regexp.MustCompile(`(?:\\e|\\E|\\033|\\x1[bB])\[([0-9;:]+)m`)
	sgrEnvRe        = regexp.MustCompile(`\b(LS_COLORS|GREP_COLORS|JQ_COLORS)=\$?['"]([^'"]+)['"]`)
	ripgrepRGB      = regexp.MustCompile(`(?:fg|bg):(\d{1,3}),(\d{1,3}),(\d{1,3})`)
	cssRGBRe        = regexp.MustCompile(`rgba?\(\s*(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*[,/][^)]*)?\)`)
	bareHexFile     = map[string]bool{
		"themes/fish/fmind.theme":          true,
		"themes/jetbrains/fmind.icls":      true,
		"themes/matplotlib/fmind.mplstyle": true,
	}
	dircolorsKW = map[string]bool{"COLOR": true, "COLORTERM": true, "EIGHTBIT": true, "OPTIONS": true, "TERM": true}
	sgrCodes    = buildSGRCodes()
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

func checkFloatTriplet(rel, label string, r, g, b float64, colors map[string]bool) []string {
	ri := int(math.Round(r * 255))
	gi := int(math.Round(g * 255))
	bi := int(math.Round(b * 255))
	if !isValidRGB(ri, gi, bi, colors) {
		return []string{fmt.Sprintf("%s: %s=#%02x%02x%02x", rel, label, ri, gi, bi)}
	}
	return nil
}

func fileOffPaletteColors(rel, text string, colors map[string]bool) ([]string, int, map[string]bool) {
	var bad []string
	for _, val := range findHexColors(text) {
		if !isPaletteHex(val, colors) {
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
	for _, tok := range sgrColonTokenRe.FindAllString(text, -1) {
		for _, item := range checkColonTruecolor(tok, colors) {
			bad = append(bad, fmt.Sprintf("%s: %s", rel, item))
		}
	}
	ansiHits := sgrANSIRe.FindAllStringSubmatch(text, -1)
	for _, m := range ansiHits {
		for _, item := range badSGR(m[1], colors) {
			bad = append(bad, fmt.Sprintf("%s: %s", rel, item))
		}
	}
	if strings.HasSuffix(rel, ".dircolors") {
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
	envVars := make(map[string]bool, len(envMatches))
	for _, m := range envMatches {
		varName, raw := m[1], m[2]
		envVars[varName] = true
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
				hexVal, err := extractNSRGBHex(blob)
				if err != nil {
					bad = append(bad, fmt.Sprintf("%s: %s: %v", rel, k, err))
					continue
				}
				if !colors[hexVal] {
					bad = append(bad, fmt.Sprintf("%s: %s=%s", rel, k, hexVal))
				}
			}
		}
	}
	return bad, len(ansiHits), envVars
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
	var offPalette []string
	for rel, text := range texts {
		if bareHexFile[rel] {
			bareChecked[rel] = true
		}
		bad, _, _ := fileOffPaletteColors(rel, text, colors)
		offPalette = append(offPalette, bad...)
	}
	if diff := cmp.Diff(bareHexFile, bareChecked); diff != "" {
		t.Errorf("bare hex file coverage mismatch (-want +got):\n%s", diff)
	}
	if len(offPalette) > 0 {
		t.Fatalf("off-palette theme colors found:\n%s", strings.Join(offPalette, "\n"))
	}
	readmeBytes, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readmeBad, readmeANSIHits, readmeEnvVars := fileOffPaletteColors("README.md", string(readmeBytes), colors)
	if readmeANSIHits == 0 {
		t.Error("expected at least one SGR ANSI sequence hit in README.md")
	}
	for _, wantVar := range []string{"GREP_COLORS", "JQ_COLORS"} {
		if !readmeEnvVars[wantVar] {
			t.Errorf("expected SGR env check for %s in README.md", wantVar)
		}
	}
	if len(readmeBad) > 0 {
		t.Fatalf("off-palette README.md colors found:\n%s", strings.Join(readmeBad, "\n"))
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
		bad, hits, _ := fileOffPaletteColors("README.md", esc, colors)
		if hits != 1 || len(bad) == 0 {
			t.Errorf("expected ANSI escape failure for %q, got bad=%v hits=%d", esc, bad, hits)
		}
	}

	// ISO-8613-6 colon truecolor sequences (5-part, empty colorspace, numeric colorspace) validate accurately in fileOffPaletteColors.
	for _, validColon := range []string{
		`printf '\e[38:2::23:78:166m'`,
		`printf '\e[48:2:0:210:227:252m'`,
		`printf '\e[38:2:23:78:166m'`,
	} {
		if bad, _, _ := fileOffPaletteColors("README.md", validColon, colors); len(bad) != 0 {
			t.Errorf("expected valid colon truecolor %q to pass, got %v", validColon, bad)
		}
	}
	for _, invalidColon := range []string{
		`printf '\e[38:2:0:1:2:3m'`,
		`printf '\e[38:2:23:78:166:0m'`,
		`raw 38:2:23:78:166:0`,
	} {
		if bad, _, _ := fileOffPaletteColors("README.md", invalidColon, colors); len(bad) == 0 {
			t.Errorf("expected invalid colon truecolor %q to fail", invalidColon)
		}
	}

	// .dircolors strips inline comments and rejects malformed single-token lines.
	if bad, _, _ := fileOffPaletteColors("themes/dircolors/fmind.dircolors", "DIR 01;34 # directories\n", colors); len(bad) != 0 {
		t.Errorf("expected valid dircolors inline comment to pass, got %v", bad)
	}
	if bad, _, _ := fileOffPaletteColors("themes/dircolors/fmind.dircolors", "ORPHAN\n", colors); len(bad) == 0 {
		t.Error("expected malformed single-token dircolors line to fail")
	}

	// Non-hex encodings fail closed on off-palette values.
	if bad, _, _ := fileOffPaletteColors("themes/ripgrep/fmind.ripgreprc", "--colors=path:fg:1,2,3\n", colors); len(bad) == 0 {
		t.Error("expected off-palette ripgrep RGB triplet to fail")
	}
	if bad, _, _ := fileOffPaletteColors("themes/zensical/fmind.css", "body { color: rgba(1, 2, 3, 0.5); }\n", colors); len(bad) == 0 {
		t.Error("expected off-palette CSS rgba() triplet to fail")
	}
	for _, css := range []string{"body { color: rgb(1 2 3); }\n", "body { color: rgb(1 2 3 / 50%); }\n"} {
		if bad, _, _ := fileOffPaletteColors("themes/css/fmind.css", css, colors); len(bad) == 0 {
			t.Errorf("expected off-palette CSS Color 4 %q to fail", css)
		}
	}
	makeTerminalPlist := func(t *testing.T, archive map[string]any) string {
		t.Helper()
		inner, err := plist.Marshal(map[string]any{"$objects": []any{"$null", archive}}, plist.BinaryFormat)
		if err != nil {
			t.Fatal(err)
		}
		outer, err := plist.Marshal(map[string]any{"BackgroundColor": inner}, plist.XMLFormat)
		if err != nil {
			t.Fatal(err)
		}
		return string(outer)
	}
	for _, tc := range []struct {
		name    string
		archive map[string]any
	}{
		{name: "off-palette NSRGB", archive: map[string]any{"NSRGB": []byte("0.004 0.008 0.012\x00")}},
		{name: "missing NSRGB", archive: map[string]any{"NSWhite": []byte("0.5\x00")}},
		{name: "truncated NSRGB", archive: map[string]any{"NSRGB": []byte("0.5 0.5\x00")}},
	} {
		if bad, _, _ := fileOffPaletteColors("themes/terminal-app/fmind.terminal", makeTerminalPlist(t, tc.archive), colors); len(bad) == 0 {
			t.Errorf("expected fmind.terminal %s to fail", tc.name)
		}
	}
	if _, err := parseXMLRoot([]byte("<svg><rect></svg>")); err == nil {
		t.Error("expected malformed XML to fail parseXMLRoot")
	}
}
