---
type: reference
---

# GitHub Action

Inputs:

- `before`, `after`: file or directory. Required.
- `schema`: same as `--schema`.
- `report`: file to write. Default: `plan.html`. Its name is also the artifact
  name, so it must be unique in a run.

Outputs:

- `report`: path of the file.
- `artifact-url`: link to the uploaded report. Readers must sign in to GitHub.

The runner needs Go. GitHub-hosted runners have it.
