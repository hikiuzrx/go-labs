# How Go works underneath

Mechanics that decide whether Go code is correct and fast. Every output and
compiler message quoted here was produced by running it (Go 1.27; assembly
shown for `GOARCH=amd64` unless noted).

## Contents
1. Slices
2. Strings, bytes and runes
3. Maps (Swiss tables)
4. Interfaces
5. Functions, the register ABI and inlining
6. Closures
7. defer
8. Goroutine stacks
9. Escape analysis: stack vs. heap
10. The garbage collector
11. The scheduler
12. Loops and switch: what the compiler generates

---

## 1. Slices

A slice is a 3-word header `{ptr, len, cap}` pointing into a backing array.
Assigning or passing a slice copies the header, **not** the array, so copies
share elements.

**Aliasing through append.** If `len < cap`, `append` writes into the existing
array, which other slices may also see:

```go
s2 := []int{10, 20, 30, 40, 50}
sub := s2[1:4]          // len 3, cap 4
sub = append(sub, 777)  // room left → writes s2[4]
fmt.Println(s2)         // [10 20 30 40 777]

safe := s2[1:3:3]       // full slice expression: cap == len
safe = append(safe, 1)  // no room → allocates; s2 untouched
```

**"Delete" by append shifts in place** and leaves a stale tail visible to any
other slice of the same array:

```go
x := []int{1, 2, 3, 4, 5}
orig := x
x = append(x[:2], x[3:]...)
fmt.Println(orig, x) // [1 2 4 5 5] [1 2 4 5]
```

`slices.Delete` (Go 1.21+) does the same shift and **zeroes** the tail, which
matters for slices of pointers (otherwise the GC keeps the dropped objects alive).

**Growth rule** (runtime `nextslicecap`): if the new length exceeds double
the old capacity, use the new length; else below a capacity of 256, double;
above it, grow by `(cap + 3*256) / 4` repeatedly until big enough, a smooth
transition from 2× to about 1.25×. The result is then rounded up to an
allocator size class, so exact capacities vary by element size. Never depend
on specific capacity values; preallocate with `make([]T, 0, n)` when you know `n`.

**Range copies elements.** `for _, v := range s { v.X = 1 }` changes a copy.
Use `for i := range s { s[i].X = 1 }` or `p := &s[i]`.

**Arrays are values.** `range arr` iterates a copy of the whole array (made
once, up front); `range &arr` or `range arr[:]` iterates the original.

**Memory retention.** A small sub-slice keeps the entire backing array alive.
To keep a little of a big slice, copy it: `small := slices.Clone(big[:10])`.

## 2. Strings, bytes and runes

- Strings are immutable `{ptr, len}` byte sequences: `s[0] = 'H'` fails with
  `cannot assign to s[0] (neither addressable nor a map index expression)`.
- `len(s)` counts **bytes**: `len("café") == 5`.
- `for i, r := range s` decodes UTF-8: `i` is the byte offset, `r` a rune.
  An invalid byte yields `U+FFFD` and advances one byte: `"a\xffé"` gives
  offsets 0, 1, 2 (`'a'`, `'�'`, `'é'`).
- `[]byte(s)` and `string(b)` copy (the compiler elides some copies, e.g. map
  lookups `m[string(b)]`). Build strings with `strings.Builder`, not `+=` in a
  loop (quadratic).

## 3. Maps (Swiss tables, Go 1.24+)

Since Go 1.24 the builtin map is a **Swiss table** (`internal/runtime/maps`).
Slots are organized in **groups of 8** with an 8-byte **control word**. Part
of the hash picks where probing starts; the rest is a 7-bit tag stored in the
control word, so one group's 8 candidates are filtered with a single word
comparison before any key is compared. Large maps are split into multiple
tables that grow independently, which keeps growth incremental.

(Older material, including Go books and the pre-1.24 runtime, describes
`hmap`/`bmap` buckets with overflow chains and `tophash`. That's historical
for Go 1.24+.)

Behavior that matters for code:
- **Iteration order is randomized**, deliberately. Never rely on it.
- **Not addressable:** `m[k].X = v` gives `cannot assign to struct field m[k].X in map`.
  The map may move entries as it grows.
- **Not concurrency-safe:** concurrent writes give `fatal error: concurrent map writes`,
  a fatal error that `recover` can't catch. Use `sync.Mutex`/`RWMutex`, or
  `sync.Map` for the narrow cases it's built for (keys written once and read
  many times, or disjoint key sets per goroutine).
- **Nil map:** reads return the zero value; writes panic
  (`assignment to entry in nil map`).
- **Doesn't shrink:** deleting entries doesn't return memory. To reclaim a big
  map's memory, copy the survivors into a new map.
- Keys must be comparable. Structs with slice fields aren't
  (`invalid map key type Point`). Floating-point NaN keys can't be looked up.
- Presize with `make(map[K]V, n)` to avoid incremental growth.

## 4. Interfaces

An interface value is two words: a **type pointer** (or `itab` for non-empty
interfaces, which also caches the method table) and a **data pointer**.

- **Typed nil:** `var p *MyErr = nil; var err error = p` gives `err != nil`, because
  the type word is set. Calling a method that dereferences `p` then panics.
  Return a literal `nil`.
- Comparing interfaces compiles even when the dynamic types are
  uncomparable, and then **panics at run time**:
  `runtime error: comparing uncomparable type []int`. This applies to
  `any`-keyed maps too.
- Single-value type assertions panic on mismatch
  (`interface conversion: interface {} is string, not int`). Use `v, ok := x.(T)`.
- **Method sets:** methods with pointer receivers belong to `*T` only. A `T`
  value doesn't satisfy an interface needing them
  (`Rectangle does not implement Scalable (method Scale has pointer receiver)`).
  Same reason `String()` on `*T` is ignored when printing a `T` value.
- Putting a non-pointer value in an interface usually **allocates** (boxing),
  except small or constant cases the compiler optimizes. That matters in hot loops.
- Type switches compare type pointers for concrete cases. Interface cases call
  `runtime.interfaceSwitch`, which caches per switch (Go 1.22+).

## 5. Functions, the register ABI and inlining

- Since Go 1.17 (amd64) and 1.18 (arm64) arguments and results travel in
  registers (`ABIInternal`). `func add(a, b int) int` compiles to
  `ADDQ BX, AX; RET`. Multiple return values cost nothing extra.
- Function values are pointers to a `funcval` record (code pointer plus
  captures), 8 bytes. They're comparable only to `nil`
  (`func can only be compared to nil`).
- **Variadics:** `f(s...)` passes your slice header itself, so the callee can
  modify your elements. `f(1, 2, 3)` builds a fresh hidden array.
- **Inlining:** functions whose cost is ≤ 80 are inlined. See the decisions with
  `go build -gcflags=-m` (and `-m=2` for costs:
  `cannot inline big: function too complex: cost 118 exceeds budget 80`).
  Inlining enables constant folding and lets escape analysis keep more on
  the stack. PGO (`-pgo=profile.pprof`, the default is `default.pgo` in the main
  package) raises the budget for hot call sites. `//go:noinline` opts out.

## 6. Closures

A closure is a `funcval` whose record holds the code pointer followed by
captured variables. The caller passes the record in a context register (`DX`
on amd64), and the body reads captures through it:

```asm
TEXT main.makeCounter.func1(SB), NOSPLIT|NEEDCTXT|NOFRAME|ABIInternal, $0-0
    MOVQ    8(DX), CX      ; CX = &count
    MOVQ    (CX), AX
    INCQ    AX
    MOVQ    AX, (CX)
    RET
```

- Semantically closures capture **variables**, not values. The compiler copies
  into the record only when that's unobservable: the variable is never
  reassigned, never address-taken, and ≤ 128 bytes. Check with
  `go build -gcflags=-m=2 | grep capturing`.
- **Allocation depends on use:** a returned counter costs 2 heap allocations
  (the captured variable plus the record); used and dropped locally after
  inlining it costs 0. Check with `-gcflags=-m`.
- Closures are named `outer.funcN` in stack traces and profiles.
- Goroutines sharing a captured variable race (`-race` reports it).
- Since Go 1.22 each loop iteration gets a fresh loop variable (when `go.mod`
  says ≥ 1.22): `-gcflags=-d=loopvar=2` reports
  `loop variable i now per-iteration, stack-allocated` (or `heap-allocated`).

## 7. defer

- Arguments are evaluated at the `defer` statement; the call runs at function
  return, LIFO. Deferred closures read variables at execution time.
- **Open-coded defers** (Go 1.14+): up to 8 defers outside loops compile to
  direct calls at each return, nearly free. Measured: no defer 1.66 ns/op,
  open-coded 1.88 ns/op, defer in a loop 12.81 ns/op (`runtime.deferproc`).
  Use `defer mu.Unlock()` freely; avoid `defer` in loops (slow, and it runs
  only when the function returns, holding resources until then).
- `os.Exit` and `log.Fatal` skip deferred calls.
- `recover` only works in a deferred function of the panicking goroutine. A
  panic in another goroutine kills the process.
- `panic(nil)` now recovers as `*runtime.PanicNilError` (Go 1.21+).

## 8. Goroutine stacks

- Goroutines start with a small stack (a few KB, sized from historical
  average usage). Function prologues check
  `CMPQ SP, 16(R14); JLS → runtime.morestack`. When space runs out the runtime
  allocates a stack twice as big and **copies** the old one, fixing pointers,
  so stack addresses can change mid-function (observed with `unsafe.Pointer`).
- Small leaf functions are `NOSPLIT` and skip the check.
- The max stack is 1 GB on 64-bit; exceeding it is
  `fatal error: stack overflow` (not recoverable).
- 100,000 sleeping goroutines took about 270 MB and finished a 1-second
  sleep in about 1.09 s. Goroutines are cheap, but not free.

## 9. Escape analysis: stack vs. heap

The compiler puts a value on the heap when it can't prove the value dies
with the function: its address is returned or stored somewhere long-lived,
it's captured by an escaping closure, it's too large or its size isn't known
at compile time, or it's converted to an interface whose destination escapes.

```bash
go build -gcflags=-m ./...        # "moved to heap: x", "... escapes to heap", "does not escape"
go build -gcflags='-m -l' ./...   # -l disables inlining: the raw decision per function
```

Returning `&local` is idiomatic and safe (`moved to heap: p`). Optimize
escapes only in profiled hot paths: return values instead of pointers for small
structs, accept caller-provided buffers (`func Read(p []byte)` style), avoid
`fmt` and interfaces in hot loops.

## 10. The garbage collector

- Concurrent, tri-color mark-and-sweep, non-generational, non-compacting,
  with write barriers during marking. Pauses are typically sub-millisecond;
  the main cost is **CPU spent marking** and **allocation rate**.
- `GOGC` (default 100) sets heap growth before the next cycle (100% means the
  heap can double over the live heap). `GOMEMLIMIT` (Go 1.19+) sets a soft
  ceiling; in containers set it around 90% of the limit.
- Fewer allocations and fewer pointers mean less GC work. A `[]Point` of
  pointer-free structs is far cheaper to scan than a `[]*Point`.
- Prefer `runtime.AddCleanup` (Go 1.24+) over `runtime.SetFinalizer`.
  `weak.Pointer` (1.24) and `unique.Make` (1.23) cover caches and interning.
- Read the official [GC guide](https://go.dev/doc/gc-guide) before tuning.

## 11. The scheduler

- **G-M-P model:** goroutines (G) run on OS threads (M), which need a
  processor (P) to run Go code; `GOMAXPROCS` = number of Ps. Each P has a local
  run queue, and idle Ps **steal** work from others. Blocking syscalls hand the
  P to another thread; network I/O parks goroutines on the netpoller
  (epoll/kqueue) instead of blocking threads.
- Since Go 1.25, `GOMAXPROCS` defaults to the container CPU limit (cgroup) on
  Linux and updates if the limit changes. Don't hard-code it.
- Goroutines are preempted asynchronously (Go 1.14+), so a tight loop can't
  starve the scheduler. Interleaving is still never guaranteed; synchronize
  explicitly.

## 12. Loops and switch: what the compiler generates

- **Bounds checks:** `s[i]` is bounds-checked unless provable. `range` and
  `i < len(s)` loops eliminate them; an arbitrary `n` doesn't
  (`go build -gcflags=-d=ssa/check_bce/debug=1` prints `Found IsInBounds`).
- **Range-over-func** (Go 1.23): the loop body becomes the `yield` function;
  `break` makes `yield` return `false`. An iterator that keeps calling `yield`
  after that panics:
  `range function continued iteration after function for loop body returned false`.
- **switch on integers** compiles to a lookup table (dense cases returning
  constants), a jump table (dense cases doing work: `JMP (CX)(AX*8)`), or a
  binary search (sparse cases). Never a linear scan, so don't reorder integer
  cases for speed. An equivalent `if`/`else if` chain stays linear.
- **switch on strings** compares the length first, then several bytes at once as
  integers.
- `switch` cases evaluate lazily top to bottom, so order matters only for
  expression cases with side effects or cost.
