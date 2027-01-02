# AGENTS.md

`fmind/theme` provides the Fmind light-only design system, native theme ports, brand assets, zero-dependency `palette` package, and static `theme` CLI.

Code holds details and `claims/` holds intent, so read [claims/README.md](claims/README.md) and [claims/CONTEXT.md](claims/CONTEXT.md) alongside [DESIGN.md](DESIGN.md) before editing.

## Principles

- **Fixed palette**: Never alter the canonical hex colors in the design spec or palette package without explicit approval, syncing external consumers when approved.
- **Generated assets**: Edit tokens in the design spec and regenerate CSS, Tailwind, and palette SVG outputs instead of patching generated files.
- **Lean public API**: Keep the public palette package stdlib-only with zero embeds, keep root embeds minimal, and follow Go Semantic Import Versioning on major tags.
- **Stable native ports**: Ship zero-dependency tool configs and treat path renames or removals as breaking major changes for pinned downstream consumers.
- **Offline gates**: Keep check, test, build, and all offline, reserving network audits for the security task.
- **Static brand assets**: Preserve static artworks, banners, screenshots, wallpapers, and font licenses unchanged.
- **Releases**: Follow global `git-delivery`, bump `themes/antigravity/plugin.json` when `themes/antigravity/` changes, and update `/vN` and `fmind/dot` pins on major or port changes.

## Commands

- **Offline gate**: `mise run all` (checks, tests, claims check, and build).
- **Regenerate**: `mise run generate` (CSS, Tailwind, and palette SVG) and `mise run claims` (living specs under `claims/`).
- **Format**: `mise run format` (Go sources, docs, and config files).
- **Online audit**: `mise run secure` (vulnerabilities, workflows, and external links).

## Layout

- **Specs and design**: [DESIGN.md](DESIGN.md), [claims/README.md](claims/README.md), [claims/CONTEXT.md](claims/CONTEXT.md), and root `claim_*_test.go`.
- **Go packages**: `palette/` (stdlib-only public API), root `embed.go`, `cmd/theme/` (CLI), and `internal/{cli,theme}/`.
- **Ports and assets**: `themes/`, `artworks/`, `banners/`, `screenshots/`, `wallpapers/`, and `skills/theme/SKILL.md`.
- **Docs and workflows**: [README.md](README.md) and [theme-port](.agents/skills/theme-port/SKILL.md).
