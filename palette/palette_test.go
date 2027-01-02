package palette_test

import (
	"strings"
	"testing"

	"github.com/fmind/theme/v17/palette"
)

func TestPaletteCatalogAndHelpers(t *testing.T) {
	t.Parallel()

	all := palette.All()
	names := palette.Names()
	if len(all) != 23 || len(names) != 23 {
		t.Fatalf("expected 23 canonical colors, got all=%d names=%d", len(all), len(names))
	}

	seenHex := make(map[string]string, len(all))
	for i, tok := range all {
		if tok.Name != names[i] {
			t.Errorf("Names()[%d] = %q, want %q", i, names[i], tok.Name)
		}
		got, ok := palette.Lookup(tok.Name)
		if !ok || got != tok.Hex {
			t.Errorf("Lookup(%q) = (%q, %v), want (%q, true)", tok.Name, got, ok, tok.Hex)
		}
		if !palette.Contains(tok.Hex) || !palette.Contains(strings.ToLower(tok.Hex)) {
			t.Errorf("Contains(%q) = false", tok.Hex)
		}
		low := strings.ToLower(tok.Hex)
		if prev, dup := seenHex[low]; dup {
			t.Errorf("duplicate hex %s for %q and %q", low, prev, tok.Name)
		}
		seenHex[low] = tok.Name
	}

	if _, ok := palette.Lookup("missing"); ok {
		t.Error("Lookup(missing) unexpectedly succeeded")
	}
	if palette.Contains("#123456") || palette.Contains("#fff") {
		t.Error("Contains matched non-canonical value")
	}

	series := palette.ChartSeries()
	if len(series) != 6 || series[0] != palette.Primary || series[5] != palette.Error {
		t.Fatalf("unexpected ChartSeries: %v", series)
	}
	for _, c := range series {
		if !palette.Contains(c) {
			t.Errorf("chart series color %q not in palette", c)
		}
	}

	ansi := palette.ANSI()
	for i, c := range ansi {
		if !palette.Contains(c) {
			t.Errorf("ANSI slot %d color %q not in palette", i, c)
		}
	}
	if ansi[4] != palette.Primary || ansi[8] != palette.Muted {
		t.Errorf("unexpected ANSI slots: blue=%s brightBlack=%s", ansi[4], ansi[8])
	}
}

func TestContrast(t *testing.T) {
	t.Parallel()

	ratio, err := palette.Contrast(palette.Primary, palette.Canvas)
	if err != nil {
		t.Fatalf("Contrast(Primary, Canvas): %v", err)
	}
	if ratio < 7.0 {
		t.Errorf("Contrast(Primary, Canvas) = %.2f, want >= 7.0", ratio)
	}

	// Verify symmetry and the DESIGN.md documented focus-on-selection < 3.0 caveat.
	r1, err := palette.Contrast(palette.Focus, palette.Selection)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := palette.Contrast(palette.Selection, palette.Focus)
	if err != nil {
		t.Fatal(err)
	}
	if r1 != r2 || r1 >= 3.0 {
		t.Errorf("Contrast(Focus, Selection) = (%.2f, %.2f), want symmetric < 3.0", r1, r2)
	}

	// Every ANSI text slot must maintain >= 4.5:1 contrast on Canvas.
	for i, c := range palette.ANSI() {
		r, err := palette.Contrast(c, palette.Canvas)
		if err != nil || r < 4.5 {
			t.Errorf("ANSI[%d] (%s) on Canvas contrast = %.2f (err=%v), want >= 4.5", i, c, r, err)
		}
	}

	for _, bad := range [][2]string{
		{"#fff", palette.Canvas},
		{"not-a-color", palette.Canvas},
		{palette.Canvas, "#ZZZZZZ"},
	} {
		if _, err := palette.Contrast(bad[0], bad[1]); err == nil {
			t.Errorf("Contrast(%q, %q) expected error", bad[0], bad[1])
		}
	}
}
