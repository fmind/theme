package theme

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/fmind/theme/v17/palette"
)

// ColorRef identifies a resolved foreground or background color input.
type ColorRef struct {
	Input string `json:"input"`
	Token string `json:"token,omitempty"`
	Hex   string `json:"hex"`
}

// ContrastReport summarizes a WCAG 2.1 contrast evaluation between two colors.
type ContrastReport struct {
	OK    bool     `json:"ok"`
	FG    ColorRef `json:"fg"`
	BG    ColorRef `json:"bg"`
	Ratio float64  `json:"ratio"`
	AAUI  bool     `json:"aa_ui"`
	AA    bool     `json:"aa"`
	AAA   bool     `json:"aaa"`
	Min   float64  `json:"min,omitempty"`
}

// ResolveColorInput resolves a canonical token name (such as "primary") or #RRGGBB hex value.
func ResolveColorInput(raw string) (ColorRef, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ColorRef{}, errors.New("empty color value")
	}
	lower := strings.ToLower(trimmed)
	if hexVal, ok := palette.Lookup(lower); ok {
		return ColorRef{
			Input: trimmed,
			Token: lower,
			Hex:   strings.ToUpper(hexVal),
		}, nil
	}
	if !hex6Re.MatchString(lower) {
		return ColorRef{}, fmt.Errorf("invalid color %q (expected canonical token name or #RRGGBB hex)", raw)
	}
	hexUpper := strings.ToUpper(trimmed)
	var tokenName string
	for _, tok := range palette.All() {
		if strings.EqualFold(tok.Hex, hexUpper) {
			tokenName = tok.Name
			break
		}
	}
	return ColorRef{
		Input: trimmed,
		Token: tokenName,
		Hex:   hexUpper,
	}, nil
}

// EvaluateContrast computes WCAG 2.1 contrast for two token names or #RRGGBB hex values.
func EvaluateContrast(fgRaw, bgRaw string, minRatio float64) (*ContrastReport, error) {
	if math.IsNaN(minRatio) || math.IsInf(minRatio, 0) || minRatio < 0 {
		return nil, fmt.Errorf("invalid minimum contrast ratio %v (must be >= 0)", minRatio)
	}
	fg, err := ResolveColorInput(fgRaw)
	if err != nil {
		return nil, fmt.Errorf("foreground: %w", err)
	}
	bg, err := ResolveColorInput(bgRaw)
	if err != nil {
		return nil, fmt.Errorf("background: %w", err)
	}
	ratio, err := palette.Contrast(fg.Hex, bg.Hex)
	if err != nil {
		return nil, err
	}
	return &ContrastReport{
		OK:    minRatio == 0 || ratio >= minRatio,
		FG:    fg,
		BG:    bg,
		Ratio: math.Round(ratio*100) / 100,
		AAUI:  ratio >= 3.0,
		AA:    ratio >= 4.5,
		AAA:   ratio >= 7.0,
		Min:   minRatio,
	}, nil
}
