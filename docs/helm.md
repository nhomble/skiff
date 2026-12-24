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

[`examples/helm`](../examples/helm) compares two sets of values without a cluster.
