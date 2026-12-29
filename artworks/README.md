# Branding artwork sources

The approved design uses the original FΦ logo, actual Google Sans Bold, `fmind.dev`, and `AI Agents, MLOps & Security` within the reference's rounded blue frame.

Download the finished [wallpapers](../wallpapers/README.md) or [social banners](../banners/README.md).

- [Shared composition](composition.svg)

Local inspection previews (`all-variants.png`, `composition.png`, `reference-comparison.png`, `youtube-mobile-crop.png`, and `reddit-mobile-crop.png`) are written to `.cache/artworks/previews/` by `mise run artwork`.

## Regenerate

```sh
mise -C artworks install && mise run artwork
```

The task runs the Go `theme-ops artwork` command using pure-Go HarfBuzz shaping (`go-text/typesetting`) and `resvg` (pinned in `artworks/mise.toml`).

Edit `internal/themeops/artwork.go` to change the design or canvas layouts.

It recreates the ten self-contained SVGs and RGB PNGs (six wallpapers and four banners, with X, Bluesky, and Mastodon sharing `banners/social-1500x500`), composition, contact sheet, crop previews, and [hash manifest](manifest.json).

Per-platform SVGs are generated outputs, so direct edits are replaced on regeneration.

The bundled logo, reference banner, and font make regeneration independent of external brand files or installed fonts, while `mise` supplies Go and `resvg`.

## Fidelity

`logo.png` and `reference-banner.png` are unchanged copies of the supplied originals.

In generated SVGs, the logo is composited onto the solid near-white panel, resized to 960 × 960 with Catmull-Rom scaling, stripped of metadata, and embedded as a PNG without tracing, recoloring, or cropping.

HarfBuzz shapes actual `GoogleSans-Bold.ttf` glyphs with OpenType `GPOS` kerning and exports their vector outlines so SVG viewers cannot substitute another font.

The solid frame and wordmark use the theme blue `#174ea6` from [DESIGN.md](../DESIGN.md).

The tagline `#353b4e` and near-white `#fdfdfd` were sampled from the reference's nearly opaque interior regions.

The reference and original logo retain their supplied colors, texture, and partial transparency.

Generated exports composite the original logo onto the solid near-white background.

Both text colors exceed 4.5:1 contrast on that background.

The supplied standalone logo differs from the banner's pictured mark in ring thickness and letter placement.

Actual Google Sans Bold also differs from the reference raster lettering, particularly its `f` and apparent weight.

These authentic supplied assets take priority over redrawing approximations.

The longer updated tagline is smaller to fit one line.

All variants preserve the internal proportions, changing only overall scale, placement, and surrounding whitespace.

Portrait wallpapers preserve the horizontal arrangement, giving more vertical whitespace and smaller lettering.

At 360 px display width, phone tagline capitals are approximately 11 px high.

Use Fit in wallpaper settings to preserve the complete panel.

## Crop evidence and limits

Primary sources checked on 2026-09-15.

No social upload or live profile rendering was tested.

The previews establish geometric containment, while avatar overlays and responsive crops can vary by client.

- [YouTube guidance](https://support.google.com/youtube/answer/10456525?hl=en) recommends 2560 × 1440, at most 6 MB, and a central 1235 × 338 safe area at the 2048 × 1152 minimum. Scaling by 1.25 yields 1543.75 × 422.5. The entire panel fits the conservative 1543 × 422 crop (generated at `.cache/artworks/previews/youtube-mobile-crop.png`). The requested brand frame is retained despite Google's advice against borders and frames.
- [X guidance](https://help.x.com/en/managing-your-account/common-issues-when-uploading-profile-photo) recommends 1500 × 500. The panel leaves 307.5 px at the left for typical avatar placement and space above and below for cropping.
- [LinkedIn guidance](https://www.linkedin.com/help/linkedin/answer/a568217/add-or-change-the-background-photo-on-your-profile) recommends 1584 × 396, PNG/JPG under 8 MB, and notes that browser dimensions affect appearance. The panel leaves approximately 372 px at the left, while live responsive avatar overlap remains unverified.
- [Reddit community guidance](https://support.reddithelp.com/hc/en-us/articles/15484339588884-Banner) specifies at least 1072 × 128 desktop and 1080 × 128 mobile. The requested 1920 × 384 canvas is retained, with a smaller panel fitting the conservative 1920 × 227 central crop (generated at `.cache/artworks/previews/reddit-mobile-crop.png`). This trades display size for preservation of the complete frame. Community guidance does not establish personal-profile compatibility.
- The [Bluesky profile schema](https://github.com/bluesky-social/bsky/blob/main/lexicons/app/bsky/actor/profile.json) accepts PNG/JPEG banners up to 1,000,000 bytes. The export satisfies that cap, 1500 × 500 is the requested layout choice, and the schema does not establish crop behavior.
- [Mastodon documentation](https://docs.joinmastodon.org/user/profile/) states that headers are downscaled to 1500 × 500, matching the export. Individual server and client overlays remain untested.

## Validation

`mise run all` verifies the manifest's source and PNG output hashes, PNG byte counts, variant dimensions and panel geometry, corresponding SVG XML validity, and font-license file presence.

It does not validate embedded content, encoding, or crop bounds.

Check regeneration separately by comparing output hashes before and after `mise run artwork`.

Local checks and visual acceptance do not imply platform publication.

## Font license

`GoogleSans-Bold.ttf` is Copyright 2025 The Google Sans Project Authors (github.com/googlefonts/googlesans), as recorded in its name table, and is distributed under the [SIL Open Font License 1.1](OFL.txt).

The repository MIT license does not replace this font license.

The original font bytes and attribution are preserved.
