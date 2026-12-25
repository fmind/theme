package themeops

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/harfbuzz"
)

func buildSVGFiles(p paletteSpec, artworkDir string) ([]generatedFile, error) {
	banner, err := renderRepoBannerSVG(p, artworkDir)
	if err != nil {
		return nil, err
	}
	return []generatedFile{
		{relPath: "themes/antigravity/assets/logo.svg", data: renderAntigravityLogoSVG(p)},
		{relPath: "docs/assets/banner.svg", data: banner},
		{relPath: "screenshots/palette.svg", data: renderPaletteSVG(p)},
	}, nil
}

func swatchFanSVG(p paletteSpec, indent string) string {
	return fmt.Sprintf(
		"%s<rect x=\"86\" y=\"34\" width=\"84\" height=\"176\" rx=\"18\" fill=%q stroke=%q stroke-width=\"10\" transform=\"rotate(34 128 192)\"/>\n"+
			"%s<rect x=\"86\" y=\"34\" width=\"84\" height=\"176\" rx=\"18\" fill=%q stroke=%q stroke-width=\"10\" transform=\"rotate(4 128 192)\"/>\n"+
			"%s<rect x=\"86\" y=\"34\" width=\"84\" height=\"176\" rx=\"18\" fill=%q transform=\"rotate(-26 128 192)\"/>\n"+
			"%s<circle cx=\"122\" cy=\"184\" r=\"14\" fill=%q/>",
		indent, p.upper("selection"), p.upper("primary"),
		indent, p.upper("focus"), p.upper("primary"),
		indent, p.upper("primary"),
		indent, p.upper("canvas"),
	)
}

func renderAntigravityLogoSVG(p paletteSpec) []byte {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256" role="img" aria-labelledby="title desc">` + "\n")
	b.WriteString("  <title id=\"title\">Fmind Theme</title>\n")
	b.WriteString("  <desc id=\"desc\">Three fanned blue color swatch cards on a rounded white tile with a dark blue border.</desc>\n")
	fmt.Fprintf(&b, "  <rect x=\"24\" y=\"24\" width=\"208\" height=\"208\" rx=\"40\" fill=%q stroke=%q stroke-width=\"8\"/>\n", p.upper("canvas"), p.upper("primary"))
	b.WriteString("  <g transform=\"translate(128 128) scale(0.72) translate(-136 -130)\">\n")
	b.WriteString(swatchFanSVG(p, "    "))
	b.WriteString("\n  </g>\n</svg>\n")
	return []byte(b.String())
}

func renderRepoBannerSVG(p paletteSpec, artworkDir string) ([]byte, error) {
	fontPath := filepath.Join(artworkDir, "GoogleSans-Bold.ttf")
	fontBytes, err := os.ReadFile(fontPath) //nolint:gosec // G304: repository font asset.
	if err != nil {
		return nil, err
	}
	face, err := font.ParseTTF(bytes.NewReader(fontBytes))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", fontPath, err)
	}
	hbFont := harfbuzz.NewFont(face)
	titleSVG, err := lettering("fmind/theme", 556, 162, 1100, p.upper("primary"), face, hbFont)
	if err != nil {
		return nil, err
	}
	subtitleSVG, err := lettering("Light design system and native themes for dev tools", 556, 327, 1245, p.upper("muted"), face, hbFont)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="1988" height="536" viewBox="0 0 1988 536" role="img" aria-labelledby="title desc">` + "\n")
	b.WriteString("  <title id=\"title\">fmind/theme — Light design system and native themes for dev tools</title>\n")
	b.WriteString("  <desc id=\"desc\">Three fanned color swatch cards beside the title fmind/theme and subtitle Light design system and native themes for dev tools.</desc>\n")
	fmt.Fprintf(&b, "  <rect x=\"10\" y=\"10\" width=\"1968\" height=\"516\" rx=\"48\" fill=%q stroke=%q stroke-width=\"20\"/>\n", p.upper("canvas"), p.upper("primary"))
	b.WriteString("  <g transform=\"translate(96.00 78.00) scale(1.4844)\">\n")
	b.WriteString(swatchFanSVG(p, "    "))
	b.WriteString("\n  </g>\n")
	fmt.Fprintf(&b, "  %s\n  %s\n</svg>\n", titleSVG, subtitleSVG)
	return []byte(b.String()), nil
}

func renderPaletteSVG(p paletteSpec) []byte {
	type swatch struct {
		token string
		label string
	}
	swatches := []swatch{
		{token: "canvas", label: "Background (custom)"},
		{token: "surface", label: "Off-white (custom)"},
		{token: "panel", label: "Panels"},
		{token: "hairline", label: "Hairline gray (custom)"},
		{token: "border", label: "Decorative borders"},
		{token: "muted", label: "Muted (custom)"},
		{token: "foreground", label: "Body / punctuation"},
		{token: "primary", label: "Keywords / calls"},
		{token: "focus", label: "Blue fill / cursor"},
		{token: "wash", label: "Pale blue (custom)"},
		{token: "selection", label: "Selection"},
		{token: "error", label: "Errors / deletions"},
		{token: "error-accent", label: "Cut marker"},
		{token: "error-surface", label: "Deleted background"},
		{token: "warning", label: "Literals (custom)"},
		{token: "warning-accent", label: "Warning accent"},
		{token: "highlight", label: "Active / current match"},
		{token: "warning-surface", label: "Change / search"},
		{token: "success", label: "Strings / success"},
		{token: "success-accent", label: "Green fill"},
		{token: "success-surface", label: "Added background"},
		{token: "type", label: "Types (custom)"},
		{token: "information", label: "Information (custom)"},
	}
	descParts := make([]string, len(swatches))
	for i, sw := range swatches {
		descParts[i] = fmt.Sprintf("%s: %s", sw.label, p.upper(sw.token))
	}
	const (
		cols = 4
		colW = 240
		rowH = 80
	)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="960" height="480" viewBox="0 0 960 480" role="img" aria-labelledby="title desc">` + "\n")
	b.WriteString("<title id=\"title\">Fmind palette: colors and their roles</title>\n")
	fmt.Fprintf(&b, "<desc id=\"desc\">%s</desc>\n", strings.Join(descParts, "; "))
	fmt.Fprintf(&b, "<rect width=\"960\" height=\"480\" fill=%q/>\n", p.c("canvas"))
	for i, sw := range swatches {
		x := (i % cols) * colW
		y := (i / cols) * rowH
		hexVal := p.upper(sw.token)
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%d\" width=\"40\" height=\"48\" fill=%q stroke=%q/>\n", x+12, y+16, hexVal, p.upper("border"))
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=%q font-family=\"Google Sans, sans-serif\" font-size=\"15\">%s</text>\n", x+64, y+33, p.upper("foreground"), sw.label)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=%q font-family=\"Google Sans Code, monospace\" font-size=\"14\">%s</text>\n", x+64, y+55, p.upper("foreground"), hexVal)
	}
	b.WriteString("</svg>\n")
	return []byte(b.String())
}
