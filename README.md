# skiff

structured kubernetes diff

## Usage

```sh
skiff test/test-cases/before.yaml test/test-cases/after.yaml
```

or with image

```sh
docker run --rm -v $(pwd):/app -w /app skiff:latest test/test-cases/before.yaml test/test-cases/after.yaml
```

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

## Download

From [docker hub](https://hub.docker.com/r/hombro/skiff)

From [releases](https://github.com/nhomble/skiff/releases)

## Example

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