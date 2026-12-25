<p align="center">
  <img src="docs/assets/banner.svg" alt="fmind/theme: Light design system and native themes for dev tools" width="760">
</p>

# fmind/theme

[![CI](https://github.com/fmind/theme/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/fmind/theme/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/fmind/theme)](https://github.com/fmind/theme/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-174EA6)](LICENSE)

Light-only design system and native theme catalog for Linux and macOS terminals, editors, coding agents, sites, charts, and diagrams.

Copy any native file under `themes/` with **zero build steps or dependencies**, or drop [fmind.css](themes/css/fmind.css) or [DESIGN.md](DESIGN.md) into a project.

```mermaid
mindmap
  root((fmind/theme))
    Design system
      DESIGN.md
      Palette tokens
      Artwork & banners
    Terminals & CLI
      Ghostty & Zellij
      Fish & Starship
      bat, delta, fzf
    Editors & Agents
      Neovim & VS Code
      Antigravity & Zed
      Pi & OpenCode
    Docs & Visuals
      CSS & Tailwind
      Zensical & Mermaid
      D2, Typst, VHS
```

## Features

- **Single source of truth**: [DESIGN.md](DESIGN.md) defines color roles, typography, layout, shapes, components, and do's/don'ts.
- **Native tool ports**: Zero-dependency configs covering terminals, shells, editors, coding agents, docs, diagrams, and recordings.
- **Accessible light palette**: 15 Google News hex colors plus 8 custom shades with dark text roles, bright accents, and pale surfaces.
- **Approved artwork**: Ready-to-use [wallpapers](wallpapers/README.md) and [social banners](banners/README.md) built from bundled Google Sans outlines.

| Code, shell, search and selection                    | Markdown                                        |
| :--------------------------------------------------- | :---------------------------------------------- |
| ![Neovim and Fish in Zellij](screenshots/zellij.png) | ![Markdown in Neovim](screenshots/markdown.png) |

## Install

Copy the target file under `themes/<tool>/` directly into your tool configuration, or use `fmind/dot` to deploy `~/.agents/DESIGN.md` automatically.

## Usage

### Design system

| Consumer          | File                                                                                                   |
| :---------------- | :----------------------------------------------------------------------------------------------------- |
| Coding agents     | [DESIGN.md](DESIGN.md) (deployed to `~/.agents/DESIGN.md` by `fmind/dot`)                              |
| Web pages         | [CSS](themes/css/), [Tailwind CSS](themes/tailwind/), or [daisyUI](themes/daisyui/)                    |
| Docs sites        | [Zensical](themes/zensical/) (also fits Material for MkDocs)                                           |
| Code highlighting | [Pygments](themes/pygments/), [highlight.js](themes/highlightjs/), or [Prism](themes/prism/)           |
| Diagrams          | [D2](themes/d2/), [Typst](themes/typst/), or [Mermaid](themes/mermaid/)                                |
| Charts            | [Matplotlib](themes/matplotlib/) or [Streamlit](themes/streamlit/)                                     |
| Recordings        | [VHS](themes/vhs/)                                                                                     |
| Brand assets      | [Artwork](artworks/README.md), [social banners](banners/README.md), [wallpapers](wallpapers/README.md) |

### Palette

![Fmind colors and their roles](screenshots/palette.svg)

| Color         | Hex       | Syntax and text                     | Interface and backgrounds                          |
| :------------ | :-------- | :---------------------------------- | :------------------------------------------------- |
| White         | `#FFFFFF` | Label text on dark fills            | Main background                                    |
| Off-white     | `#F8F9FA` | —                                   | Soft web bands, bento containers                   |
| Light gray    | `#F1F3F4` | —                                   | Panels, cursor line, neutral diffs                 |
| Hairline gray | `#DADCE0` | —                                   | Quiet web card hairlines and dividers              |
| Gray          | `#9AA0A6` | —                                   | Decorative borders and separators                  |
| Dark gray     | `#595D62` | Comments, gutter, secondary text    | Control borders and ANSI bright black              |
| Charcoal      | `#202124` | Body text, variables, punctuation   | Labels on bright fills, ANSI black and white       |
| Dark blue     | `#174EA6` | Keywords, functions, keys, headings | Navigation, links, and ANSI blue                   |
| Medium blue   | `#4285F4` | —                                   | Cursor and active label fills                      |
| Pale blue     | `#E8F0FE` | —                                   | Hero showcase stages, tonal secondary buttons, CTA |
| Light blue    | `#D2E3FC` | —                                   | Selections, completions, inactive ribbons          |
| Dark red      | `#A50E0E` | Errors and deleted text             | Failures, deletions, and ANSI red                  |
| Medium red    | `#EA4335` | —                                   | Cut markers and error underlines                   |
| Light red     | `#FAD2CF` | —                                   | Deletion backgrounds                               |
| Dark orange   | `#934900` | Numbers, constants, warnings        | Changes, attention, and ANSI yellow                |
| Orange        | `#E37400` | —                                   | Warning accents                                    |
| Yellow        | `#FBBC04` | —                                   | Active tabs, current match, changed words          |
| Light yellow  | `#FEEFC3` | —                                   | Change backgrounds, ordinary matches               |
| Dark green    | `#0D652D` | Strings and added text              | Success, additions, executables, ANSI green        |
| Medium green  | `#34A853` | —                                   | Mode labels, copy markers, success accents         |
| Light green   | `#CEEAD6` | —                                   | Addition backgrounds                               |
| Purple        | `#681DA8` | Types, builtins, decorators, hints  | Secondary accents and ANSI magenta                 |
| Teal          | `#00636D` | Informational diagnostics           | Information, icons, and ANSI cyan                  |

### Themes

- **Terminals**: [Alacritty](themes/alacritty/), [Ghostty](themes/ghostty/), [iTerm2](themes/iterm2/), [Kitty](themes/kitty/), [Prompt](themes/iterm2/README.md#prompt), [Terminal.app](themes/terminal-app/), [tmux](themes/tmux/), [Warp](themes/warp/), [WezTerm](themes/wezterm/), [Zellij](themes/zellij/).
- **Shell and CLI**: [Atuin](themes/atuin/), [bat](themes/bat/), [btop](themes/btop/), [delta](themes/delta/), [dircolors](themes/dircolors/), [DuckDB](themes/duckdb/), [eza](themes/eza/), [fd](themes/dircolors/README.md#fd), [Fish](themes/fish/), [fzf](themes/fzf/), [Git](themes/git/), [GitHub CLI](themes/glamour/README.md#github-cli), [Glamour](themes/glamour/), [k9s](themes/k9s/), [LazyGit](themes/lazygit/), [lsd](themes/lsd/), [ripgrep](themes/ripgrep/), [Starship](themes/starship/), [Yazi](themes/yazi/), [zsh-syntax-highlighting](themes/zsh-syntax-highlighting/).
- **Editors**: [Cursor](themes/vscode/README.md#cursor), [Helix](themes/helix/), [JetBrains](themes/jetbrains/), [lualine](themes/nvim/README.md#lualine), [Neovim](themes/nvim/), [Vim](themes/vim/), [VS Code](themes/vscode/), [Zed](themes/zed/).
- **Coding agents**: [Antigravity App](themes/antigravity/), [Antigravity IDE](themes/vscode/README.md#antigravity), [Hermes Agent](themes/hermes-agent/), [OpenCode](themes/opencode/), [Pi Coding Agent](themes/pi-coding-agent/), [T3 Code](themes/t3code/).
- **Sites and docs**: [CSS](themes/css/), [daisyUI](themes/daisyui/), [Django Admin](themes/django-admin/), [highlight.js](themes/highlightjs/), [Material for MkDocs](themes/zensical/README.md#material-for-mkdocs), [Prism](themes/prism/), [Pygments](themes/pygments/), [Starlight](themes/astro-starlight/), [Tailwind CSS](themes/tailwind/), [Zensical](themes/zensical/).
- **Data and diagrams**: [D2](themes/d2/), [JupyterLab](themes/jupyterlab/), [Matplotlib](themes/matplotlib/), [Mermaid](themes/mermaid/), [Streamlit](themes/streamlit/), [Typst](themes/typst/), [VHS](themes/vhs/).
- **Interchange**: [Base16](themes/base16/), [Chrome](themes/chrome/), [Microsoft Edge](themes/chrome/README.md#microsoft-edge), [Vivaldi](themes/chrome/README.md#vivaldi).

### Terminal delegation

These tools need only a single preference to delegate colors to your Fmind terminal palette:

- **Antigravity CLI (`agy`)**: keep `"colorScheme": "terminal"` in `~/.gemini/antigravity-cli/settings.json`.
- **Claude Code**: run `/theme` and pick **Light (ANSI colors only)** (`"theme": "light-ansi"` in `~/.claude/settings.json`).
- **Fastfetch**: set `"display": { "color": { "keys": "blue", "title": "green" } }` in `~/.config/fastfetch/config.jsonc`.
- **GitHub Copilot CLI**: run `/settings theme default` (`"theme": "default"` in `~/.copilot/settings.json`).

### Environment one-liners

These tools need only environment variables or shared config keys (no standalone folder under `themes/`):

- **GNU grep** (`GREP_COLORS`):

```sh
export GREP_COLORS='ms=01;38;2;32;33;36;48;2;254;239;195:mc=01;38;2;32;33;36;48;2;254;239;195:sl=:cx=:fn=01;38;2;23;78;166:ln=38;2;89;93;98:bn=38;2;89;93;98:se=38;2;89;93;98'
```

- **jq** (`JQ_COLORS`):

```sh
export JQ_COLORS='1;38;2;147;73;0:1;38;2;147;73;0:1;38;2;147;73;0:0;38;2;147;73;0:0;38;2;13;101;45:0;38;2;32;33;36:0;38;2;32;33;36:1;38;2;23;78;166'
```

- **man pages** (`less` via `LESS_TERMCAP_*`, setting `GROFF_NO_SGR=1` so `grotty` uses legacy overstriking):

```bash
export LESS_TERMCAP_mb=$'\e[1;31m'
export LESS_TERMCAP_md=$'\e[1;34m'
export LESS_TERMCAP_me=$'\e[0m'
export LESS_TERMCAP_so=$'\e[48;2;210;227;252m\e[38;2;32;33;36m'
export LESS_TERMCAP_se=$'\e[0m'
export LESS_TERMCAP_us=$'\e[4;32m'
export LESS_TERMCAP_ue=$'\e[0m'
export GROFF_NO_SGR=1
```

- **Lazydocker**: reuse the `gui.theme` hex keys (`activeBorderColor`, `inactiveBorderColor`, `selectedLineBgColor`, `optionsTextColor`) from [LazyGit](themes/lazygit/).

## Development

| Task                               | Purpose                                                      |
| :--------------------------------- | :----------------------------------------------------------- |
| `mise install && mise run install` | Install pinned toolchain, Go modules, and Git hooks          |
| `mise run tokens`                  | Regenerate CSS and Tailwind tokens from `DESIGN.md`          |
| `mise run generate`                | Regenerate terminal, TextMate, Mermaid CSS, and SVG outputs  |
| `mise run artwork`                 | Regenerate branding SVGs, PNGs, previews, and manifest       |
| `mise run format`                  | Format Go sources, docs, and config files                    |
| `mise run check`                   | Run offline static, design, link, leak, and workflow checks  |
| `mise run test`                    | Run offline Go tests with the race detector                  |
| `mise run all`                     | Run offline checks, tests, and build                         |
| `mise run secure`                  | Run online vulnerability, workflow, and external link audits |

See [AGENTS.md](AGENTS.md), [theme-port](.agents/skills/theme-port/SKILL.md), and [theme-release](.agents/skills/theme-release/SKILL.md) for contributing rules.

## Security

Report vulnerabilities via the [security policy](https://github.com/fmind/theme/security/policy).

## License

[MIT](LICENSE) © Médéric Hurier (Fmind). Bundled Google Sans retains its [OFL license](artworks/OFL.txt).
