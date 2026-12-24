package themeops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/harfbuzz"
	"golang.org/x/image/draw"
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

	// Variants defines every exported wallpaper and social banner layout.
	Variants = []ArtworkVariant{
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

// ArtworkVariant describes one rendered wallpaper or social banner.
type ArtworkVariant struct {
	Name     string
	Width    int
	Height   int
	Fraction float64
}

// PanelGeometry computes [x, y, panelWidth, panelHeight] matching artworks/manifest.json.
func (v ArtworkVariant) PanelGeometry() [4]float64 {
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

// ArtworkExportRecord matches an export record in artworks/manifest.json.
type ArtworkExportRecord struct {
	File   string     `json:"file"`
	SVG    string     `json:"svg"`
	Width  int        `json:"width"`
	Height int        `json:"height"`
	Panel  [4]float64 `json:"panel"`
	Bytes  int        `json:"bytes"`
	SHA256 string     `json:"sha256"`
}

// ArtworkManifest matches artworks/manifest.json.
type ArtworkManifest struct {
	Inputs  map[string]string     `json:"inputs"`
	Exports []ArtworkExportRecord `json:"exports"`
}

type bbox struct {
	set        bool
	minX, minY float64
	maxX, maxY float64
}

func (b *bbox) add(x, y float64) {
	if !b.set {
		b.minX, b.maxX = x, x
		b.minY, b.maxY = y, y
		b.set = true
		return
	}
	b.minX = min(b.minX, x)
	b.maxX = max(b.maxX, x)
	b.minY = min(b.minY, y)
	b.maxY = max(b.maxY, y)
}

func (b *bbox) addQuad(p0x, p0y, p1x, p1y, p2x, p2y float64) {
	b.add(p0x, p0y)
	b.add(p2x, p2y)
	evalAxis := func(p0, p1, p2 float64) (float64, bool) {
		denom := p0 - 2*p1 + p2
		if denom == 0 {
			return 0, false
		}
		t := (p0 - p1) / denom
		if t <= 0 || t >= 1 {
			return 0, false
		}
		return (1-t)*(1-t)*p0 + 2*(1-t)*t*p1 + t*t*p2, true
	}
	if x, ok := evalAxis(p0x, p1x, p2x); ok {
		b.minX = min(b.minX, x)
		b.maxX = max(b.maxX, x)
	}
	if y, ok := evalAxis(p0y, p1y, p2y); ok {
		b.minY = min(b.minY, y)
		b.maxY = max(b.maxY, y)
	}
}

func (b *bbox) addCubic(p0x, p0y, p1x, p1y, p2x, p2y, p3x, p3y float64) {
	b.add(p0x, p0y)
	b.add(p3x, p3y)
	// Sample interior extrema closely enough for tight vector bounds matching BoundsPen.
	for i := 1; i < 64; i++ {
		t := float64(i) / 64.0
		u := 1 - t
		x := u*u*u*p0x + 3*u*u*t*p1x + 3*u*t*t*p2x + t*t*t*p3x
		y := u*u*u*p0y + 3*u*u*t*p1y + 3*u*t*t*p2y + t*t*t*p3y
		b.add(x, y)
	}
}

func fmtCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func appendOutlineSVG(buf *strings.Builder, bounds *bbox, segs []font.Segment, ox, oy float64) {
	var curX, curY float64
	inContour := false
	for _, seg := range segs {
		switch seg.Op {
		case ot.SegmentOpMoveTo:
			if inContour {
				buf.WriteByte('Z')
			}
			curX = float64(seg.Args[0].X) + ox
			curY = float64(seg.Args[0].Y) + oy
			bounds.add(curX, curY)
			buf.WriteByte('M')
			buf.WriteString(fmtCoord(curX))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(curY))
			inContour = true
		case ot.SegmentOpLineTo:
			curX = float64(seg.Args[0].X) + ox
			curY = float64(seg.Args[0].Y) + oy
			bounds.add(curX, curY)
			buf.WriteByte('L')
			buf.WriteString(fmtCoord(curX))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(curY))
		case ot.SegmentOpQuadTo:
			cx := float64(seg.Args[0].X) + ox
			cy := float64(seg.Args[0].Y) + oy
			ex := float64(seg.Args[1].X) + ox
			ey := float64(seg.Args[1].Y) + oy
			bounds.addQuad(curX, curY, cx, cy, ex, ey)
			buf.WriteByte('Q')
			buf.WriteString(fmtCoord(cx))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(cy))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(ex))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(ey))
			curX, curY = ex, ey
		case ot.SegmentOpCubeTo:
			c1x := float64(seg.Args[0].X) + ox
			c1y := float64(seg.Args[0].Y) + oy
			c2x := float64(seg.Args[1].X) + ox
			c2y := float64(seg.Args[1].Y) + oy
			ex := float64(seg.Args[2].X) + ox
			ey := float64(seg.Args[2].Y) + oy
			bounds.addCubic(curX, curY, c1x, c1y, c2x, c2y, ex, ey)
			buf.WriteByte('C')
			buf.WriteString(fmtCoord(c1x))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(c1y))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(c2x))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(c2y))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(ex))
			buf.WriteByte(' ')
			buf.WriteString(fmtCoord(ey))
			curX, curY = ex, ey
		}
	}
	if inContour {
		buf.WriteByte('Z')
	}
}

// Lettering shapes text with HarfBuzz (OpenType GPOS kerning) and emits exact SVG glyph outlines.
func Lettering(text string, x, y, width float64, fill string, face *font.Face, hbFont *harfbuzz.Font) (string, error) {
	hbBuf := harfbuzz.NewBuffer()
	hbBuf.AddRunes([]rune(text), 0, -1)
	hbBuf.GuessSegmentProperties()
	hbBuf.Shape(hbFont, nil)

	var pathBuf strings.Builder
	var bounds bbox
	var cursor float64
	for i, info := range hbBuf.Info {
		pos := hbBuf.Pos[i]
		ox := cursor + float64(pos.XOffset)
		oy := float64(pos.YOffset)
		if data := face.GlyphData(info.Glyph); data != nil {
			if outline, ok := data.(font.GlyphOutline); ok {
				appendOutlineSVG(&pathBuf, &bounds, outline.Segments, ox, oy)
			}
		}
		cursor += float64(pos.XAdvance)
	}
	if !bounds.set || bounds.maxX <= bounds.minX {
		return "", fmt.Errorf("no glyph bounds produced for %q", text)
	}
	scale := width / (bounds.maxX - bounds.minX)
	return fmt.Sprintf(
		`<g aria-label=%q fill=%q transform="translate(%s %s) scale(%s %s)"><path d=%q/></g>`,
		html.EscapeString(text),
		fill,
		fmtCoord(x-bounds.minX*scale),
		fmtCoord(y+bounds.maxY*scale),
		fmtCoord(scale),
		fmtCoord(-scale),
		pathBuf.String(),
	), nil
}

func flattenToOpaqueRGBA(src image.Image, bg color.RGBA) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
	return dst
}

func encodeOpaquePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readPNG(path string) (image.Image, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: callers pass controlled artwork paths.
	if err != nil {
		return nil, err
	}
	return png.Decode(bytes.NewReader(data))
}

type colorBucket struct {
	c color.RGBA
	n int
}

type colorBox struct {
	items []colorBucket
	ch    int
	span  int
	total int
}

func makeColorBox(items []colorBucket) colorBox {
	minR, maxR := 255, 0
	minG, maxG := 255, 0
	minB, maxB := 255, 0
	total := 0
	for _, it := range items {
		minR, maxR = min(minR, int(it.c.R)), max(maxR, int(it.c.R))
		minG, maxG = min(minG, int(it.c.G)), max(maxG, int(it.c.G))
		minB, maxB = min(minB, int(it.c.B)), max(maxB, int(it.c.B))
		total += it.n
	}
	ch, span := 0, maxR-minR
	if gSpan := maxG - minG; gSpan > span {
		ch, span = 1, gSpan
	}
	if bSpan := maxB - minB; bSpan > span {
		ch, span = 2, bSpan
	}
	return colorBox{items: items, ch: ch, span: span, total: total}
}

func channelVal(c color.RGBA, ch int) int {
	switch ch {
	case 0:
		return int(c.R)
	case 1:
		return int(c.G)
	default:
		return int(c.B)
	}
}

func boxMeanColor(box colorBox) color.RGBA {
	var sumR, sumG, sumB int64
	for _, it := range box.items {
		w := int64(it.n)
		sumR += int64(it.c.R) * w
		sumG += int64(it.c.G) * w
		sumB += int64(it.c.B) * w
	}
	tot := int64(box.total)
	r, g, b := uint8(sumR/tot), uint8(sumG/tot), uint8(sumB/tot) //nolint:gosec // G115: weighted mean of uint8 channels stays in [0, 255].
	if absDiff(r, artworkBG.R) <= 3 && absDiff(g, artworkBG.G) <= 3 && absDiff(b, artworkBG.B) <= 3 {
		return artworkBG
	}
	return color.RGBA{R: r, G: g, B: b, A: 0xff}
}

func absDiff(a, b uint8) uint8 {
	if a >= b {
		return a - b
	}
	return b - a
}

func splitColorBoxes(boxes []colorBox) []colorBox {
	const maxColors = 256
	for len(boxes) < maxColors {
		bestIdx := -1
		bestScore := 0
		for i, bx := range boxes {
			if len(bx.items) < 2 || bx.span == 0 {
				continue
			}
			if score := bx.span * bx.span * bx.total; score > bestScore {
				bestScore = score
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			break
		}
		bx := boxes[bestIdx]
		ch := bx.ch
		slices.SortFunc(bx.items, func(a, b colorBucket) int {
			return channelVal(a.c, ch) - channelVal(b.c, ch)
		})
		acc, cut := 0, 1
		half := bx.total / 2
		for i := range len(bx.items) - 1 {
			acc += bx.items[i].n
			cut = i + 1
			if acc >= half {
				break
			}
		}
		boxes[bestIdx] = makeColorBox(bx.items[:cut])
		boxes = append(boxes, makeColorBox(bx.items[cut:]))
	}
	return boxes
}

func quantizeToPaletted256(src *image.RGBA) *image.Paletted {
	b := src.Bounds()
	// Group at 5-bit channel precision to merge 1-bit off-white background grain before median-cut.
	type key5 uint16
	buckets := make(map[key5]colorBucket, 512)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.RGBAAt(x, y)
			c.A = 0xff
			k := key5(uint16(c.R>>3)<<10 | uint16(c.G>>3)<<5 | uint16(c.B>>3))
			prev := buckets[k]
			if prev.n == 0 {
				prev.c = c
			}
			prev.n++
			buckets[k] = prev
		}
	}
	items := make([]colorBucket, 0, len(buckets))
	for _, it := range buckets {
		items = append(items, it)
	}
	boxes := splitColorBoxes([]colorBox{makeColorBox(items)})
	pal := make(color.Palette, len(boxes))
	for i, bx := range boxes {
		pal[i] = boxMeanColor(bx)
	}
	cache := make(map[color.RGBA]uint8, len(buckets))
	dst := image.NewPaletted(image.Rect(0, 0, b.Dx(), b.Dy()), pal)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.RGBAAt(x, y)
			c.A = 0xff
			if absDiff(c.R, artworkBG.R) <= 3 && absDiff(c.G, artworkBG.G) <= 3 && absDiff(c.B, artworkBG.B) <= 3 {
				c = artworkBG
			}
			idx, ok := cache[c]
			if !ok {
				if p := pal.Index(c); p >= 0 && p < 256 {
					idx = uint8(p)
				}
				cache[c] = idx
			}
			dst.SetColorIndex(x-b.Min.X, y-b.Min.Y, idx)
		}
	}
	return dst
}

func embeddedLogo(logoPath string) (string, error) {
	src, err := readPNG(logoPath)
	if err != nil {
		return "", err
	}
	flat := flattenToOpaqueRGBA(src, artworkBG)
	dst := image.NewRGBA(image.Rect(0, 0, logoEmbedSize, logoEmbedSize))
	draw.CatmullRom.Scale(dst, dst.Bounds(), flat, flat.Bounds(), draw.Src, nil)
	encoded, err := encodeOpaquePNG(quantizeToPaletted256(dst))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encoded), nil
}

func svgDocument(width, height int, content string) string {
	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+
			`<title>fmind.dev — AI Agents, MLOps &amp; Security</title>%s</svg>`,
		width,
		height,
		width,
		height,
		content,
	)
}

func renderSVGToPNG(ctx context.Context, resvgBin, svgPath, pngPath string, bg color.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(pngPath), 0o750); err != nil {
		return err
	}
	rawPath := pngPath + ".raw.png"
	defer func() { _ = os.Remove(rawPath) }()
	args := []string{resvgBin, "--background", fmt.Sprintf("#%02x%02x%02x", bg.R, bg.G, bg.B), svgPath, rawPath}
	res, err := runDesignOS(ctx, filepath.Dir(svgPath), args, resvgTimeout)
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		return formatCmdFailure("resvg", args[1:], res.ExitCode, res.Stderr, res.Stdout)
	}
	decoded, err := readPNG(rawPath)
	if err != nil {
		return err
	}
	encoded, err := encodeOpaquePNG(flattenToOpaqueRGBA(decoded, bg))
	if err != nil {
		return err
	}
	return AtomicWriteFile(pngPath, encoded, 0o644)
}

func cropPNG(srcPath, dstPath string, rect image.Rectangle) error {
	src, err := readPNG(srcPath)
	if err != nil {
		return err
	}
	flat := flattenToOpaqueRGBA(src, artworkBG)
	dst := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	draw.Draw(dst, dst.Bounds(), flat, rect.Min, draw.Src)
	encoded, err := encodeOpaquePNG(dst)
	if err != nil {
		return err
	}
	return AtomicWriteFile(dstPath, encoded, 0o644)
}

func appendVerticalPNG(topPath, bottomPath, dstPath string, topCrop image.Rectangle) error {
	topSrc, err := readPNG(topPath)
	if err != nil {
		return err
	}
	bottomSrc, err := readPNG(bottomPath)
	if err != nil {
		return err
	}
	topFlat := flattenToOpaqueRGBA(topSrc, artworkBG)
	bottomFlat := flattenToOpaqueRGBA(bottomSrc, artworkBG)
	w := max(topCrop.Dx(), bottomFlat.Bounds().Dx())
	h := topCrop.Dy() + bottomFlat.Bounds().Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: artworkBG}, image.Point{}, draw.Src)
	draw.Draw(dst, image.Rect(0, 0, topCrop.Dx(), topCrop.Dy()), topFlat, topCrop.Min, draw.Src)
	draw.Draw(dst, image.Rect(0, topCrop.Dy(), bottomFlat.Bounds().Dx(), h), bottomFlat, image.Point{}, draw.Src)
	encoded, err := encodeOpaquePNG(dst)
	if err != nil {
		return err
	}
	return AtomicWriteFile(dstPath, encoded, 0o644)
}

func renderContactSheet(ctx context.Context, resvgBin, stage string, records []ArtworkExportRecord, face *font.Face, hbFont *harfbuzz.Font) (string, error) {
	const (
		cols    = 2
		cellW   = 484
		cellH   = 336
		imgMaxW = 460.0
		imgMaxH = 280.0
		padX    = 12.0
		padTop  = 12.0
	)
	rows := (len(records) + cols - 1) / cols
	sheetW := cols * cellW
	sheetH := rows * cellH
	sheetBG := color.RGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff}

	var buf strings.Builder
	fmt.Fprintf(&buf, `<rect width="%d" height="%d" fill="#e8e8e8"/>`, sheetW, sheetH)
	for i, rec := range records {
		col := i % cols
		row := i / cols
		cx := float64(col * cellW)
		cy := float64(row * cellH)
		pngData, err := os.ReadFile(filepath.Join(stage, filepath.FromSlash(rec.File))) //nolint:gosec // G304: staging path.
		if err != nil {
			return "", err
		}
		fitScale := min(imgMaxW/float64(rec.Width), imgMaxH/float64(rec.Height))
		iw := float64(rec.Width) * fitScale
		ih := float64(rec.Height) * fitScale
		ix := cx + padX + (imgMaxW-iw)/2
		iy := cy + padTop + (imgMaxH-ih)/2
		fmt.Fprintf(
			&buf,
			`<image x="%s" y="%s" width="%s" height="%s" href="data:image/png;base64,%s"/>`,
			fmtCoord(ix),
			fmtCoord(iy),
			fmtCoord(iw),
			fmtCoord(ih),
			base64.StdEncoding.EncodeToString(pngData),
		)
		label := filepath.Base(rec.File)
		labelW := min(float64(len(label))*8.5, imgMaxW)
		labelX := cx + (cellW-labelW)/2
		labelY := cy + padTop + imgMaxH + 14
		glyphs, err := Lettering(label, labelX, labelY, labelW, "#202124", face, hbFont)
		if err != nil {
			return "", err
		}
		buf.WriteString(glyphs)
	}
	svgPath := filepath.Join(stage, "artworks/previews/all-variants.svg")
	pngPath := filepath.Join(stage, "artworks/previews/all-variants.png")
	if err := AtomicWriteFile(svgPath, []byte(svgDocument(sheetW, sheetH, buf.String())), 0o644); err != nil {
		return "", err
	}
	if err := renderSVGToPNG(ctx, resvgBin, svgPath, pngPath, sheetBG); err != nil {
		return "", err
	}
	return pngPath, nil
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

	staged := make([]string, 0, len(Variants)*2+6)
	stageRel := func(rel string) string {
		staged = append(staged, rel)
		return filepath.Join(stage, filepath.FromSlash(rel))
	}

	masterPath := stageRel("artworks/composition.svg")
	if err := AtomicWriteFile(masterPath, []byte(svgDocument(artworkWidth, artworkHeight, art)), 0o644); err != nil {
		return err
	}
	compPNG := stageRel("artworks/previews/composition.png")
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
		if err := AtomicCopyFile(filepath.Join(stage, filepath.FromSlash(rel)), filepath.Join(root, filepath.FromSlash(rel))); err != nil {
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
	titleSVG, err := Lettering("fmind.dev", 615, 96, 1280, artworkBlue, face, hbFont)
	if err != nil {
		return "", nil, nil, err
	}
	subtitleSVG, err := Lettering("AI Agents, MLOps & Security", 625, 366, 1225, artworkInk, face, hbFont)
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

func renderArtworkVariants(ctx context.Context, resvgBin, art string, stageRel func(string) string) ([]ArtworkExportRecord, error) {
	records := make([]ArtworkExportRecord, 0, len(Variants))
	for _, v := range Variants {
		panel := v.PanelGeometry()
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
		if err := AtomicWriteFile(svgPath, []byte(svgDocument(v.Width, v.Height, content)), 0o644); err != nil {
			return nil, err
		}
		if err := renderSVGToPNG(ctx, resvgBin, svgPath, pngPath, artworkBG); err != nil {
			return nil, err
		}
		pngBytes, err := os.ReadFile(pngPath) //nolint:gosec // G304: staging file.
		if err != nil {
			return nil, err
		}
		records = append(records, ArtworkExportRecord{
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
	records []ArtworkExportRecord,
	face *font.Face,
	hbFont *harfbuzz.Font,
	stageRel func(string) string,
) error {
	if _, err := renderContactSheet(ctx, resvgBin, stage, records, face, hbFont); err != nil {
		return err
	}
	_ = stageRel("artworks/previews/all-variants.png")
	refCmp := stageRel("artworks/previews/reference-comparison.png")
	if err := appendVerticalPNG(filepath.Join(artworkDir, "reference-banner.png"), compPNG, refCmp, image.Rect(34, 114, 34+1988, 114+536)); err != nil {
		return err
	}
	if err := cropPNG(
		filepath.Join(stage, "banners/youtube.png"),
		stageRel("artworks/previews/youtube-mobile-crop.png"),
		image.Rect(508, 509, 508+1543, 509+422),
	); err != nil {
		return err
	}
	return cropPNG(
		filepath.Join(stage, "banners/reddit.png"),
		stageRel("artworks/previews/reddit-mobile-crop.png"),
		image.Rect(0, 78, 1920, 78+227),
	)
}

func writeArtworkManifest(artworkDir string, records []ArtworkExportRecord, dst string) error {
	inputs := make(map[string]string)
	entries, err := os.ReadDir(artworkDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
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
	manifest := ArtworkManifest{Inputs: inputs, Exports: records}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWriteFile(dst, append(manifestBytes, '\n'), 0o644)
}
