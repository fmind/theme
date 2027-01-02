---
name: theme-port
description: "Add, fix, or remove a Fmind theme port under themes/<app>/, map palette roles to the native format, and verify in the real tool."
---

# Theme Port

Add, fix, rename, or remove native ports under `themes/<app>/` while keeping palette roles, [README.md](../../../README.md), and live verification aligned.

## Workflow

### 1. Decide scope and inspect upstream docs

- Retain only ports deployed by `fmind/dot` or active Fmind repositories.
- Read upstream format documentation or loader source against the installed tool version before writing keys.

### 2. Map roles from `DESIGN.md`

- Take semantic tokens and chart series order from [DESIGN.md](../../../DESIGN.md), syntax roles from `themes/nvim/colors/fmind.lua`, and ANSI slots from `themes/ghostty/fmind`.
- Use dark shades for text, keep bright shades (`#4285F4`, `#EA4335`, `#FBBC04`, `#34A853`, `#E37400`) on fills or markers, and never use `#9AA0A6` for text.
- Keep text upright, bold keywords, tags, headings, and named constants (`True`, `None`), keep numbers regular, and let ANSI-only tools inherit the terminal palette (see `themes/duckdb/`).

### 3. Register and verify live

- Add or update the app alphabetically under `## Native port catalog` in [README.md](../../../README.md) with file links and a one-line install summary.
- Load the port in the real tool in an isolated home directory and inspect rendered output (images for pages or diagrams, PTY checks for terminals), reporting the tested version and what actually loaded.

```bash
BIN="$(mise which <tool>)"
env -i HOME=<scratch> "$BIN"
```

### 4. Regenerate and gate

- Run `mise run generate` after editing [DESIGN.md](../../../DESIGN.md), then finish with formatting and offline gates.

```bash
mise run format && mise run all
```

## Gotchas

- **Downstream `fmind/dot` pins**: `fmind/dot` pins deployed paths by commit and SHA-256 in `.chezmoiexternal.toml.tmpl` and verifies inline blocks from `themes/ripgrep/fmind.ripgreprc` and `themes/starship/fmind.toml`, so confirm before removing, renaming, or changing formats.
- **Breaking renames or removals**: Delete or move `themes/<app>/`, update `## Native port catalog` in [README.md](../../../README.md), run `git grep -n "themes/<app>"`, and call out the breaking change in the next GitHub Release.
- **Never run `mise` with overridden `HOME`**: Resolve the tool binary with `mise which <tool>` first, then invoke the binary under `env -i HOME=<scratch>`.
