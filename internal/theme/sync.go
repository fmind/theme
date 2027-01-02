package theme

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

// DefaultConfigName is the optional project manifest auto-discovered in the working directory.
const DefaultConfigName = "theme.yaml"

// Config holds declarative sync and audit settings loaded from theme.yaml.
type Config struct {
	Sync  []FileMapping `json:"sync,omitempty"`
	Audit AuditConfig   `json:"audit,omitzero"`
}

// FileMapping maps one embedded asset path, alias, or directory prefix to a relative destination.
type FileMapping struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// AuditConfig declares paths, banner SVGs, and hex exceptions for palette auditing.
type AuditConfig struct {
	Paths     []string `json:"paths,omitempty"`
	Banners   []string `json:"banners,omitempty"`
	IgnoreHex []string `json:"ignore_hex,omitempty"`
}

// SyncOptions controls how Sync compares or writes target files.
type SyncOptions struct {
	CheckOnly bool
	DryRun    bool
	Diff      bool
}

// FileResult describes the state of one synced destination file.
type FileResult struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Status string `json:"status"`
	Diff   string `json:"diff,omitempty"`
}

// SyncReport summarizes a sync or check run across all configured mappings.
type SyncReport struct {
	Mode      string       `json:"mode"`
	Results   []FileResult `json:"results"`
	Unchanged int          `json:"unchanged"`
	Changed   int          `json:"changed"`
	Drifted   int          `json:"drifted"`
}

// ParseMappingFlag parses one `<from>=<to>` flag argument (supports exact paths, aliases, and directories).
func ParseMappingFlag(raw string) (FileMapping, error) {
	from, to, ok := strings.Cut(raw, "=")
	if !ok {
		return FileMapping{}, fmt.Errorf("invalid --file mapping %q (expected <asset>=<dest>)", raw)
	}
	cleanFrom, err := CleanAssetPath(from)
	if err != nil {
		return FileMapping{}, fmt.Errorf("mapping %q: %w", raw, err)
	}
	cleanTo, err := cleanDestPath(to)
	if err != nil {
		return FileMapping{}, fmt.Errorf("mapping %q: %w", raw, err)
	}
	return FileMapping{From: cleanFrom, To: cleanTo}, nil
}

func cleanDestPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" || strings.ContainsRune(raw, 0) {
		return "", fmt.Errorf("invalid destination path %q", raw)
	}
	if filepath.IsAbs(raw) || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, `\`) {
		return "", fmt.Errorf("destination path %q must be relative", raw)
	}
	if strings.ContainsRune(raw, '\\') {
		return "", fmt.Errorf("destination path %q must use forward slashes", raw)
	}
	cleaned := path.Clean(strings.TrimPrefix(raw, "./"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("destination path %q escapes repository root", raw)
	}
	return cleaned, nil
}

// LoadConfig parses a strict theme.yaml file (following caller-supplied symlinks),
// rejecting unknown keys, YAML aliases, and escaping paths.
func LoadConfig(cfgPath string) (*Config, error) {
	absPath, err := filepath.Abs(cfgPath)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(filepath.Dir(resolved))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	raw, err := root.ReadFile(filepath.Base(resolved))
	if err != nil {
		return nil, err
	}
	return ParseConfig(raw)
}

// ParseConfig parses strict theme.yaml bytes.
func ParseConfig(raw []byte) (*Config, error) {
	cfg := &Config{}
	if strings.TrimSpace(string(raw)) == "" {
		return cfg, nil
	}
	loader, err := yaml.NewLoader(bytes.NewReader(raw), yaml.WithUniqueKeys())
	if err != nil {
		return nil, err
	}
	var rootDoc yaml.Node
	if err := loader.Load(&rootDoc); err != nil {
		return nil, err
	}
	if err := rejectAliases(&rootDoc); err != nil {
		return nil, err
	}
	if len(rootDoc.Content) != 1 || rootDoc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("theme config must be a YAML mapping")
	}
	m := rootDoc.Content[0]
	for i := 0; i < len(m.Content); i += 2 {
		key, val := m.Content[i].Value, m.Content[i+1]
		switch key {
		case "sync":
			mappings, err := parseSyncMappings(val)
			if err != nil {
				return nil, err
			}
			cfg.Sync = mappings
		case "audit":
			auditCfg, err := parseAuditConfig(val)
			if err != nil {
				return nil, err
			}
			cfg.Audit = auditCfg
		default:
			return nil, fmt.Errorf("unknown config key %q", key)
		}
	}
	return cfg, nil
}

func parseSyncMappings(node *yaml.Node) ([]FileMapping, error) {
	if node.Kind != yaml.SequenceNode {
		return nil, errors.New("sync must be a YAML list")
	}
	out := make([]FileMapping, 0, len(node.Content))
	for idx, item := range node.Content {
		pairs, props, err := parseScalarMap(item, fmt.Sprintf("sync[%d]", idx))
		if err != nil {
			return nil, err
		}
		if err := checkAllowedKeys(pairs, map[string]bool{"from": true, "to": true}, fmt.Sprintf("sync[%d]", idx)); err != nil {
			return nil, err
		}
		from, err := CleanAssetPath(props["from"])
		if err != nil {
			return nil, fmt.Errorf("sync[%d].from: %w", idx, err)
		}
		to, err := cleanDestPath(props["to"])
		if err != nil {
			return nil, fmt.Errorf("sync[%d].to: %w", idx, err)
		}
		out = append(out, FileMapping{From: from, To: to})
	}
	return out, nil
}

func parseAuditConfig(node *yaml.Node) (AuditConfig, error) {
	if node.Kind != yaml.MappingNode {
		return AuditConfig{}, errors.New("audit must be a YAML mapping")
	}
	var out AuditConfig
	for i := 0; i < len(node.Content); i += 2 {
		key, val := node.Content[i].Value, node.Content[i+1]
		switch key {
		case "paths":
			list, err := parseScalarList(val, "audit.paths")
			if err != nil {
				return AuditConfig{}, err
			}
			for i, p := range list {
				if filepath.IsAbs(p) || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) {
					return AuditConfig{}, fmt.Errorf("audit.paths[%d]: path %q must be relative", i, p)
				}
				if _, err := cleanRelativeAuditPath(p); err != nil {
					return AuditConfig{}, fmt.Errorf("audit.paths[%d]: %w", i, err)
				}
			}
			out.Paths = list
		case "banners":
			list, err := parseScalarList(val, "audit.banners")
			if err != nil {
				return AuditConfig{}, err
			}
			for i, p := range list {
				if filepath.IsAbs(p) || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) {
					return AuditConfig{}, fmt.Errorf("audit.banners[%d]: path %q must be relative", i, p)
				}
				if _, err := cleanRelativeAuditPath(p); err != nil {
					return AuditConfig{}, fmt.Errorf("audit.banners[%d]: %w", i, err)
				}
			}
			out.Banners = list
		case "ignore_hex":
			list, err := parseScalarList(val, "audit.ignore_hex")
			if err != nil {
				return AuditConfig{}, err
			}
			out.IgnoreHex = list
		default:
			return AuditConfig{}, fmt.Errorf("unknown key %q in audit", key)
		}
	}
	return out, nil
}

func parseScalarList(node *yaml.Node, label string) ([]string, error) {
	if node.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%s must be a YAML list", label)
	}
	out := make([]string, 0, len(node.Content))
	for i, item := range node.Content {
		if item.Kind != yaml.ScalarNode || strings.TrimSpace(item.Value) == "" {
			return nil, fmt.Errorf("%s[%d] must be a non-empty string", label, i)
		}
		out = append(out, item.Value)
	}
	return out, nil
}

// Sync verifies or atomically writes embedded assets (files, aliases, or directories) into baseDir using os.OpenRoot.
func Sync(baseDir string, mappings []FileMapping, opts SyncOptions) (*SyncReport, error) {
	if len(mappings) == 0 {
		return &SyncReport{Mode: syncMode(opts), Results: []FileResult{}}, nil
	}
	seenDst := make(map[string]bool, len(mappings))
	type resolved struct {
		from string
		to   string
		data []byte
	}
	items := make([]resolved, 0, len(mappings))
	for _, m := range mappings {
		toBase, err := cleanDestPath(m.To)
		if err != nil {
			return nil, err
		}
		srcBase, files, isDir, err := ExpandAssetFiles(m.From)
		if err != nil {
			return nil, err
		}
		for _, srcFile := range files {
			dst := toBase
			if isDir {
				rel := strings.TrimPrefix(srcFile, srcBase+"/")
				dst = path.Join(toBase, rel)
			}
			if seenDst[dst] {
				return nil, fmt.Errorf("duplicate destination path %q", dst)
			}
			seenDst[dst] = true
			data, err := ReadAsset(srcFile)
			if err != nil {
				return nil, err
			}
			items = append(items, resolved{from: srcFile, to: dst, data: data})
		}
	}

	root, err := os.OpenRoot(baseDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	report := &SyncReport{
		Mode:    syncMode(opts),
		Results: make([]FileResult, 0, len(items)),
	}
	for _, item := range items {
		res, err := processSyncItem(root, item.from, item.to, item.data, opts)
		if err != nil {
			return nil, err
		}
		switch res.Status {
		case "unchanged":
			report.Unchanged++
		case "created", "updated", "would_create", "would_update":
			report.Changed++
		case "missing", "drift":
			report.Drifted++
		}
		report.Results = append(report.Results, res)
	}
	return report, nil
}

func syncMode(opts SyncOptions) string {
	if opts.CheckOnly {
		return "check"
	}
	if opts.DryRun {
		return "dry_run"
	}
	return "sync"
}

func processSyncItem(root *os.Root, from, to string, want []byte, opts SyncOptions) (FileResult, error) {
	info, statErr := root.Lstat(to)
	exists := false
	var actual []byte
	switch {
	case statErr == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return FileResult{}, fmt.Errorf("%s: refusing to read or overwrite symlink", to)
		}
		if info.IsDir() {
			return FileResult{}, fmt.Errorf("%s: destination is a directory", to)
		}
		data, err := root.ReadFile(to)
		if err != nil {
			return FileResult{}, fmt.Errorf("%s: %w", to, err)
		}
		exists = true
		actual = data
	case errors.Is(statErr, fs.ErrNotExist):
	default:
		return FileResult{}, fmt.Errorf("%s: %w", to, statErr)
	}

	if exists && bytes.Equal(actual, want) {
		return FileResult{From: from, To: to, Status: "unchanged"}, nil
	}

	var diffStr string
	if opts.Diff {
		diffStr = formatContentDiff(actual, want, exists)
	}

	if opts.CheckOnly {
		status := "drift"
		if !exists {
			status = "missing"
		}
		return FileResult{From: from, To: to, Status: status, Diff: diffStr}, nil
	}

	if opts.DryRun {
		status := "would_update"
		if !exists {
			status = "would_create"
		}
		return FileResult{From: from, To: to, Status: status, Diff: diffStr}, nil
	}

	if err := atomicWriteInRoot(root, to, want, 0o644); err != nil {
		return FileResult{}, fmt.Errorf("%s: %w", to, err)
	}
	status := "updated"
	if !exists {
		status = "created"
	}
	return FileResult{From: from, To: to, Status: status, Diff: diffStr}, nil
}

// WriteFileAtomic atomically writes data to dst while refusing to overwrite symlinks or directories.
func WriteFileAtomic(dst string, data []byte) error {
	if strings.TrimSpace(dst) == "" || strings.ContainsRune(dst, 0) {
		return fmt.Errorf("invalid output path %q", dst)
	}
	abs, err := filepath.Abs(dst)
	if err != nil {
		return err
	}
	dir := filepath.Dir(abs)
	base := filepath.Base(abs)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if info, statErr := root.Lstat(base); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s: refusing to overwrite symlink", dst)
		}
		if info.IsDir() {
			return fmt.Errorf("%s: output path is a directory", dst)
		}
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return fmt.Errorf("%s: %w", dst, statErr)
	}
	return atomicWriteInRoot(root, base, data, 0o644)
}

func formatContentDiff(actual, want []byte, exists bool) string {
	if !utf8.Valid(want) || (exists && !utf8.Valid(actual)) {
		if !exists {
			return fmt.Sprintf("missing binary file (%d bytes)\n", len(want))
		}
		return fmt.Sprintf("binary content differs (%d bytes vs %d bytes)\n", len(actual), len(want))
	}
	if !exists {
		return FormatLineDiff(nil, want)
	}
	return FormatLineDiff(actual, want)
}

// FormatLineDiff computes a minimal line-oriented diff between actual and want.
func FormatLineDiff(actual, want []byte) string {
	actualLines := strings.Split(string(actual), "\n")
	wantLines := strings.Split(string(want), "\n")
	start := 0
	for start < len(actualLines) && start < len(wantLines) && actualLines[start] == wantLines[start] {
		start++
	}
	actualEnd, wantEnd := len(actualLines), len(wantLines)
	for actualEnd > start && wantEnd > start && actualLines[actualEnd-1] == wantLines[wantEnd-1] {
		actualEnd--
		wantEnd--
	}
	var b strings.Builder
	for i := start; i < actualEnd; i++ {
		fmt.Fprintf(&b, "-%d: %s\n", i+1, actualLines[i])
	}
	for i := start; i < wantEnd; i++ {
		fmt.Fprintf(&b, "+%d: %s\n", i+1, wantLines[i])
	}
	return b.String()
}

func atomicWriteInRoot(root *os.Root, relPath string, data []byte, mode fs.FileMode) error {
	dir := path.Dir(relPath)
	if dir != "." {
		if err := root.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	var rnd [8]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return err
	}
	tmpName := path.Join(dir, ".theme-tmp-"+hex.EncodeToString(rnd[:]))
	f, err := root.OpenFile(tmpName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = root.Remove(tmpName)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := root.Rename(tmpName, relPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}
