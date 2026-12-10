<p align="center">
  <a href="https://go-labs-site.vercel.app">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="./.github/assets/banner-dark.svg">
      <img src="./.github/assets/banner-light.svg" alt="go-labs — Read how Go works. Then run it." width="100%">
    </picture>
  </a>
</p>

<p align="center">
  <a href="https://go-labs-site.vercel.app"><img src="https://img.shields.io/badge/read_it_online-go--labs--site.vercel.app-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Read it online"></a>
  <img src="https://img.shields.io/badge/lessons-30-5DC9E2?style=for-the-badge" alt="30 lessons">
  <img src="https://img.shields.io/badge/flashcards-191-CE3262?style=for-the-badge" alt="191 flashcards">
  <img src="https://img.shields.io/badge/go-1.24%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.24+">
</p>

<p align="center">
  <b><a href="https://go-labs-site.vercel.app">Open the course</a></b> ·
  <a href="#the-roadmap">Roadmap</a> ·
  <a href="#how-this-repo-is-organized">Run it locally</a> ·
  <a href="https://github.com/hikiuzrx/GoLabs-website">Website source</a>
</p>

---

**go-labs** is a hands-on course in how Go actually works — from first
principles up through the standard library, concurrency, tooling, and the
runtime. It's a lab, not a tutorial: every topic is its own runnable Go
program with inline commentary, paired with a `theory.md` that explains the
*mechanics* underneath — value vs. reference semantics, how a slice header
works, why maps panic on concurrent writes, how the scheduler steals work.

> [!TIP]
> **Read it on the web: [go-labs-site.vercel.app](https://go-labs-site.vercel.app)** — each lesson's theory
> sits beside its code, which you can **edit and run in the page** (no Go install
> needed). Flashcards with spaced repetition and a GitHub-style activity streak
> help it stick; sign in with GitHub to keep your progress across devices.

Each lesson is meant to be read top to bottom like a story, then run, then
poked at and broken on purpose.

## How this repo is organized

Numbered top-level folders represent stages of the roadmap, in the order
they're meant to be worked through. Within a stage, numbered subfolders are
individual lessons — each one a self-contained `package main` with a
`main.go` you can run directly:

```
NN-stage-name/
└── NN-lesson-name/
    ├── main.go              # the lesson itself — runnable, heavily commented
    ├── theory.md            # the deep-dive: what's happening underneath
    └── cards.md             # flashcards — each "## " heading is a question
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

| Stage | Progress |
|---|---|
| **01 — Basics** | ✅ 11 / 11 lessons |
| **02 — Intermediate** | ✅ 14 / 14 lessons (13 runnable, `modules-and-dependency-management` is theory-only) |
| **03 — Advanced** | 🟡 5 / 11 lessons — `context-package`, `sync-primitives`, `concurrency-patterns`, `reflection`, `cgo` |
| **04 — Projects** | ⏳ scaffolded — the roadmap below is the table of contents |

Every finished lesson has a `theory.md` deep-dive and a `cards.md` deck — 191
flashcards in total — and is published on [the website](https://go-labs-site.vercel.app).

## The roadmap

Four stages, each stacked with topics: **Basics** (syntax and mechanics),
**Intermediate** (the language features and stdlib you need to build
anything real), **Advanced** (concurrency and the deepest under-the-hood
write-ups in the repo), and **Projects** (capstones that force it all
together).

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

### 02 — Intermediate ✅ done

Where Go stops looking like "C with garbage collection" and starts looking
like Go, plus the standard-library and testing ground you need under you
before anything concurrent makes sense. Fourteen topics, 13 runnable:

| # | Lesson | What it covers | Deep-dive |
|---|---|---|---|
| 01 | [interfaces](./02-intermediate/01-interfaces) ✅ | Implicit satisfaction — no `implements` keyword, just matching method sets — and the two-word `(type descriptor, data pointer)` runtime representation. | |
| 02 | [error-handling](./02-intermediate/02-error-handling) ✅ | Errors are ordinary values implementing `Error() string`, not exceptions — checked with `if err != nil`, not `try/catch`. | [`theory.md`](./02-intermediate/02-error-handling/theory.md) |
| 03 | [goroutines](./02-intermediate/03-goroutines) ✅ | Launching goroutines with `go f()`, and how the Go runtime schedules them without OS-thread-per-goroutine cost. | [`theory.md`](./02-intermediate/03-goroutines/theory.md) |
| 04 | [channels](./02-intermediate/04-channels) ✅ | Unbuffered channels as a synchronous rendezvous and buffered channels as a bounded queue — Go's mechanism for goroutines to talk instead of sharing memory. | [`theory.md`](./02-intermediate/04-channels/theory.md) |
| 05 | [select-statement](./02-intermediate/05-select-statement) ✅ | Waiting on multiple channel operations at once; the `default` case for non-blocking attempts. | |
| 06 | [defer-panic-recover](./02-intermediate/06-defer-panic-recover) ✅ | `defer` stacks LIFO with arguments evaluated at defer-time; `panic` unwinds through deferred calls; `recover` only works called directly inside a deferred function. | [`theory.md`](./02-intermediate/06-defer-panic-recover/theory.md) |
| 07 | [closures](./02-intermediate/07-closures) ✅ | Functions capturing variables from their enclosing scope by reference, not by value. | [`theory.md`](./02-intermediate/07-closures/theory.md) |
| 08 | [generics](./02-intermediate/08-generics) ✅ | Type parameters and constraints (`[T any]`, `[T constraints.Ordered]`), writing one generic container/algorithm instead of N copies. | [`theory.md`](./02-intermediate/08-generics/theory.md) |
| 09 | [testing](./02-intermediate/09-testing) ✅ | `func TestXxx(t *testing.T)`, table-driven tests, and a `calculator` sub-package written specifically to be tested. | [`theory.md`](./02-intermediate/09-testing/theory.md) |
| 10 | [file-io](./02-intermediate/10-file-io) ✅ | `io.Reader`/`io.Writer` as the two interfaces nearly everything else in `stdlib` composes around; reading/writing files with `os`. | [`theory.md`](./02-intermediate/10-file-io/theory.md) |
| 11 | [json-and-encoding](./02-intermediate/11-json-and-encoding) ✅ | Marshaling/unmarshaling structs to/from JSON, struct tags, streaming with `json.Encoder`/`Decoder` over the same Reader/Writer model. | [`theory.md`](./02-intermediate/11-json-and-encoding/theory.md) |
| 12 | [modules-and-dependency-management](./02-intermediate/12-modules-and-dependency-management) 📖 | From `GOPATH` to modules, `go.mod`/`go.sum`, and how versions get resolved. Theory-only — no runnable demo. | [`theory.md`](./02-intermediate/12-modules-and-dependency-management/theory.md) |
| 13 | [go-toolchain](./02-intermediate/13-go-toolchain) ✅ | `go build`/`run`/`install`, cross-compiling with `GOOS`/`GOARCH`, `go vet`, and the rest of the single `go` binary's subcommands. | [`theory.md`](./02-intermediate/13-go-toolchain/theory.md) |
| 14 | [net-http-basics](./02-intermediate/14-net-http-basics) ✅ | A minimal HTTP server and client using `net`/`net/http` — handlers, `ServeMux` routing, middleware as function wrapping, and a client that always sets a timeout and closes `resp.Body`. | [`theory.md`](./02-intermediate/14-net-http-basics/theory.md) — `http.Handler` as a one-method interface, and how middleware is just `func(Handler) Handler` composition, no framework required |

### 03 — Advanced 🟡 underway

Deeper concurrency primitives, reflection, and the lowest-level "how the
runtime actually does this" topics — the deepest under-the-hood write-ups in
the repo live here. Five of eleven topics built so far:

| # | Lesson | What it covers | Deep-dive |
|---|---|---|---|
| 01 | [context-package](./03-advanced/01-context-package) ✅ | `context.Context` for cancellation, deadlines, and request-scoped values across API boundaries — and how closing one channel cancels an entire parent/child tree. | [`theory.md`](./03-advanced/01-context-package/theory.md) |
| 02 | [sync-primitives](./03-advanced/02-sync-primitives) ✅ | `sync.Mutex`/`RWMutex` for shared-state protection, `sync.WaitGroup` for fan-out/fan-in, `sync.Once` for one-time init. | [`theory.md`](./03-advanced/02-sync-primitives/theory.md) |
| 03 | [concurrency-patterns](./03-advanced/03-concurrency-patterns) ✅ | Worker pools, fan-in/fan-out, pipelines, and a semaphore-bounded pipeline stage. | [`theory.md`](./03-advanced/03-concurrency-patterns/theory.md) |
| 04 | [reflection](./03-advanced/04-reflection) ✅ | `reflect.Type`/`reflect.Value`, settability, and what `encoding/json`-style libraries pay for inspecting structs at runtime — built around Rob Pike's ["Laws of Reflection"](https://go.dev/blog/laws-of-reflection). | [`theory.md`](./03-advanced/04-reflection/theory.md) |
| 05 | [cgo](./03-advanced/05-cgo) ✅ | Calling C from Go and Go from C: the toolchain, how bindings are generated, callbacks with `cgo.Handle`, and keeping cgo contained in big projects. | [`theory.md`](./03-advanced/05-cgo/theory.md) |
| 06 | [profiling-and-benchmarks](./03-advanced/06-profiling-and-benchmarks) | `func BenchmarkXxx(b *testing.B)`, `pprof`, reading `ns/op`/`allocs/op`, and avoiding compiler-optimized-away benchmarks. |
| 07 | [build-tags](./03-advanced/07-build-tags) | `//go:build` constraints for platform- or environment-specific files. |
| 08 | [embedding](./03-advanced/08-embedding) | Struct and interface embedding as Go's alternative to inheritance — promoted fields/methods and the ambiguity rules. |
| 09 | [custom-http-server](./03-advanced/09-custom-http-server) | Building routing, middleware, and graceful shutdown on top of `net/http` without a framework. |
| 10 | [go-memory-model](./03-advanced/10-go-memory-model) | The happens-before guarantees Go actually promises across goroutines, and why `-race` catches violations of them. |
| 11 | [escape-analysis-and-gc](./03-advanced/11-escape-analysis-and-gc) | Why a value ends up on the heap vs. the stack, and how the garbage collector reclaims what escapes. |

### 04 — Projects *(scaffolded, not yet built)*

Capstones that force everything above into one codebase. Four projects:

| # | Project | What it'll cover |
|---|---|---|
| 01 | [cli-tool](./04-projects/01-cli-tool) | `flag` parsing, file-backed persistence (`encoding/json` + `os`), table-driven tests over the whole command surface. |
| 02 | [rest-api](./04-projects/02-rest-api) | `net/http` routing, request-scoped `context`, structured error responses, integration tests against a real listener. |
| 03 | [concurrent-web-scraper](./04-projects/03-concurrent-web-scraper) | Goroutines + buffered channels as a bounded job queue, `context` for graceful shutdown, `-race`-clean under load. |
| 04 | [generic-data-structures](./04-projects/04-generic-data-structures) | Type-parameterized containers (stack, queue, tree) built on the generics chapter, with table-driven tests over every instantiation. |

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

## Credits

The go-labs gopher is adapted from the Go gopher, designed by
[Renée French](https://go.dev/blog/gopher) and licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

<p align="center">
  <a href="https://go-labs-site.vercel.app"><b>Are you ready to become a gopher?</b> → go-labs-site.vercel.app</a>
</p>
