---
type: reference
---

# HTML report

One file with no network requests. Unlike the JSON output, it:

- shows reordered lists
- hides server-written fields until you turn them on: `status` and, in
  `metadata`, `managedFields`, `resourceVersion`, `uid`, `generation`,
  `creationTimestamp`, and last-applied and revision annotations
- treats a port without a `protocol` as TCP
- warns about an object that does not match the schema, instead of stopping

Values in Secrets are hidden: see [Secrets](secrets.md).
