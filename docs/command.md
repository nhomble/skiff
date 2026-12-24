---
type: reference
---

# Command

```
skiff [-o json|html] [--schema FILE] <before> <after>
```

- `-o`: `json` (default) or `html`.
- `--schema`: OpenAPI v2 schema file. Default: Kubernetes v1.38.0, built in.

Exits 0 on success, whether or not anything changed, and 1 on an error.

## Inputs

- **File:** YAML with one or more documents, JSON, or a `kind: List` from
  `kubectl get -o yaml`.
- **Directory:** every `.yaml`, `.yml` and `.json` file, including subdirectories.
  Hidden files are skipped. Symlinked subdirectories are not followed.

Every document must be a Kubernetes object. Anything else, such as `values.yaml`,
is an error. If an object appears twice, the last one is used.
