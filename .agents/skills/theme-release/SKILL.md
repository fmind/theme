---
name: theme-release
description: "Validate, tag, and publish a Fmind theme release with shared gates, version sync, and immutable GitHub tags."
license: MIT
metadata:
  kind: task
  author: Médéric HURIER (Fmind)
  source: github.com/fmind/theme/tree/main/.agents/skills/theme-release
  created: "2026-11-09"
  updated: "2026-12-07"
---

# Theme Release

Repo-specific checklist for **explicitly authorized** `fmind/theme` releases; generic SemVer and tag-immutability rules live in global `git-delivery` (`release`).

## Workflow

1. **Qualify locally**: run `mise install && mise run install && mise run all` (scope `MISE_IGNORED_CONFIG_PATHS` if global mise tools conflict). Verify changed themes manually in real apps and refresh Linux terminal screenshots when a screenshot-trigger port (`bat`, `fish`, `nvim`, `vhs`, `zellij`, per `screenshots/capture.py`) changed.
1. **Bump manifests and changelog**: check `git grep -l -F <previous> -- pyproject.toml themes`, update `pyproject.toml`, `themes/chrome/manifest.json`, and `themes/vscode/package.json`, run `uv lock`, rename `## Unreleased` in `CHANGELOG.md` to `## X.Y.Z - YYYY-MM-DD`, re-run `mise run all`, commit `chore(release): X.Y.Z`, and push `main`.
1. **Gate exact-head CI, tag, and publish**: wait for CI on `HEAD`, push annotated `vX.Y.Z`, and create the GitHub Release via stdin (`--notes-file -`; never write temp `*.md` files at repo root, as `test_root_markdown_files` rejects them; source archives are the payload, no PyPI/marketplace publish):

   ```bash
   git tag -a "vX.Y.Z" -m "Release vX.Y.Z"
   git push origin "refs/tags/vX.Y.Z"
   gh release create "vX.Y.Z" -R fmind/theme --verify-tag --title "vX.Y.Z" --notes-file -
   ```

1. **Verify and report consumers**: confirm peeled tag matches `HEAD` and report downstream consumers without editing them (`fmind/dot` via `mise run upgrade`, `fmind/pub` `BRANDING.md`, `fmind/www` `tests/test_palette.py`), noting any native-app acceptance gaps.
