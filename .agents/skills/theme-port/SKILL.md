---
name: theme-port
description: "Add, fix, or remove a Fmind theme port under themes/<app>/, map palette roles to the native format, and verify in the real tool."
---

# Theme Port

Add, fix, rename, or remove native ports under `themes/<app>/` while keeping roles, [README.md](../../../README.md), and live verification aligned.

## Workflow

1. **Decide scope**: Retain only ports deployed by `fmind/dot` or active Fmind projects. Document single-key terminal defaults under `### Terminal delegation` and env-var one-liners or reused-file entries under `### Environment one-liners` in `README.md` instead of adding a folder.
2. **Read upstream docs first**: Inspect primary format docs or loader source and the installed tool version before writing keys. Link that HTTPS doc in the `Format` column of `### Themes` in `README.md`.
3. **Map roles, not colors**: Take tokens and chart order from [DESIGN.md](../../../DESIGN.md), syntax from `themes/nvim/colors/fmind.lua`, and 16 ANSI slots from `themes/ghostty/fmind`. Dark shades carry text, bright shades (`#4285F4`, `#EA4335`, `#FBBC04`, `#34A853`, `#E37400`) stay fills or markers, and `#9AA0A6` never carries text. Keep text upright, bold keywords/tags/headings/named constants (`True`, `None`), and keep numbers regular. Delegate ANSI-only tools to the terminal palette (see `themes/duckdb/`).
4. **Update catalog**: Add the app alphabetically under `### Themes` in `README.md` with file links, install path, and upstream `Format` link. Add a `### Port notes` bullet only if installation needs extra context.
5. **Verify live in isolation**: Load the file in the real tool and inspect rendered output (images for pages/diagrams, PTY checks for terminals). Report the tested version and what loaded versus only parsed. Never run `mise` with `HOME` overridden.

```bash
BIN="$(mise which <tool>)"
env -i HOME=<scratch> "$BIN"
```

6. **Regenerate and gate**: After editing `DESIGN.md`, run `mise run generate`. Finish with `mise run format && mise run all`.

## Remove or Rename

Delete or move `themes/<app>/`, update `README.md`, run `git grep -n "themes/<app>"`, and note the breaking change in the next GitHub Release.

## Downstream Pins

`fmind/dot` pins deployed paths by commit and SHA-256 in `.chezmoiexternal.toml.tmpl` and verifies copied blocks from `themes/ripgrep/fmind.ripgreprc` and `themes/starship/fmind.toml`. Notify the owner before removing, renaming, or changing those formats.
