---
type: explanation
---

# Why skiff only reads plain manifests

Helm and Kustomize already render manifests. A second renderer inside skiff could
disagree with what you deploy.

So render first, then compare: see [Helm](helm.md) and [Kustomize](kustomize.md).
