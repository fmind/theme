// Package theme embeds the Fmind design system, native theme ports, and brand assets,
// and provides validation, export, synchronization, and palette auditing primitives.
package theme

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// ErrAssetNotFound reports a requested embedded asset path that does not exist.
var ErrAssetNotFound = errors.New("asset not found")

// Assets holds the embedded DESIGN.md, LICENSE, native theme ports under themes/,
// and canonical brand artwork files.
//
//go:embed DESIGN.md LICENSE themes artworks/logo.png artworks/OFL.txt banners/youtube.png
var Assets embed.FS

// AssetInfo describes one embedded file shipped inside the theme binary.
type AssetInfo struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// CleanAssetPath validates and normalizes an embedded asset path.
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

// ReadAsset reads a single file from the embedded Assets filesystem.
func ReadAsset(raw string) ([]byte, error) {
	cleaned, err := CleanAssetPath(raw)
	if err != nil {
		return nil, err
	}
	data, err := Assets.ReadFile(cleaned)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrAssetNotFound, cleaned)
		}
		return nil, err
	}
	return data, nil
}

// ListAssets returns metadata for every embedded asset in sorted path order.
func ListAssets() ([]AssetInfo, error) {
	var out []AssetInfo
	err := fs.WalkDir(Assets, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		data, err := Assets.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		out = append(out, AssetInfo{
			Path:   p,
			Size:   int64(len(data)),
			SHA256: hex.EncodeToString(sum[:]),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(out, func(a, b AssetInfo) int { return strings.Compare(a.Path, b.Path) })
	return out, nil
}
