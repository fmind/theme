---
name: theme
description: "Sync, check, audit, and export Fmind light design system tokens, native themes, and brand assets via theme CLI."
license: MIT
---

# Fmind Theme

Use the static `theme` CLI ([fmind/theme](https://github.com/fmind/theme)) to sync embedded Fmind design assets into repositories, verify drift, audit palette compliance, and export CSS or Tailwind tokens.

The canonical light-only palette, typography, spacing, and WCAG contrast rules live in `DESIGN.md` (`theme show design` or `~/.agents/DESIGN.md`).

## Workflow

### 1. Sync and check repository assets

- Prefer `theme sync` and `theme check` over copying `~/.agents/themes/` files by hand so every repo stays pinned to its locked `github:fmind/theme` version.
- Use short tool aliases for single-file ports (`css`, `design`, `logo`, `tailwind`, `typst`, `vhs`, `youtube-banner`, `zensical`) and directory aliases for multi-file ports (`antigravity`, `mermaid`, `nvim`).
- Declare `sync:` and `audit:` rules in `theme.yaml` on multi-asset repositories so `mise run check` only runs `theme check`.

```bash
theme list
theme show design
theme sync --file tailwind=assets/fmind.css
theme sync --file mermaid=docs/mermaid
theme check --file vhs=.github/assets/theme.tape --banner .github/assets/banner.svg
```

### 2. Audit palette, banners, and contrast

- Run `theme audit` on CSS, SVG, HTML, and VHS tape files to reject off-palette hex colors and banned CSS patterns, adding `--banner <svg>` (or `audit.banners:` in `theme.yaml`) to enforce canonical README banner SVGs.
- Run `theme contrast <fg> <bg>` with canonical token names or `#RRGGBB` hex values (and optional `--min 4.5`) to verify WCAG 2.1 contrast directly in the terminal.
- Exempt an intentional third-party brand color on a single line with a `theme:ignore` comment rather than disabling audits.

```bash
theme audit --banner .github/assets/banner.svg assets/styles.css
theme contrast primary canvas --min 7
```

### 3. Export tokens or use Go palette directly

- Export CSS custom properties, Tailwind v4 `@theme` tokens, or JSON from the embedded `DESIGN.md` (or a custom `--from` spec).
- In Go code that only needs hex constants, ANSI slots, or WCAG contrast helpers without embedded files, import the stdlib-only `palette` package (`go doc github.com/fmind/theme/v17/palette`).

```bash
theme export --format css --prefix ""
theme export --format tailwind -o assets/fmind.css
```

## Gotchas

- **Light-only palette**: Never invent new hex codes or dark-mode overrides outside `DESIGN.md` without explicit approval.
- **No hand-edited synced outputs**: Regenerate synced theme files via `theme sync` (or `mise run sync` when wrapped) instead of patching generated files in place.
- **Read CLI help for exact flags**: Run `theme --help` or `theme <cmd> --help` instead of guessing flags, and check `theme list --json` for exact embedded paths, short aliases, and SHA-256 digests.
