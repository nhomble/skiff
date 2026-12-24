---
type: reference
---

# Secrets

In the HTML report, a `v1/Secret` shows only `type`, `immutable` and metadata
other than annotations. Other values read `(sensitive value)`. Data keys and
annotation names stay visible.

Not hidden: `env` values, `args`, ConfigMaps, custom resources, and everything in
the JSON output.
