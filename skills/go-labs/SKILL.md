---
name: go-labs
description: Write, review, debug and optimize Go code using verified knowledge of how Go actually works (slice headers and growth, Swiss-table maps, interface values and typed nil, closures, defer, goroutine stacks, escape analysis, the GC and scheduler) plus guidance on the standard library and well-known packages (net/http routing, chi, gin, echo, grpc-go, database/sql, pgx, sqlc, sqlx, go-redis, log/slog, zap, zerolog, testify, cobra, viper, OpenTelemetry, golangci-lint, golang.org/x/sync errgroup, semaphore and singleflight). Use this skill whenever the user writes, changes or reviews Go (.go files, go.mod), asks about goroutines, channels, context, data races, deadlocks, generics, errors, iterators, allocations, performance, profiling or benchmarks, or is choosing a Go library or project structure, even if they don't say "idiomatic", "performance" or "Go best practices".
---

# go-labs: Go, from the inside out

This skill distills the [go-labs](https://go-labs-site.vercel.app) course: Go
explained by its mechanics, where every compiler message, output and benchmark
was produced by actually running it. Use it to write Go that is **correct by
construction**, **idiomatic**, and **fast for reasons you can prove**.

The core belief: most Go bugs and most Go performance problems come from a
wrong mental model of a small number of mechanisms (what a slice header
shares, what an interface value contains, when a value escapes, who closes a
channel). Get the model right and the code follows.

## Workflow

### 1. Find the Go version first

Read the `go` line in `go.mod` (and `toolchain`, if present) before writing
code. It decides **semantics**, not just available APIs. For example, loop
variables are per-iteration only when the module says `go 1.22` or later.
Then use the newest idioms that version allows (see "Version-gated features"
below). Never use an API newer than the module's `go` line. If there's no
`go.mod`, assume the latest stable Go and say so.

### 2. Write the code with the core rules in mind

The rules below prevent the bugs that actually happen. When a task touches a
specific area, read the matching reference file before writing; they're
short and loaded only when needed:

| Task touches… | Read |
|---|---|
| slices, maps, strings, interfaces, closures, defer, memory, GC, scheduler | `references/runtime.md` |
| goroutines, channels, select, context, sync, worker pools, pipelines, races | `references/concurrency.md` |
| "make it faster", allocations, benchmarks, pprof, escape analysis, inlining | `references/performance.md` |
| errors, generics, iterators, testing, API and package design, modules | `references/idioms.md` |
| choosing or using a library: HTTP, gRPC, SQL, Redis, logging, CLI, config, tracing, linting | `references/packages.md` |
| explaining a confusing compiler error, panic or output | `references/gotchas.md` |

### 3. Verify, don't assume

Go's toolchain checks most of what matters. Run it rather than asserting
code is correct:

```bash
scripts/go-check.sh [dir]          # gofmt + go vet + go test -race (+ staticcheck/golangci-lint if installed)
scripts/go-perf.sh escape [pkg]    # what escapes to the heap, and why
scripts/go-perf.sh inline [pkg]    # inlining decisions and costs
scripts/go-perf.sh bce [pkg]       # bounds checks the compiler could not remove
```

If you claim something is faster, show a benchmark (`references/performance.md`).
If you explain compiler behavior, quote the compiler's own output. Report
honestly when you couldn't run something.

## Core rules

Each rule prevents a real, recurring bug. The *why* matters more than the
rule: apply the reasoning to cases the list doesn't cover.

**Slices and maps**
1. `append` may write into a shared backing array. A sub-slice with spare
   capacity aliases its parent: `b := a[:2]; b = append(b, 99)` overwrites
   `a[2]`. When a result must not alias, use a full slice expression
   `a[lo:hi:hi]` or `slices.Clone`.
2. Always use the result of `append` (`s = append(s, x)`); the header may
   point at a new array.
3. Preallocate when the size is known: `make([]T, 0, n)`, `make(map[K]V, n)`.
4. Map iteration order is randomized; sort keys for deterministic output
   (`slices.Sorted(maps.Keys(m))` in Go 1.23+; before that, collect the keys
   and `slices.Sort`). Writing to a nil map panics; reading is fine.
5. Maps are not safe for concurrent use. A concurrent write is a **fatal
   error** that `recover` cannot catch. Guard with a mutex or redesign.
6. Map values aren't addressable: `m[k].Field = v` doesn't compile. Store
   pointers, or read-modify-write.

**Interfaces and errors**
7. An interface holding a nil pointer is **not nil**. Return a literal `nil`
   for "no error", never a typed nil pointer variable.
8. Wrap with `fmt.Errorf("context: %w", err)` and check with `errors.Is` /
   `errors.As`. `%v` cuts the chain. Never compare wrapped errors with `==`.
9. Accept interfaces, return concrete types. Define small interfaces where
   they're *used*, not where they're implemented.
10. Don't swallow errors. `x, _ := f()` gives you a valid-looking zero value.

**Concurrency**
11. Every goroutine needs a clear way to stop (a `context`, a closed channel,
    or finite work), or it leaks. Blocked goroutines are never collected.
12. Only the sender closes a channel, exactly once. Sending on or closing a
    closed channel panics.
13. `context.Context` is the first parameter, never stored in structs, never
    `nil` (use `context.TODO()`). Call every `cancel` (`defer cancel()`).
14. Call `wg.Add` before `go`, or use `wg.Go(f)` (Go 1.25+). Mutexes aren't
    reentrant and must not be copied (pointer receivers on types with locks).
15. Run tests with `-race`. A data race is undefined behavior, not "just a
    wrong number".
16. Prefer `errgroup.WithContext` over hand-rolled WaitGroup plus error
    channels when goroutines can fail.

**Resources and APIs**
17. `defer` cleanup right after acquiring (`f, err := os.Open…; defer f.Close()`),
    but never inside a loop (defers run when the *function* returns).
18. HTTP clients need timeouts (`http.Client{Timeout: …}`), and response bodies
    must be closed. Servers need `ReadHeaderTimeout` and graceful `Shutdown`.
19. Write status and headers before the body; the first `Write` sends a 200.
20. Exported names need doc comments; zero values should be useful; avoid
    package-level mutable state.

**Performance**
21. Measure before optimizing. Benchmarks with `b.Loop()` (Go 1.24+) and
    `benchstat`, profiles with `pprof`. Most "optimizations" without a
    profile are noise.
22. The usual real wins: fewer allocations (preallocate, reuse buffers,
    `strings.Builder`, avoid boxing values into interfaces in hot paths),
    better algorithms, and less contention. Not micro-tweaks.

## Version-gated features

Verified against the Go 1.27 toolchain's own API files. Use a feature only if
the module's `go` line is at least that version.

| Go | Feature | Use it for |
|---|---|---|
| 1.18 | generics, `any`, fuzzing | type-safe containers and algorithms, `go test -fuzz` |
| 1.19 | `GOMEMLIMIT` / `debug.SetMemoryLimit` | memory ceilings in containers |
| 1.20 | `errors.Join`, multiple `%w` | combining errors |
| 1.21 | `min`, `max`, `clear`, `slices`, `maps`, `cmp`, `log/slog` | replace hand-written helpers; structured logging |
| 1.22 | per-iteration loop variables, `range` over int, `ServeMux` methods and wildcards (`"GET /items/{id}"`, `r.PathValue`) | removes the `i := i` idiom and most router dependencies |
| 1.23 | range-over-func iterators (`iter.Seq`), `maps.Keys`/`slices.Sorted`/`slices.Collect`, `unique` | custom iteration, sorted map keys, interning |
| 1.24 | Swiss-table maps, `testing.B.Loop`, `os.Root`, `weak`, `runtime.AddCleanup`, `strings.SplitSeq`, generic type aliases | faster maps, correct benchmarks, sandboxed file access |
| 1.25 | `sync.WaitGroup.Go`, `testing/synctest`, container-aware `GOMAXPROCS` | simpler fan-out, deterministic concurrency tests |
| 1.27 | `encoding/json/v2` (stable) | faster, stricter JSON with better options |

## Output style

- Show complete, compiling code with imports, gofmt-formatted.
- When you rely on a mechanism (aliasing, escape, typed nil), say so in one
  line, so the user learns the model and not just the fix.
- Prefer the standard library unless a package clearly earns its place;
  `references/packages.md` says when each one does.
- Flag version requirements ("needs Go 1.22+ for…").

## Going deeper

The lessons behind this skill, with runnable code and "Break it" challenges:
https://go-labs-site.vercel.app. Official references worth citing:
[Effective Go](https://go.dev/doc/effective_go),
[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments),
[The Go Memory Model](https://go.dev/ref/mem),
[Diagnostics](https://go.dev/doc/diagnostics),
[GC guide](https://go.dev/doc/gc-guide), and the release notes for the
module's Go version.
