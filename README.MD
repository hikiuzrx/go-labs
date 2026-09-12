

## go-labs

A hands-on, self-directed roadmap for learning Go — from first principles up
through the standard library, concurrency, tooling, and into real backend
work. This is not a tutorial you read; it's a lab you run. Every topic lives
in its own runnable Go program with inline commentary written at the moment
of learning it, plus deeper `NOTES.md` write-ups for the topics that reward a
longer explanation (how maps work under the hood, how packages resolve
imports, etc.).

The guiding idea: understand the *mechanics* of the language — value vs.
reference semantics, how a slice's header works, why maps panic on
concurrent writes, how `init()` ordering is resolved — not just the syntax
needed to make something compile. Each lesson is meant to be read top to
bottom like a story, then run, then poked at and broken on purpose.

## How this repo is organized

Numbered top-level folders represent stages of the roadmap, in the order
they're meant to be worked through. Within a stage, numbered subfolders are
individual lessons — each one a self-contained `package main` with a
`main.go` you can run directly:

```
NN-stage-name/
└── NN-lesson-name/
    ├── main.go        # the lesson itself — runnable, heavily commented
    └── NOTES.md        # optional deep-dive for topics that need one
```

Every lesson is designed to be run, not just read:

```bash
cd 01-basics/06-arrays-and-slices
go run main.go
```

Lessons that outgrow a single file get their own `go.mod` and split into
sub-packages (see `10-packages-and-imports/` for an example of a lesson that
is itself a small multi-package module, used to demonstrate imports,
visibility, and `init()` ordering).

## Status

**01 — Basics** is complete: 11 lessons, hello-world through methods.
**02 — Intermediate** is in progress — interfaces through net/http basics
have code; the remaining stdlib/testing topics are still planned.
**03 — Advanced** is fully planned below — lesson-by-lesson, including which
under-the-hood deep-dive doc each one will get — but not yet built. The
roadmap section is the actual table of contents for the finished repo, three
tiers deep, not just a status report on what exists today.

## The roadmap

Three tiers, each stacked with topics: **Basics** (syntax and mechanics),
**Intermediate** (the language features and stdlib you need to build
anything real), **Advanced** (concurrency, deep testing, and the projects
that force it all together).

### 01 — Basics ✅ done

The foundation: syntax, types, and the semantics that make Go's design
decisions click. This stage covers hello-world through packages, and is
where the value-vs-reference distinction (arrays/structs copy, slices/maps
share) gets hammered on repeatedly because it underlies almost every bug a
newcomer to Go hits later.

| # | Lesson | Deep-dive |
|---|---|---|
| 01 | [hello-world](./01-basics/01-hello-world) | |
| 02 | [variables-and-types](./01-basics/02-variables-and-types) | |
| 03 | [control-flow](./01-basics/03-control-flow) | |
| 04 | [loops](./01-basics/04-loops) | |
| 05 | [functions](./01-basics/05-functions) — multiple returns | |
| 06 | [arrays-and-slices](./01-basics/06-arrays-and-slices) — headers, capacity growth, aliasing | |
| 07 | [maps](./01-basics/07-maps) | [HOW_MAPS_WORK.md](./01-basics/07-maps/HOW_MAPS_WORK.md) — bucket hashing, tophash, growth/evacuation internals |
| 08 | [structs](./01-basics/08-structs) — value semantics, embedding | [NOTES.md](./01-basics/08-structs/NOTES.md) |
| 09 | [pointers](./01-basics/09-pointers) | |
| 10 | [packages-and-imports](./01-basics/10-packages-and-imports) — its own module with `mathutils/`, `importstyles/shapes`, `importstyles/sidefx` sub-packages | [NOTES.md](./01-basics/10-packages-and-imports/NOTES.md) — import path resolution, export rules, `init()` ordering |
| 11 | [methods](./01-basics/11-methods) — value vs. pointer receivers, method sets, addressability, interface satisfaction | |

### 02 — Intermediate *(planned)*

Where Go stops looking like "C with garbage collection" and starts looking
like Go, plus the standard-library and testing ground you need under you
before anything concurrent makes sense. Sixteen topics:

| # | Lesson | What it covers | Deep-dive |
|---|---|---|---|
| 01 | `interfaces` | Implicit satisfaction — no `implements` keyword, just matching method sets. `interface{}` / `any` as the zero-method case. | `HOW_INTERFACES_WORK.md` — the `iface` (type word + data word + itab) vs `eface` representation, how an itab is built and cached the first time a `(concrete type, interface)` pair is used, and why that's a genuine dynamic-dispatch cost, not just syntax sugar |
| 02 | `error-handling` | Errors are ordinary values implementing `Error() string`, not exceptions — checked with `if err != nil`, not `try/catch`. | `NOTES.md` — wrapping with `fmt.Errorf("...: %w", err)`, unwrapping chains with `errors.Unwrap`, matching with `errors.Is`/`errors.As`, and `sentinel vs. typed error` design tradeoffs |
| 03 | `defer-panic-recover` | `defer` stacks LIFO with arguments evaluated at defer-time, not call-time; `panic` unwinds running deferred calls on the way out; `recover` only works called directly inside a deferred function. | `NOTES.md` — worked trace of a panic unwinding through three stacked defers, and why `recover()` inside a goroutine can't save a *different* goroutine |
| 04 | `methods-and-receivers` | Value vs. pointer receivers, and the resulting difference between a type's method set and its pointer's method set. | `NOTES.md` — why a value of type `T` fails to satisfy an interface that only `*T` implements, and how that interacts with storing values in interfaces/slices |
| 05 | `generics` | Type parameters and constraints (`[T any]`, `[T constraints.Ordered]`), writing one generic container/algorithm instead of N copies. | `HOW_GENERICS_ARE_COMPILED.md` — GC-shape stenciling: Go's middle ground between C++'s per-type monomorphization and Java's boxed-erasure generics |
| 06 | `closures` | Functions capturing variables from their enclosing scope by reference, not by value. | `NOTES.md` — the classic loop-variable capture bug, and how Go 1.22 changed `for` to give each iteration its own variable |
| 07 | `io-readers-and-writers` | `io.Reader`/`io.Writer` as the two interfaces nearly everything else in `stdlib` composes around. | `NOTES.md` — how `io.Copy`, `bufio.Scanner`, and `strings.Reader` all interoperate purely through those two interfaces, no shared base type needed |
| 08 | `os-and-files` | Reading/writing files, `os.Args`, environment variables, exit codes. | |
| 09 | `time` | `time.Time`, `time.Duration`, timers vs. tickers, and why comparing times with `==` is usually wrong (`Equal` instead). | |
| 10 | `encoding-json` | Marshaling/unmarshaling structs to/from JSON, struct tags, handling unknown/optional fields. | `HOW_JSON_MARSHALING_WORKS.md` — `encoding/json`'s use of reflection to walk struct fields at runtime, and what that costs vs. codegen-based alternatives (`sqlc`-style) |
| 11 | [net-http-basics](./02-intermediate/14-net-http-basics) ✅ | A minimal HTTP server and client using `net`/`net/http` — handlers, `ServeMux` routing, middleware as function wrapping, and a client that always sets a timeout and closes `resp.Body`. | [`theory.md`](./02-intermediate/14-net-http-basics/theory.md) — `http.Handler` as a one-method interface, and how middleware is just `func(Handler) Handler` composition, no framework required |
| 12 | `flag` | Parsing command-line flags with the standard `flag` package before reaching for Cobra. | |
| 13 | `tooling` | `go vet` (static analysis), `gofmt` (AST-based formatting, not regex), `go doc`, and how modules/`go.sum` pin dependency versions. | `NOTES.md` — Minimal Version Selection (MVS), Go's deliberately simpler alternative to SAT-solver-based dependency resolution |
| 14 | `basic-tests` | `func TestXxx(t *testing.T)`, `t.Error` vs `t.Fatal`, and how `go test` discovers tests by name + signature convention alone. | |
| 15 | `table-driven-tests` | The idiomatic Go pattern: a slice of input/expected-output structs looped over with `t.Run` per case. | |
| 16 | `subtests-and-helpers` | `t.Run` for named subtests (and selective `-run` filtering), `t.Helper()` for cleaner failure line numbers. | |

### 03 — Advanced *(planned)*

Concurrency, the deepest under-the-hood write-ups in the repo (because
"just add `go`" hides a scheduler and a wait-queue-based channel
implementation), the testing techniques that go beyond tables, and the
capstone projects that force everything above into one codebase. Thirteen
topics:

| # | Lesson | What it covers | Deep-dive |
|---|---|---|---|
| 01 | `goroutines` | Launching goroutines with `go f()`, and why they're cheap (2KB growable stacks) compared to OS threads. | `HOW_GOROUTINES_ARE_SCHEDULED.md` — the GMP model (Goroutines / Machine threads / Processors), cooperative + preemptive scheduling points, and work-stealing between Ps |
| 02 | `channels-unbuffered` | Unbuffered channels as a synchronous rendezvous — send blocks until a receiver is ready, and vice versa. | `HOW_CHANNELS_WORK.md` — the `hchan` struct, `sendq`/`recvq` wait queues, and how an unbuffered send hands its value directly to a parked receiver's stack |
| 03 | `channels-buffered-and-directional` | Buffered channels (`make(chan T, n)`) as a bounded queue, and directional channel types (`chan<-`, `<-chan`) as a compile-time contract. | *(same doc as above, buffered-case section)* |
| 04 | `select` | Waiting on multiple channel operations at once; the `default` case for non-blocking attempts. | `NOTES.md` — pseudo-random case selection among simultaneously-ready cases, and why that's a deliberate anti-starvation choice |
| 05 | `sync-primitives` | `sync.Mutex`/`RWMutex` for shared-state protection, `sync.WaitGroup` for fan-out/fan-in, `sync.Once` for one-time init. | `NOTES.md` — why a channel-based solution isn't always simpler than a mutex ("share memory by communicating" has limits) |
| 06 | `context` | `context.Context` for cancellation, deadlines, and request-scoped values across API boundaries. | `HOW_CONTEXT_CANCELLATION_PROPAGATES.md` — the parent/child context tree, and how closing one channel cancels an entire subtree |
| 07 | `concurrency-bugs` | Deliberately reproducing a data race, a goroutine leak, and a deadlock — then fixing each. | `NOTES.md` — reading `go run -race` output line by line, plus a leak-detection recipe using `runtime.NumGoroutine()` |
| 08 | `benchmarks` | `func BenchmarkXxx(b *testing.B)`, reading `ns/op`/`allocs/op` output, avoiding compiler-optimized-away benchmarks. | `NOTES.md` — why `b.N` is chosen adaptively by the benchmark runner rather than fixed by the test author |
| 09 | `fuzzing` | `func FuzzXxx(f *testing.F)`, seed corpus vs. generated corpus, and what fuzzing catches that table tests don't. | |
| 10 | `mocks-and-test-doubles` | Defining small interfaces at the point of use so a real implementation can be swapped for a fake/mock in tests — and when a generated mock (`mockery`/`gomock`) is worth the codegen step vs. a hand-written fake. | |
| 11 | `cli-task-tracker` (project) | `flag` parsing, file-backed persistence (`encoding/json` + `os`), table-driven tests over the whole command surface. | |
| 12 | `http-rest-service` (project) | `net/http` routing, request-scoped `context`, structured error responses, integration tests against a real listener. | |
| 13 | `concurrent-worker-pool` (project) | Goroutines + buffered channels as a bounded job queue, `context` for graceful shutdown, `-race`-clean under load. | |

## Beyond this roadmap

[`nextsteps.md`](./nextsteps.md) is the continuation past this repo: web
frameworks, database drivers, gRPC/GraphQL, observability, cloud-native
tooling, and the canonical books and resources worth reading alongside or
after working through the stages above. Treat it as the reading list for
"what to specialize in once the fundamentals stop being the bottleneck."

## Requirements

- Go 1.24+ (see individual `go.mod` files for the exact version a lesson
  was written against)
- No external dependencies for the language-fundamentals stages — the point
  is to build intuition against the standard library first
