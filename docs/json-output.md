---
type: reference
---

# JSON output

`resource_changes` has one entry per changed resource. The key is
`apiVersion/kind/namespace/name`:

```json
{
  "resource_changes": {
    "v1/ConfigMap/shop/web": {
      "type": "ConfigMap",
      "apiVersion": "v1",
      "namespace": "shop",
      "name": "web",
      "change": {
        "actions": ["update"],
        "before": {},
        "after": {},
        "changes": {
          "data.log_level": { "from": "info", "to": "debug" }
        }
      }
    }
  }
}
```

- `actions`: `create`, `update` or `delete`.
- `before`, `after`: the full objects, shortened above. A create has no `before`,
  and a delete has no `after`.
- `changes`: updates only. `from` is `null` for an added field, and `to` is
  `null` for a removed one.
- `namespace`: `default` when the manifest has none.
