package themeops

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
	"strings"

	"howett.net/plist"
)

func buildTerminalFiles(p paletteSpec) ([]generatedFile, error) {
	vhsData, err := renderVHS(p)
	if err != nil {
		return nil, err
	}
	itermData, err := renderIterm2(p)
	if err != nil {
		return nil, err
	}
	termAppData, err := renderTerminalApp(p)
	if err != nil {
		return nil, err
	}
	return []generatedFile{
		{relPath: "themes/ghostty/fmind", data: renderGhostty(p)},
		{relPath: "themes/alacritty/fmind.toml", data: renderAlacritty(p)},
		{relPath: "themes/kitty/fmind.conf", data: renderKitty(p)},
		{relPath: "themes/warp/fmind.yaml", data: renderWarp(p)},
		{relPath: "themes/wezterm/fmind.toml", data: renderWezterm(p)},
		{relPath: "themes/vhs/fmind.tape", data: vhsData},
		{relPath: "themes/iterm2/fmind.itermcolors", data: itermData},
		{relPath: "themes/terminal-app/fmind.terminal", data: termAppData},
	}, nil
}

func renderGhostty(p paletteSpec) []byte {
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	fmt.Fprintf(&b, "# https://ghostty.org/docs/config/reference\n")
	fmt.Fprintf(&b, "background = %s\n", p.c("canvas"))
	fmt.Fprintf(&b, "foreground = %s\n", p.c("foreground"))
	fmt.Fprintf(&b, "cursor-color = %s\n", p.c("focus"))
	fmt.Fprintf(&b, "cursor-text = %s\n", p.c("foreground"))
	fmt.Fprintf(&b, "background-opacity = 1\n")
	fmt.Fprintf(&b, "selection-background = %s\n", p.c("selection"))
	fmt.Fprintf(&b, "selection-foreground = %s\n", p.c("foreground"))
	fmt.Fprintf(&b, "# Text slots use dark shades; bright slots retain the same readable foregrounds.\n")
	fmt.Fprintf(&b, "# Adjust otherwise unreadable ANSI foreground/background combinations.\n")
	fmt.Fprintf(&b, "minimum-contrast = 4.5\n")
	fmt.Fprintf(&b, "# Faint (SGR 2) text is drawn at this opacity; 0.65 keeps %s at 5:1 on white.\n", p.c("foreground"))
	fmt.Fprintf(&b, "# minimum-contrast ignores opacity, so it cannot lift faint text. Ghostty 1.2.0+.\n")
	fmt.Fprintf(&b, "faint-opacity = 0.65\n")
	for i, hexVal := range p.ansi {
		fmt.Fprintf(&b, "palette = %d=%s\n", i, hexVal)
	}
	return []byte(b.String())
}

func renderAlacritty(p paletteSpec) []byte {
	var b strings.Builder
	slotNames := [8]string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}
	b.WriteString(generatedHashHeader)
	fmt.Fprintf(&b, "# https://alacritty.org/config-alacritty.html#colors\n")
	fmt.Fprintf(&b, "[colors.primary]\nbackground = %q\nforeground = %q\ndim_foreground = %q\nbright_foreground = %q\n\n",
		p.c("canvas"), p.c("foreground"), p.c("muted"), p.c("foreground"))
	fmt.Fprintf(&b, "[colors.cursor]\ntext = %q\ncursor = %q\n\n", p.c("foreground"), p.c("focus"))
	fmt.Fprintf(&b, "[colors.vi_mode_cursor]\ntext = %q\ncursor = %q\n\n", p.c("foreground"), p.c("highlight"))
	fmt.Fprintf(&b, "[colors.selection]\ntext = %q\nbackground = %q\n\n", p.c("foreground"), p.c("selection"))
	fmt.Fprintf(&b, "[colors.search.matches]\nforeground = %q\nbackground = %q\n\n", p.c("foreground"), p.c("warning-surface"))
	fmt.Fprintf(&b, "[colors.search.focused_match]\nforeground = %q\nbackground = %q\n\n", p.c("foreground"), p.c("highlight"))
	fmt.Fprintf(&b, "[colors.hints.start]\nforeground = %q\nbackground = %q\n\n", p.c("foreground"), p.c("highlight"))
	fmt.Fprintf(&b, "[colors.hints.end]\nforeground = %q\nbackground = %q\n\n", p.c("foreground"), p.c("selection"))
	fmt.Fprintf(&b, "[colors.footer_bar]\nforeground = %q\nbackground = %q\n\n", p.c("foreground"), p.c("panel"))
	b.WriteString("[colors.normal]\n")
	for i, name := range slotNames {
		fmt.Fprintf(&b, "%s = %q\n", name, p.ansi[i])
	}
	b.WriteString("\n[colors.bright]\n")
	for i, name := range slotNames {
		fmt.Fprintf(&b, "%s = %q\n", name, p.ansi[i+8])
	}
	b.WriteString("\n[colors.dim]\n")
	for i, name := range slotNames {
		val := p.ansi[i]
		if i == 0 || i == 7 {
			val = p.c("muted")
		}
		fmt.Fprintf(&b, "%s = %q\n", name, val)
	}
	return []byte(b.String())
}

func renderKitty(p paletteSpec) []byte {
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	fmt.Fprintf(&b, "# https://sw.kovidgoyal.net/kitty/conf/#color-scheme\n")
	fmt.Fprintf(&b, "background %s\n", p.c("canvas"))
	fmt.Fprintf(&b, "foreground %s\n", p.c("foreground"))
	fmt.Fprintf(&b, "cursor %s\n", p.c("focus"))
	fmt.Fprintf(&b, "cursor_text_color %s\n", p.c("foreground"))
	fmt.Fprintf(&b, "selection_foreground %s\n", p.c("foreground"))
	fmt.Fprintf(&b, "selection_background %s\n", p.c("selection"))
	fmt.Fprintf(&b, "active_border_color %s\n", p.c("primary"))
	fmt.Fprintf(&b, "inactive_border_color %s\n", p.c("separator"))
	fmt.Fprintf(&b, "bell_border_color %s\n", p.c("warning-accent"))
	fmt.Fprintf(&b, "active_tab_foreground %s\n", p.c("foreground"))
	fmt.Fprintf(&b, "active_tab_background %s\n", p.c("highlight"))
	fmt.Fprintf(&b, "active_tab_font_style bold\n")
	fmt.Fprintf(&b, "inactive_tab_foreground %s\n", p.c("muted"))
	fmt.Fprintf(&b, "inactive_tab_background %s\n", p.c("panel"))
	fmt.Fprintf(&b, "inactive_tab_font_style normal\n")
	fmt.Fprintf(&b, "tab_bar_background %s\n", p.c("panel"))
	fmt.Fprintf(&b, "url_color %s\n", p.c("primary"))
	fmt.Fprintf(&b, "mark1_foreground %s\nmark1_background %s\n", p.c("foreground"), p.c("warning-surface"))
	fmt.Fprintf(&b, "mark2_foreground %s\nmark2_background %s\n", p.c("foreground"), p.c("success-surface"))
	fmt.Fprintf(&b, "mark3_foreground %s\nmark3_background %s\n", p.c("foreground"), p.c("error-surface"))
	for i, hexVal := range p.ansi {
		fmt.Fprintf(&b, "color%d %s\n", i, hexVal)
	}
	return []byte(b.String())
}

func renderWarp(p paletteSpec) []byte {
	slotNames := [8]string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	fmt.Fprintf(&b, "# https://docs.warp.dev/terminal/appearance/custom-themes\n")
	fmt.Fprintf(&b, "name: Fmind\naccent: '%s'\ncursor: '%s'\nbackground: '%s'\nforeground: '%s'\ndetails: lighter\n",
		p.c("primary"), p.c("focus"), p.c("canvas"), p.c("foreground"))
	b.WriteString("terminal_colors:\n  normal:\n")
	for i, name := range slotNames {
		fmt.Fprintf(&b, "    %s: '%s'\n", name, p.ansi[i])
	}
	b.WriteString("  bright:\n")
	for i, name := range slotNames {
		fmt.Fprintf(&b, "    %s: '%s'\n", name, p.ansi[i+8])
	}
	return []byte(b.String())
}

func renderWezterm(p paletteSpec) []byte {
	quoteList := func(vals [8]string) string {
		parts := make([]string, 8)
		for i, v := range vals {
			parts[i] = strconv.Quote(v)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	var normal, bright [8]string
	copy(normal[:], p.ansi[:8])
	copy(bright[:], p.ansi[8:])
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	fmt.Fprintf(&b, "# https://wezterm.org/config/appearance.html#defining-your-own-color-schemes\n")
	fmt.Fprintf(&b, "[metadata]\nname = \"fmind\"\nauthor = \"Fmind\"\n\n")
	fmt.Fprintf(&b, "[colors]\nforeground = %q\nbackground = %q\ncursor_bg = %q\ncursor_fg = %q\ncursor_border = %q\nselection_fg = %q\nselection_bg = %q\nscrollbar_thumb = %q\nsplit = %q\n",
		p.c("foreground"), p.c("canvas"), p.c("focus"), p.c("foreground"), p.c("focus"),
		p.c("foreground"), p.c("selection"), p.c("muted"), p.c("separator"))
	fmt.Fprintf(&b, "ansi = %s\nbrights = %s\n", quoteList(normal), quoteList(bright))
	fmt.Fprintf(&b, "copy_mode_active_highlight_bg = { Color = %q }\ncopy_mode_active_highlight_fg = { Color = %q }\n", p.c("highlight"), p.c("foreground"))
	fmt.Fprintf(&b, "copy_mode_inactive_highlight_bg = { Color = %q }\ncopy_mode_inactive_highlight_fg = { Color = %q }\n", p.c("warning-surface"), p.c("foreground"))
	fmt.Fprintf(&b, "quick_select_label_bg = { Color = %q }\nquick_select_label_fg = { Color = %q }\n", p.c("highlight"), p.c("foreground"))
	fmt.Fprintf(&b, "quick_select_match_bg = { Color = %q }\nquick_select_match_fg = { Color = %q }\n\n", p.c("warning-surface"), p.c("foreground"))
	fmt.Fprintf(&b, "[colors.tab_bar]\nbackground = %q\ninactive_tab_edge = %q\n\n", p.c("panel"), p.c("separator"))
	fmt.Fprintf(&b, "[colors.tab_bar.active_tab]\nfg_color = %q\nbg_color = %q\nintensity = \"Bold\"\nitalic = false\n\n", p.c("foreground"), p.c("highlight"))
	fmt.Fprintf(&b, "[colors.tab_bar.inactive_tab]\nfg_color = %q\nbg_color = %q\nitalic = false\n\n", p.c("muted"), p.c("panel"))
	fmt.Fprintf(&b, "[colors.tab_bar.inactive_tab_hover]\nfg_color = %q\nbg_color = %q\nitalic = false\n\n", p.c("foreground"), p.c("selection"))
	fmt.Fprintf(&b, "[colors.tab_bar.new_tab]\nfg_color = %q\nbg_color = %q\n\n", p.c("primary"), p.c("panel"))
	fmt.Fprintf(&b, "[colors.tab_bar.new_tab_hover]\nfg_color = %q\nbg_color = %q\n", p.c("foreground"), p.c("selection"))
	return []byte(b.String())
}

type vhsThemeSpec struct {
	Name          string `json:"name"`
	Background    string `json:"background"`
	Foreground    string `json:"foreground"`
	Cursor        string `json:"cursor"`
	CursorAccent  string `json:"cursorAccent"`
	Selection     string `json:"selection"`
	Black         string `json:"black"`
	Red           string `json:"red"`
	Green         string `json:"green"`
	Yellow        string `json:"yellow"`
	Blue          string `json:"blue"`
	Magenta       string `json:"magenta"`
	Cyan          string `json:"cyan"`
	White         string `json:"white"`
	BrightBlack   string `json:"brightBlack"`
	BrightRed     string `json:"brightRed"`
	BrightGreen   string `json:"brightGreen"`
	BrightYellow  string `json:"brightYellow"`
	BrightBlue    string `json:"brightBlue"`
	BrightMagenta string `json:"brightMagenta"`
	BrightCyan    string `json:"brightCyan"`
	BrightWhite   string `json:"brightWhite"`
}

func renderVHS(p paletteSpec) ([]byte, error) {
	spec := vhsThemeSpec{
		Name:          "fmind",
		Background:    p.c("canvas"),
		Foreground:    p.c("foreground"),
		Cursor:        p.c("focus"),
		CursorAccent:  p.c("foreground"),
		Selection:     p.c("selection"),
		Black:         p.ansi[0],
		Red:           p.ansi[1],
		Green:         p.ansi[2],
		Yellow:        p.ansi[3],
		Blue:          p.ansi[4],
		Magenta:       p.ansi[5],
		Cyan:          p.ansi[6],
		White:         p.ansi[7],
		BrightBlack:   p.ansi[8],
		BrightRed:     p.ansi[9],
		BrightGreen:   p.ansi[10],
		BrightYellow:  p.ansi[11],
		BrightBlue:    p.ansi[12],
		BrightMagenta: p.ansi[13],
		BrightCyan:    p.ansi[14],
		BrightWhite:   p.ansi[15],
	}
	raw, err := json.Marshal(spec, jsontext.SpaceAfterColon(true), jsontext.SpaceAfterComma(true))
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "%s# https://github.com/charmbracelet/vhs\n# Load with: Source fmind.tape\nSet Theme %s\n", generatedHashHeader, raw), nil
}

func fmtPlistFloat(v float64) string {
	if v == 0 {
		return "0.0"
	}
	if v == 1 {
		return "1.0"
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func renderIterm2(p paletteSpec) ([]byte, error) {
	type entry struct {
		key string
		hex string
	}
	entries := make([]entry, 0, 25)
	for i, hexVal := range p.ansi {
		entries = append(entries, entry{key: fmt.Sprintf("Ansi %d Color", i), hex: hexVal})
	}
	entries = append(entries,
		entry{key: "Background Color", hex: p.c("canvas")},
		entry{key: "Foreground Color", hex: p.c("foreground")},
		entry{key: "Bold Color", hex: p.c("foreground")},
		entry{key: "Cursor Color", hex: p.c("focus")},
		entry{key: "Cursor Text Color", hex: p.c("foreground")},
		entry{key: "Selection Color", hex: p.c("selection")},
		entry{key: "Selected Text Color", hex: p.c("foreground")},
		entry{key: "Link Color", hex: p.c("primary")},
		entry{key: "Match Background Color", hex: p.c("warning-surface")},
	)
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString(generatedXMLHeader)
	b.WriteString("<!-- https://iterm2.com/documentation-preferences-profiles-colors.html -->\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	for _, e := range entries {
		r, g, bl, err := hexFloats(e.hex)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "\t<key>%s</key>\n\t<dict>\n\t\t<key>Color Space</key>\n\t\t<string>sRGB</string>\n\t\t<key>Red Component</key>\n\t\t<real>%s</real>\n\t\t<key>Green Component</key>\n\t\t<real>%s</real>\n\t\t<key>Blue Component</key>\n\t\t<real>%s</real>\n\t</dict>\n",
			e.key, fmtPlistFloat(r), fmtPlistFloat(g), fmtPlistFloat(bl))
	}
	b.WriteString("</dict>\n</plist>\n")
	return []byte(b.String()), nil
}

type nsColorObject struct {
	Class        plist.UID `plist:"$class"`
	NSColorSpace int       `plist:"NSColorSpace"`
	NSRGB        []byte    `plist:"NSRGB"`
}

type nsColorClass struct {
	Classes   []string `plist:"$classes"`
	Classname string   `plist:"$classname"`
}

type nsColorTop struct {
	Root plist.UID `plist:"root"`
}

type nsColorArchive struct {
	Archiver string     `plist:"$archiver"`
	Objects  []any      `plist:"$objects"`
	Top      nsColorTop `plist:"$top"`
	Version  int        `plist:"$version"`
}

func encodeNSColorBase64(hexVal string) (string, error) {
	r, g, b, err := hexFloats(hexVal)
	if err != nil {
		return "", err
	}
	arch := nsColorArchive{
		Archiver: "NSKeyedArchiver",
		Objects: []any{
			"$null",
			nsColorObject{
				Class:        plist.UID(2),
				NSColorSpace: 1,
				NSRGB:        fmt.Appendf(nil, "%.9f %.9f %.9f\x00", r, g, b),
			},
			nsColorClass{
				Classes:   []string{"NSColor", "NSObject"},
				Classname: "NSColor",
			},
		},
		Top:     nsColorTop{Root: plist.UID(1)},
		Version: 100000,
	}
	bin, err := plist.Marshal(arch, plist.BinaryFormat)
	if err != nil {
		return "", err
	}
	enc := base64.StdEncoding.EncodeToString(bin)
	var out strings.Builder
	for i := 0; i < len(enc); i += 68 {
		end := min(i+68, len(enc))
		out.WriteByte('\t')
		out.WriteString(enc[i:end])
		out.WriteByte('\n')
	}
	return out.String(), nil
}

func renderTerminalApp(p paletteSpec) ([]byte, error) {
	keys := [16]string{
		"ANSIBlackColor", "ANSIRedColor", "ANSIGreenColor", "ANSIYellowColor",
		"ANSIBlueColor", "ANSIMagentaColor", "ANSICyanColor", "ANSIWhiteColor",
		"ANSIBrightBlackColor", "ANSIBrightRedColor", "ANSIBrightGreenColor", "ANSIBrightYellowColor",
		"ANSIBrightBlueColor", "ANSIBrightMagentaColor", "ANSIBrightCyanColor", "ANSIBrightWhiteColor",
	}
	type entry struct {
		key string
		hex string
	}
	entries := make([]entry, 0, 21)
	for i, k := range keys {
		entries = append(entries, entry{key: k, hex: p.ansi[i]})
	}
	entries = append(entries,
		entry{key: "BackgroundColor", hex: p.c("canvas")},
		entry{key: "TextColor", hex: p.c("foreground")},
		entry{key: "TextBoldColor", hex: p.c("foreground")},
		entry{key: "SelectionColor", hex: p.c("selection")},
		entry{key: "CursorColor", hex: p.c("focus")},
	)
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString(generatedXMLHeader)
	b.WriteString("<!-- https://support.apple.com/guide/terminal/import-and-export-terminal-profiles-trml4299c696/mac -->\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	b.WriteString("\t<key>name</key>\n\t<string>Fmind</string>\n")
	b.WriteString("\t<key>type</key>\n\t<string>Window Settings</string>\n")
	b.WriteString("\t<key>ProfileCurrentVersion</key>\n\t<real>2.06</real>\n")
	b.WriteString("\t<key>UseBoldFonts</key>\n\t<true/>\n")
	b.WriteString("\t<key>UseBrightBold</key>\n\t<false/>\n")
	for _, e := range entries {
		dataB64, err := encodeNSColorBase64(e.hex)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "\t<key>%s</key>\n\t<data>\n%s\t</data>\n", e.key, dataB64)
	}
	b.WriteString("</dict>\n</plist>\n")
	return []byte(b.String()), nil
}
