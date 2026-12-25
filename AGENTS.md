# AGENTS.md

Fmind light theme and design system: [DESIGN.md](DESIGN.md), native ports under `themes/`, and brand artwork.

Keep only three root Markdown files: `AGENTS.md`, `DESIGN.md`, and [README.md](README.md).

## Principles

### Palette and tokens

- **Keep the palette fixed**: Never add, remove, or change the 15 Google News colors or eight custom shades without explicit approval.
- **Sync palette consumers**: [DESIGN.md](DESIGN.md) owns the 23 canonical hex colors across `checks/palette.yaml`, `README.md`, `screenshots/palette.svg`, `docs/assets/banner.svg`, and `fmind/www` `tests/portfolio.spec.cjs`.
- **Meet contrast targets**: Maintain `4.5:1` text contrast and `3:1` control contrast with non-color cues.
- **Generate CSS tokens**: Change design tokens in `DESIGN.md` only and regenerate `themes/css/fmind.css` and `themes/tailwind/fmind.css` via `mise run tokens`.
- **Generate derived files**: Run `mise run generate` after editing `DESIGN.md`, `checks/palette.yaml`, or `themes/mermaid/fmind.css` to sync terminal, TextMate, Zensical Mermaid, and SVG outputs.

### Ports and assets

- **Ship native, focused ports**: Follow [theme-port](.agents/skills/theme-port/SKILL.md) with zero dependencies or build steps.
- **Keep ports selective**: Retain only ports deployed by `fmind/dot`, rendered by a Fmind project, or leading Linux and macOS dev, data, or AI tools.
- **Skip new single-key snippet ports**: Document trivial one-key defaults in terminal-delegation notes instead of adding new wrapper folders.
- **Prune legacy wrappers carefully**: Remove legacy wrapper ports only at a planned major release.
- **Cite formats and honor pins**: Drop any port lacking a cited upstream `Format:` URL.
- **Treat path changes as breaking**: `fmind/dot` pins paths and checksums under `themes/`, so renames or removals require a major release.
- **Regenerate visuals cleanly**: Edit artwork logic in `internal/themeops/artwork.go` (`mise run artwork`, preserving `artworks/OFL.txt`).
- **Regenerate screenshots**: Run `mise -C screenshots install && mise run screenshots` for Linux captures.

### Checks and formatting

- **Keep gates offline**: Keep `check`, `test`, `build`, and `all` strictly offline and reserve online audits for `mise run secure`.
- **Verify ports live**: Test changed ports in an isolated real app before shipping.
- **Respect formatting boundaries**: Format only `dprint.jsonc` paths and Go sources, never native `themes/`, `screenshots/samples/`, generated artwork, or lockfiles.
- **Search ignored files safely**: Use `git grep` to search files hidden by `.ignore`.

## Commands

- **Install**: `mise install && mise run install`
- **Format**: `mise run format`
- **Offline gate**: `mise run all` (runs `check`, `test`, and `build`).
- **Online audit**: `mise run secure` (runs `vuln`, `audit-mise`, Trivy, online `arbitre`, and online `lychee`).
- **List tasks**: `mise tasks`
- **Releases**: Follow [theme-release](.agents/skills/theme-release/SKILL.md).

## Layout

- **`DESIGN.md` and `themes/`**: Canonical design system tokens and native app ports.
- **`cmd/theme-ops/` and `internal/themeops/`**: Go 1.27 maintenance CLI, design linter and token compiler, artwork generator, screenshot capture, and offline tests.
- **`checks/palette.yaml`**: Syntax and ANSI color role definitions.
- **`artworks/`, `banners/`, `screenshots/`, `wallpapers/`**: Source inputs, standalone repo header banner (`docs/assets/banner.svg`), and rendered assets (`screenshots/mise.toml` pins Linux capture tools).
- **`.agents/skills/`**: Repo workflows (`theme-port`, `theme-release`).
- **Shared policies**: Community and security defaults inherit from `fmind/.github`.
