# Reference

## Command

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

## JSON output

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

## HTML report

One file with no network requests. Unlike the JSON output, it:

- shows reordered lists
- hides server-written fields until you turn them on: `status` and, in
  `metadata`, `managedFields`, `resourceVersion`, `uid`, `generation`,
  `creationTimestamp`, and last-applied and revision annotations
- treats a port without a `protocol` as TCP
- warns about an object that does not match the schema, instead of stopping

### Hidden values

In a `v1/Secret`, only `type`, `immutable` and metadata other than annotations
are shown. Other values read `(sensitive value)`. Data keys and annotation names
stay visible.

Not hidden: `env` values, `args`, ConfigMaps, custom resources, and everything in
the JSON output.

## GitHub Action

Inputs:

- `before`, `after`: file or directory. Required.
- `schema`: same as `--schema`.
- `report`: file to write. Default: `plan.html`. Its name is also the artifact
  name, so it must be unique in a run.

Outputs:

- `report`: path of the file.
- `artifact-url`: link to the uploaded report. Readers must sign in to GitHub.

The runner needs Go. GitHub-hosted runners have it.
