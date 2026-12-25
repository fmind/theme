---
name: theme-release
description: "Validate, tag, and publish a Fmind theme release with shared gates, version sync, and immutable GitHub tags."
---

# Theme Release

Repo-specific checklist for explicitly authorized `fmind/theme` releases.

Generic SemVer and tag-immutability rules live in global `git-delivery`.

## Workflow

### 1. Qualify locally

- Run the full offline gate and the online security audit before bumping manifests.
- Verify changed themes manually in real apps.
- On Linux, refresh terminal screenshots when `bat`, `fish`, `nvim`, `vhs`, or `zellij` changed.

```bash
mise install && mise run install && mise run all && mise run secure
```

### 2. Bump manifests

- Find every manifest carrying the previous release version.
- Update `themes/antigravity/plugin.json`, `themes/chrome/manifest.json`, and `themes/vscode/package.json`.
- Re-run `mise run all`, commit `chore(release): X.Y.Z`, and push `main`.
- Publish release notes on GitHub Releases rather than a tracked `CHANGELOG.md`.

```bash
git grep -l -F <previous> -- themes
```

### 3. Gate exact-head CI, tag, and publish

- Wait for CI on `HEAD`, then push annotated tag `vX.Y.Z`.
- Create the GitHub Release via stdin with `--notes-file -`.
- Never write temp `*.md` files at repo root because `TestRootMarkdownFiles` rejects them.
- Source archives are the release payload with no PyPI or marketplace publish.

```bash
git tag -a "vX.Y.Z" -m "Release vX.Y.Z"
git push origin "refs/tags/vX.Y.Z"
gh release create "vX.Y.Z" -R fmind/theme --verify-tag --title "vX.Y.Z" --notes-file -
```

### 4. Verify and report consumers

- Confirm the peeled tag matches `HEAD`.
- Report downstream consumers without editing them, including `fmind/dot` via `mise run upgrade`, `fmind/pub` `BRANDING.md`, and `fmind/www` `tests/browser.spec.cjs`.
- Note any native-app acceptance gaps.
