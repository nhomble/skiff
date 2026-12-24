---
type: how-to
---

# Compare Kustomize overlays

```sh
kustomize build overlays/staging > before.yaml
kustomize build overlays/production > after.yaml
skiff before.yaml after.yaml
```
