package themeops

import (
	"bytes"
	"encoding/json/v2"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
	"howett.net/plist"
)

var (
	ansiSlotNames = [16]string{
		"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
		"bright_black", "bright_red", "bright_green", "bright_yellow",
		"bright_blue", "bright_magenta", "bright_cyan", "bright_white",
	}
	vhsANSIKeys = [16]string{
		"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
		"brightBlack", "brightRed", "brightGreen", "brightYellow",
		"brightBlue", "brightMagenta", "brightCyan", "brightWhite",
	}
	vscodeANSIKeys = [16]string{
		"terminal.ansiBlack", "terminal.ansiRed", "terminal.ansiGreen", "terminal.ansiYellow",
		"terminal.ansiBlue", "terminal.ansiMagenta", "terminal.ansiCyan", "terminal.ansiWhite",
		"terminal.ansiBrightBlack", "terminal.ansiBrightRed", "terminal.ansiBrightGreen", "terminal.ansiBrightYellow",
		"terminal.ansiBrightBlue", "terminal.ansiBrightMagenta", "terminal.ansiBrightCyan", "terminal.ansiBrightWhite",
	}
	terminalAppANSIKeys = [16]string{
		"ANSIBlackColor", "ANSIRedColor", "ANSIGreenColor", "ANSIYellowColor",
		"ANSIBlueColor", "ANSIMagentaColor", "ANSICyanColor", "ANSIWhiteColor",
		"ANSIBrightBlackColor", "ANSIBrightRedColor", "ANSIBrightGreenColor", "ANSIBrightYellowColor",
		"ANSIBrightBlueColor", "ANSIBrightMagentaColor", "ANSIBrightCyanColor", "ANSIBrightWhiteColor",
	}
	zedANSIKeys = [16]string{
		"terminal.ansi.black", "terminal.ansi.red", "terminal.ansi.green", "terminal.ansi.yellow",
		"terminal.ansi.blue", "terminal.ansi.magenta", "terminal.ansi.cyan", "terminal.ansi.white",
		"terminal.ansi.bright_black", "terminal.ansi.bright_red", "terminal.ansi.bright_green", "terminal.ansi.bright_yellow",
		"terminal.ansi.bright_blue", "terminal.ansi.bright_magenta", "terminal.ansi.bright_cyan", "terminal.ansi.bright_white",
	}
	jetbrainsANSIKeys = [16]string{
		"CONSOLE_BLACK_OUTPUT", "CONSOLE_RED_OUTPUT", "CONSOLE_GREEN_OUTPUT", "CONSOLE_YELLOW_OUTPUT",
		"CONSOLE_BLUE_OUTPUT", "CONSOLE_MAGENTA_OUTPUT", "CONSOLE_CYAN_OUTPUT", "CONSOLE_GRAY_OUTPUT",
		"CONSOLE_DARKGRAY_OUTPUT", "CONSOLE_RED_BRIGHT_OUTPUT", "CONSOLE_GREEN_BRIGHT_OUTPUT", "CONSOLE_YELLOW_BRIGHT_OUTPUT",
		"CONSOLE_BLUE_BRIGHT_OUTPUT", "CONSOLE_MAGENTA_BRIGHT_OUTPUT", "CONSOLE_CYAN_BRIGHT_OUTPUT", "CONSOLE_WHITE_OUTPUT",
	}

	ghosttyPaletteRe = regexp.MustCompile(`(?m)^palette\s*=\s*(\d+)=(#[0-9a-fA-F]{6})\s*$`)
	kittyColorRe     = regexp.MustCompile(`(?m)^color(\d+)\s+(#[0-9a-fA-F]{6})\s*$`)
	nvimTermColorRe  = regexp.MustCompile(`(?m)^vim\.g\.terminal_color_(\d+)\s*=\s*"(#[0-9a-fA-F]{6})"\s*$`)
	cssCommentRe     = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

func loadExpectedANSI(t *testing.T, root string) [16]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "checks/palette.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var pal struct {
		ANSI map[string]string `yaml:"ansi"`
	}
	if err := yaml.Unmarshal(raw, &pal); err != nil {
		t.Fatal(err)
	}
	var out [16]string
	for i, name := range ansiSlotNames {
		v, ok := pal.ANSI[name]
		if !ok {
			t.Fatalf("checks/palette.yaml missing ansi.%s", name)
		}
		out[i] = strings.ToLower(v)
	}
	return out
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

func parseNamedGroupANSI(normal, bright map[string]string) ([16]string, error) {
	var out [16]string
	for i := range 8 {
		v, ok := normal[ansiSlotNames[i]]
		if !ok {
			return out, fmt.Errorf("missing normal.%s", ansiSlotNames[i])
		}
		out[i] = strings.ToLower(v)
		bKey := strings.TrimPrefix(ansiSlotNames[i+8], "bright_")
		bv, ok := bright[bKey]
		if !ok {
			return out, fmt.Errorf("missing bright.%s", bKey)
		}
		out[i+8] = strings.ToLower(bv)
	}
	return out, nil
}

func parseKeyedANSI(m map[string]string, keys [16]string) ([16]string, error) {
	var out [16]string
	for i, k := range keys {
		v, ok := m[k]
		if !ok {
			return out, fmt.Errorf("missing key %q", k)
		}
		out[i] = strings.ToLower(v)
	}
	return out, nil
}

func floatRGBHex(r, g, b float64) string {
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(r*255)), int(math.Round(g*255)), int(math.Round(b*255)))
}

func parseTerminalAppANSI(data []byte) ([16]string, error) {
	var out [16]string
	var doc map[string]any
	if _, err := plist.Unmarshal(data, &doc); err != nil {
		return out, err
	}
	for i, key := range terminalAppANSIKeys {
		blob, ok := doc[key].([]byte)
		if !ok || !bytes.HasPrefix(blob, []byte("bplist00")) {
			return out, fmt.Errorf("missing bplist for %s", key)
		}
		hexVal, err := extractNSRGBHex(blob)
		if err != nil {
			return out, fmt.Errorf("%s: %w", key, err)
		}
		out[i] = hexVal
	}
	return out, nil
}

func extractNSRGBHex(blob []byte) (string, error) {
	var inner map[string]any
	if _, err := plist.Unmarshal(blob, &inner); err != nil {
		return "", err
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
			return "", fmt.Errorf("invalid NSRGB %q", string(nsrgb))
		}
		r, errR := strconv.ParseFloat(parts[0], 64)
		g, errG := strconv.ParseFloat(parts[1], 64)
		b, errB := strconv.ParseFloat(parts[2], 64)
		if errR != nil || errG != nil || errB != nil {
			return "", fmt.Errorf("invalid NSRGB floats %q", string(nsrgb))
		}
		return floatRGBHex(r, g, b), nil
	}
	return "", errors.New("missing NSRGB object")
}

func parseIterm2ANSI(data []byte) ([16]string, error) {
	var out [16]string
	var doc map[string]map[string]any
	if _, err := plist.Unmarshal(data, &doc); err != nil {
		return out, err
	}
	for i := range 16 {
		key := fmt.Sprintf("Ansi %d Color", i)
		entry, ok := doc[key]
		if !ok {
			return out, fmt.Errorf("missing %s", key)
		}
		r, okR := entry["Red Component"].(float64)
		g, okG := entry["Green Component"].(float64)
		b, okB := entry["Blue Component"].(float64)
		if !okR || !okG || !okB {
			return out, fmt.Errorf("%s missing RGB floats", key)
		}
		out[i] = floatRGBHex(r, g, b)
	}
	return out, nil
}

func parseAlacrittyANSI(data []byte) ([16]string, error) {
	var doc struct {
		Colors struct {
			Normal map[string]string `toml:"normal"`
			Bright map[string]string `toml:"bright"`
		} `toml:"colors"`
	}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return [16]string{}, err
	}
	return parseNamedGroupANSI(doc.Colors.Normal, doc.Colors.Bright)
}

func parseWarpANSI(data []byte) ([16]string, error) {
	var doc struct {
		TerminalColors struct {
			Normal map[string]string `yaml:"normal"`
			Bright map[string]string `yaml:"bright"`
		} `yaml:"terminal_colors"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return [16]string{}, err
	}
	return parseNamedGroupANSI(doc.TerminalColors.Normal, doc.TerminalColors.Bright)
}

func parseWeztermANSI(data []byte) ([16]string, error) {
	var doc struct {
		Colors struct {
			ANSI    []string `toml:"ansi"`
			Brights []string `toml:"brights"`
		} `toml:"colors"`
	}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return [16]string{}, err
	}
	if len(doc.Colors.ANSI) != 8 || len(doc.Colors.Brights) != 8 {
		return [16]string{}, fmt.Errorf("expected 8 ansi and 8 brights, got %d and %d", len(doc.Colors.ANSI), len(doc.Colors.Brights))
	}
	var out [16]string
	for i := range 8 {
		out[i] = strings.ToLower(doc.Colors.ANSI[i])
		out[i+8] = strings.ToLower(doc.Colors.Brights[i])
	}
	return out, nil
}

func parseVHSANSI(data []byte) ([16]string, error) {
	for line := range strings.SplitSeq(string(data), "\n") {
		if rawJSON, ok := strings.CutPrefix(strings.TrimSpace(line), "Set Theme "); ok {
			var doc map[string]string
			if err := json.Unmarshal([]byte(rawJSON), &doc); err != nil {
				return [16]string{}, err
			}
			return parseKeyedANSI(doc, vhsANSIKeys)
		}
	}
	return [16]string{}, errors.New("missing Set Theme line")
}

func parseVSCodeANSI(data []byte) ([16]string, error) {
	var doc struct {
		Colors map[string]string `json:"colors"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return [16]string{}, err
	}
	return parseKeyedANSI(doc.Colors, vscodeANSIKeys)
}

func parseVimANSI(data []byte) ([16]string, error) {
	for line := range strings.SplitSeq(string(data), "\n") {
		rawJSON, ok := strings.CutPrefix(strings.TrimSpace(line), "let g:terminal_ansi_colors = ")
		if !ok {
			continue
		}
		var list []string
		if err := json.Unmarshal([]byte(rawJSON), &list); err != nil {
			return [16]string{}, err
		}
		if len(list) != 16 {
			return [16]string{}, fmt.Errorf("expected 16 terminal_ansi_colors, got %d", len(list))
		}
		var out [16]string
		for i, v := range list {
			out[i] = strings.ToLower(v)
		}
		return out, nil
	}
	return [16]string{}, errors.New("missing g:terminal_ansi_colors line")
}

func parseZedANSI(data []byte) ([16]string, error) {
	var doc struct {
		Themes []struct {
			Style map[string]any `json:"style"`
		} `json:"themes"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return [16]string{}, err
	}
	if len(doc.Themes) == 0 {
		return [16]string{}, errors.New("missing themes entry")
	}
	colors := make(map[string]string, len(zedANSIKeys))
	for _, k := range zedANSIKeys {
		if v, ok := doc.Themes[0].Style[k].(string); ok {
			colors[k] = v
		}
	}
	return parseKeyedANSI(colors, zedANSIKeys)
}

func parseJetBrainsANSI(data []byte) ([16]string, error) {
	var doc struct {
		Attributes []struct {
			Name  string `xml:"name,attr"`
			Value []struct {
				Name  string `xml:"name,attr"`
				Value string `xml:"value,attr"`
			} `xml:"value>option"`
		} `xml:"attributes>option"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return [16]string{}, err
	}
	colors := make(map[string]string, len(jetbrainsANSIKeys))
	for _, attr := range doc.Attributes {
		for _, opt := range attr.Value {
			if opt.Name == "FOREGROUND" && opt.Value != "" {
				colors[attr.Name] = "#" + opt.Value
			}
		}
	}
	return parseKeyedANSI(colors, jetbrainsANSIKeys)
}

func TestTerminalPortsMatchPaletteANSI(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	want := loadExpectedANSI(t, root)
	parsers := []struct {
		rel   string
		parse func([]byte) ([16]string, error)
	}{
		{rel: "themes/ghostty/fmind", parse: func(b []byte) ([16]string, error) { return parseIndexedANSI(string(b), ghosttyPaletteRe) }},
		{rel: "themes/alacritty/fmind.toml", parse: parseAlacrittyANSI},
		{rel: "themes/kitty/fmind.conf", parse: func(b []byte) ([16]string, error) { return parseIndexedANSI(string(b), kittyColorRe) }},
		{rel: "themes/warp/fmind.yaml", parse: parseWarpANSI},
		{rel: "themes/wezterm/fmind.toml", parse: parseWeztermANSI},
		{rel: "themes/vhs/fmind.tape", parse: parseVHSANSI},
		{rel: "themes/vscode/fmind-color-theme.json", parse: parseVSCodeANSI},
		{rel: "themes/nvim/colors/fmind.lua", parse: func(b []byte) ([16]string, error) { return parseIndexedANSI(string(b), nvimTermColorRe) }},
		{rel: "themes/vim/fmind.vim", parse: parseVimANSI},
		{rel: "themes/zed/fmind.json", parse: parseZedANSI},
		{rel: "themes/jetbrains/fmind.icls", parse: parseJetBrainsANSI},
		{rel: "themes/iterm2/fmind.itermcolors", parse: parseIterm2ANSI},
		{rel: "themes/terminal-app/fmind.terminal", parse: parseTerminalAppANSI},
	}
	for _, tc := range parsers {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(tc.rel)))
		if err != nil {
			t.Fatalf("read %s: %v", tc.rel, err)
		}
		got, err := tc.parse(data)
		if err != nil {
			t.Errorf("%s parse error: %v", tc.rel, err)
			continue
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s ANSI mismatch (-palette.yaml +port):\n%s", tc.rel, diff)
		}
	}
}

type cssRuleMap map[string]map[string]string

func normalizeCSSSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func parseDeclarations(body string) map[string]string {
	decls := make(map[string]string)
	for raw := range strings.SplitSeq(body, ";") {
		prop, val, ok := strings.Cut(raw, ":")
		if !ok {
			continue
		}
		prop = normalizeCSSSpace(prop)
		val = normalizeCSSSpace(val)
		if prop != "" && val != "" {
			decls[prop] = val
		}
	}
	return decls
}

func mergeCSSRule(dst cssRuleMap, selector, body string) {
	decls := parseDeclarations(body)
	if len(decls) == 0 {
		return
	}
	if dst[selector] == nil {
		dst[selector] = make(map[string]string, len(decls))
	}
	maps.Copy(dst[selector], decls)
}

func cloneCSSRuleMap(src cssRuleMap) cssRuleMap {
	dst := make(cssRuleMap, len(src))
	for sel, decls := range src {
		dst[sel] = maps.Clone(decls)
	}
	return dst
}

func extractCSSBlock(src, anchor string) (string, error) {
	idx := strings.Index(src, anchor)
	if idx < 0 {
		return "", fmt.Errorf("missing CSS block anchor %q", anchor)
	}
	open := strings.IndexByte(src[idx:], '{')
	if open < 0 {
		return "", fmt.Errorf("missing opening brace for %q", anchor)
	}
	start := idx + open + 1
	depth := 1
	for i := start; i < len(src); i++ {
		switch src[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return src[start:i], nil
			}
		}
	}
	return "", fmt.Errorf("unclosed CSS block for %q", anchor)
}

func splitCSSSelectors(header string) []string {
	var out []string
	depth := 0
	start := 0
	for i := range len(header) {
		switch header[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				if sel := normalizeCSSSpace(header[start:i]); sel != "" {
					out = append(out, sel)
				}
				start = i + 1
			}
		}
	}
	if sel := normalizeCSSSpace(header[start:]); sel != "" {
		out = append(out, sel)
	}
	return out
}

func collectFlatCSSRules(block string) cssRuleMap {
	out := make(cssRuleMap)
	rest := block
	for {
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			break
		}
		closeIdx := strings.IndexByte(rest[open+1:], '}')
		if closeIdx < 0 {
			break
		}
		selHeader := normalizeCSSSpace(rest[:open])
		body := rest[open+1 : open+1+closeIdx]
		for _, sel := range splitCSSSelectors(selHeader) {
			mergeCSSRule(out, sel, body)
		}
		rest = rest[open+1+closeIdx+1:]
	}
	return out
}

func parseMermaidHostCSS(src string) (light, dark cssRuleMap) {
	cleaned := cssCommentRe.ReplaceAllString(src, "")
	light = make(cssRuleMap)
	darkOverrides := make(cssRuleMap)
	const darkPrefix = `:is([data-theme="dark"], [data-md-color-scheme="slate"], .dark) `
	for sel, decls := range collectFlatCSSRules(cleaned) {
		if stripped, ok := strings.CutPrefix(sel, darkPrefix); ok {
			sel = normalizeCSSSpace(stripped)
			if strings.HasPrefix(sel, ".mermaid-") {
				if darkOverrides[sel] == nil {
					darkOverrides[sel] = make(map[string]string)
				}
				maps.Copy(darkOverrides[sel], decls)
			}
			continue
		}
		if strings.HasPrefix(sel, ".mermaid-") {
			if light[sel] == nil {
				light[sel] = make(map[string]string)
			}
			maps.Copy(light[sel], decls)
		}
	}
	dark = cloneCSSRuleMap(light)
	for sel, decls := range darkOverrides {
		if dark[sel] == nil {
			dark[sel] = make(map[string]string)
		}
		maps.Copy(dark[sel], decls)
	}
	return light, dark
}

func collectNestedMermaidCSS(block string) cssRuleMap {
	out := make(cssRuleMap)
	for sel, decls := range collectFlatCSSRules(block) {
		sel = normalizeCSSSpace(strings.TrimPrefix(sel, "& "))
		if strings.HasPrefix(sel, ".mermaid-") {
			if out[sel] == nil {
				out[sel] = make(map[string]string)
			}
			maps.Copy(out[sel], decls)
		}
	}
	return out
}

func parseZensicalMermaidCSS(src string) (light, dark cssRuleMap, err error) {
	cleaned := cssCommentRe.ReplaceAllString(src, "")
	defaultBlock, err := extractCSSBlock(cleaned, `[data-md-color-scheme="default"]`)
	if err != nil {
		return nil, nil, err
	}
	slateBlock, err := extractCSSBlock(cleaned, `[data-md-color-scheme="slate"]`)
	if err != nil {
		return nil, nil, err
	}
	return collectNestedMermaidCSS(defaultBlock), collectNestedMermaidCSS(slateBlock), nil
}

func TestZensicalMermaidCSSParity(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	mermaidRaw, err := os.ReadFile(filepath.Join(root, "themes/mermaid/fmind.css"))
	if err != nil {
		t.Fatal(err)
	}
	zensicalRaw, err := os.ReadFile(filepath.Join(root, "themes/zensical/fmind.css"))
	if err != nil {
		t.Fatal(err)
	}
	mLight, mDark := parseMermaidHostCSS(string(mermaidRaw))
	zLight, zDark, err := parseZensicalMermaidCSS(string(zensicalRaw))
	if err != nil {
		t.Fatal(err)
	}
	if len(mLight) == 0 || len(mDark) == 0 {
		t.Fatalf("expected non-empty Mermaid CSS rules, got light=%d dark=%d", len(mLight), len(mDark))
	}
	if diff := cmp.Diff(mLight, zLight); diff != "" {
		t.Errorf("light Mermaid CSS drift (-mermaid +zensical):\n%s", diff)
	}
	if diff := cmp.Diff(mDark, zDark); diff != "" {
		t.Errorf("dark Mermaid CSS drift (-mermaid +zensical):\n%s", diff)
	}
}

func TestMermaidCSSParityParser(t *testing.T) {
	t.Parallel()
	mermaid := `.mermaid-sequence .messageText { stroke: #ffffff; }`
	zensical := `[data-md-color-scheme="default"] {
  & .mermaid-sequence .messageText { stroke: #202124; }
}
[data-md-color-scheme="slate"] {
  & .mermaid-flowchart .edgeLabel rect { stroke: none; }
}`
	mLight, mDark := parseMermaidHostCSS(mermaid)
	zLight, zDark, err := parseZensicalMermaidCSS(zensical)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Equal(mLight, zLight) {
		t.Error("expected light color drift to produce non-empty diff")
	}
	if cmp.Equal(mDark, zDark) {
		t.Error("expected missing dark selector to produce non-empty diff")
	}
}
