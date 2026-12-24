# skiff

See what changes between two sets of Kubernetes manifests, like `terraform plan`.

```sh
skiff before.yaml after.yaml                         # JSON, for policies and scripts
skiff -o html before.yaml after.yaml > plan.html     # one HTML file, for people
```

Both sides can be a file or a directory.

## Install

- **Homebrew (macOS):** `brew install nhomble/tap/skiff`
- **Binaries:** [releases](https://github.com/nhomble/skiff/releases)
- **Docker:** `docker run --rm -v "$(pwd):/app" -w /app hombro/skiff before.yaml after.yaml`

HTML reports and directories need a version newer than v0.1.0. Until then,
build from source with `make build`.

## GitHub Action

```yaml
- uses: nhomble/skiff@main
  with:
    before: before.yaml
    after: after.yaml
```

## Secrets

The HTML report hides values in `v1/Secret` objects. It does **not** hide
secrets stored elsewhere, such as literal `env` values or ConfigMaps. The JSON
output hides nothing.

## Docs

- [Tutorial](docs/tutorial.md): make your first plan
- [How-to guides](docs/how-to.md): CI, Helm, policies, CRDs
- [Reference](docs/reference.md): options, inputs and output format
- [Explanation](docs/explanation.md): how skiff compares, and why
- [Contributing](CONTRIBUTING.md)
