#!/usr/bin/env bash
# Lints the hand-written Go sources that the root-module `./...` lint skips:
#
#   - testdata packages, which Go package patterns never match;
#   - nested modules other than the integration fixtures, such as
#     http/integration_tests and jsonrpc/integration_tests.
#
# The integration fixture modules under */integration_tests/fixtures/ are
# excluded: `make generated-code-quality` lints their regenerated gen/ trees.
# Generated gen/ trees are excluded everywhere for the same reason. Nested
# Git checkouts are independent repositories and are excluded from discovery.
#
# Each target uses the root .golangci.yml, including its Staticcheck checks.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GOLANGCI_LINT="${GOLANGCI_LINT:-$(go env GOPATH)/bin/golangci-lint}"
CONFIG="$ROOT/.golangci.yml"

if [ ! -x "$GOLANGCI_LINT" ]; then
  echo "missing lint tool: $GOLANGCI_LINT" >&2
  echo "run: make depend" >&2
  exit 1
fi

cd "$ROOT"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# module_dirs prints every module directory except the integration fixtures.
module_dirs() {
  find . \( -path ./.git -o \( -type d ! -path . -exec test -e '{}/.git' \; \) \) -prune -o \
    -type f -name go.mod -print |
    sed 's|/go\.mod$||' |
    grep -Ev '/integration_tests/fixtures(/|$)' |
    LC_ALL=C sort
}

# testdata_dirs MODULE prints the testdata package directories of MODULE,
# relative to MODULE. It skips gen/ trees and every module nested below MODULE.
testdata_dirs() {
  local module="$1"
  local prune=(-path ./.git -o -type d -name gen
    -o '(' -type d ! -path . -exec test -e '{}/.git' ';' ')')
  local nested
  (cd "$module" && find . \
    \( -path ./.git -o \( -type d ! -path . -exec test -e '{}/.git' \; \) \) -prune -o \
    -type f -name go.mod ! -path ./go.mod -print | sed 's|/go\.mod$||') >"$work/nested"
  while IFS= read -r nested; do
    prune+=(-o -path "$nested")
  done <"$work/nested"
  (cd "$module" && find . \( "${prune[@]}" \) -prune -o -type f -name '*.go' -path '*/testdata/*' -print) |
    sed 's|/[^/]*$||' |
    LC_ALL=C sort -u
}

status=0
linted_testdata=0
linted_modules=0

module_dirs >"$work/modules"
while IFS= read -r module; do
  targets=()
  if [ "$module" != "." ]; then
    targets+=("./...")
    linted_modules=$((linted_modules + 1))
  fi
  testdata_dirs "$module" >"$work/testdata"
  while IFS= read -r dir; do
    [ -n "$dir" ] || continue
    targets+=("$dir")
    linted_testdata=$((linted_testdata + 1))
  done <"$work/testdata"
  if [ "${#targets[@]}" -eq 0 ]; then
    continue
  fi

  echo "==> test sources in module ${module#./}"
  if ! (cd "$module" && "$GOLANGCI_LINT" run --config "$CONFIG" "${targets[@]}"); then
    status=1
  fi
done <"$work/modules"

# Guard against discovery silently matching nothing.
if [ "$linted_modules" -eq 0 ] || [ "$linted_testdata" -eq 0 ]; then
  echo "test source lint discovered $linted_modules nested modules and $linted_testdata testdata packages; expected both" >&2
  exit 1
fi

exit "$status"
