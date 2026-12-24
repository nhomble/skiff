---
type: explanation
---

# Why JSON and HTML differ

**JSON is for machines.** Policies depend on it, so it stays stable and strict: an
object that does not match the schema stops skiff.

**HTML is for reviewers.** It shows as much as it can. Reorders appear because order
can matter, for example in `initContainers`. Fields written by the server are
hidden because nobody chose them.

So the two can disagree on a few changes. The
[HTML report](html-report.md) page lists where.
