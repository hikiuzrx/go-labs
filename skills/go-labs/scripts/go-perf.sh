#!/usr/bin/env bash
# Ask the Go compiler what it decided, instead of guessing.
#
#   go-perf.sh escape  [pkg]   heap escapes ("moved to heap", "escapes to heap")
#   go-perf.sh inline  [pkg]   inlining decisions with costs (budget 80)
#   go-perf.sh bce     [pkg]   bounds checks the compiler could NOT eliminate
#   go-perf.sh capture [pkg]   closure capture: by value or by reference
#   go-perf.sh asm     [pkg]   generated assembly (set GOARCH=amd64 for portable output)
#   go-perf.sh bench   [pkg] [regex]   benchmarks with -benchmem, -count=10, ready for benchstat
#
# pkg defaults to "." ; use "./..." for the whole module.
set -uo pipefail
mode="${1:-}"; pkg="${2:-.}"

case "$mode" in
  escape)  go build -o /dev/null -gcflags='-m' "$pkg" 2>&1 | grep -E 'moved to heap|escapes to heap|leaking param' | grep -v '_test.go' | sort -u ;;
  inline)  go build -o /dev/null -gcflags='-m=2' "$pkg" 2>&1 | grep -E 'can inline|cannot inline|inlining call' | sort -u ;;
  bce)     go build -o /dev/null -gcflags='-d=ssa/check_bce/debug=1' "$pkg" 2>&1 | grep -E 'Found Is' || echo "no remaining bounds checks reported" ;;
  capture) go build -o /dev/null -gcflags='-m=2' "$pkg" 2>&1 | grep -E 'capturing by' | sort -u ;;
  asm)     go build -o /dev/null -gcflags='-S' "$pkg" 2>&1 ;;
  bench)   go test -run='^$' -bench="${3:-.}" -benchmem -count=10 "$pkg"
           echo; echo "save this output, change the code, run again, then:"
           echo "  go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt" ;;
  *) sed -n '2,10p' "$0"; exit 2 ;;
esac
