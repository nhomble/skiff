---
type: how-to
---

# Add a report to CI

```yaml
- uses: nhomble/skiff@main # or a release tag or commit
  with:
    before: before.yaml
    after: after.yaml
```

The report is attached to the run as `plan.html`. For more than one plan in a
run, give each its own `report` name. See [all inputs](github-action.md).

Anyone who can read the repository can download the report. Check
[what is hidden](secrets.md) first.
