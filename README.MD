# go-labs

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

## The roadmap

### 01 — Basics

The foundation: syntax, types, and the semantics that make Go's design
decisions click. This stage covers hello-world through packages, and is
where the value-vs-reference distinction (arrays/structs copy, slices/maps
share) gets hammered on repeatedly because it underlies almost every bug a
newcomer to Go hits later.

Topics: hello world · variables & types · control flow · loops · functions
& multiple returns · arrays & slices (headers, capacity growth, aliasing) ·
maps (including the internal bucket-hashing mechanics) · structs & embedding
· pointers · packages, modules, imports, and `init()` ordering.

### 02 — Intermediate language features

Where Go stops looking like "C with garbage collection" and starts looking
like Go. Interfaces and how they're satisfied implicitly, error handling as
values rather than exceptions, `defer`/`panic`/`recover`, methods and
receivers (value vs. pointer receivers and why it matters), generics, and
closures.

### 03 — Concurrency

Go's headline feature, treated as its own stage rather than a footnote:
goroutines, channels (buffered/unbuffered, directional types, `select`),
the `sync` package (`Mutex`, `WaitGroup`, `Once`), the `context` package for
cancellation and deadlines, and the common concurrency bugs (races, leaks,
deadlocks) produced and diagnosed on purpose with the race detector.

### 04 — Standard library & tooling

A tour of the parts of `stdlib` you reach for constantly in real programs —
`io`, `os`, `time`, `encoding/json`, `net/http` at a basic level, `flag` —
alongside the tooling that goes with them: `go vet`, `gofmt`, modules and
versioning, and `go doc`.

### 05 — Testing

Go's built-in testing philosophy: table-driven tests, `testing.T` and
`testing.B` (benchmarks), subtests, fuzzing, and enough of the mocking/test
double story to know when *not* to reach for a framework.

### 06 — Small projects

Where the earlier stages stop being isolated lessons and get combined into
something with moving parts — a CLI tool, a small HTTP service, a
concurrent worker pool — sized to force integration of concurrency, error
handling, and testing in one place rather than one concept at a time.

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
