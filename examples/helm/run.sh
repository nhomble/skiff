#!/bin/bash
# Compare two renderings of a chart. skiff reads plain manifests, so Helm
# renders first.
#
# To compare with an installed release instead, use this as the "before" side.
# It has no hooks, so keep --no-hooks on the other side:
#   helm get manifest web --namespace shop
set -euo pipefail
cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

helm template web chart --namespace shop --no-hooks > "$tmp/before.yaml"
helm template web chart --namespace shop --no-hooks --values new-values.yaml > "$tmp/after.yaml"

../../skiff -o html "$tmp/before.yaml" "$tmp/after.yaml" > ../../skiff-helm-report.html
echo "Wrote skiff-helm-report.html"

# The new values change two fields of the Deployment and nothing else.
../../skiff "$tmp/before.yaml" "$tmp/after.yaml" > "$tmp/plan.json"
got=$(jq -r '.resource_changes | to_entries[] | .key as $key | .value.change.changes | keys[] | "\($key) \(.)"' "$tmp/plan.json")
echo "$got"
want='apps/v1/Deployment/shop/web spec.replicas
apps/v1/Deployment/shop/web spec.template.spec.containers[name="web"].image'
[ "$got" = "$want" ] || { printf 'Expected:\n%s\n' "$want" >&2; exit 1; }
