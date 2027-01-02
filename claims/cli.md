# CLI

Static theme CLI contracts for listing, syncing, checking, auditing, banner linting, and exporting.

| Total | Implemented | Todo | Skipped | Broken |
| ----: | ----------: | ---: | ------: | -----: |
|     1 |           1 |    0 |       0 |      0 |

## Overview

| Status | ID | Title | Source |
| --- | --- | --- | --- |
| [implemented] | [CLI-SYNC-AUDIT](#cli-sync-audit-cli-syncs-embedded-assets-verifies-drift-audits-palettes-and-banners-and-checks-contrast) | CLI syncs embedded assets, verifies drift, audits palettes and banners, and checks contrast | [`claim_cli_test.go`](../claim_cli_test.go) (`TestCLISyncAndAuditContracts`) |

## Dependencies

```mermaid
flowchart LR
  accTitle: CLI Dependencies
  accDescr: Local claim dependencies and direct external prerequisites.
  CLI_SYNC_AUDIT["CLI-SYNC-AUDIT"]
  subgraph ext_palette["Palette"]
    PALETTE_TOKENS(["PALETTE-TOKENS"])
  end
  CLI_SYNC_AUDIT -.-> PALETTE_TOKENS
```

## CLI-SYNC-AUDIT: CLI syncs embedded assets, verifies drift, audits palettes and banners, and checks contrast

`theme list` exposes short aliases, `theme sync` copies embedded assets atomically, `theme check` detects drifted files and banner issues, `theme audit --banner` enforces canonical SVG banners, `theme contrast` evaluates WCAG 2.1 ratios, and `theme export` renders deterministic CSS/JSON.

Steps:

- [x] accept: lists embedded assets with aliases and shows DESIGN.md
- [x] accept: syncs and checks an embedded asset inside an isolated repo
- [x] accept: passes canonical SVG banner with audit --banner
- [x] reject: rejects SVG banner containing \<text\> or wrong dimensions
- [x] accept: computes WCAG contrast by token name and enforces --min threshold
- [x] reject: rejects unknown export format with usage exit code 2

Metadata:

- Status: [implemented]
- Source: [`claim_cli_test.go`](../claim_cli_test.go) (`TestCLISyncAndAuditContracts`)
- Requires: [PALETTE-TOKENS](palette.md#palette-tokens-palette-exposes-23-canonical-colors-16-ansi-slots-and-wcag-contrast)
- Tags: `audit` `banner` `cli` `contrast` `sync`
