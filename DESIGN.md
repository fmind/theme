---
version: alpha
name: Fmind
description: Calm, exact, spacious light design for Médéric Hurier's (Fmind) own work on AI agents, MLOps and security.
---

# Fmind Design

## Overview

Calm, exact, spacious and technically grounded. Inspired by Google's product design, interfaces focus on the user's immediate task and strip away cognitive load: one clear purpose per view, sensible defaults that work on the first click, and progressive disclosure for complexity.

The reader or user is a peer who checks one claim before believing the rest. Every screen and visual carries evidence: crisp geometry, editable diagrams and real labels over decorative imagery or chrome.

**Scope.** This is the default design for Médéric Hurier's (Fmind) own work: fmind.dev, fmind.ai, applications, articles, talks, courses, open-source repositories, documentation and media.

When the work belongs to a customer or employer, use their design system, brand guide, templates, fonts and logo instead. Ask for their guide rather than inferring a palette, and never mix brands in one asset. An existing project's established identity also wins over this default.

The design is light only. Terminal and editor themes in this repository apply the same palette to syntax and ANSI roles.

## Colors

The palette is the 15 Google News colors plus eight custom shades (`canvas`, `surface`, `hairline`, `muted`, `wash`, `warning`, `type`, `information`). Each hue has three jobs: dark shades carry text, bright shades mark active states and accents, and pale shades provide surfaces.

```yaml
colors:
  canvas: "#FFFFFF"
  surface: "#F8F9FA"
  panel: "#F1F3F4"
  hairline: "#DADCE0"
  separator: "#9AA0A6"
  muted: "#595D62"
  foreground: "#202124"
  primary: "#174EA6"
  focus: "#4285F4"
  wash: "#E8F0FE"
  selection: "#D2E3FC"
  error: "#A50E0E"
  error-accent: "#EA4335"
  error-surface: "#FAD2CF"
  warning: "#934900"
  warning-accent: "#E37400"
  highlight: "#FBBC04"
  warning-surface: "#FEEFC3"
  success: "#0D652D"
  success-accent: "#34A853"
  success-surface: "#CEEAD6"
  type: "#681DA8"
  information: "#00636D"
```

| Token             | Role                                                                                |
| :---------------- | :---------------------------------------------------------------------------------- |
| `canvas`          | Main background and label text on dark fills                                        |
| `surface`         | Alternating web bands and borderless bento cards                                    |
| `panel`           | Panels, code blocks, chips and neutral groups                                       |
| `hairline`        | Quiet web card borders and FAQ dividers (never text or form outlines)               |
| `separator`       | Diagram and terminal separators, chart gridlines (never small text or form borders) |
| `muted`           | Secondary text, comments, chart axes and essential form control borders             |
| `foreground`      | Body text, variables, punctuation and dark labels on bright fills                   |
| `primary`         | Single brand accent: headings, links, keywords, calls, flows and logo frame         |
| `focus`           | Cursors, active controls and focus rings on light surfaces (never text)             |
| `wash`            | Hero stages, tonal secondary buttons and closing CTA bands                          |
| `selection`       | Selections and primary diagram containers                                           |
| `error`           | Error text and destructive actions                                                  |
| `error-accent`    | Cut markers and error underlines (never text)                                       |
| `error-surface`   | Removed or failed regions                                                           |
| `warning`         | Warning text, numbers and constants                                                 |
| `warning-accent`  | Warning markers and accents                                                         |
| `highlight`       | Active tabs and current search matches                                              |
| `warning-surface` | Caution regions and ordinary matches                                                |
| `success`         | Strings, success text and additions                                                 |
| `success-accent`  | Success markers and mode labels                                                     |
| `success-surface` | Added regions and actor nodes                                                       |
| `type`            | Types, builtins and hints                                                           |
| `information`     | Informational text and diagnostics                                                  |

Keep text at 4.5:1 contrast or higher on its actual surface, essential controls at 3:1, and choose `foreground` or `canvas` label text on filled shapes by measured contrast. Because `focus` drops below 3:1 on `selection` (2.74:1), use `primary` for focus outlines on selected rows. Because `warning-accent` and `success-accent` drop below 3:1 on `surface` and `panel`, pair accent status dots with a text label or dark-shade stroke on tinted backgrounds.

## Typography

Google Sans carries headings and body text, and Google Sans Code carries code, commands, paths and protocol fields. Terminals use GoogleSansCode Nerd Font Mono.

```yaml
typography:
  display:
    fontFamily: Google Sans
    fontSize: 48px
    fontWeight: 500
    lineHeight: 1.15
    letterSpacing: -0.02em
  headline-lg:
    fontFamily: Google Sans
    fontSize: 36px
    fontWeight: 500
    lineHeight: 1.2
    letterSpacing: -0.015em
  headline-md:
    fontFamily: Google Sans
    fontSize: 24px
    fontWeight: 500
    lineHeight: 1.35
  headline-sm:
    fontFamily: Google Sans
    fontSize: 20px
    fontWeight: 500
    lineHeight: 1.35
  body-lg:
    fontFamily: Google Sans
    fontSize: 18px
    fontWeight: 400
    lineHeight: 1.625
  body-md:
    fontFamily: Google Sans
    fontSize: 16px
    fontWeight: 400
    lineHeight: 1.625
  body-sm:
    fontFamily: Google Sans
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
  label-lg:
    fontFamily: Google Sans
    fontSize: 14px
    fontWeight: 500
    lineHeight: 1.4
  label-md:
    fontFamily: Google Sans
    fontSize: 12px
    fontWeight: 500
    lineHeight: 1.5
  code-md:
    fontFamily: Google Sans Code
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.6
```

Use regular (`400`) for body text and code, medium (`500`) for headlines, navigation, labels and buttons, and bold (`700`) sparingly for short brand anchors or key metrics. Use real bold and italic faces only and never synthesize weight or slant.

Headlines use medium `foreground` or `primary` with tight leading and `text-wrap: balance`. Body prose stays within 45–70ch in regular `foreground` with relaxed leading. Bundle the static TTF or WOFF2 faces with their OFL notices in standalone deliverables and verify they load before export: [Google Sans](https://github.com/googlefonts/googlesans) and [Google Sans Code](https://github.com/googlefonts/googlesans-code).

## Layout

Generous whitespace on a 4px unit, with 8px steps between related items, 24–32px margins, 48px group breaks and 96px desktop section rhythm. One job per view, one idea per slide, one thesis per diagram, one concept per illustration.

```yaml
spacing:
  unit: 4px
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 32px
  2xl: 48px
  section: 96px
  reading-width: 768px
  page-width: 1152px
  site-width: 1280px
```

Applications follow Google's canonical layouts and progressive disclosure instead of dense dashboards:

- **Single workspace (default):** one centered column (`reading-width`, 768px) with the primary input, action and inline result in a single vertical flow, like Google Search or a document canvas.
- **List-detail or supporting pane:** split up to `page-width` (1152px) into at most two panes (a primary content area plus a list or contextual inspector) only when the task compares items or inspects selections. Collapse to a single pane on narrow viewports.
- **Marketing or product site (`site-width`, 1280px):** wide editorial rhythm with alternating full-bleed tonal bands (`canvas`, `surface`, `wash`), 80–120px desktop section spacing (48–64px on mobile), concise benefit headlines and focused product visuals.
- **Responsive scale and ergonomics:** step display headlines from 32–36px on mobile up to 48px on desktop, enforce at least 44px touch targets on narrow viewports (24px WCAG 2.5.8 floor everywhere), and set `scroll-padding-top` or `scroll-margin-top` so sticky headers never obscure focused or anchored controls (WCAG 2.4.11).
- **Progressive disclosure:** keep only the 1–3 controls needed for the main run visible. Tuck advanced parameters, filters and raw diagnostics behind an expansion panel (`<details>`) or overflow menu until requested.

## Elevation & Depth

Flat for terminals, diagrams and resting cards. Hierarchy comes from tonal layers (`canvas`, `surface`, `panel`, `wash`), `hairline` strokes and typography rather than heavy shadows or gradients.

Permit `subtle` elevation strictly on scrolled sticky headers and `float` on floating web product showcases or popovers. Separate related groups with whitespace or a single 1px divider rather than nesting bordered cards inside cards.

```yaml
shadows:
  subtle: "0 1px 3px rgb(32 33 36 / 12%)"
  float: "0 1px 3px rgb(32 33 36 / 12%), 0 8px 24px rgb(32 33 36 / 8%)"
```

## Shapes

Softly rounded rectangles: 8px (`md`) for small controls and chips, 12px (`lg`) for code blocks and tiles, 16px (`xl`) for cards and illustration frames, 24px (`2xl`) for marketing feature cards and showcase frames, and pills (`full`) for buttons and badges. Lines are solid for flows and dashed for anything outside the boundary being described.

```yaml
rounded:
  md: 8px
  lg: 12px
  xl: 16px
  2xl: 24px
  full: 9999px
```

## Motion & Micro-interaction

Motion is quick, understated and strictly functional. Animate only compositor-friendly or paint-only properties (`transform`, `opacity`, `color`, `background-color`, `border-color`). Nothing loops, nothing moves purely for decoration, and every transition honors `prefers-reduced-motion: reduce`.

```yaml
motion:
  state-change:
    duration: 150ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
  surface-enter:
    duration: 250ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
  surface-exit:
    duration: 150ms
    delay: 0ms
    timingFunction: cubic-bezier(0.3, 0, 1, 1)
```

## Voice & Content Strategy

- **Tone of voice:** calm, exact and peer-to-peer. Avoid exclamation marks, marketing hype and conversational filler.
- **Capitalization:** sentence case across headings, navigation, buttons, form labels and chips. Never set labels in all caps or letter-space them.
- **Button and action labels:** use verb phrases naming the concrete outcome ("Check site", "Save changes", "Disconnect account"), never vague labels like "OK" or "Submit".
- **Empty, loading and error states:** empty states explain what to do next in one muted sentence or starter example, loading states stay inline with calm status copy, and errors state the failure and specific recovery action in plain language.
- **Numbers, dates and units:** align numeric tables, metrics and prices with `tabular-nums`, format tabular dates as `YYYY-MM-DD`, and separate values from units clearly.

## Components

### Web UI

- **Buttons and actions:** limit each view to one `button-primary` pill for the main action. Subordinate secondary actions with `button-secondary` (`button-secondary-hover` on hover), `button-outlined` (1px `hairline` stroke), or plain text links, and reserve `button-danger` for irreversible destructive actions. Never place competing primary buttons side by side or synthesize hover colors with `filter: brightness()`.
- **Focus and disabled states:** apply a 2px solid `focus` outline with 2px offset on `:focus-visible` (switching to `primary` on `selection`), and mark disabled controls at `0.5` opacity with `cursor: not-allowed`.
- **Inputs and forms:** `input` fields sit on `canvas` with a 1px `muted` control border (reserved for interactive inputs, never marketing cards), `rounded.md` radius and a 2px `focus` ring. Pair every field with a visible label, prefill sensible defaults and validate inline (`error-accent` underline and `error` helper text) rather than with popups.
- **Cards, lists and chips:** `card` containers use `rounded.xl` and 16–24px padding (`card-surface` uses `rounded.2xl` on `surface` for marketing feature cards), and `chip` holds compact filters or attributes on `panel`. Separate list rows with whitespace or a 1px `hairline` or `separator` divider.
- **Inline states and alerts:** render feedback in place using `alert-error`, `alert-warning` or `alert-success`. Reserve modal dialogs (`<dialog>`) strictly for destructive confirmations.

### Diagrams and charts

- **Nodes:** reinforce each `diagram-*` role with a label, shape or stroke rather than color alone: `diagram-group` (labeled boundary with `separator` stroke), `diagram-container` (named building block with 2px `primary` stroke), `diagram-component` (neutral leaf inside a container with `separator` stroke), `diagram-actor` (calling human or system with 2px `success` stroke), `diagram-external` (outside boundary or labeled rejected alternative with dashed `separator` stroke), `diagram-step` (numbered stage with `warning` stroke) and `diagram-terminal` (start or stop box in `foreground`).
- **Flows and charts:** draw flows and arrows in `primary`. Order categorical chart series `primary`, `information`, `warning`, `type`, `success`, `error` so neutral hues precede `success` and `error`; past six series, group or facet instead of adding colors. Label series directly or vary dash and marker, using `muted` for axes and tick labels and `separator` for gridlines.

### Editor and terminal

- **Code and highlights:** inline code uses `primary` (`code-inline`) and code blocks sit on `panel` (`code-block`). Highlight selections with `selection`, ordinary matches with `warning-surface`, current matches and active tabs with `highlight`, added diffs with `success-surface` and removed diffs with `error-surface`.
- **Markers and badges:** use `focus` for cursors (2px), `error-accent` for error underlines (2px), `warning-accent` for warning markers (8px) and `success-accent` with `foreground` text for mode labels (`label-mode`). Status badges (`badge-*`) place `canvas` text on the dark shade of their semantic role.

```yaml
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.canvas}"
    typography: "{typography.label-lg}"
    rounded: "{rounded.full}"
  button-secondary:
    backgroundColor: "{colors.wash}"
    textColor: "{colors.primary}"
    typography: "{typography.label-lg}"
    rounded: "{rounded.full}"
  button-secondary-hover:
    backgroundColor: "{colors.selection}"
    textColor: "{colors.primary}"
    typography: "{typography.label-lg}"
    rounded: "{rounded.full}"
  button-outlined:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.foreground}"
    typography: "{typography.label-lg}"
    rounded: "{rounded.full}"
  button-danger:
    backgroundColor: "{colors.error}"
    textColor: "{colors.canvas}"
    typography: "{typography.label-lg}"
    rounded: "{rounded.full}"
  input:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.foreground}"
    typography: "{typography.body-md}"
    rounded: "{rounded.md}"
    padding: "{spacing.sm}"
  chip:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.foreground}"
    typography: "{typography.label-lg}"
    rounded: "{rounded.md}"
  code-inline:
    textColor: "{colors.primary}"
    typography: "{typography.code-md}"
  code-block:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.foreground}"
    typography: "{typography.code-md}"
    rounded: "{rounded.lg}"
  card:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.xl}"
  card-surface:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.2xl}"
  alert-error:
    backgroundColor: "{colors.error-surface}"
    textColor: "{colors.error}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
  alert-warning:
    backgroundColor: "{colors.warning-surface}"
    textColor: "{colors.warning}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
  alert-success:
    backgroundColor: "{colors.success-surface}"
    textColor: "{colors.success}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
  selection:
    backgroundColor: "{colors.selection}"
    textColor: "{colors.foreground}"
  label-mode:
    backgroundColor: "{colors.success-accent}"
    textColor: "{colors.foreground}"
    typography: "{typography.label-md}"
  match:
    backgroundColor: "{colors.warning-surface}"
    textColor: "{colors.foreground}"
  match-current:
    backgroundColor: "{colors.highlight}"
    textColor: "{colors.foreground}"
  diff-added:
    backgroundColor: "{colors.success-surface}"
    textColor: "{colors.foreground}"
  diff-removed:
    backgroundColor: "{colors.error-surface}"
    textColor: "{colors.foreground}"
  badge-error:
    backgroundColor: "{colors.error}"
    textColor: "{colors.canvas}"
    rounded: "{rounded.full}"
  badge-warning:
    backgroundColor: "{colors.warning}"
    textColor: "{colors.canvas}"
    rounded: "{rounded.full}"
  badge-success:
    backgroundColor: "{colors.success}"
    textColor: "{colors.canvas}"
    rounded: "{rounded.full}"
  badge-information:
    backgroundColor: "{colors.information}"
    textColor: "{colors.canvas}"
    rounded: "{rounded.full}"
  badge-type:
    backgroundColor: "{colors.type}"
    textColor: "{colors.canvas}"
    rounded: "{rounded.full}"
  diagram-group:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.muted}"
  diagram-container:
    backgroundColor: "{colors.selection}"
    textColor: "{colors.foreground}"
  diagram-component:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.foreground}"
  diagram-actor:
    backgroundColor: "{colors.success-surface}"
    textColor: "{colors.foreground}"
  diagram-external:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.muted}"
  diagram-step:
    backgroundColor: "{colors.warning-surface}"
    textColor: "{colors.foreground}"
  diagram-terminal:
    backgroundColor: "{colors.foreground}"
    textColor: "{colors.canvas}"
```

## Do's and Don'ts

- Do keep editable sources (D2, Mermaid, SVG, Typst, VHS tapes) beside every export.
- Do copy approved artwork (logo, banners, wallpapers) unchanged instead of recoloring it.
- Don't add unrequested application chrome (navigation bars, sidebars, tabs, KPI ribbons, settings drawers, fake user menus or toast spam).
- Don't use neon, dark backgrounds, uniform all-bold headings or generic AI imagery.
- Don't put readable technical labels or data in generated imagery.
- Don't add colors outside this palette: extend a semantic role here first.
