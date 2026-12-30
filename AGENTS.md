# AGENTS.md

`fmind/theme` provides the Fmind light-only design system, native theme ports under `themes/`, and brand artwork.

It ships zero-dependency, copy-ready configs anchored by [DESIGN.md](DESIGN.md), leaving tool installation and deployment to downstream consumers.

## Principles

- **Keep the palette fixed**: Never add, remove, or change the 15 Google News colors or eight custom shades without explicit approval.
- **Sync palette consumers**: [DESIGN.md](DESIGN.md) owns the 23 canonical hex colors across [README.md](README.md), `screenshots/palette.svg`, `screenshots/banner.svg`, and `fmind/www` `tests/portfolio.spec.cjs`.
- **Meet contrast targets**: Maintain `4.5:1` text contrast and `3:1` control contrast with non-color cues.
- **Generate derived files**: Edit tokens in `DESIGN.md` or `themes/mermaid/fmind.css` and run `mise run generate` instead of editing generated CSS, Tailwind, terminal, CLI, TextMate, Zensical Mermaid, or SVG outputs.
- **Ship native ports**: Follow [theme-port](.agents/skills/theme-port/SKILL.md) with zero dependencies or build steps.
- **Keep ports selective**: Retain only ports deployed by `fmind/dot`, rendered by a Fmind project, or leading Linux and macOS dev, data, or AI tools.
- **Skip single-key snippet ports**: Document trivial one-key defaults in terminal-delegation notes instead of adding new wrapper folders.
- **Cite upstream formats**: Drop any port lacking a cited upstream `Format:` HTTPS URL.
- **Treat path changes as breaking**: `fmind/dot` pins paths and checksums under `themes/`, so prune legacy wrappers and rename or remove ports only at a planned major release.
- **Regenerate visuals from source**: Edit artwork logic in `internal/themeops/artwork.go` while preserving `artworks/OFL.txt`, and refresh Linux screenshots from synthetic inputs.
- **Keep gates offline**: Keep `check`, `test`, `build`, and `all` strictly offline and reserve online audits for `mise run secure`.
- **Verify ports live**: Test changed ports in an isolated real app before shipping.
- **Respect formatting boundaries**: Format only `dprint.jsonc` paths and Go sources, never native `themes/`, `screenshots/samples/`, generated artwork, or lockfiles.

## Commands

- **Install**: `mise install && mise run install` (pinned tools, Go modules, and Git hooks).
- **Offline gate**: `mise run all` (runs `check`, `test`, and `build`). List tasks via `mise tasks`.
- **Format**: `mise run format` (formats Go sources, docs, and config files).
- **Regenerate**: `mise run generate`, `mise -C artworks install && mise run artwork`, or `mise -C screenshots install && mise run screenshots` (Linux).
- **Focused checks and tests**: `mise run check`, `mise run test`, or `go test -race ./... -run <Test>`.
- **Online audit**: `mise run secure` (runs `vuln`, `audit-mise`, Trivy, online `arbitre`, and online `lychee`).
- **Workflows**: Manage ports via [theme-port](.agents/skills/theme-port/SKILL.md) and publish releases via [theme-release](.agents/skills/theme-release/SKILL.md).

## Layout

- **`DESIGN.md` and `themes/`**: Canonical design system tokens and native app ports.
- **`cmd/theme-ops/` and `internal/themeops/`**: Go maintenance CLI, design linter, unified theme/CSS/SVG generator, artwork generator, screenshot capture, and offline tests.
- **`artworks/`, `banners/`, `screenshots/`, `wallpapers/`**: Branding sources (`artworks/mise.toml` pins `resvg`), repo banner (`screenshots/banner.svg`), Linux capture config (`screenshots/mise.toml`), and rendered assets.
- **`.agents/skills/`**: Repo workflows for [theme-port](.agents/skills/theme-port/SKILL.md) and [theme-release](.agents/skills/theme-release/SKILL.md).
- **Docs and policies**: [README.md](README.md) owns the user-facing catalog, `mise.toml` owns tasks and pins, and security and community policies inherit from `fmind/.github`.

## Gotchas

- **Only three root Markdown files**: Repo tests reject any root `*.md` file outside `AGENTS.md`, `DESIGN.md`, and `README.md`, including temporary release notes.
- **Files hidden by `.ignore`**: `*.lock`, `go.sum`, and generated branding SVGs are excluded from ripgrep, so use `git grep` to search the full repo.
