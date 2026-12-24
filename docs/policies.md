---
type: how-to
---

# Block risky changes

Pipe the JSON into [conftest](https://www.conftest.dev). It exits non-zero when a
policy denies the change:

```sh
skiff before.yaml after.yaml | conftest test --policy policies -
```

[`examples/policy`](../examples/policy) has policies for replicas, autoscaling
and Services.
