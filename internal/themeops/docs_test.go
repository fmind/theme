package themeops

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
)

var (
	sha40Re         = regexp.MustCompile(`^[0-9a-f]{40}$`)
	themeLinkRe     = regexp.MustCompile(`\[([^\]]+)\]\(themes/[^)]+\)`)
	themePortRe     = regexp.MustCompile(`\[[^\]]+\]\(themes/([^/]+)/\)`)
	categoryLineRe  = regexp.MustCompile(`^- \*\*([^*]+)\*\*: `)
	designMDVerRe   = regexp.MustCompile(`@google/design\.md@([\w.-]+)`)
	formatCitedRe   = regexp.MustCompile(`(?m)^Format: .*\]\(https://[^)\s]+\)`)
	filesLineRe     = regexp.MustCompile(`(?m)^Files: (.*)$`)
	markdownLinkRe  = regexp.MustCompile(`\]\(([^)]+)\)`)
	headingBoundsRe = regexp.MustCompile(`\n#{2,3} `)
)

func gitFiles(t *testing.T, root string, pathspecs ...string) []string {
	t.Helper()
	args := append([]string{"ls-files", "--cached", "--others", "--exclude-standard", "-z", "--"}, pathspecs...)
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	seen := make(map[string]struct{})
	var res []string
	for raw := range strings.SplitSeq(string(out), "\x00") {
		if raw == "" {
			continue
		}
		if _, ok := seen[raw]; ok {
			continue
		}
		seen[raw] = struct{}{}
		if isRegularFile(filepath.Join(root, filepath.FromSlash(raw))) {
			res = append(res, raw)
		}
	}
	slices.Sort(res)
	return res
}

func loadCanonicalColors(t *testing.T, root string) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(string(raw), "---\n", 3)
	if len(parts) < 3 {
		t.Fatal("DESIGN.md missing YAML frontmatter")
	}
	var fm struct {
		Colors map[string]string `yaml:"colors"`
	}
	if err := yaml.Unmarshal([]byte(parts[1]), &fm); err != nil {
		t.Fatalf("parse DESIGN.md frontmatter: %v", err)
	}
	colors := make(map[string]bool, len(fm.Colors))
	for _, hexVal := range fm.Colors {
		colors[strings.ToLower(hexVal)] = true
	}
	return colors
}

func themeAppDirs(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "themes"))
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !strings.HasPrefix(e.Name(), "__") {
			dirs = append(dirs, e.Name())
		}
	}
	slices.Sort(dirs)
	return dirs
}

func workflowPins(relPath string, wf map[string]any) (map[string]bool, []string, error) {
	shas := make(map[string]bool)
	var versions []string
	jobs, ok := wf["jobs"].(map[string]any)
	if !ok {
		return shas, versions, nil
	}
	inspect := func(uses string, withAny any) error {
		if !strings.HasPrefix(uses, "jdx/mise-action") {
			return nil
		}
		_, ref, found := strings.Cut(uses, "@")
		if !found || !sha40Re.MatchString(ref) {
			return fmt.Errorf("%s: jdx/mise-action ref must be pinned to a 40-char SHA, got %q", relPath, uses)
		}
		shas[ref] = true
		withMap, ok := withAny.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: jdx/mise-action missing required with.min_version", relPath)
		}
		if _, hasVersion := withMap["version"]; hasVersion {
			return fmt.Errorf("%s: jdx/mise-action must not pin exact version", relPath)
		}
		rawMin, hasMin := withMap["min_version"]
		if !hasMin || rawMin == nil || strings.TrimSpace(fmt.Sprint(rawMin)) == "" {
			return fmt.Errorf("%s: jdx/mise-action missing required with.min_version", relPath)
		}
		versions = append(versions, strings.TrimSpace(fmt.Sprint(rawMin)))
		return nil
	}
	for _, jobAny := range jobs {
		job, ok := jobAny.(map[string]any)
		if !ok {
			continue
		}
		if uses, ok := job["uses"].(string); ok {
			if err := inspect(uses, job["with"]); err != nil {
				return nil, nil, err
			}
		}
		steps, ok := job["steps"].([]any)
		if !ok {
			continue
		}
		for _, stepAny := range steps {
			step, ok := stepAny.(map[string]any)
			if !ok {
				continue
			}
			if uses, ok := step["uses"].(string); ok {
				if err := inspect(uses, step["with"]); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	return shas, versions, nil
}

func parseXMLRoot(data []byte) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var rootName string
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if rootName == "" {
			if start, ok := tok.(xml.StartElement); ok {
				rootName = start.Name.Local
			}
		}
	}
	if rootName == "" {
		return "", errors.New("missing XML root element")
	}
	return rootName, nil
}

func validateSVGXMLAndPalette(t *testing.T, path string, colors map[string]bool) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	rootName, err := parseXMLRoot(data)
	if err != nil {
		t.Fatalf("parse XML %s: %v", path, err)
	}
	if rootName != "svg" {
		t.Fatalf("%s root element = %q, want svg", path, rootName)
	}
	text := string(data)
	for _, val := range findHexColors(text) {
		low := strings.ToLower(val)
		if !colors["#"+low[:6]] && !colors["#"+low[len(low)-6:]] {
			t.Errorf("%s contains off-palette color #%s", path, val)
		}
	}
	return strings.ToLower(text)
}

func TestRootMarkdownFiles(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, rel := range gitFiles(t, root, "*.md") {
		if filepath.Dir(filepath.FromSlash(rel)) == "." {
			got = append(got, rel)
		}
	}
	want := []string{"AGENTS.md", "DESIGN.md", "README.md"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("root markdown files mismatch (-want +got):\n%s", diff)
	}
}

func TestToolPinsStayInSync(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	var miseCfg struct {
		MinVersion string `toml:"min_version"`
	}
	rawMise, err := os.ReadFile(filepath.Join(root, "mise.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := toml.Unmarshal(rawMise, &miseCfg); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(root, ".github/workflows"))
	if err != nil {
		t.Fatal(err)
	}
	var workflows []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".yml") || strings.HasSuffix(e.Name(), ".yaml") {
			workflows = append(workflows, ".github/workflows/"+e.Name())
		}
	}
	if len(workflows) == 0 {
		t.Fatal("expected at least one GitHub Actions workflow")
	}
	allSHAs := make(map[string]bool)
	for _, rel := range workflows {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		var wf map[string]any
		if err := yaml.Unmarshal(raw, &wf); err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		shas, versions, err := workflowPins(rel, wf)
		if err != nil {
			t.Fatal(err)
		}
		if len(shas) == 0 {
			t.Fatalf("%s must pin at least one jdx/mise-action ref", rel)
		}
		if len(versions) == 0 {
			t.Fatalf("%s must declare min_version for every jdx/mise-action ref", rel)
		}
		for _, v := range versions {
			if v != miseCfg.MinVersion {
				t.Errorf("%s min_version = %q, want %q", rel, v, miseCfg.MinVersion)
			}
		}
		for sha := range shas {
			allSHAs[sha] = true
		}
	}
	if len(allSHAs) != 1 {
		t.Fatalf("workflows must pin jdx/mise-action refs to one SHA, got %v", allSHAs)
	}
	envRaw, err := os.ReadFile(filepath.Join(root, ".agents/environment.json"))
	if err != nil {
		t.Fatal(err)
	}
	envText := string(envRaw)
	wantURL := "/releases/download/v" + miseCfg.MinVersion + "/install.sh"
	wantVer := "MISE_VERSION=v" + miseCfg.MinVersion
	if !strings.Contains(envText, wantURL) || !strings.Contains(envText, wantVer) {
		t.Errorf(".agents/environment.json must pin %s and %s", wantURL, wantVer)
	}
}

func TestWorkflowPinsRejectDrift(t *testing.T) {
	t.Parallel()
	const sha = "409a78585f16b1cb5a75497118d8054c35839b01"
	wfOK := map[string]any{
		"jobs": map[string]any{
			"ci": map[string]any{
				"steps": []any{
					map[string]any{
						"uses": "jdx/mise-action@" + sha,
						"with": map[string]any{"min_version": "2026.12.12"},
					},
				},
			},
		},
	}
	shas, versions, err := workflowPins("ci.yml", wfOK)
	if err != nil || !shas[sha] || !slices.Equal(versions, []string{"2026.12.12"}) {
		t.Fatalf("wfOK = (%v, %v, %v), want SHA and min_version", shas, versions, err)
	}

	cases := []struct {
		name string
		step map[string]any
	}{
		{name: "tag ref", step: map[string]any{"uses": "jdx/mise-action@v5.6.2"}},
		{name: "exact version pin", step: map[string]any{"uses": "jdx/mise-action@" + sha, "with": map[string]any{"version": "2026.12.12", "min_version": "2026.12.12"}}},
		{name: "missing with block", step: map[string]any{"uses": "jdx/mise-action@" + sha}},
		{name: "missing min_version", step: map[string]any{"uses": "jdx/mise-action@" + sha, "with": map[string]any{"cache": true}}},
	}
	for _, tc := range cases {
		wf := map[string]any{"jobs": map[string]any{"ci": map[string]any{"steps": []any{tc.step}}}}
		if _, _, err := workflowPins("ci.yml", wf); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}

func TestAllThemesAndPaletteDocumented(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	colors := loadCanonicalColors(t, root)
	raw, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(raw)

	_, afterThemes, ok := strings.Cut(readme, "\n### Themes\n")
	if !ok {
		t.Fatal("README.md missing '### Themes' section")
	}
	catalog := afterThemes
	if loc := headingBoundsRe.FindStringIndex(afterThemes); loc != nil {
		catalog = afterThemes[:loc[0]]
	}
	var ports []string
	for line := range strings.SplitSeq(catalog, "\n") {
		m := categoryLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		var names []string
		for _, nm := range themeLinkRe.FindAllStringSubmatch(line, -1) {
			names = append(names, nm[1])
		}
		sortedNames := slices.Clone(names)
		slices.SortFunc(sortedNames, func(a, b string) int {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		})
		if diff := cmp.Diff(sortedNames, names); diff != "" {
			t.Errorf("category %q not sorted alphabetically (-want +got):\n%s", m[1], diff)
		}
		for _, pm := range themePortRe.FindAllStringSubmatch(line, -1) {
			ports = append(ports, pm[1])
		}
	}
	slices.Sort(ports)
	apps := themeAppDirs(t, root)
	if diff := cmp.Diff(apps, ports); diff != "" {
		t.Fatalf("README theme ports mismatch (-want +got):\n%s", diff)
	}
	for _, app := range apps {
		if !isRegularFile(filepath.Join(root, "themes", app, "README.md")) {
			t.Errorf("themes/%s/README.md missing", app)
		}
	}

	_, afterPalette, ok := strings.Cut(readme, "\n### Palette\n")
	if !ok {
		t.Fatal("README.md missing '### Palette' section")
	}
	paletteSection := afterPalette
	if loc := headingBoundsRe.FindStringIndex(afterPalette); loc != nil {
		paletteSection = afterPalette[:loc[0]]
	}
	lowPalette := strings.ToLower(paletteSection)
	for color := range colors {
		if !strings.Contains(lowPalette, color) {
			t.Errorf("README.md ### Palette missing canonical color %s", color)
		}
	}
	for _, val := range findHexColors(paletteSection) {
		low := strings.ToLower(val)
		if !colors["#"+low[:6]] && !colors["#"+low[len(low)-6:]] {
			t.Errorf("README.md ### Palette contains off-palette color #%s", val)
		}
	}
}

func TestDesignMDCommandsUsePinnedVersion(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	rawMise, err := os.ReadFile(filepath.Join(root, "mise.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var miseCfg struct {
		Tools map[string]any `toml:"tools"`
	}
	if err := toml.Unmarshal(rawMise, &miseCfg); err != nil {
		t.Fatal(err)
	}
	pin, ok := miseCfg.Tools["npm:@google/design.md"].(string)
	if !ok || pin == "" {
		t.Fatal("mise.toml missing npm:@google/design.md pin")
	}
	found := make(map[string]bool)
	for _, rel := range gitFiles(t, root, "*.md") {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range designMDVerRe.FindAllStringSubmatch(string(raw), -1) {
			found[m[1]] = true
		}
	}
	if len(found) != 1 || !found[pin] {
		t.Fatalf("@google/design.md versions = %v, want {%s}", found, pin)
	}
}

func TestThemeReadmesShareOneLayout(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	shipped := make(map[string][]string)
	for _, rel := range gitFiles(t, root, "themes") {
		parts := strings.SplitN(rel, "/", 3)
		if len(parts) < 3 || parts[2] == "README.md" {
			continue
		}
		shipped[parts[1]] = append(shipped[parts[1]], parts[2])
	}
	for _, app := range themeAppDirs(t, root) {
		raw, err := os.ReadFile(filepath.Join(root, "themes", app, "README.md"))
		if err != nil {
			t.Fatalf("read themes/%s/README.md: %v", app, err)
		}
		text := string(raw)
		if !strings.HasPrefix(text, "# Fmind for ") {
			t.Errorf("themes/%s/README.md must start with '# Fmind for '", app)
		}
		if !formatCitedRe.MatchString(text) {
			t.Errorf("themes/%s/README.md missing Format: https:// citation", app)
		}
		if !strings.Contains(text, "\n## Installation\n") {
			t.Errorf("themes/%s/README.md missing '## Installation' section", app)
		}
		m := filesLineRe.FindStringSubmatch(text)
		if m == nil {
			t.Errorf("themes/%s/README.md missing 'Files:' line", app)
			continue
		}
		var linked []string
		for _, lm := range markdownLinkRe.FindAllStringSubmatch(m[1], -1) {
			linked = append(linked, lm[1])
		}
		slices.Sort(linked)
		want := shipped[app]
		slices.Sort(want)
		if diff := cmp.Diff(want, linked); diff != "" {
			t.Errorf("themes/%s/README.md Files: mismatch (-want +got):\n%s", app, diff)
		}
	}
}

func TestBannerAndPaletteSVGs(t *testing.T) {
	t.Parallel()
	root, err := FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	colors := loadCanonicalColors(t, root)
	_ = validateSVGXMLAndPalette(t, filepath.Join(root, "docs/assets/banner.svg"), colors)
	paletteSVG := validateSVGXMLAndPalette(t, filepath.Join(root, "screenshots/palette.svg"), colors)
	for color := range colors {
		if !strings.Contains(paletteSVG, color) {
			t.Errorf("screenshots/palette.svg missing canonical color %s", color)
		}
	}
}
