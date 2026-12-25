# Contributing

- `make build`: build `./skiff`
- `make test/unit`: Go tests
- `make examples`: run every `examples/*/run.sh`. Needs `conftest`, `helm` and `jq`.
- `make report`: write a sample report to `skiff-report.html`

## Golden tests

Each folder in `test/golden` holds `before.yaml`, `after.yaml` and the exact JSON
output, `expected.json`. An optional `schema.json` is used like `--schema`. To add
a case, or after an intended output change:

```sh
go test ./pkg/diff -run TestGolden -update
```

Review the `expected.json` diff. Policies depend on this format.

## Report design

The files are in `pkg/report`. Colors and fonts are in `theme.css`, and layout is
in `report.css`. They are combined into one HTML file.

The font is [B612](https://github.com/polarsys/b612), under the
[SIL Open Font License](pkg/report/fonts/OFL.txt).

## Kubernetes schema

Update the built-in schema with `make schema K8S_VERSION=<version>`.
