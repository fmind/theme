# AGENTS.md

Fmind light theme and design system: [DESIGN.md](DESIGN.md), native ports under `themes/`, and brand artwork. Keep only four root Markdown files: `AGENTS.md`, `CHANGELOG.md`, `DESIGN.md`, and [README.md](README.md).

## Principles

- **Keep the palette fixed**: Never add, remove, or change the 15 Google News colors or five custom shades without explicit approval. [DESIGN.md](DESIGN.md) owns the 20 canonical hex colors; keep `DESIGN.md`, `checks/palette.yaml`, `README.md`, `screenshots/palette.svg`, and `fmind/www` `tests/test_palette.py` in sync (`4.5:1` text contrast; `3:1` controls plus non-color cues).
- **Change design tokens in `DESIGN.md` only**: Regenerate `themes/css/fmind.css` and `themes/tailwind/fmind.css` via `mise run tokens` (never hand-edit); when bumping `npm:@google/design.md`, run `mise lock npm:@google/design.md` and sync `@google/design.md@<version>` refs.
- **Native, focused ports**: Ship native port files only (zero dependencies or build steps) via [theme-port](.agents/skills/theme-port/SKILL.md), keeping only ports deployed by `fmind/dot`, rendered by a Fmind project, or leading Linux/macOS dev/data/AI tools; drop any port lacking a cited upstream `Format:`. Treat path renames/removals as breaking major changes (`fmind/dot` checksum pins depend on `themes/` paths).
- **Regenerate visuals and keep checks offline**: Edit branding in `artworks/generate.py` (`mise -C artworks install && mise run artwork`, preserving `artworks/OFL.txt`) and regenerate screenshots on Linux (`mise -C screenshots install && mise run screenshots`). Keep `checks/` generic and offline; verify changed ports in the isolated real app.
- **Formatting boundaries**: Format only `dprint.jsonc` paths and non-excluded Python; never format native `themes/`, `screenshots/samples/`, generated artwork, or lockfiles. Use `git grep` to search files hidden by `.ignore`.

## Commands

- **Install**: `mise install && mise run install`
- **Format**: `mise run format`
- **Offline iterate**: `mise run check:local && mise run test`
- **Full gate**: `mise run all` (adds `check:vuln`, matching CI; list all via `mise tasks`).
- **Releases**: Follow [theme-release](.agents/skills/theme-release/SKILL.md).

## Layout

- **`DESIGN.md` & `themes/`**: Canonical design system tokens and native app ports.
- **`artworks/`, `banners/`, `screenshots/`, `wallpapers/`**: Source visual generators and rendered assets (media tools pinned in subdir `mise.toml`).
- **`checks/` & `.agents/skills/`**: Offline invariant tests and repo workflows (`theme-port`, `theme-release`); community and security defaults inherit from `fmind/.github`.
