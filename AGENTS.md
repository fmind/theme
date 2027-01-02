# AGENTS.md

`fmind/theme` provides the Fmind light-only design system, native theme ports under `themes/`, static brand assets, the zero-dependency `palette` package, and the `theme` CLI (`github.com/fmind/theme/v17`).

## Invariants

- **Fixed palette**: Never change the 23 canonical hex colors in [DESIGN.md](DESIGN.md) or [palette/palette.go](palette/palette.go) without explicit approval. Sync external consumers (`fmind/www` `tests/portfolio.spec.cjs`) when approved.
- **Generated assets**: Edit tokens in [DESIGN.md](DESIGN.md) and run `mise run generate` instead of editing `themes/css/fmind.css`, `themes/tailwind/fmind.css`, or `screenshots/palette.svg`.
- **Lean public API**: Keep [palette/](palette/palette.go) stdlib-only with zero embeds, keep root [embed.go](embed.go) (`DESIGN.md`, `LICENSE`, `themes/**`, `artworks/logo.png`, `banners/youtube.png`) minimal, keep CLI and engine internals under `internal/`, and follow Go Semantic Import Versioning (`/v17`) on major tags.
- **Native ports and pins**: Ship zero-dependency configs under `themes/`. Downstream repos pin `github:fmind/theme` and `fmind/dot` pins paths and checksums, so treat renames or removals as breaking major changes.
- **Offline gates**: Keep `check`, `test`, `build`, and `all` offline. Reserve network audits for `mise run secure`.
- **Static assets**: Keep `artworks/`, `banners/`, `screenshots/`, and `wallpapers/` static and preserve `artworks/OFL.txt`.

## Commands

- **Offline gate**: `mise run all` (checks, tests, and build).
- **Regenerate**: `mise run generate` (CSS, Tailwind, and `screenshots/palette.svg` from [DESIGN.md](DESIGN.md)).
- **Format**: `mise run format` (Go sources, docs, and config files).
- **Online audit**: `mise run secure` (vulnerabilities, workflows, and external links).

## Where to Look

- **[DESIGN.md](DESIGN.md)**: Tokens, typography, shadows, components, contrast, and usage rules.
- **[README.md](README.md)**: User-facing CLI guide, catalog (`### Themes`), palette (`### Palette`), brand assets, and terminal delegation.
- **Workflows**: Use [theme-port](.agents/skills/theme-port/SKILL.md) for port changes and [theme-release](.agents/skills/theme-release/SKILL.md) for releases.
