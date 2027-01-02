package theme

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const expectedModulePrefix = "module github.com/fmind/theme"

// GenerateReport summarizes a generate or verify run inside the fmind/theme repository.
type GenerateReport struct {
	Write    bool         `json:"write"`
	Written  int          `json:"written"`
	Total    int          `json:"total"`
	Drifted  int          `json:"drifted"`
	Findings []string     `json:"findings,omitempty"`
	Results  []FileResult `json:"results"`
}

// FindRepoRoot walks upward from start until the fmind/theme repository root is found.
func FindRepoRoot(start string) (string, error) {
	cur, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if isThemeRepoRoot(cur) {
			return cur, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", errors.New("could not locate fmind/theme repository root (missing DESIGN.md and github.com/fmind/theme go.mod)")
		}
		cur = parent
	}
}

func isThemeRepoRoot(dir string) bool {
	if !isRegularFile(filepath.Join(dir, "DESIGN.md")) || !isRegularFile(filepath.Join(dir, "go.mod")) {
		return false
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer func() { _ = root.Close() }()
	raw, err := root.ReadFile("go.mod")
	if err != nil {
		return false
	}
	for line := range strings.SplitSeq(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		return trimmed == expectedModulePrefix || strings.HasPrefix(trimmed, expectedModulePrefix+"/")
	}
	return false
}

func isRegularFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular()
}

// Generate validates DESIGN.md in root and verifies or regenerates CSS, Tailwind, and palette SVG outputs.
func Generate(root string, write bool) (*GenerateReport, error) {
	repoRoot, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = repoRoot.Close() }()

	doc, findings, err := LoadDesignFromRoot(repoRoot)
	if err != nil {
		return nil, err
	}
	if len(findings) > 0 {
		return &GenerateReport{Write: write, Findings: findings, Results: []FileResult{}}, errors.New("DESIGN.md lint findings")
	}

	cssOut, err := ExportCSS(doc, DefaultCSSPrefix)
	if err != nil {
		return nil, err
	}
	files := []struct {
		relPath string
		data    []byte
	}{
		{relPath: "themes/css/fmind.css", data: []byte(cssOut)},
		{relPath: "themes/tailwind/fmind.css", data: []byte(ExportTailwind(doc))},
		{relPath: "screenshots/palette.svg", data: RenderPaletteSVG(doc)},
	}

	report := &GenerateReport{
		Write:   write,
		Total:   len(files),
		Results: make([]FileResult, 0, len(files)),
	}
	if write {
		for _, f := range files {
			if cur, rerr := repoRoot.ReadFile(f.relPath); rerr == nil && bytes.Equal(cur, f.data) {
				report.Results = append(report.Results, FileResult{From: "DESIGN.md", To: f.relPath, Status: "unchanged"})
				continue
			}
			if err := atomicWriteInRoot(repoRoot, f.relPath, f.data, 0o644); err != nil {
				return nil, fmt.Errorf("%s: %w", f.relPath, err)
			}
			report.Written++
			report.Results = append(report.Results, FileResult{From: "DESIGN.md", To: f.relPath, Status: "updated"})
		}
		return report, nil
	}

	for _, f := range files {
		actual, err := repoRoot.ReadFile(f.relPath)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.relPath, err)
		}
		if bytes.Equal(actual, f.data) {
			report.Results = append(report.Results, FileResult{From: "DESIGN.md", To: f.relPath, Status: "unchanged"})
			continue
		}
		report.Drifted++
		report.Results = append(report.Results, FileResult{
			From:   "DESIGN.md",
			To:     f.relPath,
			Status: "drift",
			Diff:   FormatLineDiff(actual, f.data),
		})
	}
	if report.Drifted > 0 {
		return report, errors.New("generated files are out of date")
	}
	return report, nil
}
