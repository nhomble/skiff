---
type: tutorial
---

# Make your first plan

You need Git, Go and `make`. This takes about five minutes.

## 1. Build skiff

```sh
git clone https://github.com/nhomble/skiff
cd skiff
make build
```

## 2. Compare two files

```sh
./skiff examples/policy/before.yaml examples/policy/allowed.yaml
```

The output lists three changed resources. Each has a `changes` section with the
exact fields. For the Deployment, it is the image:

```json
"changes": {
  "spec.template.spec.containers[name=\"web\"].image": {
    "from": "nginx:1.28",
    "to": "nginx:1.29"
  }
}
```

## 3. Read it as a report

```sh
./skiff -o html examples/html-report/before.yaml examples/html-report/after.yaml > plan.html
```

Open `plan.html` in a browser:

- The top shows 2 to add, 4 to change and 1 to destroy.
- Click the `shop / web` Deployment to see old and new values.
- Type `image` under **Field path or value** to keep only matching resources.
- Open the Secret. You can see that it changed, but not its values.

## Next

Use it on your own manifests, or [add it to CI](ci-report.md).
