package themeops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/aliasdata"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

const (
	yamlMaxDepth       = 64
	generatedCSSHeader = "/* Generated from DESIGN.md by theme-ops generate; do not edit directly. */\n"
)

type designFinding struct {
	Severity string
	Rule     string
	Message  string
}

type kvPair struct {
	key string
	val string
}

type typographyEntry struct {
	name          string
	fontFamily    string
	fontSize      string
	fontWeight    string
	lineHeight    string
	letterSpacing string
}

type componentEntry struct {
	name  string
	props []kvPair
}

type designSpec struct {
	version     string
	name        string
	description string
	colors      []kvPair
	colorMap    map[string]string
	typography  []typographyEntry
	typoMap     map[string]typographyEntry
	rounded     []kvPair
	roundedMap  map[string]string
	spacing     []kvPair
	spacingMap  map[string]string
	components  []componentEntry
}

var (
	designKeyRe     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	fontFamilyRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._-]*$`)
	cssLengthRe     = regexp.MustCompile(`^(?:0|[0-9]+(?:\.[0-9]+)?(?:px|rem|em))$`)
	cssWeightRe     = regexp.MustCompile(`^[1-9]00$`)
	cssLineHeightRe = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)
	cssTrackingRe   = regexp.MustCompile(`^-?[0-9]+(?:\.[0-9]+)?(?:em|rem|px)$`)

	requiredDesignSections = []string{
		"Overview",
		"Colors",
		"Typography",
		"Layout",
		"Elevation & Depth",
		"Shapes",
		"Components",
		"Do's and Don'ts",
	}
)

// RunDesign lints DESIGN.md frontmatter, tokens, contrast, and required sections.
func RunDesign(_ context.Context, root string, stderr io.Writer) error {
	repoRoot, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = repoRoot.Close() }()
	_, findings, err := loadAndLintDesign(repoRoot)
	if err != nil {
		return err
	}
	for _, f := range findings {
		if stderr != nil {
			_, _ = fmt.Fprintf(stderr, "DESIGN.md %s [%s]: %s\n", f.Severity, f.Rule, f.Message)
		}
	}
	if len(findings) > 0 {
		return errors.New("DESIGN.md lint findings")
	}
	return nil
}

func loadAndLintDesign(repoRoot *os.Root) (*designSpec, []designFinding, error) {
	raw, err := readRegularFileInRoot(repoRoot, "DESIGN.md")
	if err != nil {
		return nil, nil, err
	}
	doc, body, err := parseDesignMD(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("DESIGN.md: %w", err)
	}
	return doc, lintDesignSpec(doc, body), nil
}

func splitDesignFrontmatter(raw []byte) (fm, body string, err error) {
	text := string(raw)
	if !strings.HasPrefix(text, "---\n") {
		return "", "", errors.New("missing opening YAML frontmatter delimiter")
	}
	rest := text[len("---\n"):]
	if front, after, ok := strings.Cut(rest, "\n---\n"); ok {
		return front, after, nil
	}
	if front, ok := strings.CutSuffix(rest, "\n---"); ok {
		return front, "", nil
	}
	return "", "", errors.New("missing closing YAML frontmatter delimiter")
}

func loadSingleYAMLMapping(data []byte, label string) (*yaml.Node, error) {
	noAlias, err := aliasdata.New(aliasdata.WithDisable(true))
	if err != nil {
		return nil, err
	}
	loader, err := yaml.NewLoader(
		bytes.NewReader(data),
		yaml.WithUniqueKeys(),
		yaml.WithPlugin(loaderlimits.New(loaderlimits.DepthValue(yamlMaxDepth))),
		yaml.WithPlugin(noAlias),
	)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", label, err)
	}
	var doc yaml.Node
	if err := loader.Load(&doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", label, err)
	}
	var extra yaml.Node
	if err := loader.Load(&extra); err == nil {
		return nil, fmt.Errorf("%s must contain exactly one YAML document", label)
	} else if !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse %s: %w", label, err)
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s must be a YAML mapping", label)
	}
	return doc.Content[0], nil
}

func parseDesignMD(raw []byte) (*designSpec, string, error) {
	front, body, err := splitDesignFrontmatter(raw)
	if err != nil {
		return nil, "", err
	}
	m, err := loadSingleYAMLMapping([]byte(front), "frontmatter")
	if err != nil {
		return nil, "", err
	}
	doc := &designSpec{
		colorMap:   make(map[string]string),
		typoMap:    make(map[string]typographyEntry),
		roundedMap: make(map[string]string),
		spacingMap: make(map[string]string),
	}
	seen := make(map[string]bool)
	for i := 0; i < len(m.Content); i += 2 {
		keyNode, valNode := m.Content[i], m.Content[i+1]
		key, err := mappingKey(keyNode, "frontmatter")
		if err != nil {
			return nil, "", err
		}
		if seen[key] {
			return nil, "", fmt.Errorf("duplicate frontmatter key %q", key)
		}
		seen[key] = true
		if err := applyDesignSection(doc, key, valNode); err != nil {
			return nil, "", err
		}
	}
	return doc, body, nil
}

func applyDesignSection(doc *designSpec, key string, valNode *yaml.Node) error {
	switch key {
	case "version":
		v, err := scalarValue(valNode, "version")
		doc.version = v
		return err
	case "name":
		v, err := scalarValue(valNode, "name")
		doc.name = v
		return err
	case "description":
		v, err := scalarValue(valNode, "description")
		doc.description = v
		return err
	case "colors":
		pairs, m, err := parseScalarMap(valNode, "colors")
		doc.colors, doc.colorMap = pairs, m
		return err
	case "rounded":
		pairs, m, err := parseScalarMap(valNode, "rounded")
		doc.rounded, doc.roundedMap = pairs, m
		return err
	case "spacing":
		pairs, m, err := parseScalarMap(valNode, "spacing")
		doc.spacing, doc.spacingMap = pairs, m
		return err
	case "typography":
		entries, m, err := parseTypographyMap(valNode)
		doc.typography, doc.typoMap = entries, m
		return err
	case "components":
		entries, err := parseComponentsMap(valNode)
		doc.components = entries
		return err
	default:
		return fmt.Errorf("unknown frontmatter key %q", key)
	}
}

func mappingKey(node *yaml.Node, label string) (string, error) {
	if node == nil || node.Kind != yaml.ScalarNode || node.Tag != "!!str" || node.Value == "" {
		return "", fmt.Errorf("%q keys must be non-empty strings", label)
	}
	return node.Value, nil
}

func scalarValue(node *yaml.Node, label string) (string, error) {
	if node == nil || node.Kind != yaml.ScalarNode || node.Tag == "!!null" {
		return "", fmt.Errorf("%q must be a scalar value", label)
	}
	return node.Value, nil
}

func parseScalarMap(node *yaml.Node, label string) ([]kvPair, map[string]string, error) {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("%q must be a YAML mapping", label)
	}
	pairs := make([]kvPair, 0, len(node.Content)/2)
	m := make(map[string]string, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		k, err := mappingKey(node.Content[i], label)
		if err != nil {
			return nil, nil, err
		}
		if _, exists := m[k]; exists {
			return nil, nil, fmt.Errorf("duplicate key %q in %q", k, label)
		}
		v, err := scalarValue(node.Content[i+1], label+"."+k)
		if err != nil {
			return nil, nil, err
		}
		pairs = append(pairs, kvPair{key: k, val: v})
		m[k] = v
	}
	return pairs, m, nil
}

func parseTypographyMap(node *yaml.Node) ([]typographyEntry, map[string]typographyEntry, error) {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, nil, errors.New("typography must be a YAML mapping")
	}
	entries := make([]typographyEntry, 0, len(node.Content)/2)
	m := make(map[string]typographyEntry, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		name, err := mappingKey(node.Content[i], "typography")
		if err != nil {
			return nil, nil, err
		}
		if _, exists := m[name]; exists {
			return nil, nil, fmt.Errorf("duplicate key %q in typography", name)
		}
		_, propMap, err := parseScalarMap(node.Content[i+1], "typography."+name)
		if err != nil {
			return nil, nil, err
		}
		for k := range propMap {
			switch k {
			case "fontFamily", "fontSize", "fontWeight", "lineHeight", "letterSpacing":
			default:
				return nil, nil, fmt.Errorf("unknown key %q in typography.%q", k, name)
			}
		}
		entry := typographyEntry{
			name:          name,
			fontFamily:    propMap["fontFamily"],
			fontSize:      propMap["fontSize"],
			fontWeight:    propMap["fontWeight"],
			lineHeight:    propMap["lineHeight"],
			letterSpacing: propMap["letterSpacing"],
		}
		entries = append(entries, entry)
		m[name] = entry
	}
	return entries, m, nil
}

func parseComponentsMap(node *yaml.Node) ([]componentEntry, error) {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, errors.New("components must be a YAML mapping")
	}
	entries := make([]componentEntry, 0, len(node.Content)/2)
	seen := make(map[string]bool, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		name, err := mappingKey(node.Content[i], "components")
		if err != nil {
			return nil, err
		}
		if !designKeyRe.MatchString(name) {
			return nil, fmt.Errorf("component key %q must match %s", name, designKeyRe.String())
		}
		if seen[name] {
			return nil, fmt.Errorf("duplicate key %q in components", name)
		}
		seen[name] = true
		props, propMap, err := parseScalarMap(node.Content[i+1], "components."+name)
		if err != nil {
			return nil, err
		}
		for k := range propMap {
			switch k {
			case "backgroundColor", "textColor", "typography", "rounded", "padding", "width", "height", "size":
			default:
				return nil, fmt.Errorf("unknown key %q in components.%q", k, name)
			}
		}
		entries = append(entries, componentEntry{name: name, props: props})
	}
	return entries, nil
}

func lintDesignSpec(doc *designSpec, body string) []designFinding {
	findings := make([]designFinding, 0, len(doc.components))
	findings = append(findings, lintMetadata(doc)...)
	findings = append(findings, lintColors(doc)...)
	findings = append(findings, lintTypography(doc)...)
	findings = append(findings, lintScaleMap("rounded", doc.rounded)...)
	findings = append(findings, lintSpacing(doc)...)
	findings = append(findings, lintComponents(doc)...)
	findings = append(findings, lintSections(body)...)
	return findings
}

func lintMetadata(doc *designSpec) []designFinding {
	var out []designFinding
	for _, item := range []kvPair{
		{key: "version", val: doc.version},
		{key: "name", val: doc.name},
		{key: "description", val: doc.description},
	} {
		if strings.TrimSpace(item.val) == "" {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "metadata",
				Message:  fmt.Sprintf("missing or empty %q", item.key),
			})
		}
	}
	return out
}

func lintColors(doc *designSpec) []designFinding {
	var out []designFinding
	wantSet := make(map[string]bool, len(canonicalColorKeys))
	for _, k := range canonicalColorKeys {
		wantSet[k] = true
		if _, ok := doc.colorMap[k]; !ok {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "colors",
				Message:  fmt.Sprintf("missing canonical color %q", k),
			})
		}
	}
	seenHex := make(map[string]string, len(doc.colors))
	for _, p := range doc.colors {
		if !wantSet[p.key] {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "colors",
				Message:  fmt.Sprintf("unexpected color key %q", p.key),
			})
		}
		low := strings.ToLower(p.val)
		if !hex6Re.MatchString(low) {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "colors",
				Message:  fmt.Sprintf("color %q value %q is not #rrggbb hex", p.key, p.val),
			})
			continue
		}
		if prev, dup := seenHex[low]; dup {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "colors",
				Message:  fmt.Sprintf("duplicate color hex %s on %q and %q", low, prev, p.key),
			})
		} else {
			seenHex[low] = p.key
		}
	}
	return out
}

func lintTypography(doc *designSpec) []designFinding {
	if len(doc.typography) == 0 {
		return []designFinding{{Severity: "error", Rule: "typography", Message: "typography must not be empty"}}
	}
	var out []designFinding
	for _, e := range doc.typography {
		if !designKeyRe.MatchString(e.name) {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "typography",
				Message:  fmt.Sprintf("typography key %q must match %s", e.name, designKeyRe.String()),
			})
		}
		out = append(out, lintTypographyEntry(e)...)
	}
	return out
}

func lintTypographyEntry(e typographyEntry) []designFinding {
	checks := []struct {
		field string
		val   string
		re    *regexp.Regexp
	}{
		{field: "fontFamily", val: e.fontFamily, re: fontFamilyRe},
		{field: "fontSize", val: e.fontSize, re: cssLengthRe},
		{field: "fontWeight", val: e.fontWeight, re: cssWeightRe},
		{field: "lineHeight", val: e.lineHeight, re: cssLineHeightRe},
	}
	var out []designFinding
	for _, c := range checks {
		if !c.re.MatchString(c.val) {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "typography",
				Message:  fmt.Sprintf("typography.%q field %q value %q is invalid", e.name, c.field, c.val),
			})
		}
	}
	if e.letterSpacing != "" && !cssTrackingRe.MatchString(e.letterSpacing) {
		out = append(out, designFinding{
			Severity: "error",
			Rule:     "typography",
			Message:  fmt.Sprintf("typography.%q field %q value %q is invalid", e.name, "letterSpacing", e.letterSpacing),
		})
	}
	return out
}

func lintScaleMap(group string, pairs []kvPair) []designFinding {
	if len(pairs) == 0 {
		return []designFinding{{Severity: "error", Rule: group, Message: group + " must not be empty"}}
	}
	var out []designFinding
	for _, p := range pairs {
		if !designKeyRe.MatchString(p.key) {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     group,
				Message:  fmt.Sprintf("%s key %q must match %s", group, p.key, designKeyRe.String()),
			})
		}
		if !cssLengthRe.MatchString(p.val) {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     group,
				Message:  fmt.Sprintf("%s.%q value %q is not a valid CSS length", group, p.key, p.val),
			})
		}
	}
	return out
}

func lintSpacing(doc *designSpec) []designFinding {
	out := lintScaleMap("spacing", doc.spacing)
	if len(doc.spacing) > 0 && strings.TrimSpace(doc.spacingMap["unit"]) == "" {
		out = append(out, designFinding{
			Severity: "error",
			Rule:     "spacing",
			Message:  "spacing.unit is required",
		})
	}
	return out
}

func lintComponents(doc *designSpec) []designFinding {
	var out []designFinding
	for _, comp := range doc.components {
		propMap := make(map[string]string, len(comp.props))
		refInvalid := make(map[string]bool)
		for _, p := range comp.props {
			propMap[p.key] = p.val
			if strings.ContainsAny(p.val, "{}") {
				if err := resolveTokenRef(doc, p.val); err != nil {
					refInvalid[p.key] = true
					out = append(out, designFinding{
						Severity: "error",
						Rule:     "token-ref",
						Message:  fmt.Sprintf("component %q property %q: %v", comp.name, p.key, err),
					})
				}
			}
		}
		if fgRef, hasFG := propMap["textColor"]; hasFG {
			bgRef, hasBG := propMap["backgroundColor"]
			if !hasBG {
				bgRef = "{colors.canvas}"
			}
			out = append(out, lintComponentColorProps(doc, comp.name, fgRef, bgRef, refInvalid)...)
		} else if bgRef, hasBG := propMap["backgroundColor"]; hasBG && !refInvalid["backgroundColor"] {
			if _, err := resolveColorToken(doc, bgRef); err != nil {
				out = append(out, designFinding{
					Severity: "error",
					Rule:     "token-ref",
					Message:  fmt.Sprintf("component %q property %q: %v", comp.name, "backgroundColor", err),
				})
			}
		}
	}
	return out
}

func lintComponentColorProps(doc *designSpec, name, fgRef, bgRef string, refInvalid map[string]bool) []designFinding {
	var out []designFinding
	fgHex, fgErr := resolveColorToken(doc, fgRef)
	if fgErr != nil && !refInvalid["textColor"] {
		out = append(out, designFinding{
			Severity: "error",
			Rule:     "token-ref",
			Message:  fmt.Sprintf("component %q property %q: %v", name, "textColor", fgErr),
		})
	}
	bgHex, bgErr := resolveColorToken(doc, bgRef)
	if bgErr != nil && !refInvalid["backgroundColor"] {
		out = append(out, designFinding{
			Severity: "error",
			Rule:     "token-ref",
			Message:  fmt.Sprintf("component %q property %q: %v", name, "backgroundColor", bgErr),
		})
	}
	if fgErr != nil || bgErr != nil {
		return out
	}
	if ratio := wcagContrast(fgHex, bgHex); ratio < 4.5 {
		out = append(out, designFinding{
			Severity: "error",
			Rule:     "contrast",
			Message:  fmt.Sprintf("component %q contrast(%s, %s) = %.2f, want >= 4.5", name, fgHex, bgHex, ratio),
		})
	}
	return out
}

func resolveTokenRef(doc *designSpec, ref string) error {
	inner, ok := strings.CutPrefix(ref, "{")
	if !ok {
		return fmt.Errorf("malformed token reference %q", ref)
	}
	inner, ok = strings.CutSuffix(inner, "}")
	if !ok {
		return fmt.Errorf("malformed token reference %q", ref)
	}
	group, key, ok := strings.Cut(inner, ".")
	if !ok || group == "" || key == "" || strings.ContainsAny(key, ".{}") {
		return fmt.Errorf("malformed token reference %q", ref)
	}
	switch group {
	case "colors":
		_, ok = doc.colorMap[key]
	case "typography":
		_, ok = doc.typoMap[key]
	case "rounded":
		_, ok = doc.roundedMap[key]
	case "spacing":
		_, ok = doc.spacingMap[key]
	default:
		return fmt.Errorf("unknown token group %q in %q", group, ref)
	}
	if !ok {
		return fmt.Errorf("unresolved token reference %q", ref)
	}
	return nil
}

func resolveColorToken(doc *designSpec, ref string) (string, error) {
	inner, ok := strings.CutPrefix(ref, "{colors.")
	if !ok {
		return "", fmt.Errorf("expected {colors.<name>}, got %q", ref)
	}
	key, ok := strings.CutSuffix(inner, "}")
	if !ok {
		return "", fmt.Errorf("malformed color reference %q", ref)
	}
	raw, ok := doc.colorMap[key]
	if !ok {
		return "", fmt.Errorf("unknown color %q", key)
	}
	low := strings.ToLower(raw)
	if !hex6Re.MatchString(low) {
		return "", fmt.Errorf("invalid hex color %q", raw)
	}
	return low, nil
}

func lintSections(body string) []designFinding {
	headings := make([]string, 0, len(requiredDesignSections))
	for line := range strings.SplitSeq(body, "\n") {
		if title, ok := strings.CutPrefix(line, "## "); ok {
			headings = append(headings, strings.TrimSpace(title))
		}
	}
	var out []designFinding
	for _, want := range requiredDesignSections {
		if !slices.Contains(headings, want) {
			out = append(out, designFinding{
				Severity: "error",
				Rule:     "sections",
				Message:  fmt.Sprintf("missing required section %q", "## "+want),
			})
		}
	}
	return out
}

func designFontFamilies(doc *designSpec) (sans, mono string) {
	for _, e := range doc.typography {
		if strings.HasPrefix(e.name, "code-") {
			if mono == "" {
				mono = e.fontFamily
			}
			continue
		}
		if sans == "" {
			sans = e.fontFamily
		}
	}
	return sans, mono
}

func renderCSSVars(doc *designSpec) string {
	var b strings.Builder
	b.WriteString(generatedCSSHeader)
	b.WriteString(":root {\n")
	for _, p := range doc.colors {
		fmt.Fprintf(&b, "  --fmind-color-%s: %s;\n", p.key, strings.ToLower(p.val))
	}
	sans, mono := designFontFamilies(doc)
	if sans != "" {
		fmt.Fprintf(&b, "  --fmind-font-sans: %q, system-ui, sans-serif;\n", sans)
	}
	if mono != "" {
		fmt.Fprintf(&b, "  --fmind-font-mono: %q, ui-monospace, monospace;\n", mono)
	}
	for _, e := range doc.typography {
		fmt.Fprintf(&b, "  --fmind-text-%s: %s;\n", e.name, e.fontSize)
		fmt.Fprintf(&b, "  --fmind-leading-%s: %s;\n", e.name, e.lineHeight)
		if strings.TrimSpace(e.letterSpacing) != "" {
			fmt.Fprintf(&b, "  --fmind-tracking-%s: %s;\n", e.name, e.letterSpacing)
		}
		fmt.Fprintf(&b, "  --fmind-font-weight-%s: %s;\n", e.name, e.fontWeight)
	}
	for _, p := range doc.spacing {
		fmt.Fprintf(&b, "  --fmind-spacing-%s: %s;\n", p.key, p.val)
	}
	for _, p := range doc.rounded {
		fmt.Fprintf(&b, "  --fmind-rounded-%s: %s;\n", p.key, p.val)
	}
	b.WriteString("}\n")
	return b.String()
}

func renderTailwindCSS(doc *designSpec) string {
	var b strings.Builder
	b.WriteString(generatedCSSHeader)
	b.WriteString("@theme {\n")
	for _, p := range doc.colors {
		fmt.Fprintf(&b, "  --color-%s: %s;\n", p.key, strings.ToLower(p.val))
	}
	sans, mono := designFontFamilies(doc)
	if sans != "" {
		fmt.Fprintf(&b, "  --font-sans: %q, system-ui, sans-serif;\n", sans)
	}
	if mono != "" {
		fmt.Fprintf(&b, "  --font-mono: %q, ui-monospace, monospace;\n", mono)
	}
	for _, e := range doc.typography {
		fmt.Fprintf(&b, "  --text-%s: %s;\n", e.name, e.fontSize)
		fmt.Fprintf(&b, "  --text-%s--line-height: %s;\n", e.name, e.lineHeight)
		if strings.TrimSpace(e.letterSpacing) != "" {
			fmt.Fprintf(&b, "  --text-%s--letter-spacing: %s;\n", e.name, e.letterSpacing)
		}
		fmt.Fprintf(&b, "  --text-%s--font-weight: %s;\n", e.name, e.fontWeight)
	}
	for _, p := range doc.rounded {
		fmt.Fprintf(&b, "  --radius-%s: %s;\n", p.key, p.val)
	}
	if unit := doc.spacingMap["unit"]; unit != "" {
		fmt.Fprintf(&b, "  --spacing: %s;\n", unit)
	}
	for _, p := range doc.spacing {
		if strings.HasSuffix(p.key, "-width") {
			fmt.Fprintf(&b, "  --container-%s: %s;\n", p.key, p.val)
		}
	}
	b.WriteString("}\n")
	return b.String()
}

func wcagContrast(a, b string) float64 {
	lum := func(hexStr string) float64 {
		weights := [3]float64{0.2126, 0.7152, 0.0722}
		var total float64
		for i, w := range weights {
			v, _ := strconv.ParseUint(hexStr[1+i*2:3+i*2], 16, 8)
			c := float64(v) / 255.0
			lin := c / 12.92
			if c > 0.04045 {
				lin = math.Pow((c+0.055)/1.055, 2.4)
			}
			total += lin * w
		}
		return total
	}
	l1, l2 := lum(a), lum(b)
	if l1 > l2 {
		l1, l2 = l2, l1
	}
	return (l2 + 0.05) / (l1 + 0.05)
}
