package themeops

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/harfbuzz"
	"golang.org/x/image/draw"
)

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
	s := strconv.FormatFloat(v, 'f', 6, 64)
	if strings.ContainsRune(s, '.') {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "-0" {
		return "0"
	}
	return s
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

func lettering(text string, x, y, width float64, fill string, face *font.Face, hbFont *harfbuzz.Font) (string, error) {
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

func compareRGBA(a, b color.RGBA) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.G, b.G), cmp.Compare(a.B, b.B))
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
			return cmp.Or(cmp.Compare(channelVal(a.c, ch), channelVal(b.c, ch)), compareRGBA(a.c, b.c))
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
	slices.SortFunc(items, func(a, b colorBucket) int {
		return compareRGBA(a.c, b.c)
	})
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

func loadArtworkFont(repoRoot *os.Root) (*font.Face, *harfbuzz.Font, error) {
	const rel = "artworks/GoogleSans-Bold.ttf"
	fontBytes, err := readRegularFileInRoot(repoRoot, rel)
	if err != nil {
		return nil, nil, err
	}
	face, err := font.ParseTTF(bytes.NewReader(fontBytes))
	if err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	return face, harfbuzz.NewFont(face), nil
}

func embeddedLogoInRoot(repoRoot *os.Root, rel string) (string, error) {
	raw, err := readRegularFileInRoot(repoRoot, rel)
	if err != nil {
		return "", err
	}
	src, err := png.Decode(bytes.NewReader(raw))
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
	res, err := runCommandEnv(ctx, toolEnv(), filepath.Dir(svgPath), args, resvgTimeout)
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
	return atomicWriteFile(pngPath, encoded)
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
	return atomicWriteFile(dstPath, encoded)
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
	return atomicWriteFile(dstPath, encoded)
}

func renderContactSheet(ctx context.Context, resvgBin, stage string, records []artworkExportRecord, face *font.Face, hbFont *harfbuzz.Font) error {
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
			return err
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
		glyphs, err := lettering(label, labelX, labelY, labelW, "#202124", face, hbFont)
		if err != nil {
			return err
		}
		buf.WriteString(glyphs)
	}
	svgPath := filepath.Join(stage, ".cache/artworks/previews/all-variants.svg")
	pngPath := filepath.Join(stage, ".cache/artworks/previews/all-variants.png")
	if err := atomicWriteFile(svgPath, []byte(svgDocument(sheetW, sheetH, buf.String()))); err != nil {
		return err
	}
	return renderSVGToPNG(ctx, resvgBin, svgPath, pngPath, sheetBG)
}
