# The Go toolchain: one binary, many subcommands

Everything from compiling to formatting to dependency resolution goes
through a single `go` binary dispatching subcommands (`go build`, `go vet`,
`go doc`, ...) — there's no separate make-equivalent, no external linter
required to get real value, and no separate formatter binary to install.
This is deliberate: Go ships its own compiler, linker, assembler, formatter,
and a handful of static analyzers *in the same distribution* as the
language, so "how do I build/format/vet this" has one answer on every
machine, not a project-specific config file's worth of tool choices.

Chapter 12 already covered `go.mod`/`go.sum`, Minimal Version Selection, and
the module-fetching commands (`go mod tidy`, `go get`, ...) in depth — this
chapter doesn't repeat that. It covers the rest of the toolchain: the
build/run/install commands, the build cache underneath them, cross-
compilation, static analysis, formatting, documentation extraction, code
generation, and the introspection commands (`go env`, `go list`) that other
tools are built on top of.

This is the theory companion to [`main.go`](./main.go) and
[`gen/main.go`](./gen/main.go), which have a runnable example for most
sections below.

```bash
go run .              # run the demo program
go generate ./...     # regenerate version_generated.go, see section 6
go vet ./...          # static analysis
gofmt -l .            # list unformatted files (prints nothing here)
go doc .              # package docs extracted from source comments
```

---

## 1. `go build`, `go run`, `go install` — three ways to reach the same compiler

All three drive the exact same compile pipeline; they differ only in what
happens to the result:

| Command | Compiles to | Then | Leaves behind |
|---|---|---|---|
| `go build` | build cache, then copied out | nothing (just exits) | a binary in the current dir (implicit name = module/dir name), *only* for a single main package with no `-o`; discarded for `./...` with multiple mains unless `-o` is given |
| `go run .` | a temp directory | executes it immediately | nothing — the temp binary is deleted after the process exits |
| `go install .` | build cache, then copied out | nothing | a binary in `$GOBIN` (or `$(go env GOPATH)/bin` if `$GOBIN` is unset) — the one command meant to leave a binary somewhere on `$PATH` |

`go run` is for "I want the side effects of running this once" — it's not a
lighter-weight compiler, it's the same build with the output routed to a
throwaway location. There is no meaningful "interpreted mode" in Go; even
`go run` fully compiles first.

## 2. The build cache: content-addressed, not timestamp-based

Every compile/link step's inputs (source bytes, imported packages' already-
computed outputs, compiler flags, `GOOS`/`GOARCH`, cgo settings, ...) are
hashed together into one action ID; the result is stored in `$GOCACHE`
(`go env GOCACHE`) keyed by that hash. The next build recomputes the same
hash from the same inputs and, on a match, skips recompiling entirely and
reuses the cached object — this is why incremental Go builds are fast even
in large module graphs, and why touching a file's mtime without changing
its bytes triggers no rebuild (unlike make-style mtime-based systems, where
a `touch` alone forces a rebuild).

Because the cache is content-addressed, it's also safe to share across
projects and even across machines with identical toolchain versions — two
unrelated modules that happen to compile the exact same package at the
exact same flags reuse one cache entry. `go clean -cache` empties it
entirely (next build repopulates from scratch); `go build -a` forces a
full rebuild while leaving the cache itself in place.

## 3. Cross-compilation: `GOOS`/`GOARCH`, no separate toolchain download

Every Go installation ships the compiler and linker for *every* supported
target platform, not just the host's — cross-compiling is just setting two
environment variables for a single invocation, no cross toolchain to
install first:

```bash
GOOS=linux GOARCH=arm64 go build -o demo-linux-arm64 .
GOOS=windows GOARCH=amd64 go build -o demo.exe .
```

`go tool dist list` prints every supported `GOOS/GOARCH` pair the installed
toolchain can target. This works cleanly as long as the package tree is
pure Go. The moment `cgo` is involved (directly, or transitively through a
dependency that calls into C), cross-compiling additionally needs a C cross
compiler for the target platform — by default `CGO_ENABLED=0` when
`GOOS`/`GOARCH` don't match the host, which silently switches off cgo
rather than failing, so a package relying on cgo will fail to build (or
build with a pure-Go fallback, if the package provides one) rather than
quietly cross-compiling the C parts.

## 4. `go vet`: static analysis for things that compile but are still wrong

`go vet` runs a fixed set of analyzers that catch constructs the compiler
accepts as valid Go but that are almost certainly bugs — a different job
from `gofmt` (which only reformats, never flags logic) and from third-party
linters like `golangci-lint` (not part of the standard distribution, run a
much larger and configurable analyzer set). A few of the checks bundled
into `go vet`:

- **Printf-family format mismatches** — `fmt.Printf("%d", "oops")` (a
  `%d` verb fed a string) compiles fine (it's just a variadic `...any`
  call) but is caught by vet's `printf` analyzer.
- **Struct tag mistakes** — a malformed `json:"..."` tag, or a tag on an
  unexported field where it can never be read by `encoding/json`.
- **Copying a value containing a `sync.Mutex`** — copying a locked mutex
  by value produces two independently-tracked locks sharing no state,
  silently breaking the mutual exclusion the code assumed it had.
- **Unreachable code** — a `return`, `panic`, or infinite loop followed by
  code that can never execute.
- **Loop variable capture in closures/goroutines** — historically a common
  bug (pre Go 1.22, `for _, v := range xs { go func(){ use(v) }() }` closed
  over one shared `v`); the analyzer flags the pattern that used to be
  dangerous even though Go 1.22 changed loop-variable semantics to make it
  safe by default now.

`go build` and `go test` both run a *small subset* of vet's checks
automatically before compiling; the full check set only runs on an explicit
`go vet ./...`. It is not a substitute for tests — it flags
*syntactically-valid-but-almost-certainly-wrong* patterns, not logic
errors specific to your program's intent.

## 5. `gofmt`: an AST-based formatter, not a set of style rules

`gofmt` parses source into an abstract syntax tree and re-prints it in one
canonical form — it never operates on lines or regexes the way many other
languages' formatters do. Two direct consequences:

- **It's idempotent by construction.** Running it twice never changes
  anything the second time, because there's exactly one canonical printing
  for any given AST — there's no "mostly formatted" intermediate state.
- **It's not configurable.** No line-length flag, no brace-style option,
  no tabs-vs-spaces choice (tabs, always, for indentation) — the explicit
  design position is that a single canonical form for all Go code is more
  valuable than any project being able to pick its own house style. This
  is also why Go code from unrelated projects looks uniform at a glance.

`gofmt -l <path>` lists files that differ from canonical formatting without
changing them (useful in CI); `gofmt -w <path>` rewrites them in place;
`gofmt -d <path>` prints a diff without writing. `go fmt ./...` is a thin
wrapper that runs `gofmt -l -w` over every package in the given pattern.
`goimports` (a separate, commonly-installed tool, not part of the base
distribution) is a superset of `gofmt` that additionally inserts/removes
import lines to match what the file actually uses.

## 6. `go generate`: a naming convention, not a build step

A line of the exact form `//go:generate <command>` (no space after `//`)
anywhere in a source file registers a command. Running `go generate ./...`
scans for these comments and executes each command verbatim, with its
working directory set to the directory containing that file — nothing
more. Critically:

- **It never runs automatically.** Not during `go build`, not during
  `go run`, not during `go test`. It only runs when a human (or CI step)
  explicitly types `go generate`.
- **The command can be anything** — another Go program run via `go run`,
  `stringer` (generates `String()` methods for enum-like constants),
  `protoc` (Protocol Buffers codegen), or an arbitrary shell command. The
  `go` tool doesn't know or care what the command produces; it only finds
  and runs it.

This repo's demo: [`main.go`](./main.go) has
`//go:generate go run ./gen` at the top, and [`gen/main.go`](./gen/main.go)
is a small standalone program that writes `version_generated.go` — a file
with two constants (the Go version and timestamp used to generate it) that
`main.go` prints at startup. Run `go generate ./...`, then `go run .` again,
and the printed timestamp changes — proof it's a real file being rewritten
on disk, not something computed at run time. Generated files are ordinary
source (this one is committed here so the chapter runs out of the box);
convention is to start them with a `// Code generated ... DO NOT EDIT.`
comment, which some tools (and IDEs) specifically recognize to suppress
lint warnings and hide the file from "you wrote this, go fix it" tooling.

## 7. `go doc`: documentation extracted straight from source comments

There's no separate documentation file, doc-comment database, or build
step — `go doc` parses the package's AST and prints the comment
immediately preceding each declaration, verbatim. The convention (not
enforced by the compiler, only by `go vet`'s `stdmethods`/`lostcancel`-
adjacent doc checks and by `golint`-style tools) is that the comment starts
with the identifier's own name — see `Greet` in `main.go`, where the doc
comment begins "Greet returns...". `go doc .` prints the current package's
overview and every exported declaration's one-line signature; `go doc
.Greet` (or `go doc <import-path>.Identifier`) prints one identifier's full
comment. This is also exactly what powers `pkg.go.dev` for public modules —
that site is a rendering of the same comments `go doc` reads locally, with
no separate authoring step.

## 8. `go env`: reading and persisting toolchain configuration

The `go` command's own behavior is controlled by environment variables —
`GOOS`, `GOARCH`, `GOPROXY`, `GOFLAGS`, `GOCACHE`, `GOMODCACHE`, and dozens
more — resolved in order: an actual OS environment variable, if set;
otherwise a value previously persisted with `go env -w KEY=value` into a
per-user config file (`go env GOENV` prints its path); otherwise a
compiled-in default. `go env` with no arguments prints the fully resolved
set; `go env GOOS GOARCH` prints just those; `go env -json` emits the same
data as JSON for scripts to parse instead of scraping `KEY="value"` lines.
[`main.go`](./main.go)'s `printGoEnv` shells out to exactly this command
(via `os/exec`) rather than re-implementing the resolution order — the
supported way to read this configuration from outside the `go` tool itself
is to ask the tool, not to re-derive its precedence rules.

## 9. `go list`: packages and modules as structured data

`go list ./...` prints the import path of every package in the current
module; `go list -m all` (module-aware) prints the full resolved module
graph after MVS; `go list -f '{{.Deps}}' .` runs a Go template against the
`Package` struct for the given package, here printing its full transitive
import list. `go list -json ./...` emits the same information other tools
consume — this is the mechanism editors, `gopls`, and build tools like
`bazel`-Go integrations use to discover package structure, rather than
each one independently parsing `go.mod` and walking the filesystem itself.

## 10. `go.work`: workspace mode for developing across multiple modules

When actively changing two or more modules together locally (an app module
and a library module it depends on, say), chapter 12's `replace ../local-path`
directive works but requires editing (and remembering to revert) `go.mod`.
`go work init ./app ./lib` instead creates a `go.work` file listing both
directories; every `go` command run from anywhere inside either module then
resolves imports between them from the local checkouts first, with **no
edits to either module's `go.mod`/`go.sum` at all**. `go.work` is meant to
stay *out* of version control (it's local-developer-machine setup, not a
build requirement) — unlike a committed `replace` directive, an
uncommitted `go.work` can't break anyone else's build, since it simply
won't exist on their machine.

## 11. `go tool`: the auxiliary programs bundled with the distribution

Beyond the subcommands above, `go tool <name>` runs a handful of separately
bundled utilities that don't need their own top-level verb: `go tool cover
-html=cover.out` (opens an HTML coverage report — see chapter 9), `go tool
pprof <profile>` (interactively explore a CPU/memory profile — see chapter
`06-profiling-and-benchmarks`), `go tool objdump` (disassemble a compiled
binary), `go tool dist list` (supported cross-compile targets, section 3
above). `go tool` with no arguments lists everything currently installed.

## Common mistakes

- **Expecting `go generate` to run on `go build`/`go test`.** It never
  does — it's an explicit, separate step; a generated file left stale after
  editing its source of truth won't be caught by the build, only by
  re-running `go generate` yourself (or a CI step that does and then checks
  `git diff` is empty).
- **Assuming `go vet` is a linter that catches style issues or logic bugs.**
  It only catches a fixed set of "compiles but is essentially always wrong"
  patterns (section 4) — it is not a substitute for tests, and it is a much
  smaller check set than a third-party linter like `golangci-lint`.
- **Looking for a `gofmt` config flag.** There isn't one, deliberately —
  see section 5. If a team wants import grouping/sorting beyond raw
  formatting, that's `goimports`, a different (and separately installed)
  tool, not a `gofmt` flag.
- **Cross-compiling a cgo-dependent package and expecting it to "just
  work."** `CGO_ENABLED` silently drops to `0` on a cross build by default
  (section 3), which either fails the build or silently switches to a
  pure-Go fallback if the package has one — worth explicitly checking
  `CGO_ENABLED` when a cross build behaves unexpectedly.
- **Committing `go.work`.** It's meant to stay local (section 10); a
  committed one can point teammates' builds at local paths that don't
  exist on their machines, the same failure mode as a committed `replace`
  directive in chapter 12.
- **Confusing `go build`'s build-cache skip with "nothing changed, so
  it's safe to skip testing."** The cache reuses *compiled output* for
  identical inputs — it says nothing about whether the program's behavior
  is correct, only that recompiling it would produce byte-identical
  results to what's already cached.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Delete the generated file

Remove `version_generated.go` and `go run .`.

<details>
<summary>What happens</summary>

`undefined: generatedWithGoVersion` and `undefined: generatedAt`.
`go build` never runs `go generate` for you. Restore it with
`go generate ./...` and you'll see the timestamp change. Generated files are
committed precisely so that a plain `go build` works.

</details>

### 2. Let `vet` catch what the compiler can't

Add `fmt.Printf("%d\n", "x")` to `main`.

<details>
<summary>What happens</summary>

It compiles and prints `%!d(string=x)`. But `go vet` reports
`fmt.Printf format %d has arg "x" of wrong type string`. The compiler checks
types; `vet` checks *likely mistakes*. `go test` runs a subset of `vet`
automatically.

</details>

### 3. Build for another OS

`GOOS=windows GOARCH=amd64 go build -o demo.exe .` then `file demo.exe`.

<details>
<summary>What happens</summary>

You get a `PE32+ executable … for MS Windows`, built on your machine with no
extra toolchain. That works as long as cgo is off. Add `import "C"` anywhere and
cross-compiling suddenly needs a C cross-compiler (see
`03-advanced/05-cgo`).

</details>
