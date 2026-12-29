# Fmind for Tailwind CSS

Files: [fmind.css](fmind.css).

Format: [Tailwind CSS theme variables](https://tailwindcss.com/docs/theme)

## Installation

Requires Tailwind CSS v4. Copy `fmind.css` next to your stylesheet and import it after Tailwind:

```css
@import "tailwindcss";
@import "./fmind.css";
```

The `@theme` block defines the [DESIGN.md](../../DESIGN.md) tokens: colors (`bg-canvas`, `text-foreground`, `bg-surface`, `border-hairline`, `bg-wash`, `text-primary`, `border-separator`, `bg-error-surface`), fonts (`font-sans`, `font-mono` with system fallbacks), paired typography scales (`text-display`, `text-headline-lg`, `text-body-md`, `text-code-md` with line height, letter spacing, and font weight), radii (`rounded-md` to `rounded-2xl`, `rounded-full`), the 4px spacing unit (`--spacing: 4px`), and container widths (`max-w-reading-width`, `max-w-page-width`, `max-w-site-width`). Tailwind's built-in `max-w-xs` to `max-w-xl` utilities remain intact. Use `border-muted` (`#595D62`) rather than decorative `border-separator` (`#9AA0A6`) on form controls so borders meet 3:1 contrast. Add the [daisyUI theme](../daisyui/) for components.

`fmind.css` is generated from `DESIGN.md` by `mise run generate`. Edit tokens in `DESIGN.md` instead of patching this file directly. Tested with Tailwind CSS v4.
