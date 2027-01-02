# Claims

`fmind/theme` provides the Fmind light-only design system, native tool ports, zero-dependency `palette` package, and static `theme` CLI.

See [CONTEXT.md](CONTEXT.md) for background context and agreed assumptions.

| Total | Implemented | Todo | Skipped | Broken |
| ----: | ----------: | ---: | ------: | -----: |
|     3 |           3 |    0 |       0 |      0 |

## Modules

| Module                          | Summary                                                                                             | Total | Implemented | Todo | Skipped | Broken |
| ------------------------------- | --------------------------------------------------------------------------------------------------- | ----: | ----------: | ---: | ------: | -----: |
| [Architecture](architecture.md) | Strict one-way package layers keeping palette stdlib-only and embeds minimal.                       |     1 |           1 |    0 |       0 |      0 |
| [CLI](cli.md)                   | Static theme CLI contracts for listing, syncing, checking, auditing, banner linting, and exporting. |     1 |           1 |    0 |       0 |      0 |
| [Palette](palette.md)           | Public zero-dependency palette tokens, ANSI slots, and WCAG 2.1 contrast math.                      |     1 |           1 |    0 |       0 |      0 |

## Diagrams

Visual diagrams compiled from verified claims and requirement links.

| Group                                    | Kinds          | Summary                                            | Claims |
| ---------------------------------------- | -------------- | -------------------------------------------------- | -----: |
| [Packages](diagrams/packages.md)         | `packages`     | 5 packages, 4 imports, 3 external deps, 2 policies |      1 |
| [Requirements](diagrams/requirements.md) | `requirements` | 3 claims, 3 modules, 1 dependency                  |      3 |

## Tags

| Tag            | Total | Implemented | Todo | Skipped | Broken |
| -------------- | ----: | ----------: | ---: | ------: | -----: |
| `api`          |     1 |           1 |    0 |       0 |      0 |
| `architecture` |     1 |           1 |    0 |       0 |      0 |
| `audit`        |     1 |           1 |    0 |       0 |      0 |
| `banner`       |     1 |           1 |    0 |       0 |      0 |
| `cli`          |     1 |           1 |    0 |       0 |      0 |
| `contrast`     |     1 |           1 |    0 |       0 |      0 |
| `palette`      |     1 |           1 |    0 |       0 |      0 |
| `sync`         |     1 |           1 |    0 |       0 |      0 |
