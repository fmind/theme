# AGENTS.md

Fmind light theme and design system: [DESIGN.md](DESIGN.md), native ports under `themes/`, and brand artwork.

Keep only three root Markdown files: `AGENTS.md`, `DESIGN.md`, and [README.md](README.md).

## Principles

- **Keep the palette fixed**: Never add, remove, or change the 15 Google News colors or eight custom shades without explicit approval.
- **Sync palette consumers**: [DESIGN.md](DESIGN.md) owns the 23 canonical hex colors across `checks/palette.yaml`, `README.md`, `screenshots/palette.svg`, `docs/assets/banner.svg`, and `fmind/www` `tests/browser.spec.cjs` (keeping `4.5:1` text contrast and `3:1` control contrast with non-color cues).
- **Change design tokens in `DESIGN.md` only**: Regenerate `themes/css/fmind.css` and `themes/tailwind/fmind.css` via `mise run tokens` instead of hand-editing.
- **Sync design.md version refs**: When bumping `npm:@google/design.md`, run `mise lock npm:@google/design.md` and update `@google/design.md@<version>` references.
- **Ship native, focused ports**: Follow [theme-port](.agents/skills/theme-port/SKILL.md) with zero dependencies or build steps, keeping only ports deployed by `fmind/dot`, rendered by a Fmind project, or leading Linux and macOS dev, data, or AI tools.
- **Skip new single-key snippet ports**: Document trivial one-key defaults in terminal-delegation notes rather than adding new wrapper folders, and prune legacy wrapper ports only at a planned major release.
- **Cite formats and honor pins**: Drop any port lacking a cited upstream `Format:` URL, and treat path renames or removals under `themes/` as breaking major changes because `fmind/dot` pins paths and checksums.
- **Regenerate visuals cleanly**: Edit artwork logic in `internal/themeops/artwork.go` (`mise run artwork`, preserving `artworks/OFL.txt`), and regenerate Linux screenshots via `mise -C screenshots install && mise run screenshots`.
- **Keep gates offline**: Keep `check`, `test`, `build`, and `all` strictly offline, verify changed ports in an isolated real app, and reserve online audits for `mise run secure`.
- **Respect formatting boundaries**: Format only `dprint.jsonc` paths and Go sources, never native `themes/`, `screenshots/samples/`, generated artwork, or lockfiles, and use `git grep` to search files hidden by `.ignore`.

## Commands

- **Install**: `mise install && mise run install`
- **Format**: `mise run format`
- **Offline gate**: `mise run all` (runs `check`, `test`, and `build`)
- **Online audit**: `mise run secure` (runs `vuln`, `audit-mise`, Trivy, online `arbitre`, and online `lychee`)
- **List tasks**: `mise tasks`
- **Releases**: Follow [theme-release](.agents/skills/theme-release/SKILL.md)

## Layout

- **`DESIGN.md` & `themes/`**: Canonical design system tokens and native app ports.
- **`cmd/theme-ops/` & `internal/themeops/`**: Go 1.27 maintenance CLI, design linter wrapper, artwork generator, screenshot capture, and offline test suite (`checks/palette.yaml` holds syntax and ANSI roles).
- **`artworks/`, `banners/`, `docs/assets/banner.svg`, `screenshots/`, `wallpapers/`**: Source inputs, standalone repo header banner, and rendered assets (`screenshots/mise.toml` pins Linux capture tools).
- **`.agents/skills/`**: Repo workflows (`theme-port`, `theme-release`). Community and security defaults inherit from `fmind/.github`.
