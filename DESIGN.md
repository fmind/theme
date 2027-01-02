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

The palette is the 15 Google News colors plus eight custom shades (white, off-white, hairline gray, dark gray, pale blue, dark orange, purple and teal). Each hue has three jobs: dark shades carry text, bright shades mark active states and accents, and pale shades provide surfaces.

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

- **Neutrals (`canvas`, `surface`, `panel`):** pure white main background and label text on dark fills, off-white alternating web bands and borderless bento cards, and light gray panels, code blocks and neutral groups.
- **Lines (`hairline`, `separator`, `muted`):** hairline gray for quiet web card borders and FAQ dividers (never text or form outlines), gray for diagram and terminal separators (never small text or form borders), and dark gray for secondary text, comments and essential interactive form control borders.
- **Ink (`foreground`):** charcoal for body text, variables, punctuation and dark labels on bright fills.
- **Brand blues (`primary`, `focus`, `wash`, `selection`):** dark blue for headings, links, keywords, calls and the logo frame (the single brand accent), medium blue for cursors, active controls and focus rings on white or light surfaces, pale blue for hero stages, tonal secondary buttons and closing CTA bands, and light blue for selections and primary containers.
- **Error (`error`, `error-accent`, `error-surface`):** dark red for error text, medium red for markers and underlines, light red for removed or failed regions.
- **Warning (`warning`, `warning-accent`, `highlight`, `warning-surface`):** dark orange for warning text, numbers and constants, orange for warning accents, yellow for active tabs and current matches, light yellow for caution regions and ordinary matches.
- **Success (`success`, `success-accent`, `success-surface`):** dark green for strings, success text and additions, medium green for success markers and mode labels, light green for added regions and actor nodes.
- **Secondary semantics (`type`, `information`):** purple for types, builtins and hints, and teal for informational text and diagnostics.

Keep text at 4.5:1 contrast or higher on its actual surface, and essential controls at 3:1. Because `focus` drops below 3:1 on `selection` (2.74:1), use `primary` for focus outlines on selected rows. Because `warning-accent` and `success-accent` drop below 3:1 on `surface` and `panel`, pair accent status dots with a text label or dark-shade stroke on tinted backgrounds.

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

Headlines are medium charcoal or dark blue with tight leading and `text-wrap: balance`. Body prose stays within 45–70ch in regular charcoal with relaxed leading. Bundle the static TTF or WOFF2 faces with their OFL notices in standalone deliverables and verify they load before export: [Google Sans](https://github.com/googlefonts/googlesans) and [Google Sans Code](https://github.com/googlefonts/googlesans-code).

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

Flat for terminals, diagrams and resting cards. Hierarchy comes from tonal layers (`canvas`, `surface`, `panel`, `wash`), hairline strokes and typography rather than heavy shadows or gradients.

Permit whisper-soft charcoal elevation strictly on scrolled sticky headers (`0 1px 3px rgb(32 33 36 / 12%)`) and floating web product showcases or popovers (`0 1px 3px rgb(32 33 36 / 12%), 0 8px 24px rgb(32 33 36 / 8%)`). Separate related groups with whitespace or a single 1px divider rather than nesting bordered cards inside cards.

```yaml
shadows:
  subtle: "0 1px 3px rgb(32 33 36 / 12%)"
  float: "0 1px 3px rgb(32 33 36 / 12%), 0 8px 24px rgb(32 33 36 / 8%)"
```

## Shapes

Softly rounded rectangles: 8px for small controls, 12px for code blocks and tiles, 16px for cards and illustration frames, 24px for marketing feature cards and showcase frames, and pills for buttons and badges. Lines are solid for flows and dashed for anything outside the boundary being described.

```yaml
rounded:
  md: 8px
  lg: 12px
  xl: 16px
  2xl: 24px
  full: 9999px
```

## Motion & Micro-interaction

Motion is quick, understated and strictly functional. Small state changes settle in 150ms, entering surfaces decelerate over 250ms, and exiting surfaces accelerate away in 150ms.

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

Animate only compositor-friendly or paint-only properties (`transform`, `opacity`, `color`, `background-color`, `border-color`). Nothing loops and nothing moves purely for decoration. Always honor `prefers-reduced-motion: reduce`.

## Voice & Content Strategy

- **Tone of voice:** calm, exact and peer-to-peer. Avoid exclamation marks, marketing hype and conversational filler.
- **Capitalization:** sentence case across headings, navigation, buttons, form labels and chips. Never set labels in all caps or letter-space them.
- **Button and action labels:** use verb phrases naming the concrete outcome ("Check site", "Save changes", "Disconnect account"), never vague labels like "OK" or "Submit".
- **Empty, loading and error states:** empty states explain what to do next in one muted sentence or starter example, loading states stay inline with calm status copy, and errors state the failure and specific recovery action in plain language.
- **Numbers, dates and units:** align numeric tables, metrics and prices with `tabular-nums`, format tabular dates as `YYYY-MM-DD`, and separate values from units clearly.

## Components

Application components keep interaction direct, predictable and low-noise:

- **Buttons and actions:** limit each view to one primary button pill (`button-primary`) for the main action. Subordinate secondary actions with a tonal secondary pill (`button-secondary`, shifting to `button-secondary-hover` on hover), a quiet outlined pill (`button-outlined` with a `1px hairline` stroke), or plain text links. Reserve `button-danger` for irreversible destructive actions. Never place competing primary buttons side by side or synthesize hover colors with `filter: brightness()`.
- **Focus and disabled states:** apply a `2px solid focus` outline with `2px` offset on `:focus-visible` (switching to `primary` on `selection`), and mark disabled controls at `0.5` opacity with `cursor: not-allowed`.
- **Inputs and forms:** input fields sit on `canvas` with a `1px muted` control border (reserved for interactive inputs, never marketing cards), `8px` radius and a `2px focus` ring. Pair every field with a visible label, prefill sensible defaults so the form works immediately, and validate inline (`underline-error` and dark red helper text) rather than with popups.
- **Cards, lists and chips:** card containers group related content with `16px` radius and `16–24px` padding (`24px` radius for marketing feature cards on `surface`), and chips hold compact filters or attributes on `panel`. Separate list rows with whitespace or a `1px` divider.
- **Inline states and alerts:** render empty, loading, error and result feedback in place using `alert-error`, `alert-warning` or `alert-success`. Reserve modal dialogs (`<dialog>`) strictly for destructive confirmations.

Diagram components carry fixed meanings. Reinforce each with a label, shape or line style rather than color alone.

- **diagram-group:** a labeled boundary holding other shapes (platform, layer, zone), with a gray stroke and the quietest fill.
- **diagram-container:** a major building block the text names, with a dark blue 2px stroke.
- **diagram-component:** a leaf part inside a container, with a gray stroke, neutral on purpose.
- **diagram-actor:** a human or calling system where the flow enters, with a dark green 2px stroke.
- **diagram-external:** something outside the described boundary, with a gray dashed stroke. A rejected alternative is an external whose label says so.
- **diagram-step:** one numbered stage of a sequence, with a dark orange stroke.
- **diagram-terminal:** where a flow starts or stops, as a solid charcoal box with its label inside.

Charts order categorical series dark blue, teal, dark orange, purple, dark green, dark red: neutral hues come first, so green and red keep their success and error meaning. Past six series, group or facet instead of adding colors. Label series directly or vary dash and marker so color is never the only cue. Axes and tick labels are dark gray and gridlines gray.

Flows and arrows use dark blue. Inline code uses dark blue, and code blocks sit on light gray. Status badges put white text on the dark shade of their role. Medium blue and medium red never carry text: they mark cursors, focus and error underlines. Current matches and active tabs use yellow, ordinary matches light yellow, and diffs the pale surface of their role.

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
  cursor:
    backgroundColor: "{colors.focus}"
    width: 2px
  divider:
    backgroundColor: "{colors.separator}"
    height: 1px
  divider-hairline:
    backgroundColor: "{colors.hairline}"
    height: 1px
  underline-error:
    backgroundColor: "{colors.error-accent}"
    height: 2px
  marker-warning:
    backgroundColor: "{colors.warning-accent}"
    size: 8px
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

- Do give each view one focal point and one primary action, revealing secondary controls progressively.
- Do handle empty, loading, error and result states inline with plain-language recovery.
- Do use dark shades for text and bright shades only for fills, markers and accents.
- Do keep text at 4.5:1 contrast or more on its actual surface, essential controls at 3:1, and interactive targets at least 44px on mobile (24px minimum everywhere).
- Do choose charcoal or white label text on filled shapes by measured contrast.
- Do honor `prefers-reduced-motion: reduce` and keep transitions brief and functional.
- Do keep editable sources (D2, Mermaid, SVG, Typst, VHS tapes) beside every export.
- Do copy approved artwork (logo, banners, wallpapers) unchanged instead of recoloring it.
- Don't add unrequested application chrome (navigation bars, sidebars, tabs, KPI ribbons, settings drawers, fake user menus or toast spam).
- Don't nest bordered cards inside cards or place multiple primary buttons in the same view.
- Don't use heavy drop shadows, neon, dark backgrounds, uniform all-bold headings, off-palette `filter: brightness()` hovers or generic AI imagery.
- Don't put readable technical labels or data in generated imagery.
- Don't add colors outside this palette. Extend a semantic role here first.
- Don't apply this design to customer work.
