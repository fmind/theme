# Fmind for Mermaid

Files: [fmind.json](fmind.json), [fmind.css](fmind.css).

Format: [Mermaid theme configuration](https://mermaid.js.org/config/theming.html) · [Mermaid CLI](https://mermaid.js.org/config/mermaidCLI.html)

## Installation

Render via Mermaid v13 using `check_mermaid.py --theme-file` (or inject into YAML frontmatter):

```sh
python3 -I ~/.agents/skills/diagrams-as-code/references/mermaid/scripts/check_mermaid.py \
  --theme-file fmind.json --format svg --strict-warnings --output diagram.svg diagram.mmd
```

For legacy Mermaid CLI (`mmdc`):

```sh
mmdc --configFile fmind.json --input diagram.mmd --output diagram.svg
```

In a page, pass the same object to `mermaid.initialize()`. In Markdown that renders Mermaid itself, such as GitHub, copy the `theme` and `themeVariables` keys into the diagram frontmatter:

```mermaid
---
config:
  theme: base
  themeVariables:
    primaryColor: "#ffffff"
    primaryTextColor: "#202124"
    primaryBorderColor: "#174ea6"
    lineColor: "#174ea6"
---
flowchart LR
  Evidence --> Decision --> Outcome
```

The file customizes Mermaid's `base` theme, the only one that accepts `themeVariables`. It omits `layout` so mindmaps keep their radial layout in Mermaid v13 instead of flattening into a wide horizontal strip. Nodes are white with a dark blue border on light-gray clusters, flows are dark blue with muted gray edge labels, notes are light yellow, sequences omit repeated bottom actors (`sequence.mirrorActors: false`), quadrants highlight the top-right target zone with extra dot-to-label padding (`quadrantChart.pointTextPadding: 8`), `xyChart.plotColorPalette` puts `#e37400` second for clear bar-plus-line contrast, `cScaleLabel11` is `#595d62` so Mermaid v13 `timeline` axis arrows and dashed connectors stay visible on white backgrounds, and pie, mindmap, timeline, Git and `themeVariables.xyChart` series follow the chart colors of [DESIGN.md](../../DESIGN.md#components). Load Google Sans before rendering, or Mermaid falls back to a system sans-serif.

Include optional [fmind.css](fmind.css) on host pages serving Mermaid v13 SVGs: Mermaid v13 removed `themeCSS`, so this stylesheet strips box borders around flowchart and state edge labels, adds a background halo behind sequence message labels so lifelines do not cut through text, aligns dark-mode `xychart-beta` canvas backgrounds to `#202124`, and tones down dark-mode flowchart subgraphs, sequence notes, lifelines and mindmap branches (also bundled inside [themes/zensical/fmind.css](../zensical/fmind.css)).

User journey actors and faces keep Mermaid's built-in colors, and timeline events use tints that Mermaid derives. Tested with Mermaid 13.0.0 (zero warnings) on flowchart, sequence, state, class, entity, Gantt, pie, mindmap, timeline, Git, quadrant and `xychart-beta` diagrams.
