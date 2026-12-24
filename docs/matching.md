---
type: explanation
---

# How objects and lists are matched

## Objects, not text

A text diff shows noise when keys move or a file is split. skiff reads both sides
as Kubernetes objects and matches them by API version, kind, namespace and name.
Moving an object to another file is not a change.

Renaming an object, or changing its API version, shows as a delete and a create.

## Lists

Most Kubernetes lists have an identifying field: containers have a `name`, ports
have a number and protocol. The Kubernetes schema says which. skiff uses it the
same way server-side apply does, so adding a sidecar shows only the sidecar.

Other lists, such as `args`, have no such field. Any change shows the whole list.
Lists in custom resources work this way too, unless the CRD declares a key and you
[pass its schema](custom-resources.md).
