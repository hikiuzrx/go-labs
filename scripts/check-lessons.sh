#!/usr/bin/env bash
# Vets, tests and runs every lesson that has a main.go, so a lesson that
# stops compiling (or hangs, or panics) fails CI instead of failing a reader.
#
#   ./scripts/check-lessons.sh            # all lessons
#   ./scripts/check-lessons.sh 02-*       # only one stage
#
# Lessons with their own go.mod are checked as a module (./...); the rest are
# single-file programs checked as `main.go`.
set -uo pipefail

cd "$(dirname "$0")/.."
RUN_TIMEOUT="${RUN_TIMEOUT:-60}"
patterns=("${@:-0[0-9]-*}")

if command -v timeout >/dev/null; then
  with_timeout() { timeout "$RUN_TIMEOUT" "$@"; }
else # macOS without coreutils
  with_timeout() { perl -e 'alarm shift; exec @ARGV' "$RUN_TIMEOUT" "$@"; }
fi

pass=0
failed=()
log="$(mktemp)"
trap 'rm -f "$log"' EXIT

for stage in ${patterns[@]}; do
  for dir in "$stage"/*/; do
    dir="${dir%/}"
    [[ -f "$dir/main.go" ]] || continue

    if [[ -f "$dir/go.mod" ]]; then
      steps=("go vet ./..." "go test ./..." "go run .")
    else
      steps=("go vet main.go" "go run main.go")
    fi

    ok=1
    for step in "${steps[@]}"; do
      # shellcheck disable=SC2086
      if ! (cd "$dir" && with_timeout $step </dev/null >/dev/null 2>"$log"); then
        echo "✗ $dir — $step"
        sed 's/^/    /' "$log"
        ok=0
        break
      fi
    done

    if ((ok)); then
      echo "✓ $dir"
      pass=$((pass + 1))
    else
      failed+=("$dir")
    fi
  done
done

echo
echo "$pass passed, ${#failed[@]} failed"
if ((${#failed[@]})); then
  printf '  - %s\n' "${failed[@]}"
  exit 1
fi
