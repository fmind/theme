# Requirements

See [Claims](../README.md) and [CONTEXT.md](../CONTEXT.md).

## Claim Requirements

Metadata:

- Modules: 3
- Claims: 3
- Dependencies: 1

Showing 2 of 3 modules with cross-module dependencies.

```mermaid
flowchart LR
  accTitle: Claim Requirements
  accDescr: Cross-module requirement dependencies aggregated by module.
  cli["CLI"]
  palette["Palette"]
  cli -->|"1"| palette
```

| Status | Claim | Module | Title | Requires | Required by |
| --- | --- | --- | --- | --- | --- |
| [implemented] | [ARCH-LAYERS](../architecture.md#arch-layers-packages-follow-a-strict-one-way-layer-dag) | [Architecture](../architecture.md) | Packages follow a strict one-way layer DAG |  |  |
| [implemented] | [CLI-SYNC-AUDIT](../cli.md#cli-sync-audit-cli-syncs-embedded-assets-verifies-drift-audits-palettes-and-banners-and-checks-contrast) | [CLI](../cli.md) | CLI syncs embedded assets, verifies drift, audits palettes and banners, and checks contrast | [PALETTE-TOKENS](../palette.md#palette-tokens-palette-exposes-23-canonical-colors-16-ansi-slots-and-wcag-contrast) |  |
| [implemented] | [PALETTE-TOKENS](../palette.md#palette-tokens-palette-exposes-23-canonical-colors-16-ansi-slots-and-wcag-contrast) | [Palette](../palette.md) | Palette exposes 23 canonical colors, 16 ANSI slots, and WCAG contrast |  | [CLI-SYNC-AUDIT](../cli.md#cli-sync-audit-cli-syncs-embedded-assets-verifies-drift-audits-palettes-and-banners-and-checks-contrast) |
