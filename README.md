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

## GitHub Action

```yaml
- uses: nhomble/skiff@main
  with:
    before: before.yaml
    after: after.yaml
```

## Docs

Start with [your first plan](docs/first-plan.md), or see [all docs](docs/README.md).
To work on skiff itself, see [Contributing](CONTRIBUTING.md).
