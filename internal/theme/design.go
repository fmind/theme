package theme

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	rootassets "github.com/fmind/theme/v17"
	"github.com/fmind/theme/v17/palette"
)

const (
	generatedCSSHeader = "/* Generated from DESIGN.md by theme generate; do not edit directly. */\n"
	// DefaultCSSPrefix is the default custom-property prefix for ExportCSS.
	DefaultCSSPrefix = "fmind-"
)

// KVPair preserves key order for a scalar token map.
type KVPair struct {
	Key string
	Val string
}

// TypographyEntry describes one named typography scale from DESIGN.md.
type TypographyEntry struct {
	Name          string `json:"-"`
	FontFamily    string `json:"fontFamily"`
	FontSize      string `json:"fontSize"`
	FontWeight    string `json:"fontWeight"`
	LineHeight    string `json:"lineHeight"`
	LetterSpacing string `json:"letterSpacing,omitempty"`
}

// MotionEntry describes one named motion timing token from DESIGN.md.
type MotionEntry struct {
	Name           string `json:"-"`
	Duration       string `json:"duration"`
	Delay          string `json:"delay,omitempty"`
	TimingFunction string `json:"timingFunction"`
}

// ComponentEntry describes one named component token group from DESIGN.md.
type ComponentEntry struct {
	Name  string
	Props map[string]string
}

// Spec holds the parsed DESIGN.md metadata and token groups.
type Spec struct {
	Version     string
	Name        string
	Description string
	Colors      []KVPair
	ColorMap    map[string]string
	Typography  []TypographyEntry
	TypoMap     map[string]TypographyEntry
	Rounded     []KVPair
	RoundedMap  map[string]string
	Spacing     []KVPair
	SpacingMap  map[string]string
	Shadows     []KVPair
	ShadowMap   map[string]string
	Motion      []MotionEntry
	MotionMap   map[string]MotionEntry
	Components  []ComponentEntry
}

var (
	hex6Re         = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	durationMsRe   = regexp.MustCompile(`^\d+(?:\.\d+)?ms$`)
	cssDimensionRe = regexp.MustCompile(`^-?\d+(?:\.\d+)?(?:px|rem|em|%)$`)
	cssPrefixRe    = regexp.MustCompile(`^[a-z0-9-]*$`)
	fontWeightRe   = regexp.MustCompile(`^[1-9]00$`)
	lineHeightRe   = regexp.MustCompile(`^\d+(?:\.\d+)?(?:px|rem|em|%)?$`)

	requiredDesignSections = []string{
		"Overview",
		"Colors",
		"Typography",
		"Layout",
		"Elevation & Depth",
		"Shapes",
		"Motion & Micro-interaction",
		"Voice & Content Strategy",
		"Components",
		"Do's and Don'ts",
	}

	allowedTypographyKeys = map[string]bool{
		"fontFamily":    true,
		"fontSize":      true,
		"fontWeight":    true,
		"lineHeight":    true,
		"letterSpacing": true,
	}

	allowedMotionKeys = map[string]bool{
		"duration":       true,
		"delay":          true,
		"timingFunction": true,
	}

	allowedComponentKeys = map[string]bool{
		"backgroundColor": true,
		"textColor":       true,
		"typography":      true,
		"rounded":         true,
		"padding":         true,
		"size":            true,
		"height":          true,
		"width":           true,
	}
)

// LoadEmbeddedDesign parses and lints the embedded DESIGN.md document.
func LoadEmbeddedDesign() (*Spec, error) {
	raw, err := rootassets.Assets.ReadFile("DESIGN.md")
	if err != nil {
		return nil, err
	}
	doc, headings, err := ParseDesign(raw)
	if err != nil {
		return nil, err
	}
	if findings := LintDesign(doc, headings); len(findings) > 0 {
		return nil, fmt.Errorf("embedded DESIGN.md invalid: %s", strings.Join(findings, "; "))
	}
	return doc, nil
}

// LoadDesignFromRoot reads, parses, and lints DESIGN.md inside repoRoot.
func LoadDesignFromRoot(repoRoot *os.Root) (*Spec, []string, error) {
	raw, err := repoRoot.ReadFile("DESIGN.md")
	if err != nil {
		return nil, nil, err
	}
	doc, headings, err := ParseDesign(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("DESIGN.md: %w", err)
	}
	return doc, LintDesign(doc, headings), nil
}

// ParseDesign parses DESIGN.md YAML frontmatter, interleaved YAML blocks, and H2 section headings.
func ParseDesign(raw []byte) (*Spec, []string, error) {
	normalized := strings.ReplaceAll(string(raw), "\r\n", "\n")
	front, body, err := splitDesignFrontmatter(normalized)
	if err != nil {
		return nil, nil, err
	}
	blocks, headings, err := scanDesignBody(body)
	if err != nil {
		return nil, nil, err
	}
	doc := &Spec{
		ColorMap:   make(map[string]string),
		TypoMap:    make(map[string]TypographyEntry),
		RoundedMap: make(map[string]string),
		SpacingMap: make(map[string]string),
		ShadowMap:  make(map[string]string),
		MotionMap:  make(map[string]MotionEntry),
	}
	seenTop := make(map[string]bool)
	if err := parseDesignYAMLBlock(doc, seenTop, front); err != nil {
		return nil, nil, err
	}
	for _, blk := range blocks {
		if err := parseDesignYAMLBlock(doc, seenTop, blk); err != nil {
			return nil, nil, err
		}
	}
	return doc, headings, nil
}

func splitDesignFrontmatter(text string) (front, body string, err error) {
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return "", "", errors.New("missing opening YAML frontmatter delimiter")
	}
	if front, body, ok = strings.Cut(rest, "\n---\n"); ok {
		return front, body, nil
	}
	if front, ok = strings.CutSuffix(rest, "\n---"); ok {
		return front, "", nil
	}
	return "", "", errors.New("missing closing YAML frontmatter delimiter")
}

func rejectAliases(node *yaml.Node) error {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.AliasNode {
		return errors.New("YAML aliases are not allowed")
	}
	for _, child := range node.Content {
		if err := rejectAliases(child); err != nil {
			return err
		}
	}
	return nil
}

func parseScalarMap(node *yaml.Node, label string) ([]KVPair, map[string]string, error) {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("%s must be a YAML mapping", label)
	}
	pairs := make([]KVPair, 0, len(node.Content)/2)
	m := make(map[string]string, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		k, v := node.Content[i], node.Content[i+1]
		if k.Kind != yaml.ScalarNode || v.Kind != yaml.ScalarNode || k.Value == "" {
			return nil, nil, fmt.Errorf("%s entries must be scalar key/value pairs", label)
		}
		if _, exists := m[k.Value]; exists {
			return nil, nil, fmt.Errorf("duplicate key %q in %s", k.Value, label)
		}
		pairs = append(pairs, KVPair{Key: k.Value, Val: v.Value})
		m[k.Value] = v.Value
	}
	return pairs, m, nil
}

func scanDesignBody(body string) (blocks, headings []string, err error) {
	var cur []string
	inFence := false
	inYAML := false
	fenceChar := byte(0)
	fenceLen := 0

	for line := range strings.SplitSeq(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if ch, n := leadingFence(trimmed); n >= 3 {
				inFence = true
				fenceChar = ch
				fenceLen = n
				inYAML = strings.TrimSpace(trimmed[n:]) == "yaml"
				if inYAML {
					cur = cur[:0]
				}
				continue
			}
			if title, ok := strings.CutPrefix(line, "## "); ok {
				headings = append(headings, strings.TrimSpace(title))
			}
			continue
		}
		if ch, n := leadingFence(trimmed); ch == fenceChar && n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
			if inYAML {
				blocks = append(blocks, strings.Join(cur, "\n"))
			}
			inFence = false
			inYAML = false
			continue
		}
		if inYAML {
			cur = append(cur, line)
		}
	}
	if inFence {
		return nil, nil, errors.New("unclosed fenced code block")
	}
	return blocks, headings, nil
}

func leadingFence(trimmed string) (byte, int) {
	if trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0
	}
	ch := trimmed[0]
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	return ch, n
}

func parseDesignYAMLBlock(doc *Spec, seenTop map[string]bool, raw string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	loader, err := yaml.NewLoader(bytes.NewReader([]byte(raw)), yaml.WithUniqueKeys())
	if err != nil {
		return err
	}
	var rootDoc yaml.Node
	if err := loader.Load(&rootDoc); err != nil {
		return err
	}
	if err := rejectAliases(&rootDoc); err != nil {
		return err
	}
	if len(rootDoc.Content) != 1 || rootDoc.Content[0].Kind != yaml.MappingNode {
		return errors.New("YAML block must be a mapping")
	}
	m := rootDoc.Content[0]
	for i := 0; i < len(m.Content); i += 2 {
		key, val := m.Content[i].Value, m.Content[i+1]
		if seenTop[key] {
			return fmt.Errorf("duplicate top-level key %q across YAML blocks", key)
		}
		seenTop[key] = true
		switch key {
		case "version":
			doc.Version = val.Value
		case "name":
			doc.Name = val.Value
		case "description":
			doc.Description = val.Value
		case "colors":
			doc.Colors, doc.ColorMap, err = parseScalarMap(val, "colors")
		case "rounded":
			doc.Rounded, doc.RoundedMap, err = parseScalarMap(val, "rounded")
		case "spacing":
			doc.Spacing, doc.SpacingMap, err = parseScalarMap(val, "spacing")
		case "shadows":
			doc.Shadows, doc.ShadowMap, err = parseScalarMap(val, "shadows")
		case "typography":
			err = parseTypographySection(doc, val)
		case "motion":
			err = parseMotionSection(doc, val)
		case "components":
			err = parseComponentsSection(doc, val)
		default:
			err = fmt.Errorf("unknown top-level key %q", key)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func checkAllowedKeys(pairs []KVPair, allowed map[string]bool, label string) error {
	for _, p := range pairs {
		if !allowed[p.Key] {
			return fmt.Errorf("unknown key %q in %s", p.Key, label)
		}
	}
	return nil
}

func parseMotionSection(doc *Spec, node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return errors.New("motion must be a YAML mapping")
	}
	for i := 0; i < len(node.Content); i += 2 {
		name := node.Content[i].Value
		pairs, props, err := parseScalarMap(node.Content[i+1], "motion."+name)
		if err != nil {
			return err
		}
		if err := checkAllowedKeys(pairs, allowedMotionKeys, "motion."+name); err != nil {
			return err
		}
		entry := MotionEntry{
			Name:           name,
			Duration:       props["duration"],
			Delay:          props["delay"],
			TimingFunction: props["timingFunction"],
		}
		doc.Motion = append(doc.Motion, entry)
		doc.MotionMap[name] = entry
	}
	return nil
}

func parseTypographySection(doc *Spec, node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return errors.New("typography must be a YAML mapping")
	}
	for i := 0; i < len(node.Content); i += 2 {
		name := node.Content[i].Value
		pairs, props, err := parseScalarMap(node.Content[i+1], "typography."+name)
		if err != nil {
			return err
		}
		if err := checkAllowedKeys(pairs, allowedTypographyKeys, "typography."+name); err != nil {
			return err
		}
		entry := TypographyEntry{
			Name:          name,
			FontFamily:    props["fontFamily"],
			FontSize:      props["fontSize"],
			FontWeight:    props["fontWeight"],
			LineHeight:    props["lineHeight"],
			LetterSpacing: props["letterSpacing"],
		}
		doc.Typography = append(doc.Typography, entry)
		doc.TypoMap[name] = entry
	}
	return nil
}

func parseComponentsSection(doc *Spec, node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return errors.New("components must be a YAML mapping")
	}
	for i := 0; i < len(node.Content); i += 2 {
		name := node.Content[i].Value
		pairs, props, err := parseScalarMap(node.Content[i+1], "components."+name)
		if err != nil {
			return err
		}
		if err := checkAllowedKeys(pairs, allowedComponentKeys, "components."+name); err != nil {
			return err
		}
		doc.Components = append(doc.Components, ComponentEntry{Name: name, Props: props})
	}
	return nil
}

// LintDesign validates DESIGN.md against canonical Fmind invariants (strict 23 colors,
// schema rules, WCAG >= 4.5 contrast on components, shadows, and canonical H2 sections).
func LintDesign(doc *Spec, headings []string) []string {
	return validateDesignSpec(doc, headings, true)
}

// LintGenericDesign validates an arbitrary DESIGN.md document (for external exports)
// without requiring the 23 Fmind-specific color names or canonical section headings.
func LintGenericDesign(doc *Spec, headings []string) []string {
	return validateDesignSpec(doc, headings, false)
}

func validateDesignSpec(doc *Spec, headings []string, requireCanonical bool) []string {
	var out []string
	if strings.TrimSpace(doc.Version) == "" || strings.TrimSpace(doc.Name) == "" || strings.TrimSpace(doc.Description) == "" {
		out = append(out, "missing version, name, or description metadata")
	}
	canonicalKeys := palette.Names()
	wantColors := make(map[string]bool, len(canonicalKeys))
	if requireCanonical {
		for _, k := range canonicalKeys {
			wantColors[k] = true
			if _, ok := doc.ColorMap[k]; !ok {
				out = append(out, fmt.Sprintf("missing canonical color %q", k))
			}
		}
	} else if len(doc.Colors) == 0 {
		out = append(out, "colors are required")
	}
	colorSet := make(map[string]bool, len(doc.Colors))
	seenHex := make(map[string]string, len(doc.Colors))
	for _, p := range doc.Colors {
		if requireCanonical && !wantColors[p.Key] {
			out = append(out, fmt.Sprintf("unexpected color key %q", p.Key))
		}
		low := strings.ToLower(p.Val)
		if !hex6Re.MatchString(low) {
			out = append(out, fmt.Sprintf("color %q value %q is not #rrggbb hex", p.Key, p.Val))
			continue
		}
		colorSet[low] = true
		if requireCanonical {
			if prev, dup := seenHex[low]; dup {
				out = append(out, fmt.Sprintf("duplicate color hex %s on %q and %q", low, prev, p.Key))
			} else {
				seenHex[low] = p.Key
			}
		}
	}
	if len(doc.Typography) == 0 || len(doc.Rounded) == 0 || len(doc.Motion) == 0 || strings.TrimSpace(doc.SpacingMap["unit"]) == "" {
		out = append(out, "typography, rounded, motion, and spacing.unit are required")
	}
	if requireCanonical && len(doc.Shadows) == 0 {
		out = append(out, "shadows are required")
	}
	for _, e := range doc.Typography {
		if strings.TrimSpace(e.FontFamily) == "" {
			out = append(out, fmt.Sprintf("typography %q.fontFamily is required", e.Name))
		}
		if !cssDimensionRe.MatchString(e.FontSize) {
			out = append(out, fmt.Sprintf("typography %q.fontSize %q must be a CSS dimension", e.Name, e.FontSize))
		}
		if !fontWeightRe.MatchString(e.FontWeight) {
			out = append(out, fmt.Sprintf("typography %q.fontWeight %q must be 100..900", e.Name, e.FontWeight))
		}
		if !lineHeightRe.MatchString(e.LineHeight) {
			out = append(out, fmt.Sprintf("typography %q.lineHeight %q must be a number or CSS dimension", e.Name, e.LineHeight))
		}
		if e.LetterSpacing != "" && !cssDimensionRe.MatchString(e.LetterSpacing) {
			out = append(out, fmt.Sprintf("typography %q.letterSpacing %q must be a CSS dimension", e.Name, e.LetterSpacing))
		}
	}
	for _, p := range doc.Rounded {
		if !cssDimensionRe.MatchString(p.Val) {
			out = append(out, fmt.Sprintf("rounded %q value %q must be a CSS dimension", p.Key, p.Val))
		}
	}
	for _, p := range doc.Spacing {
		if !cssDimensionRe.MatchString(p.Val) {
			out = append(out, fmt.Sprintf("spacing %q value %q must be a CSS dimension", p.Key, p.Val))
		}
	}
	for _, p := range doc.Shadows {
		if strings.TrimSpace(p.Val) == "" {
			out = append(out, fmt.Sprintf("shadows %q value must not be empty", p.Key))
			continue
		}
		for _, val := range findHexColors(p.Val) {
			if !isPaletteHex(val, colorSet) {
				out = append(out, fmt.Sprintf("shadows %q uses off-palette hex #%s", p.Key, val))
			}
		}
		for _, val := range findShortHexInFragment(p.Val) {
			if !isPaletteShortHex(val, colorSet) {
				out = append(out, fmt.Sprintf("shadows %q uses off-palette hex #%s", p.Key, val))
			}
		}
		for _, m := range cssRGBCallRe.FindAllStringSubmatch(p.Val, -1) {
			if ch := cssRGBIntChannels.FindStringSubmatch(m[1]); ch != nil {
				r, _ := strconv.Atoi(ch[1])
				g, _ := strconv.Atoi(ch[2])
				b, _ := strconv.Atoi(ch[3])
				if !isValidRGB(r, g, b, colorSet) {
					out = append(out, fmt.Sprintf("shadows %q uses off-palette rgb(%s,%s,%s)", p.Key, ch[1], ch[2], ch[3]))
				}
				continue
			}
			out = append(out, fmt.Sprintf("shadows %q uses off-palette %s", p.Key, strings.TrimSpace(m[0])))
		}
		for _, m := range cssColorFuncRe.FindAllStringSubmatch(p.Val, -1) {
			out = append(out, fmt.Sprintf("shadows %q uses non-palette color function %s()", p.Key, strings.ToLower(m[1])))
		}
	}
	for _, m := range doc.Motion {
		if !durationMsRe.MatchString(m.Duration) {
			out = append(out, fmt.Sprintf("motion %q.duration %q must use ms units", m.Name, m.Duration))
		}
		if m.Delay != "" && !durationMsRe.MatchString(m.Delay) {
			out = append(out, fmt.Sprintf("motion %q.delay %q must use ms units", m.Name, m.Delay))
		}
		if strings.TrimSpace(m.TimingFunction) == "" {
			out = append(out, fmt.Sprintf("motion %q.timingFunction is required", m.Name))
		}
	}
	for _, comp := range doc.Components {
		out = append(out, lintComponent(doc, comp)...)
	}
	seenHeadings := make(map[string]bool, len(headings))
	for _, h := range headings {
		if seenHeadings[h] {
			out = append(out, fmt.Sprintf("duplicate section heading %q", "## "+h))
		}
		seenHeadings[h] = true
	}
	if requireCanonical {
		lastIdx := -1
		for _, want := range requiredDesignSections {
			idx := slices.Index(headings, want)
			if idx < 0 {
				out = append(out, fmt.Sprintf("missing required section %q", "## "+want))
				continue
			}
			if idx < lastIdx {
				out = append(out, fmt.Sprintf("section %q is out of canonical order", "## "+want))
			}
			lastIdx = idx
		}
	}
	return out
}

func lintComponent(doc *Spec, comp ComponentEntry) []string {
	var out []string
	for _, prop := range slices.Sorted(maps.Keys(comp.Props)) {
		val := comp.Props[prop]
		switch prop {
		case "backgroundColor", "textColor":
			if _, err := resolveColorToken(doc, val); err != nil {
				out = append(out, fmt.Sprintf("component %q.%s: %v", comp.Name, prop, err))
			}
		case "typography":
			if err := resolveTypedTokenRef(doc, val, "typography"); err != nil {
				out = append(out, fmt.Sprintf("component %q.%s: %v", comp.Name, prop, err))
			}
		case "rounded":
			if err := lintDimensionOrRef(doc, val, "rounded"); err != nil {
				out = append(out, fmt.Sprintf("component %q.%s: %v", comp.Name, prop, err))
			}
		case "padding", "size", "height", "width":
			if err := lintDimensionOrRef(doc, val, "spacing"); err != nil {
				out = append(out, fmt.Sprintf("component %q.%s: %v", comp.Name, prop, err))
			}
		}
	}
	if fgRef, hasFG := comp.Props["textColor"]; hasFG {
		bgRef := comp.Props["backgroundColor"]
		if bgRef == "" {
			bgRef = "{colors.canvas}"
		}
		fgHex, fgErr := resolveColorToken(doc, fgRef)
		bgHex, bgErr := resolveColorToken(doc, bgRef)
		if fgErr == nil && bgErr == nil {
			if ratio, cerr := palette.Contrast(fgHex, bgHex); cerr == nil && ratio < 4.5 {
				out = append(out, fmt.Sprintf("component %q contrast(%s, %s) = %.2f, want >= 4.5", comp.Name, fgHex, bgHex, ratio))
			}
		}
	}
	return out
}

func lintDimensionOrRef(doc *Spec, val, group string) error {
	if strings.ContainsAny(val, "{}") {
		return resolveTypedTokenRef(doc, val, group)
	}
	if !cssDimensionRe.MatchString(val) {
		return fmt.Errorf("expected CSS dimension or {%s.<name>}, got %q", group, val)
	}
	return nil
}

func resolveTypedTokenRef(doc *Spec, ref, wantGroup string) error {
	inner, ok := strings.CutPrefix(ref, "{")
	if !ok {
		return fmt.Errorf("malformed token reference %q", ref)
	}
	inner, ok = strings.CutSuffix(inner, "}")
	if !ok {
		return fmt.Errorf("malformed token reference %q", ref)
	}
	group, key, ok := strings.Cut(inner, ".")
	if !ok || group == "" || key == "" {
		return fmt.Errorf("malformed token reference %q", ref)
	}
	if group != wantGroup {
		return fmt.Errorf("expected {%s.<name>}, got %q", wantGroup, ref)
	}
	switch group {
	case "colors":
		_, ok = doc.ColorMap[key]
	case "typography":
		_, ok = doc.TypoMap[key]
	case "rounded":
		_, ok = doc.RoundedMap[key]
	case "spacing":
		_, ok = doc.SpacingMap[key]
	default:
		return fmt.Errorf("unknown token group %q", group)
	}
	if !ok {
		return fmt.Errorf("unresolved token reference %q", ref)
	}
	return nil
}

func resolveColorToken(doc *Spec, ref string) (string, error) {
	if err := resolveTypedTokenRef(doc, ref, "colors"); err != nil {
		return "", err
	}
	key := strings.TrimSuffix(strings.TrimPrefix(ref, "{colors."), "}")
	raw := doc.ColorMap[key]
	low := strings.ToLower(raw)
	if !hex6Re.MatchString(low) {
		return "", fmt.Errorf("invalid hex color %q", raw)
	}
	return low, nil
}

func designFontFamilies(doc *Spec) (sans, mono string) {
	for _, e := range doc.Typography {
		if strings.HasPrefix(e.Name, "code-") {
			if mono == "" {
				mono = e.FontFamily
			}
			continue
		}
		if sans == "" {
			sans = e.FontFamily
		}
	}
	return sans, mono
}

// ValidateCSSPrefix validates a CSS custom-property prefix (lowercase ASCII, digits, or hyphens; empty allowed).
func ValidateCSSPrefix(prefix string) error {
	if !cssPrefixRe.MatchString(prefix) {
		return fmt.Errorf("invalid CSS prefix %q (expected lowercase letters, digits, or hyphens)", prefix)
	}
	return nil
}

// ExportCSS renders DESIGN.md tokens as CSS custom properties on :root with the given prefix.
func ExportCSS(doc *Spec, prefix string) (string, error) {
	if err := ValidateCSSPrefix(prefix); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(generatedCSSHeader)
	b.WriteString(":root {\n")
	for _, p := range doc.Colors {
		fmt.Fprintf(&b, "  --%scolor-%s: %s;\n", prefix, p.Key, strings.ToLower(p.Val))
	}
	sans, mono := designFontFamilies(doc)
	if sans != "" {
		fmt.Fprintf(&b, "  --%sfont-sans: %q, system-ui, sans-serif;\n", prefix, sans)
	}
	if mono != "" {
		fmt.Fprintf(&b, "  --%sfont-mono: %q, ui-monospace, monospace;\n", prefix, mono)
	}
	for _, e := range doc.Typography {
		fmt.Fprintf(&b, "  --%stext-%s: %s;\n", prefix, e.Name, e.FontSize)
		fmt.Fprintf(&b, "  --%sleading-%s: %s;\n", prefix, e.Name, e.LineHeight)
		if strings.TrimSpace(e.LetterSpacing) != "" {
			fmt.Fprintf(&b, "  --%stracking-%s: %s;\n", prefix, e.Name, e.LetterSpacing)
		}
		fmt.Fprintf(&b, "  --%sfont-weight-%s: %s;\n", prefix, e.Name, e.FontWeight)
	}
	for _, p := range doc.Spacing {
		fmt.Fprintf(&b, "  --%sspacing-%s: %s;\n", prefix, p.Key, p.Val)
	}
	for _, p := range doc.Rounded {
		fmt.Fprintf(&b, "  --%srounded-%s: %s;\n", prefix, p.Key, p.Val)
	}
	for _, m := range doc.Motion {
		fmt.Fprintf(&b, "  --%smotion-%s-duration: %s;\n", prefix, m.Name, m.Duration)
		fmt.Fprintf(&b, "  --%smotion-%s-easing: %s;\n", prefix, m.Name, m.TimingFunction)
	}
	for _, s := range doc.Shadows {
		fmt.Fprintf(&b, "  --%sshadow-%s: %s;\n", prefix, s.Key, s.Val)
	}
	b.WriteString("}\n")
	return b.String(), nil
}

// ExportTailwind renders DESIGN.md tokens as a Tailwind CSS v4 @theme block.
func ExportTailwind(doc *Spec) string {
	var b strings.Builder
	b.WriteString(generatedCSSHeader)
	b.WriteString("@theme {\n")
	for _, p := range doc.Colors {
		fmt.Fprintf(&b, "  --color-%s: %s;\n", p.Key, strings.ToLower(p.Val))
	}
	sans, mono := designFontFamilies(doc)
	if sans != "" {
		fmt.Fprintf(&b, "  --font-sans: %q, system-ui, sans-serif;\n", sans)
	}
	if mono != "" {
		fmt.Fprintf(&b, "  --font-mono: %q, ui-monospace, monospace;\n", mono)
	}
	for _, e := range doc.Typography {
		fmt.Fprintf(&b, "  --text-%s: %s;\n", e.Name, e.FontSize)
		fmt.Fprintf(&b, "  --text-%s--line-height: %s;\n", e.Name, e.LineHeight)
		if strings.TrimSpace(e.LetterSpacing) != "" {
			fmt.Fprintf(&b, "  --text-%s--letter-spacing: %s;\n", e.Name, e.LetterSpacing)
		}
		fmt.Fprintf(&b, "  --text-%s--font-weight: %s;\n", e.Name, e.FontWeight)
	}
	for _, p := range doc.Rounded {
		fmt.Fprintf(&b, "  --radius-%s: %s;\n", p.Key, p.Val)
	}
	if unit := doc.SpacingMap["unit"]; unit != "" {
		fmt.Fprintf(&b, "  --spacing: %s;\n", unit)
	}
	for _, p := range doc.Spacing {
		if strings.HasSuffix(p.Key, "-width") {
			fmt.Fprintf(&b, "  --container-%s: %s;\n", p.Key, p.Val)
		}
	}
	for _, m := range doc.Motion {
		fmt.Fprintf(&b, "  --duration-%s: %s;\n", m.Name, m.Duration)
		fmt.Fprintf(&b, "  --ease-%s: %s;\n", m.Name, m.TimingFunction)
	}
	for _, s := range doc.Shadows {
		fmt.Fprintf(&b, "  --shadow-%s: %s;\n", s.Key, s.Val)
	}
	b.WriteString("}\n")
	return b.String()
}

type exportedJSON struct {
	Version     string                       `json:"version"`
	Name        string                       `json:"name"`
	Description string                       `json:"description"`
	Colors      map[string]string            `json:"colors"`
	Typography  map[string]TypographyEntry   `json:"typography"`
	Spacing     map[string]string            `json:"spacing"`
	Rounded     map[string]string            `json:"rounded"`
	Motion      map[string]MotionEntry       `json:"motion"`
	Shadows     map[string]string            `json:"shadows,omitempty"`
	Components  map[string]map[string]string `json:"components"`
}

// ExportJSON serializes DESIGN.md tokens as a deterministic JSON document.
func ExportJSON(doc *Spec) ([]byte, error) {
	colors := make(map[string]string, len(doc.Colors))
	for _, p := range doc.Colors {
		colors[p.Key] = strings.ToLower(p.Val)
	}
	components := make(map[string]map[string]string, len(doc.Components))
	for _, c := range doc.Components {
		components[c.Name] = maps.Clone(c.Props)
	}
	var shadows map[string]string
	if len(doc.ShadowMap) > 0 {
		shadows = maps.Clone(doc.ShadowMap)
	}
	payload := exportedJSON{
		Version:     doc.Version,
		Name:        doc.Name,
		Description: doc.Description,
		Colors:      colors,
		Typography:  doc.TypoMap,
		Spacing:     doc.SpacingMap,
		Rounded:     doc.RoundedMap,
		Motion:      doc.MotionMap,
		Shadows:     shadows,
		Components:  components,
	}
	out, err := json.Marshal(payload, jsontext.WithIndent("  "), json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// RenderPaletteSVG renders the canonical 23-color palette swatch SVG.
func RenderPaletteSVG(doc *Spec) []byte {
	swatches := []struct{ token, label string }{
		{"canvas", "Background (custom)"},
		{"surface", "Off-white (custom)"},
		{"panel", "Panels"},
		{"hairline", "Hairline gray (custom)"},
		{"separator", "Decorative separators"},
		{"muted", "Muted (custom)"},
		{"foreground", "Body / punctuation"},
		{"primary", "Keywords / calls"},
		{"focus", "Blue fill / cursor"},
		{"wash", "Pale blue (custom)"},
		{"selection", "Selection"},
		{"error", "Errors / deletions"},
		{"error-accent", "Cut marker"},
		{"error-surface", "Deleted background"},
		{"warning", "Literals (custom)"},
		{"warning-accent", "Warning accent"},
		{"highlight", "Active / current match"},
		{"warning-surface", "Change / search"},
		{"success", "Strings / success"},
		{"success-accent", "Green fill"},
		{"success-surface", "Added background"},
		{"type", "Types (custom)"},
		{"information", "Information (custom)"},
	}
	upper := func(token string) string { return strings.ToUpper(doc.ColorMap[token]) }
	descParts := make([]string, len(swatches))
	for i, sw := range swatches {
		descParts[i] = fmt.Sprintf("%s: %s", sw.label, upper(sw.token))
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="960" height="480" viewBox="0 0 960 480" role="img" aria-labelledby="title desc">` + "\n")
	b.WriteString("<title id=\"title\">Fmind palette: colors and their roles</title>\n")
	fmt.Fprintf(&b, "<desc id=\"desc\">%s</desc>\n", strings.Join(descParts, "; "))
	fmt.Fprintf(&b, "<rect width=\"960\" height=\"480\" fill=%q/>\n", strings.ToLower(doc.ColorMap["canvas"]))
	for i, sw := range swatches {
		x, y := (i%4)*240, (i/4)*80
		hexVal := upper(sw.token)
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%d\" width=\"40\" height=\"48\" fill=%q stroke=%q/>\n", x+12, y+16, hexVal, upper("separator"))
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=%q font-family=\"Google Sans, sans-serif\" font-size=\"15\">%s</text>\n", x+64, y+33, upper("foreground"), sw.label)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=%q font-family=\"Google Sans Code, monospace\" font-size=\"14\">%s</text>\n", x+64, y+55, upper("foreground"), hexVal)
	}
	b.WriteString("</svg>\n")
	return []byte(b.String())
}
