# Packages

See [Claims](../README.md) and [CONTEXT.md](../CONTEXT.md).

## Package Architecture

Metadata:

- Packages: 5
- Direct imports: 4
- External deps: 3
- Proven by: [ARCH-LAYERS](../architecture.md#arch-layers-packages-follow-a-strict-one-way-layer-dag) ([`claim_architecture_test.go`](../../claim_architecture_test.go))
- Verified policies: `forbid external in palette`, `strict acyclic layers`

```mermaid
flowchart TB
  accTitle: Package Architecture
  accDescr: Transitive reduction of the verified acyclic Go package dependency graph.
  cmd_theme["L4: cmd/theme"]
  internal_cli["L3: internal/cli"]
  internal_theme["L2: internal/theme"]
  root_pkg["L1: root (.)"]
  palette["L0: palette"]
  cmd_theme --> internal_cli
  internal_cli --> internal_theme
  internal_theme --> root_pkg
  internal_theme --> palette
```

| Layer                | Package          | Description                                                                                                                                                              |
| -------------------- | ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| L4 (CLI Entrypoint)  | `cmd/theme`      | Command theme embeds, syncs, audits, and exports Fmind design system assets.                                                                                             |
| L3 (CLI Adapter)     | `internal/cli`   | Package cli implements the urfave/cli/v3 command-line interface for theme.                                                                                               |
| L2 (Theme Engine)    | `internal/theme` | Package theme implements embedded asset resolution, DESIGN.md linting and export, atomic repository sync, palette auditing, and repository generation for the theme CLI. |
| L1 (Embedded Assets) | `.`              | Package theme embeds the Fmind design system, native theme ports, and canonical brand assets shipped inside the theme CLI binary.                                        |
| L0 (Public Palette)  | `palette`        | Package palette provides the 23 canonical Fmind light-theme hex colors, semantic chart order, terminal ANSI slot mappings, and WCAG 2.1 contrast math.                   |

### External Dependencies

| Package          | External Import            |
| ---------------- | -------------------------- |
| `internal/cli`   | `github.com/urfave/cli/v3` |
| `internal/cli`   | `golang.org/x/term`        |
| `internal/theme` | `go.yaml.in/yaml/v4`       |
