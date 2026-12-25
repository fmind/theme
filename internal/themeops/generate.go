package themeops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/go-cmp/cmp"
	"go.yaml.in/yaml/v4"
)

const (
	zensicalMermaidMarker = "/* mermaid:start — generated from themes/mermaid/fmind.css; run mise run generate. */"
	mermaidDarkPrefix     = `:is([data-theme="dark"], [data-md-color-scheme="slate"], .dark) `
)

var (
	hex6Re             = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	genCSSCommentRe    = regexp.MustCompile(`(?s)/\*.*?\*/`)
	canonicalColorKeys = []string{
		"canvas", "surface", "panel", "hairline", "border", "muted", "foreground",
		"primary", "focus", "wash", "selection",
		"error", "error-accent", "error-surface",
		"warning", "warning-accent", "highlight", "warning-surface",
		"success", "success-accent", "success-surface",
		"type", "information",
	}
	canonicalANSIKeys = [16]string{
		"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
		"bright_black", "bright_red", "bright_green", "bright_yellow",
		"bright_blue", "bright_magenta", "bright_cyan", "bright_white",
	}
)

type paletteSpec struct {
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

func loadPaletteSpec(root string) (paletteSpec, error) {
	designBytes, err := os.ReadFile(filepath.Join(root, "DESIGN.md")) //nolint:gosec // G304: repository asset under root.
	if err != nil {
		return paletteSpec{}, err
	}
	parts := strings.SplitN(string(designBytes), "---\n", 3)
	if len(parts) < 3 {
		return paletteSpec{}, errors.New("DESIGN.md missing YAML frontmatter")
	}
	var designFM struct {
		Colors map[string]string `yaml:"colors"`
	}
	if err := yaml.Unmarshal([]byte(parts[1]), &designFM); err != nil {
		return paletteSpec{}, fmt.Errorf("parse DESIGN.md frontmatter: %w", err)
	}
	colors := make(map[string]string, len(designFM.Colors))
	for k, v := range designFM.Colors {
		low := strings.ToLower(v)
		if !hex6Re.MatchString(low) {
			return paletteSpec{}, fmt.Errorf("DESIGN.md color %q invalid hex %q", k, v)
		}
		colors[k] = low
	}
	for _, k := range canonicalColorKeys {
		if _, ok := colors[k]; !ok {
			return paletteSpec{}, fmt.Errorf("DESIGN.md missing canonical color %q", k)
		}
	}

	palBytes, err := os.ReadFile(filepath.Join(root, "checks/palette.yaml")) //nolint:gosec // G304: repository asset under root.
	if err != nil {
		return paletteSpec{}, err
	}
	var palYAML struct {
		ANSI map[string]string `yaml:"ansi"`
	}
	if err := yaml.Unmarshal(palBytes, &palYAML); err != nil {
		return paletteSpec{}, fmt.Errorf("parse checks/palette.yaml: %w", err)
	}
	var ansi [16]string
	for i, k := range canonicalANSIKeys {
		v, ok := palYAML.ANSI[k]
		if !ok {
			return paletteSpec{}, fmt.Errorf("checks/palette.yaml missing ansi.%s", k)
		}
		low := strings.ToLower(v)
		if !hex6Re.MatchString(low) {
			return paletteSpec{}, fmt.Errorf("checks/palette.yaml ansi.%s invalid hex %q", k, v)
		}
		ansi[i] = low
	}
	return paletteSpec{colors: colors, ansi: ansi}, nil
}

type generatedFile struct {
	relPath string
	data    []byte
}

// RunGenerate verifies or regenerates terminal, TextMate, Mermaid-in-Zensical, and SVG assets from canonical sources.
func RunGenerate(_ context.Context, root string, write bool, stdout, stderr io.Writer) error {
	p, err := loadPaletteSpec(root)
	if err != nil {
		return err
	}
	files, err := buildGeneratedFiles(root, p)
	if err != nil {
		return err
	}
	if write {
		var written int
		for _, f := range files {
			target := filepath.Join(root, filepath.FromSlash(f.relPath))
			if cur, err := os.ReadFile(target); err == nil && bytes.Equal(cur, f.data) { //nolint:gosec // G304: generated output path inside repo root.
				continue
			}
			if err := atomicWriteFile(target, f.data); err != nil {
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
		target := filepath.Join(root, filepath.FromSlash(f.relPath))
		actualBytes, err := os.ReadFile(target) //nolint:gosec // G304: generated output path inside repo root.
		if err != nil {
			return fmt.Errorf("%s: %w", f.relPath, err)
		}
		if !bytes.Equal(actualBytes, f.data) {
			stale = true
			if stderr != nil {
				diff := cmp.Diff(strings.Split(string(actualBytes), "\n"), strings.Split(string(f.data), "\n"))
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

func buildGeneratedFiles(root string, p paletteSpec) ([]generatedFile, error) {
	terminals, err := buildTerminalFiles(p)
	if err != nil {
		return nil, err
	}
	textmate, err := buildTextMateFiles(p)
	if err != nil {
		return nil, err
	}
	zensical, err := renderZensicalCSS(root)
	if err != nil {
		return nil, err
	}
	svgs, err := buildSVGFiles(p, filepath.Join(root, "artworks"))
	if err != nil {
		return nil, err
	}
	files := make([]generatedFile, 0, len(terminals)+len(textmate)+1+len(svgs))
	files = append(files, terminals...)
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

func parseMermaidBlocks(src string) (light, dark []orderedCSSRule) {
	cleaned := genCSSCommentRe.ReplaceAllString(src, "")
	lightBySel := make(map[string][]cssDecl)
	var darkOrder []string
	darkSeen := make(map[string]bool)
	darkOverride := make(map[string][]cssDecl)
	rest := cleaned
	for {
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			break
		}
		closeIdx := strings.IndexByte(rest[open+1:], '}')
		if closeIdx < 0 {
			break
		}
		header := strings.Join(strings.Fields(rest[:open]), " ")
		decls := parseGenCSSDecls(rest[open+1 : open+1+closeIdx])
		rest = rest[open+1+closeIdx+1:]
		if len(decls) == 0 {
			continue
		}
		var lightSels []string
		for _, sel := range splitGenCSSSelectors(header) {
			if stripped, ok := strings.CutPrefix(sel, mermaidDarkPrefix); ok {
				dSel := strings.Join(strings.Fields(stripped), " ")
				if dSel == "" {
					continue
				}
				if !darkSeen[dSel] {
					darkOrder = append(darkOrder, dSel)
					darkSeen[dSel] = true
				}
				darkOverride[dSel] = mergeOrderedDecls(darkOverride[dSel], decls)
				continue
			}
			lightSels = append(lightSels, sel)
			lightBySel[sel] = mergeOrderedDecls(lightBySel[sel], decls)
		}
		if len(lightSels) > 0 {
			light = append(light, orderedCSSRule{selectors: lightSels, decls: decls})
		}
	}
	return light, buildMergedDarkRules(light, lightBySel, darkOrder, darkOverride)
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

func renderZensicalCSS(root string) ([]byte, error) {
	zensicalBytes, err := os.ReadFile(filepath.Join(root, "themes/zensical/fmind.css")) //nolint:gosec // G304: repository asset under root.
	if err != nil {
		return nil, err
	}
	mermaidBytes, err := os.ReadFile(filepath.Join(root, "themes/mermaid/fmind.css")) //nolint:gosec // G304: repository asset under root.
	if err != nil {
		return nil, err
	}
	prefix, _, ok := strings.Cut(string(zensicalBytes), "  "+zensicalMermaidMarker)
	if !ok {
		return nil, fmt.Errorf("themes/zensical/fmind.css missing marker %q", zensicalMermaidMarker)
	}
	light, dark := parseMermaidBlocks(string(mermaidBytes))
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
