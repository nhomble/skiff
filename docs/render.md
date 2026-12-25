---
type: how-to
---

# Compare rendered manifests

skiff compares what a tool prints, so it works with any renderer. Render both
sides to a file, then compare:

```sh
set -e
kubectl kustomize overlays/staging > before.yaml
kubectl kustomize overlays/prod > after.yaml
skiff before.yaml after.yaml
```

Keep `set -e` and the files. With `skiff <(...) <(...)`, a failed render can look
like an empty side, and everything in it shows as deleted or created.

## At two commits

Check out both commits next to your working tree, and render each one. Replace
`render` with your own tool or script:

```sh
#!/usr/bin/env bash
# usage: skiff-commits.sh <before> <after>
set -euo pipefail

render() { kubectl kustomize "$1/overlays/prod"; }

tmp=$(mktemp -d)
cleanup() {
  git worktree remove --force "$tmp/before" 2>/dev/null || true
  git worktree remove --force "$tmp/after" 2>/dev/null || true
  rm -rf "$tmp"
}
trap cleanup EXIT

git worktree add --quiet --detach "$tmp/before" "$1"
git worktree add --quiet --detach "$tmp/after" "$2"
render "$tmp/before" > "$tmp/before.yaml"
render "$tmp/after" > "$tmp/after.yaml"
skiff "$tmp/before.yaml" "$tmp/after.yaml"
```

If `render` runs a script from the commit itself, do not use this on commits you
do not trust.

For Helm, see [Compare a Helm chart](helm.md).
