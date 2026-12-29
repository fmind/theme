# Fmind for CSS

Files: [fmind.css](fmind.css).

Format: [CSS custom properties](https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Cascading_variables/Using_custom_properties) · [DESIGN.md spec](https://github.com/google-labs-code/design.md)

## Installation

Copy `fmind.css` into your site or rendered page and load it before your own styles:

```html
<link rel="stylesheet" href="fmind.css">
```

```css
body {
  background: var(--fmind-color-canvas);
  color: var(--fmind-color-foreground);
  font-family: var(--fmind-font-sans);
  font-size: var(--fmind-text-body-md);
  line-height: var(--fmind-leading-body-md);
}
a {
  color: var(--fmind-color-primary);
}
code {
  font-family: var(--fmind-font-mono);
}
```

The file defines the [DESIGN.md](../../DESIGN.md) colors (`--fmind-color-*`), typography (`--fmind-font-*`, `--fmind-text-*`, `--fmind-leading-*`, `--fmind-tracking-*`, `--fmind-font-weight-*`), spacing (`--fmind-spacing-*`), and radii (`--fmind-rounded-*`) on `:root`. Font files are not included: load [Google Sans](https://github.com/googlefonts/googlesans) and [Google Sans Code](https://github.com/googlefonts/googlesans-code) yourself.

`fmind.css` is generated from `DESIGN.md` by `mise run generate`. Edit tokens in `DESIGN.md` instead of patching this file directly.
