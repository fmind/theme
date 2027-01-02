# AGENTS.md

`fmind/theme` provides the Fmind light-only design system, native theme ports under `themes/`, static brand assets, and the `theme` CLI (`github.com/fmind/theme/v16`).

## Invariants

- **Fixed palette**: Never change the 23 canonical hex colors in [DESIGN.md](DESIGN.md) without explicit approval. Sync external consumers (`fmind/www` `tests/portfolio.spec.cjs`) when approved.
- **Generated assets**: Edit tokens in [DESIGN.md](DESIGN.md) and run `mise run generate` instead of editing `themes/css/fmind.css`, `themes/tailwind/fmind.css`, or `screenshots/palette.svg`.
- **Embedded CLI assets**: Keep root `embed.go` (`DESIGN.md`, `LICENSE`, `themes/**`, `artworks/logo.png`, `artworks/OFL.txt`, `banners/youtube.png`) in sync with repository files and follow Go Semantic Import Versioning (`/v16`) on major tags.
- **Native ports and pins**: Ship zero-dependency configs under `themes/`. Downstream repos pin `github:fmind/theme` and `fmind/dot` pins paths and checksums, so treat renames or removals as breaking major changes.
- **Offline gates**: Keep `check`, `test`, `build`, and `all` offline. Reserve network audits for `mise run secure`.
- **Static assets**: Keep `artworks/`, `banners/`, `screenshots/`, and `wallpapers/` static and preserve `artworks/OFL.txt`.

## Commands

- **Offline gate**: `mise run all` (checks, tests, and build).
- **Regenerate**: `mise run generate` (CSS, Tailwind, and `screenshots/palette.svg` from [DESIGN.md](DESIGN.md)).
- **Format**: `mise run format` (Go sources, docs, and config files).
- **Online audit**: `mise run secure` (vulnerabilities, workflows, and external links).

## Where to Look

- **[DESIGN.md](DESIGN.md)**: Tokens, typography, components, contrast, and usage rules.
- **[README.md](README.md)**: User-facing CLI guide, catalog (`### Themes`), palette (`### Palette`), brand assets, and terminal/env snippets.
- **Workflows**: Use [theme-port](.agents/skills/theme-port/SKILL.md) for port changes and [theme-release](.agents/skills/theme-release/SKILL.md) for releases.
