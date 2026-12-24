#!/bin/bash
# Check changes against Rego policies with conftest. A denied change exits
# non-zero, which stops a CI job.
set -euo pipefail
cd "$(dirname "$0")"

check() { ../../skiff before.yaml "$1" | conftest test --no-color --policy policies -; }

# Fail unless the output has every expected message.
expect() {
  for message in "$@"; do
    if [[ "$output" != *"$message"* ]]; then
      echo "Missing from the output: $message" >&2
      exit 1
    fi
  done
}

echo "allowed.yaml: passes with warnings"
output=$(check allowed.yaml) || { echo "$output"; echo "Expected a pass" >&2; exit 1; }
echo "$output"
expect "ConfigMap 'web' in namespace 'shop' has 1 data field(s) modified" \
  "now has loadBalancerSourceRanges restrictions"

echo
echo "blocked.yaml: denied"
status=0
output=$(check blocked.yaml) || status=$?
echo "$output"
[ "$status" -eq 1 ] || { echo "Expected exit code 1, got $status" >&2; exit 1; }
expect "has 5 replicas, which exceeds the limit of 1" \
  "replica count increased from 1 to 5" \
  "has 6 ports, which exceeds the limit of 5" \
  "has maxReplicas 20, which exceeds the limit of 12" \
  "maxReplicas increased from 10 to 20" \
  "scale-up percentage 100%" \
  "new scaling behavior field(s)" \
  "behavior field(s) modified"
