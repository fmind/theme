package theme_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fmind/theme/v17/internal/theme"
)

const validBannerSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="1988" height="536" viewBox="0 0 1988 536" role="img" aria-labelledby="title desc">
<title id="title">demo: Sample banner</title>
<desc id="desc">An emblem beside the title demo.</desc>
<rect x="10" y="10" width="1968" height="516" rx="48" fill="#FFFFFF" stroke="#174EA6" stroke-width="20"/>
<path d="M10 10 L20 20" fill="#174EA6"/>
</svg>
`

func TestAuditBannerSVG(t *testing.T) {
	t.Parallel()

	if findings := theme.AuditBannerSVG("banner.svg", []byte(validBannerSVG)); len(findings) != 0 {
		t.Fatalf("valid banner failed: %+v", findings)
	}

	cases := []struct {
		name   string
		svg    string
		needle string
	}{
		{
			name:   "wrong dimensions",
			svg:    strings.ReplaceAll(validBannerSVG, "1988", "1200"),
			needle: "1988x536",
		},
		{
			name:   "missing role",
			svg:    strings.ReplaceAll(validBannerSVG, ` role="img"`, ""),
			needle: `role="img"`,
		},
		{
			name:   "text element rejected",
			svg:    strings.ReplaceAll(validBannerSVG, `</svg>`, `<text x="10" y="10">hi</text></svg>`),
			needle: "outlined vector",
		},
		{
			name:   "opaque full-bleed background rejected",
			svg:    strings.ReplaceAll(validBannerSVG, `<rect x="10"`, `<rect x="0" y="0" width="1988" height="536" fill="#FFFFFF"/><rect x="10"`),
			needle: "transparent",
		},
		{
			name:   "missing canonical card",
			svg:    strings.ReplaceAll(validBannerSVG, `rx="48"`, `rx="12"`),
			needle: "canonical rounded white card",
		},
		{
			name:   "empty title",
			svg:    strings.ReplaceAll(validBannerSVG, "demo: Sample banner", "   "),
			needle: "non-empty <title>",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			findings := theme.AuditBannerSVG("banner.svg", []byte(tc.svg))
			found := false
			for _, f := range findings {
				if strings.Contains(f.Reason, tc.needle) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected finding containing %q, got %+v", tc.needle, findings)
			}
		})
	}
}

func TestAuditBannerModeRejectsNonSVG(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.css"), []byte("body { color: #202124; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, err := theme.Audit(dir, []string{"notes.css"}, theme.AuditOptions{Banner: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 1 || !strings.Contains(rep.Findings[0].Reason, ".svg") {
		t.Fatalf("expected non-SVG finding in banner mode, got %+v", rep.Findings)
	}
}

func TestAuditDeduplicatesOverlappingBannerAndPath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	badBanner := strings.ReplaceAll(validBannerSVG, `fill="#174EA6"`, `fill="#123456"`)
	bannerPath := filepath.Join(dir, "banner.svg")
	if err := os.WriteFile(bannerPath, []byte(badBanner), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.css"), []byte("body { color: #202124; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Relative directory walk plus overlapping relative banner path must check each file once.
	rep, err := theme.Audit(dir, []string{"."}, theme.AuditOptions{
		Banners: []string{"banner.svg"},
	})
	if err != nil {
		t.Fatalf("Audit overlapping relative banner failed: %v", err)
	}
	if rep.CheckedFiles != 2 {
		t.Fatalf("CheckedFiles = %d, want 2 (findings=%+v)", rep.CheckedFiles, rep.Findings)
	}
	if len(rep.Findings) != 1 || rep.Findings[0].Value != "#123456" {
		t.Fatalf("expected exactly one #123456 finding without duplication, got %+v", rep.Findings)
	}

	// Relative directory walk plus overlapping absolute banner path must also deduplicate and run banner rules.
	badDimBanner := strings.ReplaceAll(badBanner, `rx="48"`, `rx="12"`)
	if err := os.WriteFile(bannerPath, []byte(badDimBanner), 0o600); err != nil {
		t.Fatal(err)
	}
	repAbs, err := theme.Audit(dir, []string{"."}, theme.AuditOptions{
		Banners:             []string{bannerPath},
		AllowAbsoluteBanner: true,
	})
	if err != nil {
		t.Fatalf("Audit overlapping absolute banner failed: %v", err)
	}
	if repAbs.CheckedFiles != 2 {
		t.Fatalf("abs CheckedFiles = %d, want 2 (findings=%+v)", repAbs.CheckedFiles, repAbs.Findings)
	}
	if len(repAbs.Findings) != 2 {
		t.Fatalf("expected 1 card finding + 1 hex finding without duplication, got %+v", repAbs.Findings)
	}
}
