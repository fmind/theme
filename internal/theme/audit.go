package theme

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/fmind/theme/v17/palette"
)

// AuditOptions customizes palette auditing.
type AuditOptions struct {
	IgnoreHex           []string
	AllowAbsolute       bool
	Banner              bool
	Banners             []string
	AllowAbsoluteBanner bool
}

// AuditFinding reports one palette, CSS guardrail, or XML validation failure.
type AuditFinding struct {
	Path   string `json:"path"`
	Line   int    `json:"line,omitempty"`
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

// AuditReport summarizes an audit run across files and directories.
type AuditReport struct {
	CheckedFiles int            `json:"checked_files"`
	Findings     []AuditFinding `json:"findings"`
}

type auditTarget struct {
	displayPath string
	rootDir     string
	relPath     string
	banner      bool
}

var (
	hexRunRe           = regexp.MustCompile(`(?i)#([0-9a-f]{8}|[0-9a-f]{6})`)
	shortHexTokenRe    = regexp.MustCompile(`(?i)#([0-9a-f]{4}|[0-9a-f]{3})`)
	bareHex6Re         = regexp.MustCompile(`[0-9a-fA-F]{6}`)
	ripgrepRGBRe       = regexp.MustCompile(`(?:fg|bg):(\d{1,3}),(\d{1,3}),(\d{1,3})`)
	cssRGBCallRe       = regexp.MustCompile(`(?i)\brgba?\(\s*([^)]*)\)`)
	cssRGBIntChannels  = regexp.MustCompile(`^\s*(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*[,/].*)?\s*$`)
	cssColorFuncRe     = regexp.MustCompile(`(?i)\b(hsla?|hwb|oklch|oklab|lab|lch|color)\s*\(`)
	filterBrightnessRe = regexp.MustCompile(`(?i)\bfilter\s*:[^;{}]*\bbrightness\s*\(`)
	styleAttrRe        = regexp.MustCompile(`(?i)\b(?:fill|stroke|stop-color|flood-color|lighting-color|color|bgcolor|style)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	styleOpenTagRe     = regexp.MustCompile(`(?i)<style\b[^>]*>`)
	styleCloseTagRe    = regexp.MustCompile(`(?i)</style\s*>`)
	urlRefRe           = regexp.MustCompile(`(?i)(?:url\(\s*['"]?|(?:xlink:)?href\s*=\s*['"])#[0-9a-z_-]+`)
	dataURIRe          = regexp.MustCompile(`data:[^"'\s)>]+`)

	auditableExts = map[string]bool{
		".conf":      true,
		".css":       true,
		".gitconfig": true,
		".html":      true,
		".json":      true,
		".kdl":       true,
		".lua":       true,
		".md":        true,
		".ripgreprc": true,
		".svg":       true,
		".tape":      true,
		".templ":     true,
		".theme":     true,
		".tmtheme":   true,
		".toml":      true,
		".typ":       true,
		".yaml":      true,
		".yml":       true,
	}
	skippedDirs = map[string]bool{
		".cache":       true,
		".git":         true,
		".mise":        true,
		"dist":         true,
		"node_modules": true,
		"tmp":          true,
		"vendor":       true,
	}
)

// CanonicalPalette returns the lowercase #rrggbb set for the 23 canonical Fmind colors.
func CanonicalPalette() map[string]bool {
	all := palette.All()
	colors := make(map[string]bool, len(all))
	for _, tok := range all {
		colors[strings.ToLower(tok.Hex)] = true
	}
	return colors
}

// Audit validates paths under baseDir (and optional absolute paths when AllowAbsolute is set)
// against the 23 canonical Fmind colors, DESIGN.md CSS guardrails, and SVG XML rules.
func Audit(baseDir string, paths []string, opts AuditOptions) (*AuditReport, error) {
	colors := CanonicalPalette()
	for _, raw := range opts.IgnoreHex {
		low := strings.ToLower(strings.TrimSpace(raw))
		if !hex6Re.MatchString(low) {
			return nil, fmt.Errorf("invalid ignore hex %q (expected #rrggbb)", raw)
		}
		colors[low] = true
	}
	if len(paths) == 0 && len(opts.Banners) == 0 {
		return &AuditReport{Findings: []AuditFinding{}}, nil
	}

	targets, err := collectAuditTargets(baseDir, paths, opts)
	if err != nil {
		return nil, err
	}

	// Group targets by rootDir so at most one os.Root FD is open at a time (O(1) FDs).
	slices.SortFunc(targets, func(a, b auditTarget) int {
		if c := strings.Compare(a.rootDir, b.rootDir); c != 0 {
			return c
		}
		return strings.Compare(a.relPath, b.relPath)
	})

	report := &AuditReport{
		CheckedFiles: len(targets),
		Findings:     []AuditFinding{},
	}

	var (
		curRootDir string
		curRoot    *os.Root
	)
	defer func() {
		if curRoot != nil {
			_ = curRoot.Close()
		}
	}()

	for _, target := range targets {
		if curRoot == nil || target.rootDir != curRootDir {
			if curRoot != nil {
				_ = curRoot.Close()
				curRoot = nil
			}
			r, openErr := os.OpenRoot(target.rootDir)
			if openErr != nil {
				return nil, openErr
			}
			curRoot = r
			curRootDir = target.rootDir
		}
		data, err := curRoot.ReadFile(target.relPath)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", target.displayPath, err)
		}
		if !utf8.Valid(data) {
			report.Findings = append(report.Findings, AuditFinding{
				Path:   target.displayPath,
				Value:  "binary",
				Reason: "file contains invalid UTF-8 bytes",
			})
			continue
		}
		if strings.EqualFold(path.Ext(target.relPath), ".svg") {
			if tag, err := ParseXMLRoot(data); err != nil || tag != "svg" {
				reason := "SVG root element must be <svg>"
				if err != nil {
					reason = fmt.Sprintf("invalid SVG XML: %v", err)
				}
				report.Findings = append(report.Findings, AuditFinding{
					Path:   target.displayPath,
					Value:  tag,
					Reason: reason,
				})
				continue
			}
			if target.banner {
				report.Findings = append(report.Findings, AuditBannerSVG(target.displayPath, data)...)
			}
		} else if target.banner {
			report.Findings = append(report.Findings, AuditFinding{
				Path:   target.displayPath,
				Value:  path.Ext(target.relPath),
				Reason: "banner audit requires an .svg file",
			})
			continue
		}
		report.Findings = append(report.Findings, AuditText(target.displayPath, string(data), colors)...)
	}
	slices.SortFunc(report.Findings, func(a, b AuditFinding) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		if a.Line != b.Line {
			if a.Line < b.Line {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Value, b.Value)
	})
	return report, nil
}

func canonicalAuditKey(rootDir, relPath string) string {
	full := filepath.Join(rootDir, filepath.FromSlash(relPath))
	if resolved, err := filepath.EvalSymlinks(full); err == nil {
		return resolved
	}
	return full
}

func collectAuditTargets(baseDir string, paths []string, opts AuditOptions) ([]auditTarget, error) {
	indexByKey := make(map[string]int)
	var targets []auditTarget

	var baseRoot *os.Root
	defer func() {
		if baseRoot != nil {
			_ = baseRoot.Close()
		}
	}()

	addTarget := func(t auditTarget) {
		key := canonicalAuditKey(t.rootDir, t.relPath)
		if idx, ok := indexByKey[key]; ok {
			if t.banner {
				targets[idx].banner = true
			}
			return
		}
		indexByKey[key] = len(targets)
		targets = append(targets, t)
	}

	collectGroup := func(groupPaths []string, allowAbsolute, asBanner bool) error {
		for _, raw := range groupPaths {
			if strings.TrimSpace(raw) == "" || strings.ContainsRune(raw, 0) {
				return fmt.Errorf("invalid audit path %q", raw)
			}
			if filepath.IsAbs(raw) || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, `\`) {
				if !allowAbsolute {
					return fmt.Errorf("audit path %q must be relative", raw)
				}
				abs := filepath.Clean(raw)
				resolved, err := filepath.EvalSymlinks(abs)
				if err != nil {
					return fmt.Errorf("%s: %w", abs, err)
				}
				info, err := os.Stat(resolved)
				if err != nil {
					return fmt.Errorf("%s: %w", abs, err)
				}
				if !info.IsDir() {
					addTarget(auditTarget{
						displayPath: abs,
						rootDir:     filepath.Dir(resolved),
						relPath:     filepath.Base(resolved),
						banner:      asBanner,
					})
					continue
				}
				dirRoot, err := os.OpenRoot(resolved)
				if err != nil {
					return err
				}
				err = fs.WalkDir(dirRoot.FS(), ".", func(p string, d fs.DirEntry, walkErr error) error {
					if walkErr != nil {
						return walkErr
					}
					if d.IsDir() {
						if p != "." && skippedDirs[d.Name()] {
							return fs.SkipDir
						}
						return nil
					}
					if !d.Type().IsRegular() || !auditableExts[strings.ToLower(path.Ext(p))] {
						return nil
					}
					addTarget(auditTarget{
						displayPath: filepath.Join(abs, filepath.FromSlash(p)),
						rootDir:     resolved,
						relPath:     p,
						banner:      asBanner,
					})
					return nil
				})
				_ = dirRoot.Close()
				if err != nil {
					return err
				}
				continue
			}

			cleaned, err := cleanRelativeAuditPath(raw)
			if err != nil {
				return err
			}
			if baseRoot == nil {
				baseRoot, err = os.OpenRoot(baseDir)
				if err != nil {
					return err
				}
			}
			info, err := baseRoot.Stat(cleaned)
			if err != nil {
				return fmt.Errorf("%s: %w", cleaned, err)
			}
			if !info.IsDir() {
				addTarget(auditTarget{
					displayPath: cleaned,
					rootDir:     baseDir,
					relPath:     cleaned,
					banner:      asBanner,
				})
				continue
			}
			err = fs.WalkDir(baseRoot.FS(), cleaned, func(p string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if d.IsDir() {
					if p != cleaned && skippedDirs[d.Name()] {
						return fs.SkipDir
					}
					return nil
				}
				if !d.Type().IsRegular() || !auditableExts[strings.ToLower(path.Ext(p))] {
					return nil
				}
				addTarget(auditTarget{
					displayPath: p,
					rootDir:     baseDir,
					relPath:     p,
					banner:      asBanner,
				})
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	}

	if err := collectGroup(paths, opts.AllowAbsolute, opts.Banner); err != nil {
		return nil, err
	}
	if err := collectGroup(opts.Banners, opts.AllowAbsoluteBanner, true); err != nil {
		return nil, err
	}

	return targets, nil
}

func cleanRelativeAuditPath(raw string) (string, error) {
	cleaned := path.Clean(strings.ReplaceAll(raw, `\`, "/"))
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("audit path %q escapes base directory", raw)
	}
	return cleaned, nil
}

// ParseXMLRoot validates XML syntax and returns the root element's local name.
func ParseXMLRoot(data []byte) (string, error) {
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

// cssLineScanner tracks multi-line /* ... */ comments and { ... } declaration blocks.
type cssLineScanner struct {
	inComment  bool
	braceDepth int
}

// extractDeclFragments strips comments, tracks brace depth, and returns declaration-value
// fragments inside { ... } blocks along with the comment-stripped line.
func (s *cssLineScanner) extractDeclFragments(line string) (uncommented string, frags []string) {
	uncommented = s.stripComments(line)
	var buf strings.Builder
	flushDecl := func() {
		if trimmed := strings.TrimSpace(buf.String()); trimmed != "" {
			frags = append(frags, trimmed)
		}
		buf.Reset()
	}
	for i := range len(uncommented) {
		ch := uncommented[i]
		switch ch {
		case ';':
			if s.braceDepth > 0 {
				flushDecl()
			}
		case '{':
			// Text immediately before '{' is a selector or at-rule prelude, not a declaration.
			buf.Reset()
			s.braceDepth++
		case '}':
			flushDecl()
			if s.braceDepth > 0 {
				s.braceDepth--
			}
		default:
			if s.braceDepth > 0 {
				buf.WriteByte(ch)
			}
		}
	}
	flushDecl()
	return uncommented, frags
}

func (s *cssLineScanner) stripComments(line string) string {
	var b strings.Builder
	i := 0
	for i < len(line) {
		if s.inComment {
			end := strings.Index(line[i:], "*/")
			if end < 0 {
				return b.String()
			}
			s.inComment = false
			i += end + 2
			continue
		}
		start := strings.Index(line[i:], "/*")
		if start < 0 {
			b.WriteString(line[i:])
			break
		}
		b.WriteString(line[i : i+start])
		s.inComment = true
		i += start + 2
	}
	return b.String()
}

// AuditText scans one text document for off-palette colors and banned DESIGN.md CSS patterns.
// Lines containing "theme:ignore" are skipped.
func AuditText(rel, text string, colors map[string]bool) []AuditFinding {
	var findings []AuditFinding
	ext := strings.ToLower(path.Ext(rel))
	isSVG := ext == ".svg"
	isCSS := ext == ".css"
	isMarkup := isSVG || ext == ".html" || ext == ".templ"
	isStyleLike := isCSS || isMarkup
	isFish := ext == ".theme"
	isRipgrep := ext == ".ripgreprc"

	var (
		cssState   cssLineScanner
		inStyleTag bool
	)

	lineNo := 0
	for rawLine := range strings.SplitSeq(text, "\n") {
		lineNo++

		var (
			styleFrags  []string
			hexScanLine string
		)
		sanitizedLine := rawLine
		if isSVG {
			sanitizedLine = dataURIRe.ReplaceAllString(sanitizedLine, "")
		}
		if isStyleLike {
			sanitizedLine = urlRefRe.ReplaceAllString(sanitizedLine, "")
		}
		switch {
		case isCSS:
			hexScanLine, styleFrags = cssState.extractDeclFragments(sanitizedLine)
		case isMarkup:
			hexScanLine = sanitizedLine
			styleFrags = extractMarkupStyleFragments(sanitizedLine, &inStyleTag, &cssState)
		default:
			hexScanLine = sanitizedLine
		}

		if strings.Contains(rawLine, "theme:ignore") {
			continue
		}

		for _, val := range findHexColors(hexScanLine) {
			if !isPaletteHex(val, colors) {
				findings = append(findings, AuditFinding{
					Path:   rel,
					Line:   lineNo,
					Value:  "#" + val,
					Reason: "off-palette hex color",
				})
			}
		}

		if isStyleLike {
			for _, frag := range styleFrags {
				findings = append(findings, auditStyleFragment(rel, lineNo, frag, colors)...)
			}
		}

		if isFish {
			for _, val := range findBareHex6(rawLine) {
				if !colors["#"+strings.ToLower(val)] {
					findings = append(findings, AuditFinding{
						Path:   rel,
						Line:   lineNo,
						Value:  val,
						Reason: "off-palette bare hex color",
					})
				}
			}
		}
		if isRipgrep {
			for _, m := range ripgrepRGBRe.FindAllStringSubmatch(rawLine, -1) {
				r, _ := strconv.Atoi(m[1])
				g, _ := strconv.Atoi(m[2])
				b, _ := strconv.Atoi(m[3])
				if !isValidRGB(r, g, b, colors) {
					findings = append(findings, AuditFinding{
						Path:   rel,
						Line:   lineNo,
						Value:  fmt.Sprintf("%s,%s,%s", m[1], m[2], m[3]),
						Reason: "off-palette ripgrep RGB color",
					})
				}
			}
		}
	}
	return findings
}

func extractMarkupStyleFragments(line string, inStyleTag *bool, cssState *cssLineScanner) []string {
	var frags []string
	// 1. Color and style attributes on elements (fill, stroke, style, etc.).
	for _, m := range styleAttrRe.FindAllStringSubmatch(line, -1) {
		if m[1] != "" {
			frags = append(frags, m[1])
		} else if m[2] != "" {
			frags = append(frags, m[2])
		}
	}
	// 2. Inline and multi-line <style>...</style> blocks.
	rest := line
	for rest != "" {
		if !*inStyleTag {
			loc := styleOpenTagRe.FindStringIndex(rest)
			if loc == nil {
				break
			}
			*inStyleTag = true
			rest = rest[loc[1]:]
			continue
		}
		closeLoc := styleCloseTagRe.FindStringIndex(rest)
		if closeLoc == nil {
			_, extracted := cssState.extractDeclFragments(rest)
			frags = append(frags, extracted...)
			break
		}
		body := rest[:closeLoc[0]]
		_, extracted := cssState.extractDeclFragments(body)
		frags = append(frags, extracted...)
		*inStyleTag = false
		*cssState = cssLineScanner{}
		rest = rest[closeLoc[1]:]
	}
	return frags
}

func auditStyleFragment(rel string, lineNo int, frag string, colors map[string]bool) []AuditFinding {
	var findings []AuditFinding
	for _, val := range findShortHexInFragment(frag) {
		if !isPaletteShortHex(val, colors) {
			findings = append(findings, AuditFinding{
				Path:   rel,
				Line:   lineNo,
				Value:  "#" + val,
				Reason: "off-palette short hex color",
			})
		}
	}
	for _, m := range cssRGBCallRe.FindAllStringSubmatch(frag, -1) {
		inner := m[1]
		if ch := cssRGBIntChannels.FindStringSubmatch(inner); ch != nil {
			r, _ := strconv.Atoi(ch[1])
			g, _ := strconv.Atoi(ch[2])
			b, _ := strconv.Atoi(ch[3])
			if !isValidRGB(r, g, b, colors) {
				findings = append(findings, AuditFinding{
					Path:   rel,
					Line:   lineNo,
					Value:  fmt.Sprintf("rgb(%s,%s,%s)", ch[1], ch[2], ch[3]),
					Reason: "off-palette rgb color",
				})
			}
			continue
		}
		// Flag CSS Color 4 percentage, float, or non-integer rgb() channels (skip var(...) expressions).
		if !strings.Contains(strings.ToLower(inner), "var(") {
			findings = append(findings, AuditFinding{
				Path:   rel,
				Line:   lineNo,
				Value:  strings.TrimSpace(m[0]),
				Reason: "off-palette rgb color",
			})
		}
	}
	for _, m := range cssColorFuncRe.FindAllStringSubmatch(frag, -1) {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Line:   lineNo,
			Value:  strings.ToLower(m[1]) + "()",
			Reason: "non-palette CSS color function",
		})
	}
	if filterBrightnessRe.MatchString(frag) {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Line:   lineNo,
			Value:  "filter: brightness()",
			Reason: "banned DESIGN.md CSS filter: brightness() hover",
		})
	}
	return findings
}

func isWordOrHexChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func findHexColors(text string) []string {
	var hits []string
	for _, loc := range hexRunRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := loc[0], loc[1]
		if start > 0 {
			prev := text[start-1]
			if isWordOrHexChar(prev) || prev == '&' || prev == '#' || prev == '/' {
				continue
			}
		}
		if end < len(text) {
			next := text[end]
			if isWordOrHexChar(next) || next == '-' {
				continue
			}
		}
		hits = append(hits, text[loc[2]:loc[3]])
	}
	return hits
}

func findShortHexInFragment(frag string) []string {
	var hits []string
	for _, loc := range shortHexTokenRe.FindAllStringSubmatchIndex(frag, -1) {
		start, end := loc[0], loc[1]
		if start > 0 {
			prev := frag[start-1]
			if isWordOrHexChar(prev) || prev == '&' || prev == '#' || prev == '/' || prev == '-' {
				continue
			}
		}
		if end < len(frag) {
			next := frag[end]
			if isWordOrHexChar(next) || next == '-' {
				continue
			}
		}
		hits = append(hits, frag[loc[2]:loc[3]])
	}
	return hits
}

func findBareHex6(text string) []string {
	var hits []string
	for _, loc := range bareHex6Re.FindAllStringIndex(text, -1) {
		start, end := loc[0], loc[1]
		if start > 0 && (isWordOrHexChar(text[start-1]) || text[start-1] == '#') {
			continue
		}
		if end < len(text) && isWordOrHexChar(text[end]) {
			continue
		}
		hits = append(hits, text[start:end])
	}
	return hits
}

func isPaletteHex(val string, colors map[string]bool) bool {
	return colors["#"+strings.ToLower(val[:6])]
}

func isPaletteShortHex(val string, colors map[string]bool) bool {
	low := strings.ToLower(val)
	expanded := fmt.Sprintf("#%c%c%c%c%c%c", low[0], low[0], low[1], low[1], low[2], low[2])
	return colors[expanded]
}

func isValidRGB(r, g, b int, colors map[string]bool) bool {
	return r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255 && colors[fmt.Sprintf("#%02x%02x%02x", r, g, b)]
}
