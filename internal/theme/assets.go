// Package theme implements embedded asset resolution, DESIGN.md linting and export,
// atomic repository sync, palette auditing, and repository generation for the theme CLI.
package theme

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	rootassets "github.com/fmind/theme/v17"
)

// ErrAssetNotFound reports a requested embedded asset path that does not exist.
var ErrAssetNotFound = errors.New("asset not found")

// AssetInfo describes one embedded file shipped inside the theme binary.
type AssetInfo struct {
	Path   string `json:"path"`
	Alias  string `json:"alias,omitempty"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

var shortAssetAliases = map[string]string{
	"design":         "DESIGN.md",
	"license":        "LICENSE",
	"logo":           "artworks/logo.png",
	"youtube-banner": "banners/youtube.png",
}

// AssetAlias returns the short CLI alias for an embedded asset path, or "" if none applies.
func AssetAlias(assetPath string) string {
	for alias, target := range shortAssetAliases {
		if target == assetPath {
			return alias
		}
	}
	if rest, ok := strings.CutPrefix(assetPath, "themes/"); ok {
		if tool, _, ok := strings.Cut(rest, "/"); ok && tool != "" {
			return tool
		}
	}
	return ""
}

// CleanAssetPath validates and normalizes an embedded asset path or alias.
func CleanAssetPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" || strings.ContainsRune(raw, 0) {
		return "", fmt.Errorf("invalid asset path %q", raw)
	}
	if strings.ContainsRune(raw, '\\') {
		return "", fmt.Errorf("asset path %q must use forward slashes", raw)
	}
	cleaned := path.Clean(strings.TrimPrefix(raw, "./"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("invalid asset path %q", raw)
	}
	return cleaned, nil
}

// ResolveAssetPath resolves an exact embedded path, directory prefix, or short alias
// (such as "vhs", "css", "tailwind", "zensical", "typst", "mermaid", or "design").
func ResolveAssetPath(raw string) (resolved string, isDir bool, err error) {
	cleaned, err := CleanAssetPath(raw)
	if err != nil {
		return "", false, err
	}
	if info, statErr := fs.Stat(rootassets.Assets, cleaned); statErr == nil {
		return cleaned, info.IsDir(), nil
	}
	if !strings.ContainsRune(cleaned, '/') {
		if mapped, ok := shortAssetAliases[strings.ToLower(cleaned)]; ok {
			info, statErr := fs.Stat(rootassets.Assets, mapped)
			if statErr == nil {
				return mapped, info.IsDir(), nil
			}
		}
		toolDir := "themes/" + cleaned
		if info, statErr := fs.Stat(rootassets.Assets, toolDir); statErr == nil && info.IsDir() {
			files, listErr := walkAssetFiles(toolDir)
			if listErr != nil {
				return "", false, listErr
			}
			if len(files) == 1 {
				return files[0], false, nil
			}
			return toolDir, true, nil
		}
	}
	return "", false, fmt.Errorf("%w: %s", ErrAssetNotFound, cleaned)
}

// ExpandAssetFiles resolves a file or directory asset reference into sorted embedded file paths.
func ExpandAssetFiles(raw string) (base string, files []string, isDir bool, err error) {
	resolved, isDir, err := ResolveAssetPath(raw)
	if err != nil {
		return "", nil, false, err
	}
	if !isDir {
		return resolved, []string{resolved}, false, nil
	}
	files, err = walkAssetFiles(resolved)
	if err != nil {
		return "", nil, false, err
	}
	return resolved, files, true, nil
}

func walkAssetFiles(rootDir string) ([]string, error) {
	var files []string
	err := fs.WalkDir(rootassets.Assets, rootDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	return files, nil
}

// ReadAsset reads a single file from the embedded Assets filesystem, supporting short aliases.
func ReadAsset(raw string) ([]byte, error) {
	resolved, isDir, err := ResolveAssetPath(raw)
	if err != nil {
		return nil, err
	}
	if isDir {
		files, listErr := walkAssetFiles(resolved)
		if listErr != nil {
			return nil, listErr
		}
		return nil, fmt.Errorf("asset %q is a directory (files: %s)", resolved, strings.Join(files, ", "))
	}
	data, err := rootassets.Assets.ReadFile(resolved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrAssetNotFound, resolved)
		}
		return nil, err
	}
	return data, nil
}

// ListAssets returns metadata for embedded assets in sorted path order, optionally filtered by prefix or alias.
func ListAssets(prefix string) ([]AssetInfo, error) {
	var files []string
	if strings.TrimSpace(prefix) == "" {
		var err error
		files, err = walkAssetFiles(".")
		if err != nil {
			return nil, err
		}
	} else {
		_, expanded, _, err := ExpandAssetFiles(prefix)
		if err != nil {
			return nil, err
		}
		files = expanded
	}
	out := make([]AssetInfo, 0, len(files))
	for _, p := range files {
		data, err := rootassets.Assets.ReadFile(p)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		out = append(out, AssetInfo{
			Path:   p,
			Alias:  AssetAlias(p),
			Size:   int64(len(data)),
			SHA256: hex.EncodeToString(sum[:]),
		})
	}
	return out, nil
}
