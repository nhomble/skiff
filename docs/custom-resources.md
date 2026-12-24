---
type: how-to
---

# Compare custom resources item by item

Custom resources work without any setup. Changed fields show one by one, but a
change inside a list shows the whole list, because skiff does not know what
identifies an item.

If your CRD declares that, pass your cluster's schema to match items:

```sh
kubectl get --raw /openapi/v2 > schema.json
skiff --schema schema.json before.yaml after.yaml
```

The CRD declares it on the list with `x-kubernetes-list-type: map` and
`x-kubernetes-list-map-keys`. Lists without them still show whole.

This also compares built-in kinds against your cluster's Kubernetes version.
