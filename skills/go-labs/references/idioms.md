# Idiomatic Go

## Contents
1. Errors
2. API and package design
3. Generics
4. Iterators
5. Testing
6. Modules and the toolchain
7. Style checklist

---

## 1. Errors

- Errors are values. Handle each one once: wrap and return it, *or* log and
  handle it, not both.
- Wrap with context using `%w`:
  `return fmt.Errorf("load config %q: %w", path, err)`. Messages are
  lowercase with no trailing punctuation, so they chain nicely.
- Inspect with `errors.Is(err, ErrNotFound)` (sentinels) and
  `errors.As(err, &target)` (types). `==` fails on wrapped errors; `%v` cuts
  the chain (`errors.Is` becomes false).
- `errors.As` needs a pointer to a type that implements `error`. If `Error()`
  has a pointer receiver, the target is `var ve *ValidationError` and you pass
  `&ve`. Passing a value type panics, and `go vet` warns first.
- Sentinels: `var ErrNotFound = errors.New("not found")`. Custom types when
  callers need fields.
- `errors.Join` (Go 1.20) for several independent failures, e.g. validation.
- Return a literal `nil` for success, never a typed nil pointer.
- `panic` is for programmer errors and impossible states, not control flow.
  Recover only at boundaries (HTTP middleware, worker loops) and turn it into
  an error. Libraries shouldn't panic across their API.

## 2. API and package design

- Package names are short, lowercase and singular (`user`, not `users` or
  `userUtils`); avoid `util`, `common` and `helpers`. Call sites read
  `user.New`, not `user.NewUser`.
- **Accept interfaces, return structs.** Define small interfaces in the
  consuming package (`type Store interface{ Get(ctx, id) (User, error) }`).
- Make the zero value useful (`var buf bytes.Buffer`, `var mu sync.Mutex`).
- Constructors take required dependencies as parameters. Use functional
  options (`func WithTimeout(d) Option`) only when there are many optional
  settings.
- `context.Context` first, `error` last.
- Avoid package-level mutable state and `init()` side effects; pass
  dependencies explicitly.
- Layout: a flat `main` + `internal/` for most services. `cmd/<binary>/` when
  there are several binaries. `pkg/` is not required. `internal/` prevents
  external imports.
- Exported identifiers get doc comments starting with the name.

## 3. Generics

- Use them for **algorithms and containers** that are identical across types
  (`Map`, `Filter`, sets, caches, `Max[T cmp.Ordered]`). Don't use them for
  everyday business code where an interface or a concrete type reads better.
- Constraints: `any`, `comparable`, `cmp.Ordered`, or your own with `~`:
  `type Number interface{ ~int | ~float64 }`. Without `~`, named types like
  `type Celsius float64` are rejected
  (`Celsius does not satisfy Number (possibly missing ~ for float64 in Number)`).
- Inference with untyped constants: `Add(1, 2.5)` infers `float64`;
  `a := 1; Add(a, 2.5)` fails because `T` is already `int`.
- Generic code is compiled per "GC shape", with dictionaries. It isn't always
  faster than interfaces. Benchmark if it matters.
- Prefer the stdlib generic packages: `slices`, `maps`, `cmp`, `iter`, `sync`
  helpers (`OnceValue`).

## 4. Iterators (Go 1.23+)

```go
func (s *Set[T]) All() iter.Seq[T] {
    return func(yield func(T) bool) {
        for v := range s.m {
            if !yield(v) {
                return // the consumer did `break`: stop now
            }
        }
    }
}
for v := range set.All() { … }
```

- Return `iter.Seq`/`iter.Seq2` from methods named `All`, `Keys`, `Values`
  (the stdlib convention).
- Always stop when `yield` returns `false`; otherwise the runtime panics.
- Compose with `slices.Collect`, `slices.Sorted`, `maps.Keys`,
  `strings.SplitSeq`/`Lines` (1.24). `iter.Pull` converts to a `next()` style.

## 5. Testing

- **Table-driven tests** with named subtests:

```go
tests := []struct{ name string; in, want int }{
    {"positive", 2, 4},
    {"zero", 0, 0},
}
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        if got := Double(tt.in); got != tt.want {
            t.Errorf("Double(%d) = %d, want %d", tt.in, got, tt.want)
        }
    })
}
```

  Choose inputs that tell bugs apart: with `Add` broken to `a - b`, a
  `{0, 0, 0}` case still passes.
- `t.Errorf` to continue, `t.Fatalf` when continuing makes no sense. `t.Helper()`
  in helpers. `t.Cleanup`, `t.TempDir`, `t.Setenv`, `t.Context` (1.24).
- `t.Parallel()` for independent tests. Since Go 1.22 the loop variable is
  safe to capture.
- Example functions with `// Output:` are tests and documentation. Fuzz
  with `func FuzzX(f *testing.F)`.
- Run subsets: `go test -run 'TestAdd/mixed' -v` (spaces in names become `_`).
- Test behavior through the public API (`package foo_test`). Use internal
  tests sparingly.
- `go test -race -count=1 ./...` in CI. `testing/synctest` for time-based
  concurrency (1.25).
- `httptest.NewServer` / `httptest.NewRecorder` for HTTP; real databases
  via testcontainers rather than heavy mocks when practical.

## 6. Modules and the toolchain

- The `go.mod` `go` line sets the **language version** (semantics such as loop
  variables) and the minimum toolchain; `toolchain` suggests a newer one.
- `go get pkg@version` changes dependencies; builds never edit `go.mod`
  silently. `go mod tidy` adds missing and drops unused requirements.
- `go.sum` pins content hashes. A mismatch is a `SECURITY ERROR`; don't
  "fix" it by deleting lines.
- `replace` is for local development. A committed `replace` to a local path
  breaks everyone else. Prefer `go work` for multi-module local development.
- Major versions v2+ change the import path (`/v2`).
- Tools: `go tool` directives in `go.mod` (1.24) pin dev tools per module.
- `go vet` catches what the compiler can't: printf mismatches, copied locks,
  lost cancels, bad struct tags.
- Cross-compile with `GOOS`/`GOARCH`; cgo disables that unless a C
  cross-compiler is available (`CGO_ENABLED=0` for static binaries).
- `//go:generate` runs only on `go generate`; commit generated files.

## 7. Style checklist

- `gofmt` and `goimports` always. Short variable names in small scopes,
  descriptive ones for wide scope.
- Early returns (`if err != nil { return … }`); keep the happy path
  unindented.
- No getters named `GetX`; use `X()`. Interfaces with one method end in `-er`.
- Don't name return values just to use naked returns in long functions.
- Comment *why*, not *what*.
