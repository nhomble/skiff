# How skiff compares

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
Lists in custom resources work this way too, unless you
[pass a schema](how-to.md#compare-custom-resources-item-by-item).

## Two outputs

**JSON is for machines.** Policies depend on it, so it stays stable and strict: an
object that does not match the schema stops skiff.

**HTML is for reviewers.** It shows as much as it can. Reorders appear because order
can matter, for example in `initContainers`. Fields written by the server are
hidden because nobody chose them.

So the two can disagree on a few changes. The
[reference](reference.md#html-report) lists where.

## No Helm or Kustomize support

skiff only reads plain manifests. Those tools already render them, and a second
renderer could disagree with what you deploy. A manifest it
cannot read is an error, never silently skipped.
