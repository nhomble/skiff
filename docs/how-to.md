# How-to guides

## Add a report to CI

```yaml
- uses: nhomble/skiff@main # or a release tag or commit
  with:
    before: before.yaml
    after: after.yaml
```

The report is attached to the run as `plan.html`. For more than one plan in a
run, give each its own `report` name. See [all inputs](reference.md#github-action).

Anyone who can read the repository can download the report. Check
[what is hidden](reference.md#hidden-values) first.

## Compare a Helm chart

Render first, then compare. To see what an upgrade would change:

```sh
helm get manifest web -n shop > before.yaml
helm template web ./chart -n shop --no-hooks > after.yaml
skiff -o html before.yaml after.yaml > plan.html
```

Keep `--no-hooks`: `helm get manifest` leaves hooks out, so they would show as
new. For a first install, use `/dev/null` as the before file.

[`examples/helm`](../examples/helm) compares two sets of values without a cluster.

## Compare Kustomize overlays

```sh
kustomize build overlays/staging > before.yaml
kustomize build overlays/production > after.yaml
skiff before.yaml after.yaml
```

## Block risky changes

Pipe the JSON into [conftest](https://www.conftest.dev). It exits non-zero when a
policy denies the change:

```sh
skiff before.yaml after.yaml | conftest test --policy policies -
```

[`examples/policy`](../examples/policy) has policies for replicas, autoscaling
and Services.

## Compare custom resources item by item

skiff has no schema for your CRDs, so it shows any change in a list as the whole
list. Pass your cluster's schema to match items instead:

```sh
kubectl get --raw /openapi/v2 > schema.json
skiff --schema schema.json before.yaml after.yaml
```

This also compares against your cluster's Kubernetes version.
