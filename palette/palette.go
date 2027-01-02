// Package palette provides the 23 canonical Fmind light-theme hex colors,
// semantic chart order, terminal ANSI slot mappings, and WCAG 2.1 contrast math.
//
// This package depends only on the Go standard library and embeds no files.
package palette

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Canonical Fmind light palette hex values matching DESIGN.md.
const (
	Canvas         = "#FFFFFF"
	Surface        = "#F8F9FA"
	Panel          = "#F1F3F4"
	Hairline       = "#DADCE0"
	Separator      = "#9AA0A6"
	Muted          = "#595D62"
	Foreground     = "#202124"
	Primary        = "#174EA6"
	Focus          = "#4285F4"
	Wash           = "#E8F0FE"
	Selection      = "#D2E3FC"
	Error          = "#A50E0E"
	ErrorAccent    = "#EA4335"
	ErrorSurface   = "#FAD2CF"
	Warning        = "#934900"
	WarningAccent  = "#E37400"
	Highlight      = "#FBBC04"
	WarningSurface = "#FEEFC3"
	Success        = "#0D652D"
	SuccessAccent  = "#34A853"
	SuccessSurface = "#CEEAD6"
	Type           = "#681DA8"
	Information    = "#00636D"
)

// Token pairs one canonical DESIGN.md color token name with its #RRGGBB hex value.
type Token struct {
	Name string
	Hex  string
}

var (
	tokens = []Token{
		{Name: "canvas", Hex: Canvas},
		{Name: "surface", Hex: Surface},
		{Name: "panel", Hex: Panel},
		{Name: "hairline", Hex: Hairline},
		{Name: "separator", Hex: Separator},
		{Name: "muted", Hex: Muted},
		{Name: "foreground", Hex: Foreground},
		{Name: "primary", Hex: Primary},
		{Name: "focus", Hex: Focus},
		{Name: "wash", Hex: Wash},
		{Name: "selection", Hex: Selection},
		{Name: "error", Hex: Error},
		{Name: "error-accent", Hex: ErrorAccent},
		{Name: "error-surface", Hex: ErrorSurface},
		{Name: "warning", Hex: Warning},
		{Name: "warning-accent", Hex: WarningAccent},
		{Name: "highlight", Hex: Highlight},
		{Name: "warning-surface", Hex: WarningSurface},
		{Name: "success", Hex: Success},
		{Name: "success-accent", Hex: SuccessAccent},
		{Name: "success-surface", Hex: SuccessSurface},
		{Name: "type", Hex: Type},
		{Name: "information", Hex: Information},
	}

	nameToHex = map[string]string{
		"canvas":          Canvas,
		"surface":         Surface,
		"panel":           Panel,
		"hairline":        Hairline,
		"separator":       Separator,
		"muted":           Muted,
		"foreground":      Foreground,
		"primary":         Primary,
		"focus":           Focus,
		"wash":            Wash,
		"selection":       Selection,
		"error":           Error,
		"error-accent":    ErrorAccent,
		"error-surface":   ErrorSurface,
		"warning":         Warning,
		"warning-accent":  WarningAccent,
		"highlight":       Highlight,
		"warning-surface": WarningSurface,
		"success":         Success,
		"success-accent":  SuccessAccent,
		"success-surface": SuccessSurface,
		"type":            Type,
		"information":     Information,
	}

	lowerHexSet = map[string]bool{
		"#ffffff": true,
		"#f8f9fa": true,
		"#f1f3f4": true,
		"#dadce0": true,
		"#9aa0a6": true,
		"#595d62": true,
		"#202124": true,
		"#174ea6": true,
		"#4285f4": true,
		"#e8f0fe": true,
		"#d2e3fc": true,
		"#a50e0e": true,
		"#ea4335": true,
		"#fad2cf": true,
		"#934900": true,
		"#e37400": true,
		"#fbbc04": true,
		"#feefc3": true,
		"#0d652d": true,
		"#34a853": true,
		"#ceead6": true,
		"#681da8": true,
		"#00636d": true,
	}

	chartSeries = []string{
		Primary,
		Information,
		Warning,
		Type,
		Success,
		Error,
	}

	ansiSlots = [16]string{
		Foreground,  // 0: black
		Error,       // 1: red
		Success,     // 2: green
		Warning,     // 3: yellow
		Primary,     // 4: blue
		Type,        // 5: magenta
		Information, // 6: cyan
		Foreground,  // 7: white
		Muted,       // 8: bright black
		Error,       // 9: bright red
		Success,     // 10: bright green
		Warning,     // 11: bright yellow
		Primary,     // 12: bright blue
		Type,        // 13: bright magenta
		Information, // 14: bright cyan
		Foreground,  // 15: bright white
	}
)

// All returns a copy of all 23 canonical palette tokens in DESIGN.md order.
func All() []Token {
	return slices.Clone(tokens)
}

// Names returns the 23 canonical DESIGN.md color token names in order.
func Names() []string {
	out := make([]string, len(tokens))
	for i, tok := range tokens {
		out[i] = tok.Name
	}
	return out
}

// Lookup resolves a canonical color token name (such as "primary") to its #RRGGBB hex value.
func Lookup(name string) (string, bool) {
	hexVal, ok := nameToHex[name]
	return hexVal, ok
}

// Contains reports whether hexStr is one of the 23 canonical #RRGGBB colors (case-insensitive).
func Contains(hexStr string) bool {
	return lowerHexSet[strings.ToLower(strings.TrimSpace(hexStr))]
}

// ChartSeries returns the 6 categorical chart series hex colors in DESIGN.md order.
func ChartSeries() []string {
	return slices.Clone(chartSeries)
}

// ANSI returns the 16 canonical terminal ANSI slot hex colors (slots 0..15).
func ANSI() [16]string {
	return ansiSlots
}

// Contrast computes the WCAG 2.1 contrast ratio between two #RRGGBB hex colors.
func Contrast(a, b string) (float64, error) {
	l1, err := relativeLuminance(a)
	if err != nil {
		return 0, fmt.Errorf("first color %q: %w", a, err)
	}
	l2, err := relativeLuminance(b)
	if err != nil {
		return 0, fmt.Errorf("second color %q: %w", b, err)
	}
	if l1 > l2 {
		l1, l2 = l2, l1
	}
	return (l2 + 0.05) / (l1 + 0.05), nil
}

func relativeLuminance(hexStr string) (float64, error) {
	s := strings.TrimSpace(hexStr)
	if len(s) != 7 || s[0] != '#' {
		return 0, errors.New("expected #RRGGBB hex color")
	}
	weights := [3]float64{0.2126, 0.7152, 0.0722}
	var total float64
	for i, w := range weights {
		v, err := strconv.ParseUint(s[1+i*2:3+i*2], 16, 8)
		if err != nil {
			return 0, fmt.Errorf("invalid hex channel: %w", err)
		}
		c := float64(v) / 255.0
		lin := c / 12.92
		if c > 0.04045 {
			lin = math.Pow((c+0.055)/1.055, 2.4)
		}
		total += lin * w
	}
	return total, nil
}
