package themeops

import (
	"fmt"
	"strings"
)

func buildSimplePortFiles(p paletteSpec) ([]generatedFile, error) {
	ripgrep, err := renderRipgrep(p)
	if err != nil {
		return nil, err
	}
	return []generatedFile{
		{relPath: "themes/daisyui/fmind.css", data: renderDaisyUI(p)},
		{relPath: "themes/fzf/fmind.conf", data: renderFzf(p)},
		{relPath: "themes/ripgrep/fmind.ripgreprc", data: ripgrep},
		{relPath: "themes/starship/fmind.toml", data: renderStarship(p)},
		{relPath: "themes/tmux/fmind.conf", data: renderTmux(p)},
	}, nil
}

func renderDaisyUI(p paletteSpec) []byte {
	var b strings.Builder
	b.WriteString(generatedCSSHeader)
	b.WriteString("/* Fmind light theme for daisyUI 5: https://daisyui.com/docs/themes/ */\n")
	b.WriteString("@plugin \"daisyui/theme\" {\n")
	b.WriteString("  name: \"fmind\";\n")
	b.WriteString("  default: true;\n")
	b.WriteString("  prefersdark: false;\n")
	b.WriteString("  color-scheme: light;\n\n")
	b.WriteString("  /* Surfaces: white canvas, off-white surfaces, hairline gray borders. */\n")
	fmt.Fprintf(&b, "  --color-base-100: %s;\n", p.c("canvas"))
	fmt.Fprintf(&b, "  --color-base-200: %s;\n", p.c("surface"))
	fmt.Fprintf(&b, "  --color-base-300: %s;\n", p.c("hairline"))
	fmt.Fprintf(&b, "  --color-base-content: %s;\n\n", p.c("foreground"))
	b.WriteString("  /* Dark blue is the single brand accent; tonal pale blue carries secondary actions. */\n")
	fmt.Fprintf(&b, "  --color-primary: %s;\n", p.c("primary"))
	fmt.Fprintf(&b, "  --color-primary-content: %s;\n", p.c("canvas"))
	fmt.Fprintf(&b, "  --color-secondary: %s;\n", p.c("wash"))
	fmt.Fprintf(&b, "  --color-secondary-content: %s;\n", p.c("primary"))
	fmt.Fprintf(&b, "  --color-accent: %s;\n", p.c("primary"))
	fmt.Fprintf(&b, "  --color-accent-content: %s;\n", p.c("canvas"))
	fmt.Fprintf(&b, "  --color-neutral: %s;\n", p.c("foreground"))
	fmt.Fprintf(&b, "  --color-neutral-content: %s;\n\n", p.c("canvas"))
	b.WriteString("  /* Status fills use the dark shade of their role with white text. */\n")
	fmt.Fprintf(&b, "  --color-info: %s;\n", p.c("information"))
	fmt.Fprintf(&b, "  --color-info-content: %s;\n", p.c("canvas"))
	fmt.Fprintf(&b, "  --color-success: %s;\n", p.c("success"))
	fmt.Fprintf(&b, "  --color-success-content: %s;\n", p.c("canvas"))
	fmt.Fprintf(&b, "  --color-warning: %s;\n", p.c("warning"))
	fmt.Fprintf(&b, "  --color-warning-content: %s;\n", p.c("canvas"))
	fmt.Fprintf(&b, "  --color-error: %s;\n", p.c("error"))
	fmt.Fprintf(&b, "  --color-error-content: %s;\n\n", p.c("canvas"))
	b.WriteString("  /* Pills for badges and toggles, 8px fields, 16px cards; flat, without depth or noise. */\n")
	b.WriteString("  --radius-selector: 9999px;\n")
	b.WriteString("  --radius-field: 0.5rem;\n")
	b.WriteString("  --radius-box: 1rem;\n")
	b.WriteString("  --size-selector: 0.25rem;\n")
	b.WriteString("  --size-field: 0.25rem;\n")
	b.WriteString("  --border: 1px;\n")
	b.WriteString("  --depth: 0;\n")
	b.WriteString("  --noise: 0;\n")
	b.WriteString("}\n")
	return []byte(b.String())
}

func renderFzf(p paletteSpec) []byte {
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	b.WriteString("# https://github.com/junegunn/fzf/blob/master/man/man1/fzf.1\n")
	b.WriteString("#\n")
	b.WriteString("# Point fzf at this file with FZF_DEFAULT_OPTS_FILE. Explicit role colors\n")
	b.WriteString("# stay independent of ANSI hue slots; -1 inherits the terminal default.\n\n")
	b.WriteString("# base16 first: everything not named below falls back to a palette slot\n")
	b.WriteString("# rather than to one of fzf's own 256-color defaults.\n")
	b.WriteString("--color=base16\n\n")
	b.WriteString("# ground and body, left to the terminal\n")
	b.WriteString("--color=fg:-1              # the terminal's own foreground\n")
	b.WriteString("--color=bg:-1              # transparent over the prompt\n")
	b.WriteString("--color=gutter:-1          # no bar down the left\n")
	b.WriteString("--color=query:-1           # what you typed reads as input\n\n")
	b.WriteString("# the current line\n")
	fmt.Fprintf(&b, "--color=fg+:%s        # readable on %s even on a dark terminal\n", p.c("foreground"), p.c("selection"))
	fmt.Fprintf(&b, "--color=bg+:%s        # light selection surface\n", p.c("selection"))
	fmt.Fprintf(&b, "--color=hl:%s         # escape — the matched run\n", p.c("primary"))
	fmt.Fprintf(&b, "--color=hl+:%s        # escape — matched, on the current line\n\n", p.c("primary"))
	b.WriteString("# chrome recedes, the way comments do\n")
	fmt.Fprintf(&b, "--color=border:%s     # comment\n", p.c("muted"))
	fmt.Fprintf(&b, "--color=separator:%s  # comment\n", p.c("muted"))
	fmt.Fprintf(&b, "--color=scrollbar:%s  # visible position indicator\n", p.c("muted"))
	fmt.Fprintf(&b, "--color=info:%s       # comment\n", p.c("muted"))
	fmt.Fprintf(&b, "--color=disabled:%s   # comment\n", p.c("muted"))
	fmt.Fprintf(&b, "--color=ghost:%s:regular    # placeholder without SGR dim\n", p.c("muted"))
	fmt.Fprintf(&b, "--color=nomatch:%s:regular  # non-matching lines without SGR dim\n\n", p.c("muted"))
	b.WriteString("# what you point at and what you pick\n")
	fmt.Fprintf(&b, "--color=prompt:%s     # keyword\n", p.c("primary"))
	fmt.Fprintf(&b, "--color=pointer:%s    # constant\n", p.c("warning"))
	fmt.Fprintf(&b, "--color=marker:%s     # parameter\n", p.c("foreground"))
	fmt.Fprintf(&b, "--color=spinner:%s    # property\n", p.c("foreground"))
	fmt.Fprintf(&b, "--color=header:%s     # type\n", p.c("type"))
	fmt.Fprintf(&b, "--color=footer:%s     # type\n", p.c("type"))
	fmt.Fprintf(&b, "--color=label:%s      # type\n", p.c("type"))
	return []byte(b.String())
}

func fmtRGBCSV(hexVal string) (string, error) {
	r, g, b, err := hexRGB(hexVal)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d,%d,%d", r, g, b), nil
}

func renderRipgrep(p paletteSpec) ([]byte, error) {
	pathRGB, err := fmtRGBCSV(p.c("primary"))
	if err != nil {
		return nil, err
	}
	mutedRGB, err := fmtRGBCSV(p.c("muted"))
	if err != nil {
		return nil, err
	}
	fgRGB, err := fmtRGBCSV(p.c("foreground"))
	if err != nil {
		return nil, err
	}
	matchBG, err := fmtRGBCSV(p.c("warning-surface"))
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	fmt.Fprintf(&b, "--colors=path:fg:%s\n", pathRGB)
	b.WriteString("--colors=path:style:bold\n")
	fmt.Fprintf(&b, "--colors=line:fg:%s\n", mutedRGB)
	fmt.Fprintf(&b, "--colors=column:fg:%s\n", mutedRGB)
	fmt.Fprintf(&b, "--colors=match:fg:%s\n", fgRGB)
	fmt.Fprintf(&b, "--colors=match:bg:%s\n", matchBG)
	b.WriteString("--colors=match:style:bold\n")
	return []byte(b.String()), nil
}

func renderStarship(p paletteSpec) []byte {
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	b.WriteString("# https://starship.rs/config/#prompt\n")
	b.WriteString("# Merge into ~/.config/starship.toml and set palette = \"fmind\"\n\n")
	b.WriteString("palette = \"fmind\"\n\n")
	b.WriteString("[palettes.fmind]\n")
	fmt.Fprintf(&b, "text = %q\n", p.c("foreground"))
	fmt.Fprintf(&b, "green = %q\n", p.c("success"))
	fmt.Fprintf(&b, "bright-green = %q\n", p.c("success"))
	fmt.Fprintf(&b, "red = %q\n", p.c("error"))
	fmt.Fprintf(&b, "bright-red = %q\n", p.c("error"))
	fmt.Fprintf(&b, "orange = %q\n", p.c("warning"))
	fmt.Fprintf(&b, "blue = %q\n", p.c("primary"))
	fmt.Fprintf(&b, "bright-blue = %q\n", p.c("primary"))
	fmt.Fprintf(&b, "cyan = %q\n", p.c("information"))
	fmt.Fprintf(&b, "bright-cyan = %q\n", p.c("information"))
	fmt.Fprintf(&b, "gray = %q\n", p.c("muted"))
	fmt.Fprintf(&b, "purple = %q\n", p.c("type"))
	fmt.Fprintf(&b, "bright-purple = %q\n", p.c("type"))
	fmt.Fprintf(&b, "magenta = %q\n", p.c("type"))
	fmt.Fprintf(&b, "yellow = %q\n", p.c("warning"))
	fmt.Fprintf(&b, "bright-yellow = %q\n", p.c("warning"))
	fmt.Fprintf(&b, "white = %q\n", p.c("foreground"))
	fmt.Fprintf(&b, "bright-white = %q\n", p.c("foreground"))
	fmt.Fprintf(&b, "black = %q\n", p.c("foreground"))
	fmt.Fprintf(&b, "bright-black = %q\n", p.c("muted"))
	return []byte(b.String())
}

func renderTmux(p paletteSpec) []byte {
	var b strings.Builder
	b.WriteString(generatedHashHeader)
	b.WriteString("# https://github.com/tmux/tmux/wiki/Getting-Started#changing-the-status-line\n")
	fmt.Fprintf(&b, "set -g status-style 'fg=%s,bg=%s'\n", p.c("foreground"), p.c("panel"))
	fmt.Fprintf(&b, "set -g message-style 'fg=%s,bg=%s'\n", p.c("foreground"), p.c("selection"))
	fmt.Fprintf(&b, "set -g message-command-style 'fg=%s,bg=%s'\n", p.c("foreground"), p.c("warning-surface"))
	fmt.Fprintf(&b, "set -g mode-style 'fg=%s,bg=%s'\n", p.c("foreground"), p.c("selection"))
	fmt.Fprintf(&b, "set -g copy-mode-match-style 'fg=%s,bg=%s'\n", p.c("foreground"), p.c("warning-surface"))
	fmt.Fprintf(&b, "set -g copy-mode-current-match-style 'fg=%s,bg=%s,bold'\n", p.c("foreground"), p.c("highlight"))
	fmt.Fprintf(&b, "set -g copy-mode-mark-style 'fg=%s,bg=%s'\n", p.c("foreground"), p.c("success-surface"))
	fmt.Fprintf(&b, "set -g menu-style 'fg=%s,bg=%s'\n", p.c("foreground"), p.c("panel"))
	fmt.Fprintf(&b, "set -g menu-selected-style 'fg=%s,bg=%s,bold'\n", p.c("foreground"), p.c("selection"))
	fmt.Fprintf(&b, "set -g menu-border-style 'fg=%s,bg=%s'\n", p.c("separator"), p.c("panel"))
	fmt.Fprintf(&b, "set -g pane-border-style 'fg=%s'\n", p.c("separator"))
	fmt.Fprintf(&b, "set -g pane-active-border-style 'fg=%s'\n", p.c("primary"))
	fmt.Fprintf(&b, "set -g display-panes-colour '%s'\n", p.c("muted"))
	fmt.Fprintf(&b, "set -g display-panes-active-colour '%s'\n", p.c("primary"))
	fmt.Fprintf(&b, "set -g clock-mode-colour '%s'\n", p.c("primary"))
	fmt.Fprintf(&b, "set -g window-status-style 'fg=%s,bg=%s'\n", p.c("muted"), p.c("panel"))
	fmt.Fprintf(&b, "set -g window-status-current-style 'fg=%s,bg=%s,bold'\n", p.c("foreground"), p.c("highlight"))
	fmt.Fprintf(&b, "set -g window-status-activity-style 'fg=%s,bg=%s,bold'\n", p.c("primary"), p.c("selection"))
	fmt.Fprintf(&b, "set -g window-status-bell-style 'fg=%s,bg=%s,bold'\n", p.c("error"), p.c("error-surface"))
	fmt.Fprintf(&b, "set -g window-status-last-style 'fg=%s,bg=%s'\n", p.c("type"), p.c("panel"))
	return []byte(b.String())
}
