---
type: how-to
---

# Compare custom resources item by item

skiff has no schema for your CRDs, so it shows any change in a list as the whole
list. Pass your cluster's schema to match items instead:

```sh
kubectl get --raw /openapi/v2 > schema.json
skiff --schema schema.json before.yaml after.yaml
```

This also compares against your cluster's Kubernetes version.
