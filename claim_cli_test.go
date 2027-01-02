package theme_test

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fmind/go-claims"

	"github.com/fmind/theme/v17/internal/cli"
	"github.com/fmind/theme/v17/internal/theme"
)

var modCLI = claims.Module{
	Title:       "CLI",
	Description: "Static theme CLI contracts for listing, syncing, checking, auditing, banner linting, and exporting.",
}

func runThemeCLI(c *claims.C, args ...string) (stdout, stderr string, code int) {
	c.Helper()
	var out, errBuf bytes.Buffer
	code = cli.Run(c.Context(), append([]string{"theme"}, args...), strings.NewReader(""), &out, &errBuf, "17.0.0")
	return out.String(), errBuf.String(), code
}

func TestCLISyncAndAuditContracts(t *testing.T) {
	t.Parallel()

	modCLI.Test(t, claims.Spec{
		ID:          "CLI-SYNC-AUDIT",
		Title:       "CLI syncs embedded assets, verifies drift, audits palettes and banners, and checks contrast",
		Description: "`theme list` exposes short aliases, `theme sync` copies embedded assets atomically, `theme check` detects drifted files and banner issues, `theme audit --banner` enforces canonical SVG banners, `theme contrast` evaluates WCAG 2.1 ratios, and `theme export` renders deterministic CSS/JSON.",
		Tags:        []string{"cli", "sync", "audit", "banner", "contrast"},
		Requires:    []string{"PALETTE-TOKENS"},
	}, func(c *claims.C) {
		c.Rules(
			claims.Accept("lists embedded assets with aliases and shows DESIGN.md", func() {
				out, errOut, code := runThemeCLI(c, "list", "--json")
				if code != 0 || errOut != "" || !strings.Contains(out, `"DESIGN.md"`) || !strings.Contains(out, `"alias":"design"`) {
					c.Fatalf("theme list --json = (%d, %q, %q)", code, out, errOut)
				}
				showOut, showErr, showCode := runThemeCLI(c, "show", "design")
				if showCode != 0 || showErr != "" || !strings.Contains(showOut, "#174EA6") {
					c.Fatalf("theme show design = (%d, len=%d, %q)", showCode, len(showOut), showErr)
				}
			}),
			claims.Accept("syncs and checks an embedded asset inside an isolated repo", func() {
				dir := c.TempDir()
				_, errOut, code := runThemeCLI(c, "sync", "-C", dir, "--file", "css=fmind.css")
				if code != 0 {
					c.Fatalf("theme sync failed (%d): %s", code, errOut)
				}
				out, errOut, code := runThemeCLI(c, "check", "-C", dir, "--file", "css=fmind.css", "--json")
				if code != 0 || errOut != "" {
					c.Fatalf("theme check failed (%d): out=%q err=%q", code, out, errOut)
				}
				var doc struct {
					OK bool `json:"ok"`
				}
				if err := json.Unmarshal([]byte(out), &doc); err != nil || !doc.OK {
					c.Fatalf("expected ok=true, got err=%v body=%q", err, out)
				}
			}),
			claims.Accept("passes canonical SVG banner with audit --banner", func() {
				root, err := theme.FindRepoRoot(".")
				if err != nil {
					c.Fatal(err)
				}
				banner := filepath.Join(root, "screenshots", "banner.svg")
				out, errOut, code := runThemeCLI(c, "audit", "--banner", banner, "--json")
				if code != 0 || errOut != "" {
					c.Fatalf("theme audit --banner failed (%d): out=%q err=%q", code, out, errOut)
				}
				var doc struct {
					OK bool `json:"ok"`
				}
				if err := json.Unmarshal([]byte(out), &doc); err != nil || !doc.OK {
					c.Fatalf("expected banner ok=true, got err=%v body=%q", err, out)
				}
			}),
			claims.Reject("rejects SVG banner containing <text> or wrong dimensions", func() {
				dir := c.TempDir()
				badBanner := filepath.Join(dir, "banner.svg")
				badSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="800" height="200" viewBox="0 0 800 200"><text>hi</text></svg>`
				if err := os.WriteFile(badBanner, []byte(badSVG), 0o600); err != nil {
					c.Fatal(err)
				}
				out, _, code := runThemeCLI(c, "audit", "--banner", badBanner, "--json")
				if code != 1 || !strings.Contains(out, "1988x536") || !strings.Contains(out, "outlined vector") {
					c.Fatalf("expected exit 1 with banner findings, got (%d, %q)", code, out)
				}
			}),
			claims.Accept("computes WCAG contrast by token name and enforces --min threshold", func() {
				out, errOut, code := runThemeCLI(c, "contrast", "--min", "7", "--json", "primary", "canvas")
				if code != 0 || errOut != "" {
					c.Fatalf("theme contrast primary canvas = (%d, %q, %q)", code, out, errOut)
				}
				var passDoc struct {
					OK    bool    `json:"ok"`
					Ratio float64 `json:"ratio"`
					AAA   bool    `json:"aaa"`
				}
				if err := json.Unmarshal([]byte(out), &passDoc); err != nil || !passDoc.OK || !passDoc.AAA || passDoc.Ratio < 7.0 {
					c.Fatalf("unexpected contrast pass JSON: err=%v body=%q", err, out)
				}
				failOut, _, failCode := runThemeCLI(c, "contrast", "--min", "3", "--json", "focus", "selection")
				if failCode != 1 || !strings.Contains(failOut, `"ok":false`) {
					c.Fatalf("expected contrast below --min to exit 1 with ok=false, got (%d, %q)", failCode, failOut)
				}
			}),
			claims.Reject("rejects unknown export format with usage exit code 2", func() {
				_, _, code := runThemeCLI(c, "export", "--format", "bogus")
				if code != 2 {
					c.Fatalf("theme export --format bogus = %d, want 2", code)
				}
			}),
		)
	})
}
