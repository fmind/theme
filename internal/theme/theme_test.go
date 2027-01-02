package theme_test

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fmind/theme/v17/internal/theme"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err := theme.FindRepoRoot(wd)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestEmbeddedAssetsAndAliases(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	assets, err := theme.ListAssets("")
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) < 25 {
		t.Fatalf("expected >= 25 embedded assets, got %d", len(assets))
	}
	for _, a := range assets {
		if a.Path == "artworks/OFL.txt" {
			t.Errorf("artworks/OFL.txt should not be embedded in the CLI binary")
		}
		if a.Alias == "" {
			t.Errorf("embedded asset %q has empty alias", a.Path)
		} else if _, _, err := theme.ResolveAssetPath(a.Alias); err != nil {
			t.Errorf("embedded asset %q alias %q failed to resolve: %v", a.Path, a.Alias, err)
		}
		embedded, err := theme.ReadAsset(a.Path)
		if err != nil {
			t.Fatalf("ReadAsset(%q): %v", a.Path, err)
		}
		onDisk, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(a.Path)))
		if err != nil {
			t.Fatalf("read disk %s: %v", a.Path, err)
		}
		if !bytes.Equal(embedded, onDisk) {
			t.Errorf("embedded %s differs from repository file", a.Path)
		}
	}

	for alias, wantPath := range map[string]string{
		"design":         "DESIGN.md",
		"license":        "LICENSE",
		"logo":           "artworks/logo.png",
		"youtube-banner": "banners/youtube.png",
		"vhs":            "themes/vhs/fmind.tape",
		"css":            "themes/css/fmind.css",
		"tailwind":       "themes/tailwind/fmind.css",
		"zensical":       "themes/zensical/fmind.css",
		"typst":          "themes/typst/fmind.typ",
	} {
		got, isDir, err := theme.ResolveAssetPath(alias)
		if err != nil || isDir || got != wantPath {
			t.Errorf("ResolveAssetPath(%q) = (%q, %v, %v), want (%q, false, nil)", alias, got, isDir, err, wantPath)
		}
	}
	mermaidDir, isDir, err := theme.ResolveAssetPath("mermaid")
	if err != nil || !isDir || mermaidDir != "themes/mermaid" {
		t.Fatalf("ResolveAssetPath(mermaid) = (%q, %v, %v), want (themes/mermaid, true, nil)", mermaidDir, isDir, err)
	}
	if _, err := theme.ReadAsset("mermaid"); err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Errorf("ReadAsset(mermaid) expected directory error, got %v", err)
	}
	filtered, err := theme.ListAssets("mermaid")
	if err != nil || len(filtered) != 2 {
		t.Fatalf("ListAssets(mermaid) = (%d items, %v), want 2", len(filtered), err)
	}
	if _, err := theme.ReadAsset("../etc/passwd"); err == nil {
		t.Error("expected traversal path error")
	}
	if _, err := theme.ReadAsset("themes/does-not-exist"); err == nil {
		t.Error("expected missing asset error")
	}
}

func TestDesignLintAndExport(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	doc, err := theme.LoadEmbeddedDesign()
	if err != nil {
		t.Fatalf("LoadEmbeddedDesign: %v", err)
	}
	if len(doc.Shadows) != 2 {
		t.Fatalf("expected 2 shadow tokens in DESIGN.md, got %d", len(doc.Shadows))
	}

	prefixed, err := theme.ExportCSS(doc, theme.DefaultCSSPrefix)
	if err != nil || !strings.Contains(prefixed, "--fmind-color-primary: #174ea6;") || !strings.Contains(prefixed, "--fmind-shadow-subtle:") {
		t.Fatalf("ExportCSS default unexpected: err=%v", err)
	}
	unprefixed, err := theme.ExportCSS(doc, "")
	if err != nil || !strings.Contains(unprefixed, "--color-primary: #174ea6;") || !strings.Contains(unprefixed, "--shadow-subtle:") {
		t.Fatalf("ExportCSS unprefixed unexpected: err=%v", err)
	}
	if _, err := theme.ExportCSS(doc, "BAD_PREFIX!"); err == nil {
		t.Error("expected invalid CSS prefix rejection")
	}

	jsonOut, err := theme.ExportJSON(doc)
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(jsonOut, &parsed); err != nil {
		t.Fatalf("ExportJSON invalid JSON: %v", err)
	}
	if parsed["name"] != "Fmind" {
		t.Errorf("ExportJSON name = %v, want Fmind", parsed["name"])
	}

	customDesign := `---
version: "1.0"
name: Custom
description: Minimal custom design system.
---

# Custom

` + "```yaml\ncolors:\n  canvas: \"#FFFFFF\"\n  ink: \"#111111\"\ntypography:\n  body:\n    fontFamily: Inter\n    fontSize: 16px\n    fontWeight: 400\n    lineHeight: 1.5\nspacing:\n  unit: 4px\nrounded:\n  md: 8px\nmotion:\n  fast:\n    duration: 150ms\n    timingFunction: ease\n```\n"
	genDoc, genHeadings, err := theme.ParseDesign([]byte(customDesign))
	if err != nil {
		t.Fatalf("ParseDesign custom: %v", err)
	}
	if findings := theme.LintGenericDesign(genDoc, genHeadings); len(findings) > 0 {
		t.Fatalf("LintGenericDesign custom findings: %v", findings)
	}

	repoDesign, err := os.ReadFile(filepath.Join(root, "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	crlfDoc, crlfHeadings, err := theme.ParseDesign([]byte(strings.ReplaceAll(string(repoDesign), "\n", "\r\n")))
	if err != nil {
		t.Fatalf("ParseDesign CRLF: %v", err)
	}
	if findings := theme.LintDesign(crlfDoc, crlfHeadings); len(findings) > 0 {
		t.Fatalf("LintDesign CRLF failed: %v", findings)
	}

	cases := []struct {
		name    string
		mutate  func(string) string
		wantErr string
	}{
		{
			name:    "broken token ref",
			mutate:  func(s string) string { return strings.Replace(s, `"{colors.primary}"`, `"{colors.missing}"`, 1) },
			wantErr: "unresolved token reference",
		},
		{
			name: "low contrast",
			mutate: func(s string) string {
				return strings.Replace(s,
					"  button-primary:\n    backgroundColor: \"{colors.primary}\"\n    textColor: \"{colors.canvas}\"",
					"  button-primary:\n    backgroundColor: \"{colors.canvas}\"\n    textColor: \"{colors.hairline}\"",
					1)
			},
			wantErr: "contrast(",
		},
		{
			name:    "missing section",
			mutate:  func(s string) string { return strings.Replace(s, "## Do's and Don'ts", "## Extra", 1) },
			wantErr: "missing required section",
		},
		{
			name:    "duplicate section",
			mutate:  func(s string) string { return s + "\n## Colors\n" },
			wantErr: "duplicate section heading",
		},
		{
			name: "out of order sections",
			mutate: func(s string) string {
				s = strings.Replace(s, "## Shapes", "## TEMP_SWAP", 1)
				s = strings.Replace(s, "## Layout", "## Shapes", 1)
				return strings.Replace(s, "## TEMP_SWAP", "## Layout", 1)
			},
			wantErr: "out of canonical order",
		},
		{
			name:    "missing canonical color",
			mutate:  func(s string) string { return strings.Replace(s, "  information: \"#00636D\"\n", "", 1) },
			wantErr: "missing canonical color",
		},
		{
			name: "duplicate yaml key",
			mutate: func(s string) string {
				return strings.Replace(s, "  information: \"#00636D\"\n", "  information: \"#00636D\"\n  information: \"#00636D\"\n", 1)
			},
			wantErr: "duplicate key",
		},
		{
			name:    "duplicate top-level block",
			mutate:  func(s string) string { return s + "\n```yaml\nrounded:\n  sm: 4px\n```\n" },
			wantErr: "duplicate top-level key",
		},
		{
			name: "off-palette shadow rgb",
			mutate: func(s string) string {
				return strings.Replace(s,
					`  subtle: "0 1px 3px rgb(32 33 36 / 12%)"`,
					`  subtle: "0 1px 3px rgb(1 2 3 / 12%)"`,
					1)
			},
			wantErr: "off-palette rgb(1,2,3)",
		},
		{
			name: "off-palette shadow hex",
			mutate: func(s string) string {
				return strings.Replace(s,
					`  subtle: "0 1px 3px rgb(32 33 36 / 12%)"`,
					`  subtle: "0 1px 3px #123456"`,
					1)
			},
			wantErr: "off-palette hex #123456",
		},
		{
			name: "off-palette shadow short hex",
			mutate: func(s string) string {
				return strings.Replace(s,
					`  subtle: "0 1px 3px rgb(32 33 36 / 12%)"`,
					`  subtle: "0 1px 3px #000"`,
					1)
			},
			wantErr: "off-palette hex #000",
		},
		{
			name: "off-palette shadow oklch",
			mutate: func(s string) string {
				return strings.Replace(s,
					`  subtle: "0 1px 3px rgb(32 33 36 / 12%)"`,
					`  subtle: "0 1px 3px oklch(0.2 0 0)"`,
					1)
			},
			wantErr: "non-palette color function oklch()",
		},
		{
			name:    "invalid motion duration",
			mutate:  func(s string) string { return strings.Replace(s, "duration: 150ms", "duration: 150s", 1) },
			wantErr: "duration",
		},
		{
			name:    "empty typography fontSize",
			mutate:  func(s string) string { return strings.Replace(s, "fontSize: 48px", `fontSize: ""`, 1) },
			wantErr: "fontSize",
		},
		{
			name: "unknown typography key",
			mutate: func(s string) string {
				return strings.Replace(s, "fontSize: 48px", "fontSize: 48px\n    bogus: 1px", 1)
			},
			wantErr: `unknown key "bogus"`,
		},
		{
			name: "unknown component property",
			mutate: func(s string) string {
				return strings.Replace(s,
					"  selection:\n    backgroundColor: \"{colors.selection}\"",
					"  selection:\n    backgroundColor: \"{colors.selection}\"\n    borderColor: \"{colors.hairline}\"",
					1)
			},
			wantErr: `unknown key "borderColor"`,
		},
		{
			name: "color-only component raw hex",
			mutate: func(s string) string {
				return strings.Replace(s,
					"components:\n",
					"components:\n  cursor:\n    backgroundColor: \"#123456\"\n",
					1)
			},
			wantErr: `component "cursor".backgroundColor`,
		},
		{
			name: "color-only component wrong token group",
			mutate: func(s string) string {
				return strings.Replace(s,
					"components:\n",
					"components:\n  cursor:\n    backgroundColor: \"{typography.display}\"\n",
					1)
			},
			wantErr: "expected {colors.<name>}",
		},
		{
			name:    "invalid rounded value",
			mutate:  func(s string) string { return strings.Replace(s, "  md: 8px", `  md: ""`, 1) },
			wantErr: `rounded "md"`,
		},
	}
	for _, tc := range cases {
		d, h, perr := theme.ParseDesign([]byte(tc.mutate(string(repoDesign))))
		if perr != nil {
			if !strings.Contains(perr.Error(), tc.wantErr) {
				t.Errorf("%s: parse error = %q, want %q", tc.name, perr, tc.wantErr)
			}
			continue
		}
		findings := theme.LintDesign(d, h)
		joined := strings.Join(findings, "\n")
		if !strings.Contains(joined, tc.wantErr) {
			t.Errorf("%s: findings = %q, want %q", tc.name, joined, tc.wantErr)
		}
	}
}

func TestSyncConfigAliasesAndDirectories(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sharedDir := t.TempDir()
	cfgText := `
sync:
  - from: vhs
    to: docs/assets/theme.tape
  - from: mermaid
    to: docs/mermaid
  - from: logo
    to: static/logo.png
audit:
  paths:
    - docs/assets/theme.tape
  ignore_hex:
    - "#123456"
`
	realCfg := filepath.Join(sharedDir, "shared-theme.yaml")
	if err := os.WriteFile(realCfg, []byte(cfgText), 0o600); err != nil {
		t.Fatal(err)
	}
	// Symlinked theme.yaml across directories loads cleanly.
	cfgFile := filepath.Join(dir, "theme.yaml")
	if err := os.Symlink(realCfg, cfgFile); err != nil {
		t.Fatal(err)
	}
	cfg, err := theme.LoadConfig(cfgFile)
	if err != nil {
		t.Fatalf("LoadConfig symlink: %v", err)
	}
	if len(cfg.Sync) != 3 || len(cfg.Audit.Paths) != 1 {
		t.Fatalf("unexpected parsed config: %+v", cfg)
	}
	if _, err := theme.ParseConfig([]byte("bogus: true\n")); err == nil {
		t.Error("expected unknown config key rejection")
	}
	if _, err := theme.ParseConfig([]byte("a: &x\n  from: DESIGN.md\n  to: a\nsync:\n  - *x\n")); err == nil {
		t.Error("expected YAML alias rejection")
	}
	if _, err := theme.ParseConfig([]byte("audit:\n  paths:\n    - /etc/passwd\n")); err == nil {
		t.Error("expected absolute audit.paths rejection in theme.yaml")
	}
	if _, err := theme.ParseConfig([]byte("audit:\n  paths:\n    - ../escape.css\n")); err == nil {
		t.Error("expected traversal audit.paths rejection in theme.yaml")
	}

	m, err := theme.ParseMappingFlag("vhs=docs/assets/theme.tape")
	if err != nil || m.From != "vhs" || m.To != "docs/assets/theme.tape" {
		t.Fatalf("ParseMappingFlag = (%+v, %v)", m, err)
	}
	if _, err := theme.ParseMappingFlag("missing-equals"); err == nil {
		t.Error("expected ParseMappingFlag error")
	}

	dry, err := theme.Sync(dir, cfg.Sync, theme.SyncOptions{DryRun: true, Diff: true})
	if err != nil || dry.Changed != 4 {
		t.Fatalf("dry-run = (%+v, %v), want 4 changed", dry, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs/assets/theme.tape")); err == nil {
		t.Fatal("dry-run must not write files")
	}

	chk, err := theme.Sync(dir, cfg.Sync, theme.SyncOptions{CheckOnly: true, Diff: true})
	if err != nil || chk.Drifted != 4 {
		t.Fatalf("missing check = (%+v, %v), want 4 drifted", chk, err)
	}

	rep, err := theme.Sync(dir, cfg.Sync, theme.SyncOptions{})
	if err != nil || rep.Changed != 4 {
		t.Fatalf("sync write = (%+v, %v), want 4 changed", rep, err)
	}
	for _, wantFile := range []string{
		"docs/assets/theme.tape",
		"docs/mermaid/fmind.css",
		"docs/mermaid/fmind.json",
		"static/logo.png",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(wantFile))); err != nil {
			t.Errorf("missing synced file %s: %v", wantFile, err)
		}
	}

	chk, err = theme.Sync(dir, cfg.Sync, theme.SyncOptions{CheckOnly: true})
	if err != nil || chk.Drifted != 0 || chk.Unchanged != 4 {
		t.Fatalf("clean check = (%+v, %v), want 0 drifted, 4 unchanged", chk, err)
	}

	if err := os.WriteFile(filepath.Join(dir, "docs/assets/theme.tape"), []byte("Set Theme {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	chk, err = theme.Sync(dir, cfg.Sync, theme.SyncOptions{CheckOnly: true, Diff: true})
	if err != nil || chk.Drifted != 1 || chk.Results[0].Diff == "" {
		t.Fatalf("drift check = (%+v, %v), want 1 drifted with diff", chk, err)
	}

	// Duplicate destinations (including directory expansion collision) and directory targets fail closed.
	if _, err := theme.Sync(dir, []theme.FileMapping{
		{From: "mermaid", To: "docs/mermaid"},
		{From: "themes/mermaid/fmind.css", To: "docs/mermaid/fmind.css"},
	}, theme.SyncOptions{}); err == nil || !strings.Contains(err.Error(), "duplicate destination") {
		t.Errorf("expected duplicate destination error, got %v", err)
	}
	if _, err := theme.Sync(dir, []theme.FileMapping{{From: "vhs", To: "docs/mermaid"}}, theme.SyncOptions{}); err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Errorf("expected destination directory error, got %v", err)
	}

	if _, err := theme.Sync(dir, []theme.FileMapping{{From: "DESIGN.md", To: "../escape.md"}}, theme.SyncOptions{}); err == nil {
		t.Error("expected path traversal rejection")
	}
	linkPath := filepath.Join(dir, "link.tape")
	if err := os.Symlink(filepath.Join(dir, "docs/assets/theme.tape"), linkPath); err != nil {
		t.Fatal(err)
	}
	if _, err := theme.Sync(dir, []theme.FileMapping{{From: "vhs", To: "link.tape"}}, theme.SyncOptions{}); err == nil {
		t.Error("expected symlink overwrite rejection in Sync")
	}
	if err := theme.WriteFileAtomic(linkPath, []byte("x")); err == nil {
		t.Error("expected symlink overwrite rejection in WriteFileAtomic")
	}
	if err := theme.WriteFileAtomic(filepath.Join(dir, "docs"), []byte("x")); err == nil {
		t.Error("expected directory overwrite rejection in WriteFileAtomic")
	}
}

func TestAuditScanners(t *testing.T) {
	t.Parallel()
	colors := theme.CanonicalPalette()
	cases := []struct {
		name       string
		rel        string
		text       string
		wantValues []string
	}{
		{
			name:       "valid palette hex, short #fff, rgba alpha, and color-mix oklab",
			rel:        "styles.css",
			text:       "a { color: #174ea6; background: #fff; border-color: color-mix(in oklab, var(--tag) 30%, transparent); box-shadow: 0 1px 3px rgb(32 33 36 / 12%); }",
			wantValues: nil,
		},
		{
			name:       "ignore CSS pseudo-class ID selectors, comments, and url/href fragments",
			rel:        "styles.css",
			text:       ":is(#feed) { color: #174ea6; }\n.card:hover #bad { background: #ffffff; }\n/* TODO: fix #123 and #123456 */\n.icon { clip-path: url(#abc); mask: url(#facade); }",
			wantValues: nil,
		},
		{
			name:       "ignore SVG and HTML url/href 6-hex and 8-hex fragments plus prose/Go calls",
			rel:        "view.templ",
			text:       `<svg><rect fill="url(#a1b2c3)"/><use href="#deadbeef"/></svg>` + "\nNote: PR #123, issue #404, lab(x), color(y)\n",
			wantValues: nil,
		},
		{
			name:       "catch both adjacent short hex colors separated by space or comma",
			rel:        "styles.css",
			text:       "a { border-color: #fff #000; background: linear-gradient(#f00,#0f0); }",
			wantValues: []string{"#000", "#f00", "#0f0"},
		},
		{
			name:       "catch single-line nested CSS declaration before nested block",
			rel:        "styles.css",
			text:       ".card { color: #000; &:hover { color: #174ea6; } }",
			wantValues: []string{"#000"},
		},
		{
			name:       "catch multi-line CSS property values and ignore multi-line comments",
			rel:        "styles.css",
			text:       "/*\n  ignored #123456 and #000\n*/\na {\n  background: linear-gradient(\n    #000,\n    #333\n  );\n}\n",
			wantValues: []string{"#000", "#333"},
		},
		{
			name:       "catch single-line SVG style tag and attributes",
			rel:        "banner.svg",
			text:       `<svg><style>.a { fill: #000; }</style><rect fill="#333" stroke="rgb(255, 0, 0 )"/></svg>`,
			wantValues: []string{"#333", "rgb(255,0,0)", "#000"},
		},
		{
			name:       "catch off-palette 6-digit hex, 4-digit hex, percentage rgb, hwb, color, oklch, and filter brightness",
			rel:        "styles.css",
			text:       "a { color: #123456; border-color: #f008; fill: rgb(100%, 0%, 0%); outline-color: hwb(120 0% 0%); accent-color: color(display-p3 1 0 0); caret-color: oklch(0.6 0.2 250); filter: brightness(0.9); }",
			wantValues: []string{"#123456", "#f008", "rgb(100%, 0%, 0%)", "hwb()", "color()", "oklch()", "filter: brightness()"},
		},
		{
			name:       "catch off-palette rgb in HTML style attribute",
			rel:        "page.html",
			text:       `<div style="color: rgba(1, 2, 3, 0.5)"></div>`,
			wantValues: []string{"rgb(1,2,3)"},
		},
		{
			name:       "honor inline theme:ignore pragma while keeping CSS block state",
			rel:        "styles.css",
			text:       "a {\n  color: #123456; /* theme:ignore third-party brand */\n  filter: brightness(0.9); /* theme:ignore */\n  border-color: #000;\n}\n",
			wantValues: []string{"#000"},
		},
		{
			name:       "ignore PR numbers in Markdown",
			rel:        "README.md",
			text:       "Fixed in PR #123 and issue #404.\n",
			wantValues: nil,
		},
		{
			name:       "reject AARRGGBB hex disguised as RRGGBBAA",
			rel:        "styles.css",
			text:       "a { color: #ff174ea6; }",
			wantValues: []string{"#ff174ea6"},
		},
		{
			name:       "reject off-palette fish bare hex and ignore comment words",
			rel:        "themes/fish/fmind.theme",
			text:       "# embedded colors stay valid\nfish_color_normal 123456\n",
			wantValues: []string{"123456"},
		},
		{
			name:       "reject off-palette ripgrep RGB",
			rel:        "themes/ripgrep/fmind.ripgreprc",
			text:       "--colors=path:fg:1,2,3\n",
			wantValues: []string{"1,2,3"},
		},
	}
	for _, tc := range cases {
		got := theme.AuditText(tc.rel, tc.text, colors)
		var gotVals []string
		for _, f := range got {
			gotVals = append(gotVals, f.Value)
		}
		if !slices.Equal(gotVals, tc.wantValues) {
			t.Errorf("%s: AuditText(%q) values = %v, want %v (findings=%+v)", tc.name, tc.rel, gotVals, tc.wantValues, got)
		}
	}
}

func TestAuditDirectoryWalkSymlinksAndErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	outside := t.TempDir()

	okSVG := filepath.Join(dir, "ok.svg")
	badCSS := filepath.Join(dir, "bad.css")
	badXMLSVG := filepath.Join(dir, "broken.svg")
	binCSS := filepath.Join(dir, "binary.css")
	skippedCSS := filepath.Join(dir, "node_modules/ignored.css")
	outsideCSS := filepath.Join(outside, "external.css")

	if err := os.MkdirAll(filepath.Dir(skippedCSS), 0o750); err != nil {
		t.Fatal(err)
	}
	for p, data := range map[string][]byte{
		okSVG:      []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="#174EA6"/></svg>`),
		badCSS:     []byte("a { color: #123456; }\n"),
		badXMLSVG:  []byte(`<html></html>`),
		binCSS:     {0xff, 0xfe, 0x00},
		skippedCSS: []byte("a { color: #654321; }\n"),
		outsideCSS: []byte("a { color: #174ea6; }\n"),
	} {
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Directory walk must skip escaping, dangling, and intra-root symlinks without aborting or duplicating.
	for link, target := range map[string]string{
		filepath.Join(dir, "escape.css"):   outsideCSS,
		filepath.Join(dir, "dangling.css"): filepath.Join(dir, "missing.css"),
		filepath.Join(dir, "dup.css"):      badCSS,
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}

	rep, err := theme.Audit(dir, []string{"."}, theme.AuditOptions{})
	if err != nil {
		t.Fatalf("Audit dir with symlinks failed: %v", err)
	}
	// CheckedFiles: bad.css, binary.css, broken.svg, ok.svg (node_modules and all 3 symlinks skipped).
	if rep.CheckedFiles != 4 {
		t.Fatalf("CheckedFiles = %d, want 4 (findings=%+v)", rep.CheckedFiles, rep.Findings)
	}
	if len(rep.Findings) != 3 {
		t.Fatalf("Findings count = %d, want 3 (bad.css, binary.css, broken.svg): %+v", len(rep.Findings), rep.Findings)
	}

	// Relative traversal is rejected.
	if _, err := theme.Audit(dir, []string{"../escape.css"}, theme.AuditOptions{}); err == nil {
		t.Error("expected relative traversal rejection")
	}
	// Absolute path rejected when AllowAbsolute=false, allowed (even via cross-dir symlink!) when AllowAbsolute=true.
	if _, err := theme.Audit(dir, []string{okSVG}, theme.AuditOptions{}); err == nil {
		t.Error("expected absolute path rejection when AllowAbsolute=false")
	}
	absLink := filepath.Join(dir, "abs-link.css")
	if err := os.Symlink(outsideCSS, absLink); err != nil {
		t.Fatal(err)
	}
	repAbs, err := theme.Audit(dir, []string{absLink}, theme.AuditOptions{AllowAbsolute: true})
	if err != nil || repAbs.CheckedFiles != 1 || len(repAbs.Findings) != 0 {
		t.Fatalf("absolute symlink audit failed: rep=%+v err=%v", repAbs, err)
	}
}

func TestGenerateCleanAndRepoGuard(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	rep, err := theme.Generate(root, false)
	if err != nil {
		t.Fatalf("theme.Generate check failed: %v (rep=%+v)", err, rep)
	}

	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "go.mod"), []byte("module example.com/other\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "DESIGN.md"), []byte("---\n---\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := theme.FindRepoRoot(other); err == nil {
		t.Fatalf("FindRepoRoot(%s) unexpectedly matched %s", other, got)
	}
}
