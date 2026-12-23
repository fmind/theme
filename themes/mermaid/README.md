# Fmind for Mermaid

Files: [fmind.json](fmind.json).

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

The file customizes Mermaid's `base` theme, the only one that accepts `themeVariables`. Nodes are white with a dark blue border on light-gray clusters, flows are dark blue, notes are light yellow, and pie, mindmap, timeline, Git and `themeVariables.xyChart` series follow the chart order of [DESIGN.md](../../DESIGN.md#components). Load Google Sans before rendering, or Mermaid falls back to a system sans-serif.

User journey actors and faces keep Mermaid's built-in colors, and timeline events use tints that Mermaid derives. Tested with Mermaid 13.0.0 (zero warnings) on flowchart, sequence, state, class, entity, Gantt, pie, mindmap, timeline, Git and `xychart-beta` diagrams.
