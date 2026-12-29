---
name: theme-port
description: "Add, fix, or remove a Fmind theme port under themes/<app>/, map palette roles to the native format, and verify in the real tool."
---

# Theme Port

Add, fix, rename, or remove native ports under `themes/<app>/` while keeping palette roles, README structure, and isolated tool verification aligned with `AGENTS.md`.

## Workflow

### 1. Decide scope

- Apply the port scope rules in `AGENTS.md`.
- Document an app that loads an existing port's file as a section of that port's README rather than creating a new folder.
- Avoid adding new single-key preference-snippet ports, and document trivial defaults in terminal-delegation notes instead.

### 2. Read the upstream format

- Open primary documentation or loader source and check the installed tool version before writing keys.
- Never write keys from memory.
- Link every page read on the port README `Format:` line.

### 3. Map roles, not colors

- Take palette tokens, surfaces, components, and chart series order from `DESIGN.md`, and the 16 ANSI slot token mappings from `internal/themeops/generate.go`.
- Reference `themes/nvim/colors/fmind.lua` for syntax and `themes/ghostty/fmind` for 16 ANSI slots.
- Dark shades carry text, bright shades `#4285F4`, `#EA4335`, `#FBBC04`, `#34A853`, and `#E37400` stay fills or markers, and `#9AA0A6` never carries text.
- Keep text upright, use bold for keywords, tags, headings, and named constants like `True` and `None`, and keep numbers regular.
- Delegate to the terminal palette when a tool accepts only ANSI names, as in `themes/duckdb/`.

### 4. Write native files only

- Ship zero dependencies, lockfiles, or build steps.
- Start `themes/<app>/README.md` with `# Fmind for <App>`, include `Files:` linking every shipped file, include `Format:` with an upstream HTTPS link, and add `## Installation` with the full destination path.
- Optionally add a brief `Tested with <Tool> <version>` line.
- Add the app alphabetically to its category in `README.md`.

### 5. Verify in an isolated config

- Load the file in the real tool and inspect rendered output with images for diagrams or pages and PTY color checks for terminal tools.
- Report the tested tool version plus what the tool loaded versus only parsed.
- Never run `mise` with `HOME` overridden because it reinstalls every tool there.

```bash
BIN="$(mise which <tool>)"
env -i HOME=<scratch> "$BIN"
```

### 6. Refresh derived files and gate

- On Linux, refresh terminal screenshots after editing `bat`, `fish`, `nvim`, `vhs`, or `zellij`.
- Run `mise run generate` after editing `DESIGN.md` or `themes/mermaid/fmind.css` (generated ports carry a header comment and must not be hand-edited).
- Finish with formatting and the offline repository gate.

```bash
mise -C screenshots install && mise run screenshots
mise run generate
mise run format && mise run all
```

## Remove or Rename a Port

### 1. Update files and references

- Delete or move `themes/<app>/` and update its `README.md` category.
- Note the breaking removal or rename in the next GitHub Release.
- Search all references before committing.

```bash
git grep -n "themes/<app>"
```

## Gotchas

### Downstream pins in fmind/dot

- **Pinned paths and inline copies**: `.chezmoiexternal.toml.tmpl` and `dot/cmd/tasks/theme_pin.go` pin deployed theme files by commit and SHA-256 and validate copied blocks in `themes/ripgrep/fmind.ripgreprc` and `themes/starship/fmind.toml`.
- **Coordinate breaking changes**: Notify the owner before removing, renaming, or changing the format of any pinned path so `fmind/dot` updates together.
