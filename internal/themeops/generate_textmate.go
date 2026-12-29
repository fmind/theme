package themeops

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"
)

type tmRule struct {
	name      string
	scopes    []string
	fg        string
	fontStyle string
}

func canonicalTextMateRules(p paletteSpec) []tmRule {
	return []tmRule{
		{name: "comment", scopes: []string{"comment", "punctuation.definition.comment"}, fg: p.c("muted")},
		{name: "punctuation", scopes: []string{"punctuation", "keyword.operator"}, fg: p.c("foreground")},
		{name: "variable", scopes: []string{"variable", "variable.parameter"}, fg: p.c("foreground")},
		{
			name: "keyword",
			scopes: []string{
				"keyword", "keyword.operator.word", "keyword.operator.logical",
				"keyword.operator.new", "keyword.operator.expression", "storage", "entity.name.tag",
			},
			fg:        p.c("primary"),
			fontStyle: "bold",
		},
		{name: "function", scopes: []string{"entity.name.function", "variable.function", "support.function.any-method"}, fg: p.c("primary")},
		{name: "builtin", scopes: []string{"support.function", "support.constant", "support.macro", "variable.language"}, fg: p.c("type")},
		{
			name: "type",
			scopes: []string{
				"entity.name.type", "entity.name.class", "entity.name.struct", "entity.name.enum",
				"entity.name.trait", "entity.name.interface", "entity.name.union", "entity.name.impl",
				"entity.other.inherited-class", "storage.type.primitive", "storage.type.built-in",
				"storage.type.numeric", "storage.type.boolean", "storage.type.string", "storage.type.byte",
				"storage.type.error", "storage.type.uintptr", "storage.type.rune", "support.type",
				"support.class", "entity.other.attribute-name", "variable.annotation",
				"meta.annotation punctuation.definition.annotation",
			},
			fg: p.c("type"),
		},
		{name: "string", scopes: []string{"string", "punctuation.definition.string"}, fg: p.c("success")},
		{name: "number", scopes: []string{"constant.numeric"}, fg: p.c("warning")},
		{name: "constant", scopes: []string{"constant.language", "variable.other.constant"}, fg: p.c("warning"), fontStyle: "bold"},
		{name: "escape", scopes: []string{"constant.character.escape", "string.regexp", "constant.other.placeholder"}, fg: p.c("primary")},
		{name: "error", scopes: []string{"invalid"}, fg: p.c("error"), fontStyle: "bold"},
		{name: "deleted", scopes: []string{"markup.deleted", "punctuation.definition.deleted"}, fg: p.c("error")},
		{name: "string", scopes: []string{"markup.inserted"}, fg: p.c("success")},
		{name: "changed", scopes: []string{"markup.changed"}, fg: p.c("warning")},
		{name: "keyword", scopes: []string{"markup.heading", "punctuation.definition.heading"}, fg: p.c("primary"), fontStyle: "bold"},
		{name: "link", scopes: []string{"markup.underline.link"}, fg: p.c("primary"), fontStyle: "underline"},
		{name: "link label", scopes: []string{"string.other.link"}, fg: p.c("primary")},
		{name: "variable", scopes: []string{"markup.bold"}, fg: p.c("foreground"), fontStyle: "bold"},
		{name: "type", scopes: []string{"markup.italic"}, fg: p.c("type")},
		{name: "escape", scopes: []string{"markup.raw.inline", "markup.inline.raw"}, fg: p.c("primary")},
		{name: "comment", scopes: []string{"markup.strikethrough"}, fg: p.c("muted")},
		{
			name: "keyword",
			scopes: []string{
				"entity.name.tag.yaml", "meta.mapping.key.yaml", "meta.mapping.key.yaml string",
				"meta.mapping.key.yaml punctuation.definition.string",
				"support.type.property-name.json", "support.type.property-name.json punctuation.definition.string",
				"meta.mapping.key.json string", "meta.mapping.key.json punctuation.definition.string",
				"entity.name.tag.toml", "meta.tag.key.toml", "meta.tag.key.toml string",
				"meta.tag.key.toml punctuation.definition.string",
			},
			fg:        p.c("primary"),
			fontStyle: "bold",
		},
		{
			name:   "diff header",
			scopes: []string{"meta.diff.header", "meta.diff.index", "punctuation.definition.from-file", "punctuation.definition.to-file"},
			fg:     p.c("muted"),
		},
		{name: "diff range", scopes: []string{"meta.diff.range", "punctuation.definition.range"}, fg: p.c("primary")},
		{name: "inserted marker", scopes: []string{"punctuation.definition.inserted"}, fg: p.c("success")},
	}
}

func buildTextMateFiles(p paletteSpec) ([]generatedFile, error) {
	rules := canonicalTextMateRules(p)
	vscodeData, err := renderVSCodeTheme(p, rules)
	if err != nil {
		return nil, err
	}
	return []generatedFile{
		{relPath: "themes/bat/fmind.tmTheme", data: renderBatTheme(p, rules)},
		{relPath: "themes/vscode/fmind-color-theme.json", data: vscodeData},
	}, nil
}

func renderBatTheme(p paletteSpec, rules []tmRule) []byte {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString(generatedXMLHeader)
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	b.WriteString("\t<key>name</key>\n\t<string>fmind</string>\n")
	b.WriteString("\t<key>author</key>\n\t<string>Fmind</string>\n")
	b.WriteString("\t<key>settings</key>\n\t<array>\n")
	fmt.Fprintf(&b, "\t\t<dict>\n\t\t\t<key>settings</key>\n\t\t\t<dict>\n"+
		"\t\t\t\t<key>background</key>\n\t\t\t\t<string>%s</string>\n"+
		"\t\t\t\t<key>foreground</key>\n\t\t\t\t<string>%s</string>\n"+
		"\t\t\t\t<key>caret</key>\n\t\t\t\t<string>%s</string>\n"+
		"\t\t\t\t<key>selection</key>\n\t\t\t\t<string>%s</string>\n"+
		"\t\t\t\t<key>lineHighlight</key>\n\t\t\t\t<string>%s</string>\n"+
		"\t\t\t\t<key>gutterForeground</key>\n\t\t\t\t<string>%s</string>\n"+
		"\t\t\t</dict>\n\t\t</dict>\n",
		p.c("canvas"), p.c("foreground"), p.c("focus"), p.c("selection"), p.c("panel"), p.c("muted"))
	for _, r := range rules {
		fmt.Fprintf(&b, "\t\t<dict>\n\t\t\t<key>name</key>\n\t\t\t<string>%s</string>\n"+
			"\t\t\t<key>scope</key>\n\t\t\t<string>%s</string>\n"+
			"\t\t\t<key>settings</key>\n\t\t\t<dict>\n"+
			"\t\t\t\t<key>foreground</key>\n\t\t\t\t<string>%s</string>\n"+
			"\t\t\t\t<key>fontStyle</key>\n\t\t\t\t<string>%s</string>\n"+
			"\t\t\t</dict>\n\t\t</dict>\n",
			r.name, strings.Join(r.scopes, ", "), r.fg, r.fontStyle)
	}
	b.WriteString("\t</array>\n</dict>\n</plist>\n")
	return []byte(b.String())
}

type vscodeTokenSettings struct {
	Foreground string `json:"foreground"`
	FontStyle  string `json:"fontStyle"`
}

type vscodeTokenColor struct {
	Name     string              `json:"name"`
	Scope    []string            `json:"scope"`
	Settings vscodeTokenSettings `json:"settings"`
}

type vscodeSemanticColor struct {
	Foreground string `json:"foreground"`
	Bold       bool   `json:"bold,omitzero"`
	Italic     bool   `json:"italic"`
}

type vscodeThemeDoc struct {
	Schema               string                         `json:"$schema"`
	Name                 string                         `json:"name"`
	Type                 string                         `json:"type"`
	Colors               map[string]string              `json:"colors"`
	TokenColors          []vscodeTokenColor             `json:"tokenColors"`
	SemanticHighlighting bool                           `json:"semanticHighlighting"`
	SemanticTokenColors  map[string]vscodeSemanticColor `json:"semanticTokenColors"`
}

func vscodeUIColors(p paletteSpec) map[string]string {
	colors := map[string]string{
		"foreground":                                   p.c("foreground"),
		"descriptionForeground":                        p.c("muted"),
		"disabledForeground":                           p.c("muted"),
		"errorForeground":                              p.c("error"),
		"focusBorder":                                  p.c("focus"),
		"widget.border":                                p.c("hairline"),
		"selection.background":                         p.c("selection"),
		"textLink.foreground":                          p.c("primary"),
		"textLink.activeForeground":                    p.c("primary"),
		"textBlockQuote.background":                    p.c("panel"),
		"textBlockQuote.border":                        p.c("hairline"),
		"textCodeBlock.background":                     p.c("panel"),
		"textPreformat.foreground":                     p.c("primary"),
		"editor.background":                            p.c("canvas"),
		"editor.foreground":                            p.c("foreground"),
		"editorLineNumber.foreground":                  p.c("muted"),
		"editorLineNumber.activeForeground":            p.c("primary"),
		"editorCursor.foreground":                      p.c("focus"),
		"editorCursor.background":                      p.c("foreground"),
		"editor.selectionBackground":                   p.c("selection"),
		"editor.selectionForeground":                   p.c("foreground"),
		"editor.inactiveSelectionBackground":           p.c("selection"),
		"editor.selectionHighlightBackground":          p.c("selection"),
		"editor.wordHighlightBackground":               p.c("panel"),
		"editor.wordHighlightStrongBackground":         p.c("selection"),
		"editor.lineHighlightBackground":               p.c("panel"),
		"editor.findMatchBackground":                   p.c("highlight"),
		"editor.findMatchForeground":                   p.c("foreground"),
		"editor.findMatchHighlightBackground":          p.c("warning-surface"),
		"editor.findMatchHighlightForeground":          p.c("foreground"),
		"editorBracketMatch.background":                p.c("warning-surface"),
		"editorBracketMatch.border":                    p.c("warning"),
		"editorWhitespace.foreground":                  p.c("muted"),
		"editorIndentGuide.background1":                p.c("panel"),
		"editorIndentGuide.activeBackground1":          p.c("hairline"),
		"editorError.foreground":                       p.c("error"),
		"editorWarning.foreground":                     p.c("warning"),
		"editorInfo.foreground":                        p.c("information"),
		"editorHint.foreground":                        p.c("type"),
		"editorGutter.addedBackground":                 p.c("success"),
		"editorGutter.deletedBackground":               p.c("error"),
		"editorGutter.modifiedBackground":              p.c("warning"),
		"diffEditor.insertedLineBackground":            p.c("success-surface"),
		"diffEditor.removedLineBackground":             p.c("error-surface"),
		"diffEditor.insertedTextBackground":            p.c("success-surface"),
		"diffEditor.removedTextBackground":             p.c("error-surface"),
		"editorWidget.background":                      p.c("panel"),
		"editorWidget.foreground":                      p.c("foreground"),
		"editorSuggestWidget.background":               p.c("panel"),
		"editorSuggestWidget.foreground":               p.c("foreground"),
		"editorSuggestWidget.selectedBackground":       p.c("selection"),
		"editorSuggestWidget.selectedForeground":       p.c("foreground"),
		"editorSuggestWidget.highlightForeground":      p.c("primary"),
		"editorSuggestWidget.focusHighlightForeground": p.c("primary"),
		"editorHoverWidget.background":                 p.c("panel"),
		"editorHoverWidget.foreground":                 p.c("foreground"),
		"editorInlayHint.foreground":                   p.c("muted"),
		"editorInlayHint.background":                   p.c("panel"),
		"activityBar.background":                       p.c("surface"),
		"activityBar.foreground":                       p.c("primary"),
		"activityBar.inactiveForeground":               p.c("muted"),
		"activityBarBadge.background":                  p.c("primary"),
		"activityBarBadge.foreground":                  p.c("canvas"),
		"sideBar.background":                           p.c("surface"),
		"sideBar.foreground":                           p.c("foreground"),
		"sideBarTitle.foreground":                      p.c("foreground"),
		"sideBarSectionHeader.background":              p.c("surface"),
		"sideBarSectionHeader.foreground":              p.c("primary"),
		"list.activeSelectionBackground":               p.c("selection"),
		"list.activeSelectionForeground":               p.c("foreground"),
		"list.inactiveSelectionBackground":             p.c("selection"),
		"list.inactiveSelectionForeground":             p.c("foreground"),
		"list.hoverBackground":                         p.c("panel"),
		"list.hoverForeground":                         p.c("foreground"),
		"list.focusBackground":                         p.c("selection"),
		"list.focusForeground":                         p.c("foreground"),
		"list.highlightForeground":                     p.c("primary"),
		"list.focusHighlightForeground":                p.c("primary"),
		"input.background":                             p.c("canvas"),
		"input.foreground":                             p.c("foreground"),
		"input.placeholderForeground":                  p.c("muted"),
		"input.border":                                 p.c("muted"),
		"inputOption.activeBackground":                 p.c("selection"),
		"inputOption.activeForeground":                 p.c("foreground"),
		"inputValidation.errorBackground":              p.c("error-surface"),
		"inputValidation.errorForeground":              p.c("error"),
		"inputValidation.warningBackground":            p.c("warning-surface"),
		"inputValidation.warningForeground":            p.c("warning"),
		"inputValidation.infoBackground":               p.c("selection"),
		"inputValidation.infoForeground":               p.c("information"),
		"dropdown.background":                          p.c("canvas"),
		"dropdown.foreground":                          p.c("foreground"),
		"dropdown.border":                              p.c("muted"),
		"button.background":                            p.c("primary"),
		"button.foreground":                            p.c("canvas"),
		"button.hoverBackground":                       p.c("primary"),
		"button.secondaryBackground":                   p.c("wash"),
		"button.secondaryForeground":                   p.c("primary"),
		"button.secondaryHoverBackground":              p.c("selection"),
		"badge.background":                             p.c("primary"),
		"badge.foreground":                             p.c("canvas"),
		"panel.background":                             p.c("canvas"),
		"panel.border":                                 p.c("hairline"),
		"panelTitle.activeForeground":                  p.c("primary"),
		"panelTitle.inactiveForeground":                p.c("muted"),
		"statusBar.background":                         p.c("surface"),
		"statusBar.foreground":                         p.c("foreground"),
		"statusBar.noFolderBackground":                 p.c("surface"),
		"statusBar.noFolderForeground":                 p.c("foreground"),
		"statusBar.debuggingBackground":                p.c("warning-surface"),
		"statusBar.debuggingForeground":                p.c("foreground"),
		"statusBarItem.remoteBackground":               p.c("primary"),
		"statusBarItem.remoteForeground":               p.c("canvas"),
		"statusBarItem.errorBackground":                p.c("error-surface"),
		"statusBarItem.errorForeground":                p.c("error"),
		"statusBarItem.warningBackground":              p.c("warning-surface"),
		"statusBarItem.warningForeground":              p.c("warning"),
		"titleBar.activeBackground":                    p.c("surface"),
		"titleBar.activeForeground":                    p.c("foreground"),
		"titleBar.inactiveBackground":                  p.c("surface"),
		"titleBar.inactiveForeground":                  p.c("muted"),
		"editorGroupHeader.tabsBackground":             p.c("surface"),
		"tab.activeBackground":                         p.c("canvas"),
		"tab.activeForeground":                         p.c("foreground"),
		"tab.activeBorderTop":                          p.c("focus"),
		"tab.inactiveBackground":                       p.c("surface"),
		"tab.inactiveForeground":                       p.c("muted"),
		"tab.unfocusedActiveForeground":                p.c("muted"),
		"gitDecoration.addedResourceForeground":        p.c("success"),
		"gitDecoration.modifiedResourceForeground":     p.c("warning"),
		"gitDecoration.deletedResourceForeground":      p.c("error"),
		"gitDecoration.untrackedResourceForeground":    p.c("success"),
		"gitDecoration.ignoredResourceForeground":      p.c("muted"),
		"gitDecoration.conflictingResourceForeground":  p.c("error"),
		"notifications.background":                     p.c("panel"),
		"notifications.foreground":                     p.c("foreground"),
		"notificationLink.foreground":                  p.c("primary"),
		"progressBar.background":                       p.c("focus"),
		"scrollbarSlider.background":                   p.c("muted") + "80",
		"scrollbarSlider.hoverBackground":              p.c("muted") + "b3",
		"scrollbarSlider.activeBackground":             p.c("primary") + "cc",
		"terminal.background":                          p.c("canvas"),
		"terminal.foreground":                          p.c("foreground"),
		"terminalCursor.foreground":                    p.c("focus"),
		"terminalCursor.background":                    p.c("foreground"),
		"terminal.selectionBackground":                 p.c("selection"),
		"terminal.selectionForeground":                 p.c("foreground"),
	}
	ansiKeys := [16]string{
		"terminal.ansiBlack", "terminal.ansiRed", "terminal.ansiGreen", "terminal.ansiYellow",
		"terminal.ansiBlue", "terminal.ansiMagenta", "terminal.ansiCyan", "terminal.ansiWhite",
		"terminal.ansiBrightBlack", "terminal.ansiBrightRed", "terminal.ansiBrightGreen", "terminal.ansiBrightYellow",
		"terminal.ansiBrightBlue", "terminal.ansiBrightMagenta", "terminal.ansiBrightCyan", "terminal.ansiBrightWhite",
	}
	for i, key := range ansiKeys {
		colors[key] = p.ansi[i]
	}
	return colors
}

func renderVSCodeTheme(p paletteSpec, rules []tmRule) ([]byte, error) {
	tokenColors := make([]vscodeTokenColor, len(rules))
	for i, r := range rules {
		tokenColors[i] = vscodeTokenColor{
			Name:     r.name,
			Scope:    r.scopes,
			Settings: vscodeTokenSettings{Foreground: r.fg, FontStyle: r.fontStyle},
		}
	}
	doc := vscodeThemeDoc{
		Schema:               "vscode://schemas/color-theme",
		Name:                 "fmind",
		Type:                 "light",
		Colors:               vscodeUIColors(p),
		TokenColors:          tokenColors,
		SemanticHighlighting: true,
		SemanticTokenColors: map[string]vscodeSemanticColor{
			"namespace":         {Foreground: p.c("type")},
			"type":              {Foreground: p.c("type")},
			"class":             {Foreground: p.c("type")},
			"enum":              {Foreground: p.c("type")},
			"interface":         {Foreground: p.c("type")},
			"struct":            {Foreground: p.c("type")},
			"typeParameter":     {Foreground: p.c("type")},
			"parameter":         {Foreground: p.c("foreground")},
			"variable":          {Foreground: p.c("foreground")},
			"property":          {Foreground: p.c("foreground")},
			"enumMember":        {Foreground: p.c("warning")},
			"function":          {Foreground: p.c("primary")},
			"method":            {Foreground: p.c("primary")},
			"macro":             {Foreground: p.c("type")},
			"decorator":         {Foreground: p.c("type")},
			"comment":           {Foreground: p.c("muted")},
			"string":            {Foreground: p.c("success")},
			"number":            {Foreground: p.c("warning")},
			"regexp":            {Foreground: p.c("primary")},
			"operator":          {Foreground: p.c("foreground")},
			"keyword":           {Foreground: p.c("primary"), Bold: true},
			"variable.readonly": {Foreground: p.c("warning"), Bold: true},
			"*.defaultLibrary":  {Foreground: p.c("type")},
		},
	}
	out, err := json.Marshal(doc, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
