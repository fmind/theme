<p align="center">
  <img src="screenshots/banner.svg" alt="fmind/theme: Light design system and native themes for dev tools" width="760">
</p>

# fmind/theme

[![CI](https://github.com/fmind/theme/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/fmind/theme/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/fmind/theme)](https://github.com/fmind/theme/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-174EA6)](LICENSE)

Light-only design system and native theme catalog for Fmind terminals, editors, coding agents, sites, diagrams, and recordings.

Copy any native file under `themes/` with **zero build steps or dependencies**, or drop [fmind.css](themes/css/fmind.css) or [DESIGN.md](DESIGN.md) into a project.

```mermaid
mindmap
  root((fmind/theme))
    Design system
      DESIGN.md
      Palette tokens
      Brand assets
    Terminals and CLI
      Ghostty and Zellij
      Fish and Starship
      bat, delta, fzf
    Editors and Agents
      Neovim and lualine
      Antigravity App
      Pi Coding Agent
    Docs and Visuals
      CSS and Tailwind
      Zensical and Mermaid
      Typst and VHS
```

## Features

- **Brand assets**: Ready-to-use logo, [wallpapers](#brand-assets), and [social banners](#brand-assets).
- **Single source of truth**: [DESIGN.md](DESIGN.md) defines color roles, typography, layout, shapes, components, and do's/don'ts.
- **Native tool ports**: Zero-dependency configs covering terminals, shells, editors, coding agents, docs, diagrams, and recordings.
- **Accessible light palette**: 15 Google News hex colors plus 8 custom shades with dark text roles, bright accents, and pale surfaces.

| Code, shell, search and selection                    |
| :--------------------------------------------------- |
| ![Neovim and Fish in Zellij](screenshots/zellij.png) |

| Markdown                                        |
| :---------------------------------------------- |
| ![Markdown in Neovim](screenshots/markdown.png) |

## Install

Install the static `theme` CLI (embeds `DESIGN.md`, all native themes, and brand assets) via **Homebrew**, **Scoop**, `mise`, Go, or [GitHub Releases](https://github.com/fmind/theme/releases/latest):

```bash
# macOS / Linux (Homebrew)
brew install fmind/tap/theme

# Windows (Scoop)
scoop bucket add fmind https://github.com/fmind/scoop-bucket
scoop install fmind/theme

# mise or Go
mise use -g github:fmind/theme
go install github.com/fmind/theme/v16/cmd/theme@latest
```

Or copy any target file under `themes/<tool>/` directly (see [Themes](#themes) for paths), or use Fmind's dotfiles repository ([fmind/dot](https://github.com/fmind/dot)) to deploy `~/.agents/DESIGN.md` and tool themes automatically.

## Usage

### CLI

| Command            | Purpose                                                             | Key flags                                                           |
| :----------------- | :------------------------------------------------------------------ | :------------------------------------------------------------------ |
| `list`             | List embedded assets, sizes, and SHA-256 digests                    | `--json`                                                            |
| `show PATH`        | Print `DESIGN.md` or any embedded asset verbatim to stdout          | `-h`/`--help`                                                       |
| `sync`             | Atomically copy embedded assets into repo destinations              | `--file <src>=<dst>`, `--config`, `-n`/`--dry-run`, `--diff`        |
| `check`            | Verify synced files and configured palette audits without writing   | `--file <src>=<dst>`, `--audit`, `--ignore-hex`, `--diff`, `--json` |
| `audit [PATHS...]` | Scan CSS, SVG, HTML, and tape files against the 23 canonical colors | `--config`, `--ignore-hex`, `--json`                                |
| `export`           | Export embedded or custom `DESIGN.md` as CSS, Tailwind v4, or JSON  | `--from`, `--format`, `-o`/`--output`                               |
| `completion SHELL` | Print shell completions for `bash`, `zsh`, `fish`, or `pwsh`        | `-h`/`--help`                                                       |

```bash
theme sync --file themes/tailwind/fmind.css=assets/fmind.css
theme check --file themes/tailwind/fmind.css=assets/fmind.css --audit docs/assets/banner.svg
theme audit docs/assets/banner.svg
theme export --format tailwind
```

For multi-asset repositories, declare `sync:` and `audit:` rules in `theme.yaml` and run `theme sync` / `theme check`.

### Design system

| Consumer      | File                                                                                                    |
| :------------ | :------------------------------------------------------------------------------------------------------ |
| Coding agents | [DESIGN.md](DESIGN.md) (deployed to `~/.agents/DESIGN.md` by [fmind/dot](https://github.com/fmind/dot)) |
| Web pages     | [CSS](themes/css/fmind.css) or [Tailwind CSS](themes/tailwind/fmind.css)                                |
| Docs sites    | [Zensical](themes/zensical/fmind.css) (also fits Material for MkDocs)                                   |
| Diagrams      | [Typst](themes/typst/fmind.typ) or [Mermaid](themes/mermaid/fmind.json)                                 |
| Recordings    | [VHS](themes/vhs/fmind.tape)                                                                            |
| Brand assets  | [Logo, banners, and wallpapers](#brand-assets)                                                          |

### Palette

![Fmind colors and their roles](screenshots/palette.svg)

Full token roles, contrast rules, and component specs live in [DESIGN.md](DESIGN.md).

<details>
<summary>Full palette table (23 colors)</summary>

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

### Themes

| Tool            | Files                                                                                                                                             | Install                                                                                                                              | Format                                                                                                                       |
| :-------------- | :------------------------------------------------------------------------------------------------------------------------------------------------ | :----------------------------------------------------------------------------------------------------------------------------------- | :--------------------------------------------------------------------------------------------------------------------------- |
| Antigravity App | [plugin.json](themes/antigravity/plugin.json), [fmind.json](themes/antigravity/themes/fmind.json), [logo.svg](themes/antigravity/assets/logo.svg) | Copy `themes/antigravity` to `~/.gemini/config/plugins/fmind-theme`, validate with `agy plugin validate --strict`, then apply in App | [Antigravity Themes](https://antigravity.google/docs/themes/?tab=app)                                                        |
| Atuin           | [fmind.toml](themes/atuin/fmind.toml)                                                                                                             | Copy to `~/.config/atuin/themes/fmind.toml` and set `[theme] name = "fmind"` in `~/.config/atuin/config.toml`                        | [Atuin theming](https://docs.atuin.sh/latest/guide/theming/)                                                                 |
| bat             | [fmind.tmTheme](themes/bat/fmind.tmTheme)                                                                                                         | Copy to `$(bat --config-dir)/themes/fmind.tmTheme`, run `bat cache --build`, and set `--theme=fmind` in `~/.config/bat/config`       | [bat themes](https://github.com/sharkdp/bat#adding-new-themes)                                                               |
| CSS             | [fmind.css](themes/css/fmind.css)                                                                                                                 | Load via `<link rel="stylesheet" href="fmind.css">` before site styles (generated from `DESIGN.md`)                                  | [CSS custom properties](https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Cascading_variables/Using_custom_properties) |
| delta           | [fmind.gitconfig](themes/delta/fmind.gitconfig)                                                                                                   | Install the `bat` theme first, then `[include] path = .../themes/delta/fmind.gitconfig` in `~/.gitconfig`                            | [delta configuration](https://dandavison.github.io/delta/configuration.html)                                                 |
| DuckDB          | [fmind.duckdbrc](themes/duckdb/fmind.duckdbrc)                                                                                                    | Append to `~/.duckdbrc` or run `duckdb -init fmind.duckdbrc` (delegates ANSI names to terminal palette)                              | [DuckDB CLI highlighting](https://duckdb.org/docs/stable/clients/cli/syntax_highlighting)                                    |
| eza             | [fmind.yml](themes/eza/fmind.yml)                                                                                                                 | Copy to `~/.config/eza/theme.yml`                                                                                                    | [eza_colors(5)](https://github.com/eza-community/eza/blob/main/man/eza_colors-explanation.5.md)                              |
| Fish            | [fmind.theme](themes/fish/fmind.theme)                                                                                                            | Copy to `~/.config/fish/themes/fmind.theme` and run `fish_config theme choose fmind` in `conf.d` (Fish 3.4+)                         | [fish theme files](https://fishshell.com/docs/current/cmds/fish_config.html#theme-files)                                     |
| fzf             | [fmind.conf](themes/fzf/fmind.conf)                                                                                                               | Copy to `~/.config/fzf/fmind.conf` and set `FZF_DEFAULT_OPTS_FILE="$HOME/.config/fzf/fmind.conf"`                                    | [fzf(1)](https://github.com/junegunn/fzf/blob/master/man/man1/fzf.1)                                                         |
| Ghostty         | [fmind](themes/ghostty/fmind)                                                                                                                     | Copy to `~/.config/ghostty/themes/fmind` and set `theme = fmind` in `~/.config/ghostty/config` (Ghostty 1.2.0+)                      | [Ghostty config](https://ghostty.org/docs/config/reference)                                                                  |
| Git             | [fmind.gitconfig](themes/git/fmind.gitconfig)                                                                                                     | Include from `~/.gitconfig` via `[include] path = .../themes/git/fmind.gitconfig`                                                    | [git-config color](https://git-scm.com/docs/git-config#Documentation/git-config.txt-color)                                   |
| Glamour         | [fmind.json](themes/glamour/fmind.json)                                                                                                           | Copy to `~/.config/glamour/fmind.json` and set `GLAMOUR_STYLE="$HOME/.config/glamour/fmind.json"` (also themes `gh`)                 | [Glamour styles](https://github.com/charmbracelet/glamour/tree/main/styles)                                                  |
| LazyGit         | [fmind.yml](themes/lazygit/fmind.yml)                                                                                                             | Merge `gui.colorScheme` and `gui.theme` into `config.yml` or append to `LG_CONFIG_FILE`                                              | [lazygit Config.md](https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md#color-attributes)                    |
| Mermaid         | [fmind.json](themes/mermaid/fmind.json), [fmind.css](themes/mermaid/fmind.css)                                                                    | Pass `fmind.json` via frontmatter or `mermaid.initialize()` and load `fmind.css` as host CSS (Mermaid v13)                           | [Mermaid theming](https://mermaid.js.org/config/theming.html)                                                                |
| Neovim          | [fmind.lua](themes/nvim/colors/fmind.lua), [lualine](themes/nvim/lua/lualine/themes/fmind.lua)                                                    | Copy `colors/fmind.lua` and `lua/lualine/themes/fmind.lua` into `~/.config/nvim/` and set `colorscheme fmind`                        | [Neovim :colorscheme](https://neovim.io/doc/user/syntax/#%3Acolorscheme)                                                     |
| Pi Coding Agent | [fmind.json](themes/pi-coding-agent/fmind.json)                                                                                                   | Copy to `~/.pi/agent/themes/fmind.json` and set `"theme": "fmind"` in `~/.pi/agent/settings.json`                                    | [Pi themes](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/themes.md)                             |
| ripgrep         | [fmind.ripgreprc](themes/ripgrep/fmind.ripgreprc)                                                                                                 | Copy to `~/.config/ripgrep/fmind.ripgreprc` and set `RIPGREP_CONFIG_PATH` (or append flags to your config)                           | [ripgrep config](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md#configuration-file)                              |
| Starship        | [fmind.toml](themes/starship/fmind.toml)                                                                                                          | Merge `[palettes.fmind]` and `palette = "fmind"` into `~/.config/starship.toml`                                                      | [Starship palettes](https://starship.rs/config/#prompt)                                                                      |
| Tailwind CSS    | [fmind.css](themes/tailwind/fmind.css)                                                                                                            | Import `@import "./fmind.css";` after `@import "tailwindcss";` (Tailwind v4, generated from `DESIGN.md`)                             | [Tailwind theme](https://tailwindcss.com/docs/theme)                                                                         |
| Typst           | [fmind.typ](themes/typst/fmind.typ)                                                                                                               | Copy beside `.typ` sources, `#import "fmind.typ": *`, and apply `#show: fmind-diagram` or `#show: fmind-doc`                         | [Typst color](https://typst.app/docs/reference/visualize/color/)                                                             |
| VHS             | [fmind.tape](themes/vhs/fmind.tape)                                                                                                               | Copy beside your tape and load with `Source fmind.tape`                                                                              | [VHS Set Theme](https://github.com/charmbracelet/vhs#set-theme)                                                              |
| Yazi            | [fmind.toml](themes/yazi/fmind.toml)                                                                                                              | Merge into `~/.config/yazi/theme.toml` and install the `bat` theme at `mgr.syntect_theme`                                            | [Yazi theme.toml](https://yazi-rs.github.io/docs/configuration/theme/)                                                       |
| Zellij          | [fmind.kdl](themes/zellij/fmind.kdl)                                                                                                              | Copy to `~/.config/zellij/themes/fmind.kdl` and set `theme "fmind"` in `~/.config/zellij/config.kdl` (Zellij 0.42+)                  | [Zellij themes](https://zellij.dev/documentation/themes)                                                                     |
| Zensical        | [fmind.css](themes/zensical/fmind.css)                                                                                                            | Copy to `docs/stylesheets/fmind.css`, set `primary = "custom"` and `accent = "custom"` on `default`, and load via `extra_css`        | [Zensical custom colors](https://zensical.org/docs/setup/colors/#custom-colors)                                              |

### Port notes

<details>
<summary>Notes for CSS, Tailwind, Typst, and Zensical</summary>

- **CSS & Tailwind CSS**: Both files are generated from [DESIGN.md](DESIGN.md) via `mise run generate`. Load [Google Sans](https://github.com/googlefonts/googlesans) and [Google Sans Code](https://github.com/googlefonts/googlesans-code) separately.
- **Typst**: Pure Typst stdlib with zero external packages. Copy [fmind.tmTheme](themes/bat/fmind.tmTheme) beside your `.typ` sources (or pass its relative path) and apply `#show: fmind-doc.with(code-theme: read("fmind.tmTheme", encoding: none))` for syntax highlighting.
- **Zensical & Material for MkDocs**: [themes/zensical/fmind.css](themes/zensical/fmind.css) styles the light `default` scheme and bundles Mermaid v13 dark overrides for optional `slate` schemes. Material for MkDocs uses the same variables via `extra_css`.

</details>

### Brand assets

Static brand masters and ready-to-upload exports live under `artworks/`, `banners/`, and `wallpapers/`. Copy files unchanged instead of recoloring them.

<details>
<summary>Masters, banners, and wallpapers</summary>

- **Masters**: [logo.png](artworks/logo.png), [composition.svg](artworks/composition.svg) (outlined Google Sans lettering under [OFL license](artworks/OFL.txt)).
- **Banners**: YouTube 2560×1440 ([PNG](banners/youtube.png), [SVG](banners/youtube.svg)), X/Bluesky/Mastodon 1500×500 ([PNG](banners/social-1500x500.png), [SVG](banners/social-1500x500.svg)), LinkedIn 1584×396 ([PNG](banners/linkedin.png), [SVG](banners/linkedin.svg)), Reddit 1920×384 ([PNG](banners/reddit.png), [SVG](banners/reddit.svg)).
- **Wallpapers**: Desktop 16:9 ([PNG](wallpapers/fmind-desktop-16x9.png), [SVG](wallpapers/fmind-desktop-16x9.svg)), Laptop 16:10 ([PNG](wallpapers/fmind-laptop-16x10.png), [SVG](wallpapers/fmind-laptop-16x10.svg)), Ultrawide 21:9 ([PNG](wallpapers/fmind-ultrawide-21x9.png), [SVG](wallpapers/fmind-ultrawide-21x9.svg)), Tablet 3:4 ([PNG](wallpapers/fmind-tablet-3x4.png), [SVG](wallpapers/fmind-tablet-3x4.svg)), Phone 9:20 ([PNG](wallpapers/fmind-phone-9x20.png), [SVG](wallpapers/fmind-phone-9x20.svg)), Square ([PNG](wallpapers/fmind-square.png), [SVG](wallpapers/fmind-square.svg)).

</details>

### Terminal delegation

<details>
<summary>Single-key defaults for terminal-delegated tools</summary>

These tools need only a single preference to delegate colors to your Fmind terminal palette:

- **Antigravity CLI (`agy`)**: keep `"colorScheme": "terminal"` in `~/.gemini/antigravity-cli/settings.json`.
- **Claude Code**: run `/theme` and pick **Light (ANSI colors only)** (`"theme": "light-ansi"` in `~/.claude/settings.json`).
- **Fastfetch**: set `"display": { "color": { "keys": "blue", "title": "green" } }` in `~/.config/fastfetch/config.jsonc`.
- **GitHub Copilot CLI**: run `/settings theme default` (`"theme": "default"` in `~/.copilot/settings.json`).

</details>

### Environment one-liners

<details>
<summary>GREP_COLORS, JQ_COLORS, LESS_TERMCAP, and Lazydocker</summary>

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

- **Lazydocker**: reuse the `gui.theme` hex keys (`activeBorderColor`, `inactiveBorderColor`, `selectedLineBgColor`, `optionsTextColor`) from [LazyGit](themes/lazygit/fmind.yml).

</details>

## Development

Contributors and coding agents: start with [AGENTS.md](AGENTS.md), [theme-port](.agents/skills/theme-port/SKILL.md), and [theme-release](.agents/skills/theme-release/SKILL.md).

<details>
<summary>Common mise tasks</summary>

| Task                               | Purpose                                                      |
| :--------------------------------- | :----------------------------------------------------------- |
| `mise install && mise run install` | Install pinned toolchain, Go modules, and Git hooks          |
| `mise run generate`                | Regenerate CSS, Tailwind, and palette SVG from `DESIGN.md`   |
| `mise run format`                  | Format Go sources, docs, and config files                    |
| `mise run check`                   | Run offline static, design, link, leak, and workflow checks  |
| `mise run test`                    | Run offline Go and Typst tests with the race detector        |
| `mise run all`                     | Run offline checks, tests, and build                         |
| `mise run secure`                  | Run online vulnerability, workflow, and external link audits |

</details>

## Security

Report vulnerabilities via the [security policy](https://github.com/fmind/theme/security/policy).

## License

[MIT](LICENSE) © Médéric Hurier (Fmind). Outlined Google Sans lettering retains its [OFL license](artworks/OFL.txt).
