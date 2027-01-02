---
name: theme-release
description: "Validate, tag, and publish a Fmind theme release with shared gates, version sync, and attested GitHub Release binaries."
---

# Theme Release

Repo-specific checklist for authorized `fmind/theme` releases. Generic SemVer, signed tag, and verification rules live in global `git-delivery`.

1. **Qualify**: Verify changed ports live, check Go module path `/vN` on major bumps, then run `mise install && mise run install && mise run all && mise run secure`.
2. **Bump manifest**: Check `git diff --stat <previous-tag> -- themes/antigravity`. If plugin files (`plugin.json`, `themes/`, `assets/`) changed, sync `"version"` in `themes/antigravity/plugin.json` to `X.Y.Z`, re-run `mise run all`, commit `chore(release): X.Y.Z`, and push `main` (no `CHANGELOG.md`). Otherwise push `main` and tag `HEAD` directly.
3. **Tag and let CD publish**: Wait for CI on `HEAD`, then push signed annotated tag `vX.Y.Z`. `.github/workflows/cd.yml` owns GoReleaser packaging, `actions/attest` provenance, release publishing, `proxy.golang.org` warming, and Homebrew/Scoop tap dispatches (never run manual `gh release create`).

```bash
git tag -s "vX.Y.Z" -m "vX.Y.Z" -m "Release vX.Y.Z"
git verify-tag "vX.Y.Z"
git push origin "refs/tags/vX.Y.Z"
```

4. **Verify and report**: Wait for `cd.yml` and downstream tap `update.yml` runs, verify with `git-delivery`'s `verify_release.py`, and report downstream consumers (`github:fmind/theme` repos, `fmind/dot`, `fmind/pub`, `fmind/www`).
