# Testing in Go

Go ships a testing toolchain in the standard library — no external framework
required to get real value: unit tests, subtests, benchmarks, example-based
docs, coverage, and (since 1.18) fuzzing. This is the theory companion to
[`main.go`](./main.go) and the two test files in
[`calculator/`](./calculator), which have a runnable example for every
section below.

```bash
go run .                          # run the demo program
go test -v ./...                  # run every test, verbose
go test -cover ./...              # print statement coverage
go test -bench=. -benchmem ./...  # run benchmarks
```

---

## 1. The basics: what `go test` looks for

- Any file named `*_test.go` is a **test file** — excluded from normal
  builds (`go build`/`go run`), compiled only when you run `go test`.
- A function `func TestXxx(t *testing.T)` (name must start with `Test`,
  followed by a capital letter or nothing) is a **test case**. `go test`
  discovers and runs every one automatically — no registration needed.
- A test **passes** unless it calls `t.Fail`, `t.Error(f)`, or `t.Fatal(f)`
  (or a helper that does). There's no built-in `assert` — you compare values
  yourself and report failures explicitly:

```go
func TestAdd(t *testing.T) {
    got := Add(2, 3)
    if got != 5 {
        t.Errorf("Add(2, 3) = %d, want 5", got)
    }
}
```

- **`t.Error(f)`** records a failure and keeps running the rest of the test
  function. **`t.Fatal(f)`** records a failure and stops the function
  immediately — use it when continuing would be meaningless or panic (e.g.
  the next line dereferences a result that's only valid on success).

---

## 2. Table-driven tests & subtests

The idiomatic way to cover many cases without duplicating the test body: a
slice of input/expected structs, looped with `t.Run` so each case gets its
own named, individually-runnable result.

```go
tests := []struct {
    name     string
    a, b     int
    expected int
}{
    {"positive numbers", 2, 3, 5},
    {"negative numbers", -2, -3, -5},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        if got := Add(tt.a, tt.b); got != tt.expected {
            t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.expected)
        }
    })
}
```

`t.Run` gives you output like `--- PASS: TestAdd/negative_numbers` and lets
you target one case: `go test -run TestAdd/negative_numbers`.

---

## 3. `go test` command essentials

| Command | What it does |
| --- | --- |
| `go test ./...` | run every test in every package under the current directory |
| `go test -v ./...` | verbose: print each Test/subtest name and result |
| `go test -run TestAdd` | run only tests whose name matches the regexp `TestAdd` |
| `go test -run TestAdd/negative` | run one specific subtest |
| `go test -bench=. ` | run benchmarks (skipped by default; regular tests still run too) |
| `go test -bench=. -benchmem` | benchmarks + allocations/op |
| `go test -cover` | print % of statements covered |
| `go test -coverprofile=cover.out` then `go tool cover -html=cover.out` | HTML, line-by-line coverage report |
| `go test -race` | run with the race detector instrumented in |
| `go test -short` | signal long-running tests to skip (they check `testing.Short()`) |

---

## 4. `t.Helper()`, `t.Parallel()`, and `TestMain`

**`t.Helper()`** marks a function as a test helper, so a failure inside it is
reported at the **caller's** line number instead of pointing into the helper
itself:

```go
func assertEqual(t *testing.T, got, want int) {
    t.Helper()
    if got != want {
        t.Errorf("got %d, want %d", got, want)
    }
}
```

**`t.Parallel()`**, called at the top of a test/subtest, lets it run
concurrently with other parallel tests (all non-parallel tests in the file
still finish first). Only mark tests parallel when they share no mutable
state.

**`TestMain(m *testing.M)`** is an optional package-level entry point for the
whole test binary — used for one-time setup/teardown (spin up a test DB, seed
fixtures) wrapped around `m.Run()`. Most packages never need one; `go test`
supplies a default if you don't write one.

---

## 5. Benchmarks: `func BenchmarkXxx(b *testing.B)`

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}
```

`go test` calls the loop body `b.N` times, increasing `N` until the timing
is statistically stable, then reports `ns/op` (and, with `-benchmem`,
`allocs/op` / `B/op`). Benchmarks are skipped unless you pass `-bench`, so
they never slow down a normal `go test`.

---

## 6. Example tests: living documentation that's also a test

```go
func ExampleAdd() {
    fmt.Println(Add(2, 3))
    // Output: 5
}
```

A `func ExampleXxx()` is compiled AND executed by `go test`: it captures
stdout and compares it against the `// Output:` comment, failing the test on
a mismatch. `go doc` and pkg.go.dev also render these as usage examples — one
piece of code serves as documentation and a regression test simultaneously.

---

## 7. White-box vs. black-box testing

Go's package system gives you both styles for free, distinguished only by
the **package declaration** at the top of the test file:

| | White-box | Black-box |
| --- | --- | --- |
| **Package** | same as the code (`package calculator`) | `<pkg>_test` (`package calculator_test`) |
| **File** | `calculator_test.go` | `calculator_external_test.go` (any name ending `_test.go`) |
| **Import needed?** | no — already in the package | yes — `import "testingdemo/calculator"` |
| **Can see** | exported *and* unexported identifiers | exported identifiers only |
| **Tests** | internals: private helpers, edge cases only reachable through unexported state | the public contract: exactly what a real caller can do |
| **Breaks when** | an internal helper's behavior changes, even if the public API doesn't | the public API's observable behavior changes |

```go
// calculator_test.go -- WHITE-BOX (package calculator)
func TestDoubleUnexported(t *testing.T) {
    if got := double(21); got != 42 { // `double` is unexported
        t.Errorf("double(21) = %d, want 42", got)
    }
}

// calculator_external_test.go -- BLACK-BOX (package calculator_test)
package calculator_test

import "testingdemo/calculator"

func TestMultiply_BlackBox(t *testing.T) {
    if got := calculator.Multiply(3, 4); got != 12 { // only exported API
        t.Errorf("Multiply(3, 4) = %d, want 12", got)
    }
}
```

You can freely mix both styles in the same package directory — that's what
[`calculator/calculator_test.go`](./calculator/calculator_test.go) (white-box)
and
[`calculator/calculator_external_test.go`](./calculator/calculator_external_test.go)
(black-box) do. A healthy test suite leans black-box for most coverage
(it survives refactors of the internals) and reaches for white-box only when
an internal detail genuinely needs its own test.

> Note: this only applies to *importable* packages. Since `main.go` here is
> `package main`, it isn't imported by the test files at all — the demo
> program and the tests deliberately live in separate packages
> (`testingdemo` and `testingdemo/calculator`) so the calculator package can
> be tested both ways.

---

## 8. Gotchas & things to remember

- **No built-in assertions.** Comparing values and calling `t.Errorf` is
  normal, idiomatic Go — reach for a library (see references) only if your
  team wants fluent assertions or deep-equality helpers.
- **`reflect.DeepEqual` / `cmp.Diff`** are the usual tools for comparing
  structs/slices/maps in a test, since `==` doesn't work on them.
- **Table-driven + subtests is the default shape** for anything with more
  than one or two cases — resist writing `TestFoo1`, `TestFoo2`, `TestFoo3`.
- **Coverage % is a floor, not a goal.** 100% statement coverage can still
  miss real bugs (wrong branch combinations, concurrency issues) — pair it
  with the race detector (`-race`) and table cases that hit edges (zero,
  negative, empty, error paths).
- **Fuzzing** (Go 1.18+): `func FuzzXxx(f *testing.F)` lets `go test -fuzz=.`
  generate inputs automatically to find panics/crashes — worth knowing about
  even though this chapter doesn't demo it.

---

## 9. References

- [Go blog: testing package tour](https://go.dev/doc/tutorial/add-a-test) — official "add a test" tutorial
- [`testing` package docs](https://pkg.go.dev/testing) — the canonical reference for `T`, `B`, `M`, `F`
- [Go blog: "Using Subtests and Sub-benchmarks"](https://go.dev/blog/subtests)
- [Go blog: "Go Fuzzing"](https://go.dev/security/fuzz/)
- [Effective Go — Testing section](https://go.dev/doc/effective_go)
- ["Learn Go with Tests"](https://quii.gitbook.io/learn-go-with-tests) — free book teaching Go via TDD, excellent for internalizing table-driven style
- [`testify`](https://github.com/stretchr/testify) — the most widely used third-party assertion/mocking library, if a team wants `assert.Equal(t, want, got)` ergonomics
- [`go-cmp`](https://github.com/google/go-cmp) — better struct/slice diffing than `reflect.DeepEqual` for test failure messages

---

## Summary

- `go test` discovers `TestXxx`/`BenchmarkXxx`/`ExampleXxx`/`FuzzXxx` in
  `*_test.go` files automatically — no registration.
- Table-driven tests + `t.Run` subtests are the idiomatic way to cover many
  cases; `t.Error` keeps going, `t.Fatal` stops.
- **White-box** (`package foo`) sees everything, including unexported code;
  **black-box** (`package foo_test`, imports `foo`) sees only the public API
  and survives internal refactors better.
- Benchmarks and Example tests turn performance checks and documentation into
  things `go test` actually runs and verifies.
- The standard library is enough for most projects; reach for `testify` or
  `go-cmp` only when they genuinely improve test readability.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Break `Add`

In `calculator/calculator.go`, change `Add` to `return a - b` and run
`go test ./...`.

<details>
<summary>What happens</summary>

`TestAddSingleCase`, three subtests of `TestAdd` (each by name, e.g.
`TestAdd/negative_numbers`) and `ExampleAdd` all fail. But **`TestAdd/zero`
passes**, because `0 - 0 == 0 + 0`. A test case that can't tell the bug apart
from the correct behaviour is worth nothing. Choose inputs that make wrong
answers visible.

</details>

### 2. Lie in an example

Change `// Output: 5` under `ExampleAdd` to `// Output: 6`.

<details>
<summary>What happens</summary>

`--- FAIL: ExampleAdd` with `got: 5` / `want: 6`. Examples are real tests
that run with the rest of the suite. Delete the `// Output:` line and the
example still *compiles* but no longer runs, so it can't fail.

</details>

### 3. Run just one subtest

`go test ./calculator -run 'TestAdd/mixed' -v`

<details>
<summary>What happens</summary>

Only `TestAdd/mixed_signs` runs. `-run` is a regex matched per level,
separated by `/`, and spaces in subtest names become `_`. This is why
table-driven tests use `t.Run(tt.name, ...)`: every row becomes individually
runnable.

</details>
