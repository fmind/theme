package themeops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	zensicalMermaidMarker = "/* mermaid:start — generated from themes/mermaid/fmind.css; run mise run generate. */"
	mermaidDarkPrefix     = `:is([data-theme="dark"], [data-md-color-scheme="slate"], .dark) `
	generatedHashHeader   = "# Generated from DESIGN.md by theme-ops generate; do not edit directly.\n"
	generatedXMLHeader    = "<!-- Generated from DESIGN.md by theme-ops generate; do not edit directly. -->\n"
)

var (
	hex6Re             = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	genCSSCommentRe    = regexp.MustCompile(`(?s)/\*.*?\*/`)
	canonicalColorKeys = []string{
		"canvas", "surface", "panel", "hairline", "separator", "muted", "foreground",
		"primary", "focus", "wash", "selection",
		"error", "error-accent", "error-surface",
		"warning", "warning-accent", "highlight", "warning-surface",
		"success", "success-accent", "success-surface",
		"type", "information",
	}
	// canonicalANSITokens maps the 16 ANSI terminal slots to DESIGN.md color tokens.
	// White slots use dark foregrounds so light terminals keep >= 4.5:1 contrast.
	canonicalANSITokens = [16]string{
		"foreground", "error", "success", "warning",
		"primary", "type", "information", "foreground",
		"muted", "error", "success", "warning",
		"primary", "type", "information", "foreground",
	}
)

type paletteSpec struct {
	design *designSpec
	colors map[string]string
	ansi   [16]string
}

func (p paletteSpec) c(name string) string {
	return p.colors[name]
}

func (p paletteSpec) upper(name string) string {
	return strings.ToUpper(p.colors[name])
}

func hexRGB(hexVal string) (r, g, b uint8, err error) {
	low := strings.ToLower(hexVal)
	if !hex6Re.MatchString(low) {
		return 0, 0, 0, fmt.Errorf("invalid hex color %q", hexVal)
	}
	rv, errR := strconv.ParseUint(low[1:3], 16, 8)
	gv, errG := strconv.ParseUint(low[3:5], 16, 8)
	bv, errB := strconv.ParseUint(low[5:7], 16, 8)
	if errR != nil || errG != nil || errB != nil {
		return 0, 0, 0, fmt.Errorf("parse hex color %q", hexVal)
	}
	return uint8(rv), uint8(gv), uint8(bv), nil
}

func hexFloats(hexVal string) (r, g, b float64, err error) {
	ru, gu, bu, err := hexRGB(hexVal)
	if err != nil {
		return 0, 0, 0, err
	}
	return float64(ru) / 255.0, float64(gu) / 255.0, float64(bu) / 255.0, nil
}

func loadPaletteSpec(repoRoot *os.Root) (paletteSpec, error) {
	doc, findings, err := loadAndLintDesign(repoRoot)
	if err != nil {
		return paletteSpec{}, err
	}
	if len(findings) > 0 {
		return paletteSpec{}, fmt.Errorf("DESIGN.md: %s [%s]: %s", findings[0].Severity, findings[0].Rule, findings[0].Message)
	}
	colors := make(map[string]string, len(doc.colorMap))
	for k, v := range doc.colorMap {
		colors[k] = strings.ToLower(v)
	}
	canvas := colors["canvas"]
	var ansi [16]string
	for i, token := range canonicalANSITokens {
		hexVal, ok := colors[token]
		if !ok {
			return paletteSpec{}, fmt.Errorf("DESIGN.md missing ANSI token %q", token)
		}
		if ratio := wcagContrast(hexVal, canvas); ratio < 4.5 {
			return paletteSpec{}, fmt.Errorf("ANSI slot %d (%s=%s) contrast on %s = %.2f, want >= 4.5", i, token, hexVal, canvas, ratio)
		}
		ansi[i] = hexVal
	}
	return paletteSpec{design: doc, colors: colors, ansi: ansi}, nil
}

type generatedFile struct {
	relPath string
	data    []byte
}

// RunGenerate verifies or regenerates terminal, TextMate, Mermaid-in-Zensical, and SVG assets from canonical sources.
func RunGenerate(_ context.Context, root string, write bool, stdout, stderr io.Writer) error {
	repoRoot, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = repoRoot.Close() }()
	p, err := loadPaletteSpec(repoRoot)
	if err != nil {
		return err
	}
	files, err := buildGeneratedFiles(repoRoot, p)
	if err != nil {
		return err
	}
	if write {
		var written int
		for _, f := range files {
			if cur, err := readRegularFileInRoot(repoRoot, f.relPath); err == nil && bytes.Equal(cur, f.data) {
				continue
			}
			if err := atomicWriteFileInRoot(repoRoot, f.relPath, f.data); err != nil {
				return err
			}
			written++
		}
		if stdout != nil {
			_, _ = fmt.Fprintf(stdout, "Generated %d/%d files.\n", written, len(files))
		}
		return nil
	}
	stale := false
	for _, f := range files {
		actualBytes, err := readRegularFileInRoot(repoRoot, f.relPath)
		if err != nil {
			return fmt.Errorf("%s: %w", f.relPath, err)
		}
		if !bytes.Equal(actualBytes, f.data) {
			stale = true
			if stderr != nil {
				diff := formatLineDiff(actualBytes, f.data)
				_, _ = fmt.Fprintf(stderr, "%s differs from generated output:\n%s", f.relPath, diff)
				_, _ = fmt.Fprintf(stderr, "%s is out of date; run `mise run generate`.\n", f.relPath)
			}
		}
	}
	if stale {
		return errors.New("generated theme or SVG files are out of date")
	}
	return nil
}

func formatLineDiff(actual, want []byte) string {
	actualLines := strings.Split(string(actual), "\n")
	wantLines := strings.Split(string(want), "\n")
	start := 0
	for start < len(actualLines) && start < len(wantLines) && actualLines[start] == wantLines[start] {
		start++
	}
	actualEnd, wantEnd := len(actualLines), len(wantLines)
	for actualEnd > start && wantEnd > start && actualLines[actualEnd-1] == wantLines[wantEnd-1] {
		actualEnd--
		wantEnd--
	}
	var b strings.Builder
	for i := start; i < actualEnd; i++ {
		fmt.Fprintf(&b, "-%d: %s\n", i+1, actualLines[i])
	}
	for i := start; i < wantEnd; i++ {
		fmt.Fprintf(&b, "+%d: %s\n", i+1, wantLines[i])
	}
	return b.String()
}

func buildGeneratedFiles(repoRoot *os.Root, p paletteSpec) ([]generatedFile, error) {
	terminals, err := buildTerminalFiles(p)
	if err != nil {
		return nil, err
	}
	simple, err := buildSimplePortFiles(p)
	if err != nil {
		return nil, err
	}
	textmate, err := buildTextMateFiles(p)
	if err != nil {
		return nil, err
	}
	zensical, err := renderZensicalCSS(repoRoot)
	if err != nil {
		return nil, err
	}
	svgs, err := buildSVGFiles(p, repoRoot)
	if err != nil {
		return nil, err
	}
	files := make([]generatedFile, 0, 2+len(terminals)+len(simple)+len(textmate)+1+len(svgs))
	files = append(files,
		generatedFile{relPath: "themes/css/fmind.css", data: []byte(renderCSSVars(p.design))},
		generatedFile{relPath: "themes/tailwind/fmind.css", data: []byte(renderTailwindCSS(p.design))},
	)
	files = append(files, terminals...)
	files = append(files, simple...)
	files = append(files, textmate...)
	files = append(files, generatedFile{relPath: "themes/zensical/fmind.css", data: zensical})
	files = append(files, svgs...)
	return files, nil
}

type cssDecl struct {
	prop string
	val  string
}

type orderedCSSRule struct {
	selectors []string
	decls     []cssDecl
}

func splitGenCSSSelectors(header string) []string {
	var out []string
	depth, start := 0, 0
	for i := range len(header) {
		switch header[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				if sel := strings.Join(strings.Fields(header[start:i]), " "); sel != "" {
					out = append(out, sel)
				}
				start = i + 1
			}
		}
	}
	if sel := strings.Join(strings.Fields(header[start:]), " "); sel != "" {
		out = append(out, sel)
	}
	return out
}

func parseGenCSSDecls(body string) []cssDecl {
	var out []cssDecl
	for raw := range strings.SplitSeq(body, ";") {
		prop, val, ok := strings.Cut(raw, ":")
		if !ok {
			continue
		}
		prop = strings.Join(strings.Fields(prop), " ")
		val = strings.Join(strings.Fields(val), " ")
		if prop != "" && val != "" {
			out = append(out, cssDecl{prop: prop, val: val})
		}
	}
	return out
}

func mergeOrderedDecls(base, override []cssDecl) []cssDecl {
	out := make([]cssDecl, 0, len(base)+len(override))
	out = append(out, base...)
	for _, ov := range override {
		replaced := false
		for i := range out {
			if out[i].prop == ov.prop {
				out[i].val = ov.val
				replaced = true
				break
			}
		}
		if !replaced {
			out = append(out, ov)
		}
	}
	return out
}

type rawCSSBlock struct {
	header string
	body   string
}

func normalizeCSSSelector(raw string) string {
	s := strings.Join(strings.Fields(raw), " ")
	s = strings.ReplaceAll(s, "( ", "(")
	s = strings.ReplaceAll(s, " )", ")")
	return strings.ReplaceAll(s, " ,", ",")
}

func scanFlatCSSBlocks(src string) ([]rawCSSBlock, error) {
	var blocks []rawCSSBlock
	rest := src
	for {
		header, after, ok := strings.Cut(rest, "{")
		if !ok {
			if strings.Contains(rest, "}") {
				return nil, errors.New("unexpected closing brace in CSS")
			}
			if strings.TrimSpace(rest) != "" {
				return nil, fmt.Errorf("trailing CSS tokens outside rule block: %q", strings.TrimSpace(rest))
			}
			return blocks, nil
		}
		if strings.Contains(header, "}") {
			return nil, errors.New("unexpected closing brace before CSS rule")
		}
		body, tail, ok := strings.Cut(after, "}")
		if !ok {
			return nil, fmt.Errorf("unclosed CSS block for %q", strings.TrimSpace(header))
		}
		if strings.Contains(body, "{") {
			return nil, fmt.Errorf("nested CSS block not supported in %q", strings.TrimSpace(header))
		}
		blocks = append(blocks, rawCSSBlock{header: normalizeCSSSelector(header), body: body})
		rest = tail
	}
}

func classifyMermaidSelector(raw string) (selector string, isDark bool, err error) {
	sel := normalizeCSSSelector(raw)
	if stripped, ok := strings.CutPrefix(sel, mermaidDarkPrefix); ok {
		dSel := normalizeCSSSelector(stripped)
		if !strings.HasPrefix(dSel, ".mermaid-") {
			return "", true, fmt.Errorf("unexpected Mermaid dark selector %q", raw)
		}
		return dSel, true, nil
	}
	if strings.Contains(sel, ":is(") || strings.Contains(sel, "data-theme") || strings.Contains(sel, "data-md-color-scheme") || strings.Contains(sel, ".dark") {
		return "", false, fmt.Errorf("unrecognized dark selector %q (expected prefix %q)", sel, mermaidDarkPrefix)
	}
	if !strings.HasPrefix(sel, ".mermaid-") {
		return "", false, fmt.Errorf("unexpected Mermaid selector %q (expected .mermaid-*)", sel)
	}
	return sel, false, nil
}

func parseMermaidBlocks(src string) (light, dark []orderedCSSRule, err error) {
	cleaned := genCSSCommentRe.ReplaceAllString(src, "")
	blocks, err := scanFlatCSSBlocks(cleaned)
	if err != nil {
		return nil, nil, err
	}
	lightBySel := make(map[string][]cssDecl)
	var darkOrder []string
	darkSeen := make(map[string]bool)
	darkOverride := make(map[string][]cssDecl)
	for _, blk := range blocks {
		decls := parseGenCSSDecls(blk.body)
		if len(decls) == 0 {
			continue
		}
		sels := splitGenCSSSelectors(blk.header)
		if len(sels) == 0 {
			return nil, nil, errors.New("empty selector list in Mermaid CSS")
		}
		var lightSels []string
		for _, rawSel := range sels {
			sel, isDark, cerr := classifyMermaidSelector(rawSel)
			if cerr != nil {
				return nil, nil, cerr
			}
			if isDark {
				if !darkSeen[sel] {
					darkOrder = append(darkOrder, sel)
					darkSeen[sel] = true
				}
				darkOverride[sel] = mergeOrderedDecls(darkOverride[sel], decls)
				continue
			}
			lightSels = append(lightSels, sel)
			lightBySel[sel] = mergeOrderedDecls(lightBySel[sel], decls)
		}
		if len(lightSels) > 0 {
			light = append(light, orderedCSSRule{selectors: lightSels, decls: decls})
		}
	}
	dark = buildMergedDarkRules(light, lightBySel, darkOrder, darkOverride)
	if len(light) == 0 || len(dark) == 0 {
		return nil, nil, fmt.Errorf("mermaid CSS produced empty rules (light=%d, dark=%d)", len(light), len(dark))
	}
	return light, dark, nil
}

func buildMergedDarkRules(
	light []orderedCSSRule,
	lightBySel map[string][]cssDecl,
	darkOrder []string,
	darkOverride map[string][]cssDecl,
) []orderedCSSRule {
	mergedDark := make([]orderedCSSRule, 0, len(light)+len(darkOrder))
	for _, lr := range light {
		kept := make([]string, 0, len(lr.selectors))
		for _, sel := range lr.selectors {
			if _, overridden := darkOverride[sel]; !overridden {
				kept = append(kept, sel)
			}
		}
		if len(kept) > 0 {
			mergedDark = append(mergedDark, orderedCSSRule{selectors: kept, decls: lr.decls})
		}
	}
	for _, sel := range darkOrder {
		mergedDark = append(mergedDark, orderedCSSRule{
			selectors: []string{sel},
			decls:     mergeOrderedDecls(lightBySel[sel], darkOverride[sel]),
		})
	}
	return mergedDark
}

func writeNestedCSSRules(buf *strings.Builder, rules []orderedCSSRule) {
	for i, rule := range rules {
		if i > 0 {
			buf.WriteByte('\n')
		}
		for j, sel := range rule.selectors {
			if j < len(rule.selectors)-1 {
				fmt.Fprintf(buf, "  & %s,\n", sel)
			} else {
				fmt.Fprintf(buf, "  & %s {\n", sel)
			}
		}
		for _, d := range rule.decls {
			fmt.Fprintf(buf, "    %s: %s;\n", d.prop, d.val)
		}
		buf.WriteString("  }\n")
	}
}

func renderZensicalCSS(repoRoot *os.Root) ([]byte, error) {
	zensicalBytes, err := readRegularFileInRoot(repoRoot, "themes/zensical/fmind.css")
	if err != nil {
		return nil, err
	}
	mermaidBytes, err := readRegularFileInRoot(repoRoot, "themes/mermaid/fmind.css")
	if err != nil {
		return nil, err
	}
	prefix, _, ok := strings.Cut(string(zensicalBytes), "  "+zensicalMermaidMarker)
	if !ok {
		return nil, fmt.Errorf("themes/zensical/fmind.css missing marker %q", zensicalMermaidMarker)
	}
	light, dark, err := parseMermaidBlocks(string(mermaidBytes))
	if err != nil {
		return nil, fmt.Errorf("themes/mermaid/fmind.css: %w", err)
	}
	var buf strings.Builder
	buf.WriteString(prefix)
	buf.WriteString("  " + zensicalMermaidMarker + "\n")
	writeNestedCSSRules(&buf, light)
	buf.WriteString("}\n\n")
	buf.WriteString("/* Mermaid v13 dark-mode overrides only; stock Zensical slate chrome stays unchanged. */\n")
	buf.WriteString("[data-md-color-scheme=\"slate\"] {\n")
	writeNestedCSSRules(&buf, dark)
	buf.WriteString("}\n")
	return []byte(buf.String()), nil
}
