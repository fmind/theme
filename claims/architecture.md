# Architecture

Strict one-way package layers keeping palette stdlib-only and embeds minimal.

| Total | Implemented | Todo | Skipped | Broken |
| ----: | ----------: | ---: | ------: | -----: |
|     1 |           1 |    0 |       0 |      0 |

## Overview

| Status        | ID                                                                     | Title                                      | Source                                                                                  |
| ------------- | ---------------------------------------------------------------------- | ------------------------------------------ | --------------------------------------------------------------------------------------- |
| [implemented] | [ARCH-LAYERS](#arch-layers-packages-follow-a-strict-one-way-layer-dag) | Packages follow a strict one-way layer DAG | [`claim_architecture_test.go`](../claim_architecture_test.go) (`TestArchPackageLayers`) |

## ARCH-LAYERS: Packages follow a strict one-way layer DAG

Production packages flow strictly downward from `cmd/theme` through `internal/cli` and `internal/theme` to `palette` and root `embed.go`, keeping `palette` free of external dependencies.

Steps:

- [x] packages: Package Architecture

Metadata:

- Status: [implemented]
- Source: [`claim_architecture_test.go`](../claim_architecture_test.go) (`TestArchPackageLayers`)
- Tags: `architecture`
- Diagrams: [Packages](diagrams/packages.md)
