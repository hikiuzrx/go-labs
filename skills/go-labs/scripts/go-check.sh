#!/usr/bin/env bash
# Correctness gate for a Go module: formatting, vet, tests with the race
# detector, plus staticcheck / golangci-lint when they're installed.
#
#   go-check.sh [dir]        (default: current directory)
set -uo pipefail
cd "${1:-.}" || exit 2
[[ -f go.mod ]] || { echo "no go.mod in $(pwd): run from a module root" >&2; exit 2; }

status=0
step() { printf '\n── %s\n' "$1"; }

step "gofmt"
unformatted=$(gofmt -l . 2>&1)
if [[ -n "$unformatted" ]]; then echo "needs gofmt:"; echo "$unformatted"; status=1; else echo "ok"; fi

step "go vet ./..."
go vet ./... && echo "ok" || status=1

step "go test -race ./..."
if go list -f '{{if or .TestGoFiles .XTestGoFiles}}x{{end}}' ./... 2>/dev/null | grep -q x; then
  go test -race -count=1 ./... || status=1
else
  echo "no tests found (consider adding some)"
fi

if command -v golangci-lint >/dev/null; then
  step "golangci-lint run"; golangci-lint run ./... || status=1
elif command -v staticcheck >/dev/null; then
  step "staticcheck ./..."; staticcheck ./... && echo "ok" || status=1
else
  step "extra linters"; echo "skipped: install staticcheck or golangci-lint for deeper checks"
fi

echo
if (( status == 0 )); then echo "✓ all checks passed"; else echo "✗ some checks failed"; fi
exit $status
