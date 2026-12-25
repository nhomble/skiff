---
type: how-to
---

# Compare two commits

Git can pass both versions to skiff:

```sh
git difftool -d -x skiff <before> <after> -- apps/
```

To make this a command, `git skiff`, and add one for the HTML report:

```sh
git config --global difftool.skiff.cmd 'skiff "$LOCAL" "$REMOTE"'
git config --global difftool.skiff-html.cmd 'skiff -o html "$LOCAL" "$REMOTE"'
git config --global alias.skiff 'difftool -d --trust-exit-code -t skiff'
git config --global alias.skiff-html 'difftool -d --trust-exit-code -t skiff-html'
```

Keep `--trust-exit-code`: without it, Git reports success even when skiff fails.

Then:

```sh
git skiff 166a303 e091ca5 -- apps/                  # two commits
git skiff main...HEAD -- apps/                      # what this branch changes
git skiff HEAD -- apps/                             # uncommitted changes
git skiff-html main...HEAD -- apps/ > plan.html
```

Git passes only the files that changed. If none did, skiff does not run and the
output is empty. New files are left out until you `git add` them.

skiff stops at YAML that is not a Kubernetes object. Leave such files out with
`-- apps/ ':!*values.yaml'`, but then their changes are not shown. If the files
are templates or overlays, [render both commits](render.md) instead.
