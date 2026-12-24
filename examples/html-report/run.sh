#!/bin/bash
# Write the changes as one self-contained HTML file.
set -euo pipefail
cd "$(dirname "$0")"

../../skiff -o html before.yaml after.yaml > ../../skiff-report.html
echo "Wrote skiff-report.html"
