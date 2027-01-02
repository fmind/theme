// Package theme embeds the Fmind design system, native theme ports, and canonical
// brand assets shipped inside the theme CLI binary.
//
// Go libraries that only need palette hex constants, ANSI slots, or WCAG contrast
// helpers should import github.com/fmind/theme/v17/palette instead to avoid
// linking embedded binary assets.
package theme

import "embed"

// Assets holds the embedded DESIGN.md, LICENSE, native theme ports under themes/,
// and canonical brand artwork files.
//
//go:embed DESIGN.md LICENSE themes artworks/logo.png banners/youtube.png
var Assets embed.FS
