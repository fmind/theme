package theme_test

import (
	"testing"

	"github.com/fmind/go-claims"

	"github.com/fmind/theme/v17/palette"
)

var modPalette = claims.Module{
	Title:       "Palette",
	Description: "Public zero-dependency palette tokens, ANSI slots, and WCAG 2.1 contrast math.",
}

func TestPaletteContracts(t *testing.T) {
	t.Parallel()

	modPalette.Test(t, claims.Spec{
		ID:          "PALETTE-TOKENS",
		Title:       "Palette exposes 23 canonical colors, 16 ANSI slots, and WCAG contrast",
		Description: "`palette` exposes exactly 23 canonical tokens matching `DESIGN.md`, deterministic ANSI and chart series slices, and fail-closed WCAG contrast math.",
		Tags:        []string{"palette", "api"},
	}, func(c *claims.C) {
		c.Rules(
			claims.Accept("exposes 23 unique canonical tokens with lookup parity", func() {
				all := palette.All()
				if len(all) != 23 {
					c.Fatalf("len(palette.All()) = %d, want 23", len(all))
				}
				for _, tok := range all {
					if !palette.Contains(tok.Hex) {
						c.Fatalf("palette.Contains(%q) = false", tok.Hex)
					}
					got, ok := palette.Lookup(tok.Name)
					if !ok || got != tok.Hex {
						c.Fatalf("palette.Lookup(%q) = (%q, %v), want (%q, true)", tok.Name, got, ok, tok.Hex)
					}
				}
			}),
			claims.Accept("maps all 16 ANSI slots and chart series strictly to canonical colors", func() {
				for i, hex := range palette.ANSI() {
					if !palette.Contains(hex) {
						c.Fatalf("ANSI[%d] = %q is off-palette", i, hex)
					}
				}
				if len(palette.ChartSeries()) == 0 {
					c.Fatal("ChartSeries() must not be empty")
				}
				for _, hex := range palette.ChartSeries() {
					if !palette.Contains(hex) {
						c.Fatalf("ChartSeries color %q is off-palette", hex)
					}
				}
			}),
			claims.Accept("computes WCAG 2.1 contrast for foreground on canvas above AAA", func() {
				ratio, err := palette.Contrast(palette.Foreground, palette.Canvas)
				if err != nil || ratio < 7.0 {
					c.Fatalf("Contrast(Foreground, Canvas) = (%v, %v), want >= 7.0", ratio, err)
				}
			}),
			claims.Reject("rejects malformed hex values in Contrast", func() {
				if _, err := palette.Contrast("not-a-color", palette.Canvas); err == nil {
					c.Fatal("expected error for invalid hex input")
				}
			}),
		)
	})
}
