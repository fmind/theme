# Fmind for Antigravity App

Fmind light UI and syntax theme plugin for Google Antigravity App (`v2.42.0+`).

Files: [logo](assets/logo.svg), [plugin manifest](plugin.json), [theme](themes/fmind.json).

Format: [Antigravity Custom Themes](https://antigravity.google/docs/themes/?tab=app) · [Plugin Manifest Schema](https://antigravity.google/schemas/v1/plugin.json)

## Installation

Copy this directory to `~/.gemini/config/plugins/fmind-theme/`, validate it, and apply the theme inside Antigravity App:

```bash
cp -R themes/antigravity ~/.gemini/config/plugins/fmind-theme
agy plugin validate --strict ~/.gemini/config/plugins/fmind-theme
```

Open **Plugins > Installed**, click **Apply** on the `Fmind` theme card, or pick `Fmind` under **Settings > Appearance > Preset**.
