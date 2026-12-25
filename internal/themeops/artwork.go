package themeops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/harfbuzz"
)

const (
	artworkBlue    = "#174ea6"
	artworkInk     = "#353b4e"
	artworkWhite   = "#fdfdfd"
	artworkWidth   = 1988
	artworkHeight  = 536
	logoEmbedSize  = 960
	resvgTimeout   = 60 * time.Second
	leftBannerFrac = 0.035
)

var (
	artworkBG = color.RGBA{R: 0xfd, G: 0xfd, B: 0xfd, A: 0xff}

	variants = []artworkVariant{
		{Name: "wallpapers/fmind-desktop-16x9", Width: 3840, Height: 2160, Fraction: 0.80},
		{Name: "wallpapers/fmind-laptop-16x10", Width: 2560, Height: 1600, Fraction: 0.80},
		{Name: "wallpapers/fmind-ultrawide-21x9", Width: 3360, Height: 1440, Fraction: 0.74},
		{Name: "wallpapers/fmind-tablet-3x4", Width: 1536, Height: 2048, Fraction: 0.92},
		{Name: "wallpapers/fmind-phone-9x20", Width: 1440, Height: 3200, Fraction: 0.94},
		{Name: "wallpapers/fmind-square", Width: 2048, Height: 2048, Fraction: 0.86},
		{Name: "banners/youtube", Width: 2560, Height: 1440, Fraction: 0.57},
		{Name: "banners/social-1500x500", Width: 1500, Height: 500, Fraction: 0.76},
		{Name: "banners/linkedin", Width: 1584, Height: 396, Fraction: 0.73},
		{Name: "banners/reddit", Width: 1920, Height: 384, Fraction: 0.39},
	}

	leftOffsetBanners = map[string]bool{
		"banners/social-1500x500": true,
		"banners/linkedin":        true,
	}
)

type artworkVariant struct {
	Name     string
	Width    int
	Height   int
	Fraction float64
}

func (v artworkVariant) panelGeometry() [4]float64 {
	panelWidth := math.Round(float64(v.Width) * v.Fraction)
	scale := panelWidth / artworkWidth
	panelHeight := artworkHeight * scale
	x := (float64(v.Width) - panelWidth) / 2
	if leftOffsetBanners[v.Name] {
		x = float64(v.Width) - panelWidth - float64(v.Width)*leftBannerFrac
	}
	y := (float64(v.Height) - panelHeight) / 2
	return [4]float64{x, y, panelWidth, panelHeight}
}

type artworkExportRecord struct {
	File   string     `json:"file"`
	SVG    string     `json:"svg"`
	Width  int        `json:"width"`
	Height int        `json:"height"`
	Panel  [4]float64 `json:"panel"`
	Bytes  int        `json:"bytes"`
	SHA256 string     `json:"sha256"`
}

type artworkManifest struct {
	Inputs  map[string]string     `json:"inputs"`
	Exports []artworkExportRecord `json:"exports"`
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// GenerateArtwork builds all 10 SVGs, PNGs, previews, and artworks/manifest.json using Go shaping and resvg.
func GenerateArtwork(ctx context.Context, root string, stdout io.Writer) error {
	resvgBin, err := exec.LookPath("resvg")
	if err != nil {
		return errors.New("resvg not found on PATH (run `mise install`)")
	}
	artworkDir := filepath.Join(root, "artworks")
	art, face, hbFont, err := buildArtworkComposition(artworkDir)
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp("", "fmind-artwork-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()

	staged := make([]string, 0, len(variants)*2+6)
	stageRel := func(rel string) string {
		staged = append(staged, rel)
		return filepath.Join(stage, filepath.FromSlash(rel))
	}

	masterPath := stageRel("artworks/composition.svg")
	if err := atomicWriteFile(masterPath, []byte(svgDocument(artworkWidth, artworkHeight, art))); err != nil {
		return err
	}
	compPNG := stageRel(".cache/artworks/previews/composition.png")
	if err := renderSVGToPNG(ctx, resvgBin, masterPath, compPNG, artworkBG); err != nil {
		return err
	}
	records, err := renderArtworkVariants(ctx, resvgBin, art, stageRel)
	if err != nil {
		return err
	}
	if err := renderArtworkPreviews(ctx, resvgBin, artworkDir, stage, compPNG, records, face, hbFont, stageRel); err != nil {
		return err
	}
	if err := writeArtworkManifest(artworkDir, records, stageRel("artworks/manifest.json")); err != nil {
		return err
	}
	slices.Sort(staged)
	for _, rel := range staged {
		if err := atomicCopyFile(filepath.Join(stage, filepath.FromSlash(rel)), filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			return err
		}
	}
	_, _ = fmt.Fprintf(stdout, "Generated %d SVGs and PNGs.\n", len(records))
	return nil
}

func buildArtworkComposition(artworkDir string) (string, *font.Face, *harfbuzz.Font, error) {
	fontPath := filepath.Join(artworkDir, "GoogleSans-Bold.ttf")
	fontBytes, err := os.ReadFile(fontPath) //nolint:gosec // G304: repository font asset.
	if err != nil {
		return "", nil, nil, err
	}
	face, err := font.ParseTTF(bytes.NewReader(fontBytes))
	if err != nil {
		return "", nil, nil, fmt.Errorf("parse %s: %w", fontPath, err)
	}
	hbFont := harfbuzz.NewFont(face)
	logoB64, err := embeddedLogo(filepath.Join(artworkDir, "logo.png"))
	if err != nil {
		return "", nil, nil, err
	}
	titleSVG, err := lettering("fmind.dev", 615, 96, 1280, artworkBlue, face, hbFont)
	if err != nil {
		return "", nil, nil, err
	}
	subtitleSVG, err := lettering("AI Agents, MLOps & Security", 625, 366, 1225, artworkInk, face, hbFont)
	if err != nil {
		return "", nil, nil, err
	}
	art := fmt.Sprintf(
		`<rect x="10" y="10" width="1968" height="516" rx="48" fill=%q stroke=%q stroke-width="20"/>`+
			`<image x="71" y="29" width="480" height="480" href="data:image/png;base64,%s"/>%s%s`,
		artworkWhite,
		artworkBlue,
		logoB64,
		titleSVG,
		subtitleSVG,
	)
	return art, face, hbFont, nil
}

func renderArtworkVariants(ctx context.Context, resvgBin, art string, stageRel func(string) string) ([]artworkExportRecord, error) {
	records := make([]artworkExportRecord, 0, len(variants))
	for _, v := range variants {
		panel := v.panelGeometry()
		scale := panel[2] / artworkWidth
		content := fmt.Sprintf(
			`<rect width="%d" height="%d" fill=%q/><g transform="translate(%s %s) scale(%s)">%s</g>`,
			v.Width,
			v.Height,
			artworkWhite,
			fmtCoord(panel[0]),
			fmtCoord(panel[1]),
			fmtCoord(scale),
			art,
		)
		svgRel := v.Name + ".svg"
		pngRel := v.Name + ".png"
		svgPath := stageRel(svgRel)
		pngPath := stageRel(pngRel)
		if err := atomicWriteFile(svgPath, []byte(svgDocument(v.Width, v.Height, content))); err != nil {
			return nil, err
		}
		if err := renderSVGToPNG(ctx, resvgBin, svgPath, pngPath, artworkBG); err != nil {
			return nil, err
		}
		pngBytes, err := os.ReadFile(pngPath) //nolint:gosec // G304: staging file.
		if err != nil {
			return nil, err
		}
		records = append(records, artworkExportRecord{
			File:   pngRel,
			SVG:    svgRel,
			Width:  v.Width,
			Height: v.Height,
			Panel:  panel,
			Bytes:  len(pngBytes),
			SHA256: sha256Hex(pngBytes),
		})
	}
	return records, nil
}

func renderArtworkPreviews(
	ctx context.Context,
	resvgBin, artworkDir, stage, compPNG string,
	records []artworkExportRecord,
	face *font.Face,
	hbFont *harfbuzz.Font,
	stageRel func(string) string,
) error {
	if err := renderContactSheet(ctx, resvgBin, stage, records, face, hbFont); err != nil {
		return err
	}
	_ = stageRel(".cache/artworks/previews/all-variants.png")
	refCmp := stageRel(".cache/artworks/previews/reference-comparison.png")
	if err := appendVerticalPNG(filepath.Join(artworkDir, "reference-banner.png"), compPNG, refCmp, image.Rect(34, 114, 34+1988, 114+536)); err != nil {
		return err
	}
	if err := cropPNG(
		filepath.Join(stage, "banners/youtube.png"),
		stageRel(".cache/artworks/previews/youtube-mobile-crop.png"),
		image.Rect(508, 509, 508+1543, 509+422),
	); err != nil {
		return err
	}
	return cropPNG(
		filepath.Join(stage, "banners/reddit.png"),
		stageRel(".cache/artworks/previews/reddit-mobile-crop.png"),
		image.Rect(0, 78, 1920, 78+227),
	)
}

func writeArtworkManifest(artworkDir string, records []artworkExportRecord, dst string) error {
	inputs := make(map[string]string)
	entries, err := os.ReadDir(artworkDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		ext := filepath.Ext(entry.Name())
		if ext != ".png" && ext != ".ttf" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(artworkDir, entry.Name())) //nolint:gosec // G304: repository asset.
		if err != nil {
			return err
		}
		inputs[entry.Name()] = sha256Hex(data)
	}
	manifest := artworkManifest{Inputs: inputs, Exports: records}
	manifestBytes, err := json.Marshal(manifest, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	return atomicWriteFile(dst, append(manifestBytes, '\n'))
}
