package themeops

import (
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
	repoRoot, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = repoRoot.Close() }()

	art, face, hbFont, err := buildArtworkComposition(repoRoot)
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
	if err := renderArtworkPreviews(ctx, resvgBin, repoRoot, stage, compPNG, records, face, hbFont, stageRel); err != nil {
		return err
	}
	artworkRoot, err := repoRoot.OpenRoot("artworks")
	if err != nil {
		return err
	}
	defer func() { _ = artworkRoot.Close() }()
	manifestRel := "artworks/manifest.json"
	if err := writeArtworkManifest(artworkRoot, records, filepath.Join(stage, filepath.FromSlash(manifestRel))); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	slices.Sort(staged)
	// Publish assets before the manifest so an interrupted write never leaves manifest digests ahead of disk.
	for _, rel := range staged {
		if err := atomicCopyToRoot(repoRoot, filepath.Join(stage, filepath.FromSlash(rel)), rel); err != nil {
			return err
		}
	}
	if err := atomicCopyToRoot(repoRoot, filepath.Join(stage, filepath.FromSlash(manifestRel)), manifestRel); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Generated %d SVGs and PNGs.\n", len(records))
	return nil
}

func buildArtworkComposition(repoRoot *os.Root) (string, *font.Face, *harfbuzz.Font, error) {
	face, hbFont, err := loadArtworkFont(repoRoot)
	if err != nil {
		return "", nil, nil, err
	}
	logoB64, err := embeddedLogoInRoot(repoRoot, "artworks/logo.png")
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

func (v artworkVariant) renderSVG(art string) []byte {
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
	return []byte(svgDocument(v.Width, v.Height, content))
}

func renderArtworkVariants(ctx context.Context, resvgBin, art string, stageRel func(string) string) ([]artworkExportRecord, error) {
	records := make([]artworkExportRecord, 0, len(variants))
	for _, v := range variants {
		panel := v.panelGeometry()
		svgRel := v.Name + ".svg"
		pngRel := v.Name + ".png"
		svgPath := stageRel(svgRel)
		pngPath := stageRel(pngRel)
		if err := atomicWriteFile(svgPath, v.renderSVG(art)); err != nil {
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
	resvgBin string,
	repoRoot *os.Root,
	stage, compPNG string,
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
	refCopy := filepath.Join(stage, "reference-banner.png")
	if err := atomicCopyFromRoot(repoRoot, "artworks/reference-banner.png", refCopy); err != nil {
		return err
	}
	if err := appendVerticalPNG(refCopy, compPNG, refCmp, image.Rect(34, 114, 34+1988, 114+536)); err != nil {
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

func writeArtworkManifest(artworkRoot *os.Root, records []artworkExportRecord, dst string) error {
	inputs := make(map[string]string)
	dir, err := artworkRoot.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	entries, err := dir.ReadDir(-1)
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
		data, err := readRegularFileInRoot(artworkRoot, entry.Name())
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
