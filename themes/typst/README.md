# Fmind for Typst

Files: [fmind.typ](fmind.typ).

Format: [Typst styling](https://typst.app/docs/reference/styling/) · [modules](https://typst.app/docs/reference/scripting/#modules) · [color](https://typst.app/docs/reference/visualize/color/) · [raw](https://typst.app/docs/reference/text/raw/#parameters-theme)

## Installation

Copy `fmind.typ` next to your `.typ` sources so Typst resolves it inside the project root, and import it with zero external packages ([fmind/dot](https://github.com/fmind/dot) keeps a master copy at `~/.agents/themes/typst/fmind.typ`):

```typst
#import "fmind.typ": *
#show: fmind-diagram

#frame[
  #grid(
    columns: (auto, 54pt, auto, 54pt, auto),
    align: horizon,
    diagram-actor[Developer],
    flow-arrow(step: 1, caption: "commit"),
    diagram-container[
      #tile("fmind.typ", "stdlib module · zero packages")
    ],
    flow-arrow(step: 2, caption: "compile"),
    diagram-external[2× PNG · SVG · PDF],
  )
]
```

Export composed illustrations to crisp Retina PNG or vector SVG:

```sh
typst compile --format png --ppi 192 diagram.typ diagram.png
typst compile --format svg diagram.typ diagram.svg
```

For paged reports and handouts, apply `#show: fmind-doc` instead of `#show: fmind-diagram`. Fenced `raw` code blocks default to monochrome charcoal `#202124` on light gray `#F1F3F4` so Typst's stock theme never introduces off-palette colors; copy [fmind.tmTheme](../bat/fmind.tmTheme) beside the document and pass `#show: fmind-doc.with(code-theme: read("fmind.tmTheme", encoding: none))` for full Fmind syntax highlighting (passing bytes works both standalone and when imported from a package).

`fmind.typ` uses only the Typst standard library: it exports `colors` (all 23 tokens), `palette-state`, `chart-series`, `sans-font`, `mono-fonts`, `fmind-doc`, `fmind-diagram`, the seven `diagram-*` components of [DESIGN.md](../../DESIGN.md#components), and helpers (`muted`, `mono`, `section-label`, `frame`, `chip`, `tile`, `status-badge`, `step-badge`, `flow-arrow`, `loop-back`). Pass `palette: "neutral"` or `palette: (primary: rgb(...), ...)` to `fmind-doc` or `fmind-diagram` to override document and component tokens, or update `palette-state` dynamically for diagram components.

Tested with Typst 0.15.1 on Linux (`arm64`) and macOS (`arm64`), verifying `fmind-diagram` (PNG and SVG) and `fmind-doc` (PDF and PNG, with and without `fmind.tmTheme`) in an isolated environment.
