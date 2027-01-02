# Palette

Public zero-dependency palette tokens, ANSI slots, and WCAG 2.1 contrast math.

| Total | Implemented | Todo | Skipped | Broken |
| ----: | ----------: | ---: | ------: | -----: |
|     1 |           1 |    0 |       0 |      0 |

## Overview

| Status | ID | Title | Source |
| --- | --- | --- | --- |
| [implemented] | [PALETTE-TOKENS](#palette-tokens-palette-exposes-23-canonical-colors-16-ansi-slots-and-wcag-contrast) | Palette exposes 23 canonical colors, 16 ANSI slots, and WCAG contrast | [`claim_palette_test.go`](../claim_palette_test.go) (`TestPaletteContracts`) |

## PALETTE-TOKENS: Palette exposes 23 canonical colors, 16 ANSI slots, and WCAG contrast

`palette` exposes exactly 23 canonical tokens matching `DESIGN.md`, deterministic ANSI and chart series slices, and fail-closed WCAG contrast math.

Steps:

- [x] accept: exposes 23 unique canonical tokens with lookup parity
- [x] accept: maps all 16 ANSI slots and chart series strictly to canonical colors
- [x] accept: computes WCAG 2.1 contrast for foreground on canvas above AAA
- [x] reject: rejects malformed hex values in Contrast

Metadata:

- Status: [implemented]
- Source: [`claim_palette_test.go`](../claim_palette_test.go) (`TestPaletteContracts`)
- Tags: `api` `palette`
