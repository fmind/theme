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
)

// AuditOptions customizes palette auditing.
type AuditOptions struct {
	IgnoreHex []string
}

// AuditFinding reports one palette or XML validation failure.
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

var (
	hexRunRe      = regexp.MustCompile(`(?i)#([0-9a-f]{8}|[0-9a-f]{6})`)
	bareHex6Re    = regexp.MustCompile(`[0-9a-fA-F]{6}`)
	sgrRGBRe      = regexp.MustCompile(`(?:38|48|58);2;(\d{1,3});(\d{1,3});(\d{1,3})`)
	sgrANSIRe     = regexp.MustCompile(`(?:\\e|\\E|\\033|\\x1[bB])\[([0-9;:]+)m`)
	sgrEnvRe      = regexp.MustCompile(`\b(GREP_COLORS|JQ_COLORS)=\$?['"]([^'"]+)['"]`)
	ripgrepRGBRe  = regexp.MustCompile(`(?:fg|bg):(\d{1,3}),(\d{1,3}),(\d{1,3})`)
	cssRGBRe      = regexp.MustCompile(`(?i)rgba?\(\s*(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*,\s*|\s+)(\d{1,3})(?:\s*[,/][^)]*)?\)`)
	dataURIRe     = regexp.MustCompile(`data:[^"'\s)>]+`)
	sgrCodes      = buildSGRCodes()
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

func buildSGRCodes() map[int]bool {
	codes := map[int]bool{0: true, 1: true, 2: true, 3: true, 4: true, 5: true, 7: true, 8: true, 9: true, 39: true, 49: true}
	for _, rng := range [][2]int{{22, 29}, {30, 37}, {40, 47}, {90, 97}, {100, 107}} {
		for c := rng[0]; c <= rng[1]; c++ {
			codes[c] = true
		}
	}
	return codes
}

// CanonicalPalette returns the lowercase #rrggbb set from the embedded DESIGN.md.
func CanonicalPalette() (map[string]bool, error) {
	doc, err := LoadEmbeddedDesign()
	if err != nil {
		return nil, err
	}
	colors := make(map[string]bool, len(doc.ColorMap))
	for _, hexVal := range doc.ColorMap {
		colors[strings.ToLower(hexVal)] = true
	}
	return colors, nil
}

// Audit validates paths under baseDir against the 23 canonical Fmind colors and SVG XML rules.
func Audit(baseDir string, paths []string, opts AuditOptions) (*AuditReport, error) {
	colors, err := CanonicalPalette()
	if err != nil {
		return nil, err
	}
	for _, raw := range opts.IgnoreHex {
		low := strings.ToLower(strings.TrimSpace(raw))
		if !hex6Re.MatchString(low) {
			return nil, fmt.Errorf("invalid ignore hex %q (expected #rrggbb)", raw)
		}
		colors[low] = true
	}
	if len(paths) == 0 {
		return &AuditReport{Findings: []AuditFinding{}}, nil
	}

	root, err := os.OpenRoot(baseDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	files, err := collectAuditFiles(root, paths)
	if err != nil {
		return nil, err
	}

	report := &AuditReport{
		CheckedFiles: len(files),
		Findings:     []AuditFinding{},
	}
	for _, rel := range files {
		data, err := root.ReadFile(rel)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		if !utf8.Valid(data) {
			report.Findings = append(report.Findings, AuditFinding{
				Path:   rel,
				Value:  "binary",
				Reason: "file contains invalid UTF-8 bytes",
			})
			continue
		}
		if strings.EqualFold(path.Ext(rel), ".svg") {
			if tag, err := ParseXMLRoot(data); err != nil || tag != "svg" {
				reason := "SVG root element must be <svg>"
				if err != nil {
					reason = fmt.Sprintf("invalid SVG XML: %v", err)
				}
				report.Findings = append(report.Findings, AuditFinding{
					Path:   rel,
					Value:  tag,
					Reason: reason,
				})
				continue
			}
		}
		report.Findings = append(report.Findings, AuditText(rel, string(data), colors)...)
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

func collectAuditFiles(root *os.Root, paths []string) ([]string, error) {
	seen := make(map[string]bool)
	var files []string
	rootFS := root.FS()
	for _, raw := range paths {
		cleaned, err := cleanAuditPath(raw)
		if err != nil {
			return nil, err
		}
		info, err := root.Stat(cleaned)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", cleaned, err)
		}
		if !info.IsDir() {
			if !seen[cleaned] {
				seen[cleaned] = true
				files = append(files, cleaned)
			}
			continue
		}
		err = fs.WalkDir(rootFS, cleaned, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if p != cleaned && skippedDirs[d.Name()] {
					return fs.SkipDir
				}
				return nil
			}
			if !auditableExts[strings.ToLower(path.Ext(p))] {
				return nil
			}
			if !seen[p] {
				seen[p] = true
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(files)
	return files, nil
}

func cleanAuditPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" || strings.ContainsRune(raw, 0) {
		return "", fmt.Errorf("invalid audit path %q", raw)
	}
	if filepath.IsAbs(raw) || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, `\`) {
		return "", fmt.Errorf("audit path %q must be relative", raw)
	}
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

// AuditText scans one text document for off-palette hex, RGB, and SGR color values.
func AuditText(rel, text string, colors map[string]bool) []AuditFinding {
	var findings []AuditFinding
	ext := strings.ToLower(path.Ext(rel))
	isSVG := ext == ".svg"
	isCSS := ext == ".css"
	isFish := ext == ".theme"
	isRipgrep := ext == ".ripgreprc"

	lineNo := 0
	for rawLine := range strings.SplitSeq(text, "\n") {
		lineNo++
		line := rawLine
		if isSVG {
			line = dataURIRe.ReplaceAllString(line, "")
		}
		for _, val := range findHexColors(line) {
			if !isPaletteHex(val, colors) {
				findings = append(findings, AuditFinding{
					Path:   rel,
					Line:   lineNo,
					Value:  "#" + val,
					Reason: "off-palette hex color",
				})
			}
		}
		if isFish {
			for _, val := range findBareHex6(line) {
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
		for _, m := range sgrRGBRe.FindAllStringSubmatch(line, -1) {
			r, _ := strconv.Atoi(m[1])
			g, _ := strconv.Atoi(m[2])
			b, _ := strconv.Atoi(m[3])
			if !isValidRGB(r, g, b, colors) {
				findings = append(findings, AuditFinding{
					Path:   rel,
					Line:   lineNo,
					Value:  fmt.Sprintf("%s;%s;%s", m[1], m[2], m[3]),
					Reason: "off-palette SGR truecolor",
				})
			}
		}
		for _, m := range sgrANSIRe.FindAllStringSubmatch(line, -1) {
			for _, item := range badSGR(m[1], colors) {
				findings = append(findings, AuditFinding{
					Path:   rel,
					Line:   lineNo,
					Value:  item,
					Reason: "invalid or off-palette ANSI SGR sequence",
				})
			}
		}
		for _, m := range sgrEnvRe.FindAllStringSubmatch(line, -1) {
			varName, raw := m[1], m[2]
			for entry := range strings.SplitSeq(raw, ":") {
				if entry == "" {
					continue
				}
				sgr := entry
				if varName != "JQ_COLORS" {
					if _, after, ok := strings.Cut(entry, "="); ok {
						sgr = after
					}
				}
				for _, item := range badSGR(sgr, colors) {
					findings = append(findings, AuditFinding{
						Path:   rel,
						Line:   lineNo,
						Value:  item,
						Reason: "invalid or off-palette " + varName + " color",
					})
				}
			}
		}
		if isRipgrep {
			for _, m := range ripgrepRGBRe.FindAllStringSubmatch(line, -1) {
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
		if isCSS {
			for _, m := range cssRGBRe.FindAllStringSubmatch(line, -1) {
				r, _ := strconv.Atoi(m[1])
				g, _ := strconv.Atoi(m[2])
				b, _ := strconv.Atoi(m[3])
				if !isValidRGB(r, g, b, colors) {
					findings = append(findings, AuditFinding{
						Path:   rel,
						Line:   lineNo,
						Value:  fmt.Sprintf("rgb(%s,%s,%s)", m[1], m[2], m[3]),
						Reason: "off-palette CSS rgb color",
					})
				}
			}
		}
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

func isValidRGB(r, g, b int, colors map[string]bool) bool {
	return r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255 && colors[fmt.Sprintf("#%02x%02x%02x", r, g, b)]
}

func badSGR(seq string, colors map[string]bool) []string {
	if seq == "" {
		return nil
	}
	parts := strings.Split(seq, ";")
	var invalid []string
	for i := 0; i < len(parts); {
		code, err := strconv.Atoi(parts[i])
		if err != nil {
			return []string{seq}
		}
		if (code == 38 || code == 48 || code == 58) && i+4 < len(parts) && parts[i+1] == "2" {
			r, errR := strconv.Atoi(parts[i+2])
			g, errG := strconv.Atoi(parts[i+3])
			b, errB := strconv.Atoi(parts[i+4])
			if errR == nil && errG == nil && errB == nil {
				if !isValidRGB(r, g, b, colors) {
					invalid = append(invalid, fmt.Sprintf("%d;%d;%d", r, g, b))
				}
				i += 5
				continue
			}
		}
		if sgrCodes[code] {
			i++
			continue
		}
		return append(invalid, seq)
	}
	return invalid
}
