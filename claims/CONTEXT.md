# Claims Context

`fmind/theme` provides the Fmind light-only 23-color design system, native tool ports, zero-dependency `palette` package, and static `theme` CLI.

Code holds details and `claims/` holds intent. Start with [claims/README.md](README.md) to browse verified contracts and architecture diagrams.

## Architectural Rationale

- **Stdlib-only `palette` package**: Consumers needing only hex tokens, ANSI slots, or WCAG contrast math import `palette` without pulling embedded assets or CLI dependencies.
- **One-way package layers**: `packages.Check` verifies that imports flow strictly downward from `cmd/theme` through `internal/cli` and `internal/theme` to `palette`, keeping `palette` free of third-party dependencies.
- **Offline deterministic CLI contracts**: Every claim exercises `palette`, `internal/theme`, or `internal/cli` inside isolated temporary directories without network access.

## Agreed Assumptions

- **Light-only 23-color palette**: Every canonical token in `palette.All()` matches `DESIGN.md` and meets its documented WCAG contrast thresholds.
- **Canonical README SVG banners**: `theme audit --banner` and `theme check --banner` enforce `1988x536` dimensions, a transparent outer canvas, the rounded white `#FFFFFF` / `#174EA6` card frame, accessibility metadata, and outlined vector typography.

## Non-Goals

- No dark-mode palette variants or runtime network fetches inside `theme` CLI commands.
- No hand-edited generated files under `claims/`, `themes/css/fmind.css`, `themes/tailwind/fmind.css`, or `screenshots/palette.svg`.
