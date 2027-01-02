<p align="center">
  <img src="screenshots/banner.svg" alt="fmind/theme: Light design system and native themes for dev tools" width="760">
</p>

# fmind/theme

[![CI](https://github.com/fmind/theme/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/fmind/theme/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/fmind/theme)](https://github.com/fmind/theme/releases/latest) [![Go Reference](https://pkg.go.dev/badge/github.com/fmind/theme/v17/palette.svg)](https://pkg.go.dev/github.com/fmind/theme/v17/palette) [![License: MIT](https://img.shields.io/badge/license-MIT-174EA6)](LICENSE)

Light-only design system and native theme catalog for dev tools, sites, diagrams, and recordings.

Use [DESIGN.md](DESIGN.md), the static `theme` CLI, the zero-dep `palette` package, or raw files under `themes/`.

## Features

- **Static CLI**: Sync assets, verify drift, audit palettes and banners, check contrast, and export CSS.
- **Single source**: [DESIGN.md](DESIGN.md) owns color roles, typography, layout, and contrast rules.
- **Go palette API**: Import `palette` for canonical hex colors, ANSI slots, and WCAG contrast math.
- **Native ports**: Zero-dependency configs for terminals, shells, editors, agents, and diagrams.

| Code, shell, search and selection                    |
| :--------------------------------------------------- |
| ![Neovim and Fish in Zellij](screenshots/zellij.png) |

## Install

Install `theme` via Homebrew, Scoop, mise, Go, or [GitHub Releases](https://github.com/fmind/theme/releases/latest).

```bash
brew install fmind/tap/theme
mise use -g github:fmind/theme
go install github.com/fmind/theme/v17/cmd/theme@latest
```

For Go code needing only color constants and WCAG math, import `github.com/fmind/theme/v17/palette`.

## Usage

Run `theme --help` for full commands, flags, and `theme.yaml` schema.

```bash
theme sync --file tailwind=assets/fmind.css
theme check --file vhs=.github/assets/theme.tape --banner .github/assets/banner.svg
theme audit --banner .github/assets/banner.svg assets/styles.css
theme contrast primary canvas --min 7
theme export --format css --prefix ""
```

## Palette

![Fmind colors and their roles](screenshots/palette.svg)

Full token roles, contrast ratios, and component rules live in [DESIGN.md](DESIGN.md).

<details>
<summary>Full palette table</summary>

| Color         | Hex       | Syntax and text                     | Interface and backgrounds                          |
| :------------ | :-------- | :---------------------------------- | :------------------------------------------------- |
| White         | `#FFFFFF` | Label text on dark fills            | Main background                                    |
| Off-white     | `#F8F9FA` | —                                   | Soft web bands, bento containers                   |
| Light gray    | `#F1F3F4` | —                                   | Panels, cursor line, neutral diffs                 |
| Hairline gray | `#DADCE0` | —                                   | Quiet web card hairlines and dividers              |
| Gray          | `#9AA0A6` | —                                   | Decorative separators                              |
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

</details>

## Native port catalog

Zero-dependency native ports ship under `themes/`.

| Tool            | Files                                                                                                                                             | Install summary                                                                       |
| :-------------- | :------------------------------------------------------------------------------------------------------------------------------------------------ | :------------------------------------------------------------------------------------ |
| Antigravity App | [plugin.json](themes/antigravity/plugin.json), [fmind.json](themes/antigravity/themes/fmind.json), [logo.svg](themes/antigravity/assets/logo.svg) | Copy `themes/antigravity` to `~/.gemini/config/plugins/fmind-theme`                   |
| Atuin           | [fmind.toml](themes/atuin/fmind.toml)                                                                                                             | Copy to `~/.config/atuin/themes/fmind.toml` and set `name = "fmind"`                  |
| bat             | [fmind.tmTheme](themes/bat/fmind.tmTheme)                                                                                                         | Copy to `$(bat --config-dir)/themes/fmind.tmTheme` and run `bat cache --build`        |
| CSS             | [fmind.css](themes/css/fmind.css)                                                                                                                 | Load `<link rel="stylesheet" href="fmind.css">` before site styles                    |
| delta           | [fmind.gitconfig](themes/delta/fmind.gitconfig)                                                                                                   | Include from `~/.gitconfig` after installing the `bat` theme                          |
| DuckDB          | [fmind.duckdbrc](themes/duckdb/fmind.duckdbrc)                                                                                                    | Append to `~/.duckdbrc` or pass via `-init`                                           |
| eza             | [fmind.yml](themes/eza/fmind.yml)                                                                                                                 | Copy to `~/.config/eza/theme.yml`                                                     |
| Fish            | [fmind.theme](themes/fish/fmind.theme)                                                                                                            | Copy to `~/.config/fish/themes/fmind.theme` and choose `fmind`                        |
| fzf             | [fmind.conf](themes/fzf/fmind.conf)                                                                                                               | Copy to `~/.config/fzf/fmind.conf` and export `FZF_DEFAULT_OPTS_FILE`                 |
| Ghostty         | [fmind](themes/ghostty/fmind)                                                                                                                     | Copy to `~/.config/ghostty/themes/fmind` and set `theme = fmind`                      |
| Git             | [fmind.gitconfig](themes/git/fmind.gitconfig)                                                                                                     | Include from `~/.gitconfig`                                                           |
| Glamour         | [fmind.json](themes/glamour/fmind.json)                                                                                                           | Copy to `~/.config/glamour/fmind.json` and export `GLAMOUR_STYLE`                     |
| LazyGit         | [fmind.yml](themes/lazygit/fmind.yml)                                                                                                             | Merge into LazyGit `config.yml` or `LG_CONFIG_FILE`                                   |
| Mermaid         | [fmind.json](themes/mermaid/fmind.json), [fmind.css](themes/mermaid/fmind.css)                                                                    | Pass `fmind.json` to Mermaid and load `fmind.css`                                     |
| Neovim          | [fmind.lua](themes/nvim/colors/fmind.lua), [lualine](themes/nvim/lua/lualine/themes/fmind.lua)                                                    | Copy into `~/.config/nvim/` and set `colorscheme fmind`                               |
| Pi Coding Agent | [fmind.json](themes/pi-coding-agent/fmind.json)                                                                                                   | Copy to `~/.pi/agent/themes/fmind.json` and set `"theme": "fmind"`                    |
| ripgrep         | [fmind.ripgreprc](themes/ripgrep/fmind.ripgreprc)                                                                                                 | Copy to `~/.config/ripgrep/fmind.ripgreprc` and export `RIPGREP_CONFIG_PATH`          |
| Starship        | [fmind.toml](themes/starship/fmind.toml)                                                                                                          | Merge `[palettes.fmind]` and `palette = "fmind"` into `~/.config/starship.toml`       |
| Tailwind CSS    | [fmind.css](themes/tailwind/fmind.css)                                                                                                            | Import `@import "./fmind.css";` after `@import "tailwindcss";`                        |
| Typst           | [fmind.typ](themes/typst/fmind.typ)                                                                                                               | Import `fmind.typ` and apply `#show: fmind-diagram` or `#show: fmind-doc`             |
| VHS             | [fmind.tape](themes/vhs/fmind.tape)                                                                                                               | Copy beside your tape and load with `Source fmind.tape`                               |
| Yazi            | [fmind.toml](themes/yazi/fmind.toml)                                                                                                              | Merge into `~/.config/yazi/theme.toml` alongside the `bat` theme                      |
| Zellij          | [fmind.kdl](themes/zellij/fmind.kdl)                                                                                                              | Copy to `~/.config/zellij/themes/fmind.kdl` and set `theme "fmind"`                   |
| Zensical        | [fmind.css](themes/zensical/fmind.css)                                                                                                            | Copy to `docs/stylesheets/fmind.css` and load via `extra_css` on the `default` scheme |

Brand masters, social banners, and wallpapers live under `artworks/`, `banners/`, and `wallpapers/`.

## Development

| Task                | Purpose                                                      |
| :------------------ | :----------------------------------------------------------- |
| `mise run install`  | Download Go modules and install Git hooks                    |
| `mise run generate` | Regenerate CSS, Tailwind, and palette SVG from `DESIGN.md`   |
| `mise run claims`   | Regenerate living specs and diagrams under `claims/`         |
| `mise run format`   | Format Go sources, docs, and config files                    |
| `mise run all`      | Run offline checks, tests, claims verification, and build    |
| `mise run secure`   | Run online vulnerability, workflow, and external link audits |

## AI Agents

- **Skill**: Install via `gh skill install fmind/theme theme` ([SKILL.md](skills/theme/SKILL.md)).
- **Specs and API**: Read [claims/README.md](claims/README.md), [DESIGN.md](DESIGN.md), and `go doc github.com/fmind/theme/v17/palette`.
- **Contributors**: Start with [AGENTS.md](AGENTS.md) and `.agents/skills/`.

## Security

Report vulnerabilities via the [security policy](https://github.com/fmind/theme/security/policy).

## License

[MIT](LICENSE) © Médéric Hurier (Fmind). Outlined Google Sans lettering retains its [OFL license](artworks/OFL.txt).
