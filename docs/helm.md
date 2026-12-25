---
type: how-to
---

# Compare a Helm chart

Render first, then compare. To see what an upgrade would change:

```sh
helm get manifest web -n shop > before.yaml
helm template web ./chart -n shop --no-hooks > after.yaml
skiff -o html before.yaml after.yaml > plan.html
```

Keep `--no-hooks`: `helm get manifest` leaves hooks out, so they would show as
new. For a first install, use `/dev/null` as the before file.

To see what changed in the chart since a commit, render that commit too:

```sh
git worktree add --detach ../before <commit>
helm template web ../before/chart -n shop > before.yaml
helm template web ./chart -n shop > after.yaml
git worktree remove ../before
skiff before.yaml after.yaml
```

[`examples/helm`](../examples/helm) compares two sets of values without a cluster.
