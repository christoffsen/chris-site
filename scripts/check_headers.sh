#!/usr/bin/env bash
# Checks that the live site sends its security headers, on the home page and
# on a missing address. deploy.yml runs it after each upload.
#
# The expected values copy nginx/security_headers.conf in chris-site-infra.
# Change both together. Browsers see these headers on every response, so
# listing them here makes nothing public that isn't already.
#
# Usage: scripts/check_headers.sh [base URL], default https://celder.ca
set -euo pipefail

base=${1:-https://celder.ca}

expected=(
  "content-security-policy: default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; require-trusted-types-for 'script'; trusted-types 'none'; upgrade-insecure-requests"
  "strict-transport-security: max-age=63072000; includeSubDomains; preload"
  "x-content-type-options: nosniff"
  "referrer-policy: no-referrer"
  "permissions-policy: camera=(), microphone=(), geolocation=(), payment=(), usb=()"
  "cross-origin-opener-policy: same-origin"
  "cross-origin-resource-policy: same-origin"
  "cross-origin-embedder-policy: require-corp"
  "x-frame-options: DENY"
)

failed=0

# check PATH STATUS: fetch PATH, then compare its status and headers.
check() {
  local path=$1 want_status=$2 raw status name value line count got
  raw=$(curl -sS --max-time 20 --retry 2 -o /dev/null -D - "$base$path" | tr -d '\r')
  status=$(printf '%s\n' "$raw" | head -n 1 | awk '{print $2}')
  if [ "$status" != "$want_status" ]; then
    echo "::error::$path returned $status, expected $want_status"
    failed=1
  fi
  for line in "${expected[@]}"; do
    name=${line%%: *}
    value=${line#*: }
    # Header names are case-insensitive; values must match exactly.
    count=$(printf '%s\n' "$raw" | grep -ic "^$name:" || true)
    got=$(printf '%s\n' "$raw" | grep -i "^$name:" | head -n 1 | sed 's/^[^:]*: *//' || true)
    if [ "$count" -eq 0 ]; then
      echo "::error::$path is missing $name"
      failed=1
    elif [ "$count" -gt 1 ]; then
      echo "::error::$path sends $name $count times"
      failed=1
    elif [ "$got" != "$value" ]; then
      echo "::error::$path sends $name: $got"
      echo "  expected: $value"
      failed=1
    fi
  done
  echo "$path: status $status, ${#expected[@]} headers checked"
}

check / 200
check /no-such-page-header-check 404

exit "$failed"
