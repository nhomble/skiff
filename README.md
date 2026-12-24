# skiff

structured kubernetes diff

## Usage

```sh
skiff before.yaml after.yaml
```

or with image

```sh
docker run --rm -v $(pwd):/app -w /app skiff:latest before.yaml after.yaml
```

Inputs can be multi-document YAML, JSON, or a `kind: List` as written by
`kubectl get -o yaml`.

### Directories

```sh
skiff before/ after/
```

Either side can be a directory. skiff reads every `.yaml`, `.yml` and `.json`
file in it, including subdirectories. Hidden files are skipped, and symlinked
subdirectories are not followed. Objects are matched by apiVersion, kind,
namespace and name, so moving one to another file is not a change.

skiff compares plain Kubernetes objects only. It does not render Helm charts or
Kustomize overlays: render them first and compare the output. Any other YAML or
JSON file in the directory, such as `values.yaml`, is an error.

### HTML report

```sh
skiff -o html before.yaml after.yaml > plan.html
```

`plan.html` is a single file with everything inline. It makes no network
requests, so it can be opened from disk or attached to a CI run.

#### GitHub Action

Writes the report and uploads it as an artifact:

```yaml
- uses: nhomble/skiff@main # or a release tag or commit
  with:
    before: before.yaml # a file or a directory
    after: after.yaml
```

Optional inputs are `schema`, and `report` for the file name (default
`plan.html`). Use a different `report` for each plan in a workflow run. The
outputs are `report`, the file path, and `artifact-url`.

The action builds skiff, so the runner needs Go, which GitHub-hosted runners
have. Anyone who can read the repository can download the artifact: see
[Sensitive values](#sensitive-values).

It follows the system light or dark mode, with a switch in the header. To change
colors or fonts, edit `pkg/report/theme.css`. The embedded font is
[B612](https://github.com/polarsys/b612), under the
[SIL Open Font License](pkg/report/fonts/OFL.txt).

The report is made for reading, so it differs from the JSON output:

- Reordered lists are shown, because order can matter (e.g. `initContainers`).
- Server-written fields (`status`, `metadata.managedFields`, `resourceVersion`,
  `uid`, `generation`, `creationTimestamp`, last-applied and revision
  annotations) are hidden and not counted until you turn them on.
- A port without a `protocol` equals the same port with `protocol: TCP`.
- An object that does not match the schema is compared without it and marked
  with a warning. The JSON output stops with an error instead.

#### Sensitive values

In the report, values in a `v1/Secret` are replaced with `(sensitive value)`;
only `type`, `immutable` and metadata other than annotations are shown. Data
keys and annotation names stay visible.

**Not masked:**

- The JSON output, which contains Secret values in full.
- Secrets stored anywhere else, such as literal `env` values, ConfigMaps,
  container `args` and custom resources.

### Schema

Diffs are schema-aware: skiff uses the Kubernetes OpenAPI schema (embedded,
v1.38.0) to match list elements by their merge keys, the same way server-side
apply does.

- Keyed lists: `spec.containers[name="app"].image`,
  `spec.containers[name="app"].ports[containerPort=80].containerPort`
- Atomic lists (e.g. HPA `spec.behavior.scaleUp.policies`, `args`) are reported
  as one change to the whole list.
- Kinds missing from the schema (e.g. CRDs) are still diffed, with every list
  treated as atomic.

To use another Kubernetes version, or to include your CRDs, pass the schema
from a cluster:

```sh
kubectl get --raw /openapi/v2 > schema.json
skiff --schema schema.json before.yaml after.yaml
```

Refresh the embedded schema with `make schema K8S_VERSION=v1.38.0`.

## Examples

Each folder in [`examples`](examples) has a `run.sh` that also runs in CI:

- [`html-report`](examples/html-report): write a self-contained HTML report.
- [`policy`](examples/policy): block changes with Rego policies and conftest.
- [`helm`](examples/helm): compare two renderings of a Helm chart.

`make examples` runs them all. It needs `conftest`, `helm` and `jq`.

## Tests

`make test/unit` runs the Go tests. Each folder in [`test/golden`](test/golden)
holds `before.yaml`, `after.yaml` and the exact JSON output, `expected.json`.
After an intended output change, rewrite them and review the diff:

```sh
go test ./pkg/diff -run TestGolden -update
```

## Download

From [docker hub](https://hub.docker.com/r/hombro/skiff)

From [releases](https://github.com/nhomble/skiff/releases)

## Example output

```
{
  "resource_changes": {
    "v1/ConfigMap/default/app-config": {
      "type": "ConfigMap",
      "apiVersion": "v1",
      "namespace": "default",
      "name": "app-config",
      "change": {
        "actions": [
          "update"
        ],
        "before": {
          "apiVersion": "v1",
          "data": {
            "database_url": "postgres://old-db:5432/app",
            "log_level": "info"
          },
          "kind": "ConfigMap",
          "metadata": {
            "name": "app-config",
            "namespace": "default"
          }
        },
        "after": {
          "apiVersion": "v1",
          "data": {
            "database_url": "postgres://new-db:5432/app",
            "log_level": "debug"
          },
          "kind": "ConfigMap",
          "metadata": {
            "name": "app-config",
            "namespace": "default"
          }
        },
        "changes": {
          "data.database_url": {
            "from": "postgres://old-db:5432/app",
            "to": "postgres://new-db:5432/app"
          },
          "data.log_level": {
            "from": "info",
            "to": "debug"
          }
        }
      }
    }
  }
}
```