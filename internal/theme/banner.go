package theme

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// Canonical README SVG banner dimensions and card frame attributes.
const (
	BannerWidth          = "1988"
	BannerHeight         = "536"
	BannerViewBox        = "0 0 1988 536"
	BannerCardX          = "10"
	BannerCardY          = "10"
	BannerCardWidth      = "1968"
	BannerCardHeight     = "516"
	BannerCardRX         = "48"
	BannerCardFill       = "#ffffff"
	BannerCardStroke     = "#174ea6"
	BannerCardStrokeWide = "20"
)

// AuditBannerSVG validates one README SVG banner against the canonical Fmind
// dimensions, transparent outer canvas, rounded white card, accessibility tags,
// and outlined-path typography rules.
func AuditBannerSVG(rel string, data []byte) []AuditFinding {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var (
		findings   []AuditFinding
		sawRoot    bool
		hasTitle   bool
		hasDesc    bool
		hasCard    bool
		inTitle    bool
		inDesc     bool
		titleText  strings.Builder
		descText   strings.Builder
		hasTextTag bool
	)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return []AuditFinding{{Path: rel, Value: "xml", Reason: "invalid SVG XML: " + err.Error()}}
		}
		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			if !sawRoot {
				sawRoot = true
				findings = append(findings, checkBannerRoot(rel, local, attrMap(t.Attr))...)
				continue
			}
			switch local {
			case "title":
				inTitle = true
			case "desc":
				inDesc = true
			case "text", "tspan":
				hasTextTag = true
			case "rect":
				attrs := attrMap(t.Attr)
				if isOpaqueFullBleedRect(attrs) {
					findings = append(findings, AuditFinding{
						Path:   rel,
						Value:  "rect",
						Reason: "banner outer canvas must stay transparent (remove full-bleed background rect)",
					})
				}
				if isCanonicalBannerCard(attrs) {
					hasCard = true
				}
			}
		case xml.EndElement:
			switch strings.ToLower(t.Name.Local) {
			case "title":
				if inTitle && strings.TrimSpace(titleText.String()) != "" {
					hasTitle = true
				}
				inTitle = false
			case "desc":
				if inDesc && strings.TrimSpace(descText.String()) != "" {
					hasDesc = true
				}
				inDesc = false
			}
		case xml.CharData:
			if inTitle {
				titleText.Write(t)
			}
			if inDesc {
				descText.Write(t)
			}
		}
	}
	if !sawRoot {
		return []AuditFinding{{Path: rel, Value: "svg", Reason: "missing <svg> root element"}}
	}
	if !hasTitle {
		findings = append(findings, AuditFinding{Path: rel, Value: "<title>", Reason: "banner SVG must include a non-empty <title>"})
	}
	if !hasDesc {
		findings = append(findings, AuditFinding{Path: rel, Value: "<desc>", Reason: "banner SVG must include a non-empty <desc>"})
	}
	if !hasCard {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Value:  "<rect>",
			Reason: "banner SVG must include canonical rounded white card (x=10 y=10 width=1968 height=516 rx=48 fill=#FFFFFF stroke=#174EA6 stroke-width=20)",
		})
	}
	if hasTextTag {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Value:  "<text>",
			Reason: "banner SVG typography must use outlined vector <path> glyphs instead of <text>",
		})
	}
	return findings
}

func attrMap(attrs []xml.Attr) map[string]string {
	m := make(map[string]string, len(attrs))
	for _, a := range attrs {
		m[strings.ToLower(a.Name.Local)] = strings.TrimSpace(a.Value)
	}
	return m
}

func checkBannerRoot(rel, local string, attrs map[string]string) []AuditFinding {
	if local != "svg" {
		return []AuditFinding{{Path: rel, Value: local, Reason: "SVG root element must be <svg>"}}
	}
	var findings []AuditFinding
	if attrs["width"] != BannerWidth || attrs["height"] != BannerHeight {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Value:  attrs["width"] + "x" + attrs["height"],
			Reason: "banner SVG dimensions must be 1988x536",
		})
	}
	if attrs["viewbox"] != BannerViewBox {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Value:  attrs["viewbox"],
			Reason: "banner SVG viewBox must be \"0 0 1988 536\"",
		})
	}
	if attrs["role"] != "img" {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Value:  attrs["role"],
			Reason: "banner SVG root must set role=\"img\"",
		})
	}
	labeled := strings.Fields(attrs["aria-labelledby"])
	hasTitleRef, hasDescRef := false, false
	for _, f := range labeled {
		if f == "title" {
			hasTitleRef = true
		}
		if f == "desc" {
			hasDescRef = true
		}
	}
	if !hasTitleRef || !hasDescRef {
		findings = append(findings, AuditFinding{
			Path:   rel,
			Value:  attrs["aria-labelledby"],
			Reason: "banner SVG root must set aria-labelledby=\"title desc\"",
		})
	}
	return findings
}

func isOpaqueFullBleedRect(attrs map[string]string) bool {
	fill := strings.ToLower(attrs["fill"])
	if fill == "" || fill == "none" || fill == "transparent" {
		return false
	}
	x, y := attrs["x"], attrs["y"]
	return (x == "" || x == "0") && (y == "" || y == "0") && attrs["width"] == BannerWidth && attrs["height"] == BannerHeight
}

func isCanonicalBannerCard(attrs map[string]string) bool {
	return attrs["x"] == BannerCardX &&
		attrs["y"] == BannerCardY &&
		attrs["width"] == BannerCardWidth &&
		attrs["height"] == BannerCardHeight &&
		attrs["rx"] == BannerCardRX &&
		strings.EqualFold(attrs["fill"], BannerCardFill) &&
		strings.EqualFold(attrs["stroke"], BannerCardStroke) &&
		attrs["stroke-width"] == BannerCardStrokeWide
}
