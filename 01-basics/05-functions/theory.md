# Functions

Functions in Go can return more than one value, can be assigned to variables
and passed around like any other value, and can be deferred to run later.
This file is the theory companion to [`main.go`](./main.go), which has a
runnable example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. Basic declaration

```go
func add(a, b int) int {
    return a + b
}
```

`func name(params) returnType { ... }`. When consecutive parameters share a
type, you can name them together and write the type once — `a, b int` means
both `a` and `b` are `int`, not "`a` untyped, `b` int." This is purely a
shorthand; `func add(a int, b int) int` is identical.

## 2. Multiple return values

```go
func div(a, b int) (q int, r int) {
    q = a / b
    r = a % b
    return q, r
}
```

Unlike most C-family languages, a Go function can return more than one
value — no need to bundle results into a struct or an out-parameter just to
hand back two things. This is used pervasively throughout the standard
library, most famously for the `(result, error)` pattern covered in
`02-intermediate/02-error-handling`.

`(q int, r int)` here is a **named return**: the return values are declared
as variables at the top of the function (already zero-valued, exactly like
any other `var`), and the function body assigns into them directly instead
of building the return values from scratch at the `return` statement. A bare
`return` (no arguments) would then return whatever `q` and `r` currently
hold — this lesson's `div` writes `return q, r` explicitly, but `return`
alone would do the same thing here. Named returns are most useful for
self-documenting what each return position *means* (especially when a
function returns several values of the same type, where positional-only
returns are easy to mix up) and are also the pattern used to modify an error
return from inside a deferred `recover()` (see
`02-intermediate/06-defer-panic-recover`).

Calling a multi-return function requires capturing all of its return values
at once:

```go
q, r := div(20, 5)
```

You can discard a return value you don't need with `_`, but you can't
capture only some of them positionally — Go requires either all or an
explicit `_` for each one.

## 3. Functions as values

```go
a := func() {
    fmt.Println("void functions")
}
a()
```

Functions are first-class values in Go: you can store one in a variable
(`a` here has the type `func()`), pass one as an argument, or return one from
another function. `a()` then calls it exactly like any named function. A
function literal can also be called immediately, without ever being
assigned to a variable — `main.go` does this too:

```go
func() {
    fmt.Println("another void function")
}()
```

The trailing `()` immediately after the closing `}` of the literal is what
invokes it right away, rather than just defining it. This "define and
immediately call" shape shows up constantly for one-off scoped work and, with
`go` in front of it, for launching a goroutine from an inline block
(`02-intermediate/03-goroutines`). Function literals that capture variables
from their surrounding scope are called **closures** — the full mechanics of
that are covered in `02-intermediate/07-closures`.

## 4. `defer`

```go
func deferred() {
    fmt.Println("this function is deferred")
}

func main() {
    defer deferred()
    fmt.Println("functions in go")
    // ...
}
```

`defer` schedules a function call to run right before the *enclosing*
function returns, no matter how it returns (normal `return`, falling off the
end, or even a `panic` unwinding through it). The deferred call's arguments
are evaluated immediately, at the point of the `defer` statement — only the
*call itself* is postponed.

In this lesson, `defer deferred()` is the very first line of `main`, but
"this function is deferred" still prints **last**, after every other
`fmt.Println` in `main` — because `defer` doesn't run early, it runs when
`main` is about to exit. Deferring multiple calls stacks them **LIFO** (last
deferred, first executed) — the classic illustration of this is
[the official Go Tour's defer example](https://go.dev/tour/flowcontrol/13),
worth reading once to see the stacking order made explicit. `defer` is the
idiomatic tool for guaranteed cleanup (closing a file, unlocking a mutex) —
see it used for exactly that throughout `02-intermediate/06-defer-panic-recover`
and `02-intermediate/10-file-io`.

## 5. Variadic parameters are slices

```go
func sum(nums ...int) int { ... }

sum()          // nums is nil
sum(1, 2, 3)   // nums is a []int backed by a fresh hidden array
sum(s...)      // nums IS s: same header, same backing array, no copy
```

Inside the function, `nums ...int` is simply a `[]int`. The trap is the
`s...` form: it passes **your slice header itself**, so the function shares
your backing array:

```go
func zeroFirst(nums ...int) { nums[0] = 0 }

s := []int{1, 2, 3}
zeroFirst(s...)
fmt.Println(s) // [0 2 3]: the function wrote into s
```

`fmt.Println(a ...any)` is variadic too, which is why you can pass it any
number of arguments of any type.

## 6. Function values

A function type is written like a signature without a name:
`func(int, int) int`. Its zero value is `nil`, and calling a nil function
panics.

```go
var op func(int, int) int     // nil
op = add
apply(op, 2, 3)               // pass functions to functions
```

Function values can be compared **only to `nil`**:

```go
f, g := add, add
f == g // invalid operation: f == g (func can only be compared to nil)
```

That's not an arbitrary rule. A function value is a **pointer to a small
record** (the runtime calls it a `funcval`) whose first word is the address of
the code. `unsafe.Sizeof(op)` is 8 bytes on 64-bit platforms: one pointer. For
a plain function like `add`, that record is static data in the binary. For a
closure, it's built at run time and also carries the captured variables
(`02-intermediate/07-closures`). Since two "equal" functions could be different
records, Go refuses to define `==` for them at all.

## 7. Under the hood: arguments travel in registers

Since Go 1.17 (amd64) and 1.18 (arm64), the compiler passes arguments and
results in **CPU registers** instead of on the stack. That's the internal
register-based ABI, `ABIInternal`. You can see it by asking the compiler for
its assembly:

```bash
GOARCH=amd64 go build -gcflags=-S main.go
```

Here is `add(a, b int) int` on both architectures. That's the entire function:

```asm
; amd64: a arrives in AX, b in BX, the result leaves in AX
TEXT main.add(SB), NOSPLIT|NOFRAME|ABIInternal, $0-16
    ADDQ    BX, AX
    RET

; arm64: a in R0, b in R1, the result in R0
TEXT main.add(SB), LEAF|NOFRAME|ABIInternal, $0-16
    ADD     R1, R0, R0
    RET     (R30)
```

No stack reads, no stack writes, and no frame (`NOFRAME`). On amd64 the
integer argument registers are used in this order: `AX, BX, CX, DI, SI, R8, R9,
R10, R11`. **Multiple results** use the same registers on the way out, so
`div` returns `q` in `AX` and `r` in `BX`. That's why multiple return values
cost nothing extra compared to returning one. Anything that doesn't fit
(huge structs, more than nine integer arguments) spills to the stack.

The switch to registers made typical Go programs about 5% faster. Assembly
written by hand still uses the older stack-based `ABI0`, and the toolchain
generates small wrappers between the two.

## 8. Under the hood: goroutine stacks grow

C threads get a fixed stack (often 8 MB) and crash if they exceed it. A
goroutine starts with a **few kilobytes**, which is why you can have a million of
them, and grows its stack on demand. The cost is a check at the top of almost
every function:

```asm
TEXT main.deep(SB), ABIInternal, $16-8
    CMPQ    SP, 16(R14)          ; R14 = current goroutine; 16(R14) = stack guard
    JLS     grow                 ; not enough room for this frame?
    ...
grow:
    CALL    runtime.morestack_noctxt(SB)
```

When the check fails, `runtime.morestack` allocates a stack **twice as big**,
**copies** the whole old stack into it, fixes up every pointer that pointed
into the old stack, and restarts the function. `main.go` makes this visible: it
takes the address of a local, recurses deep enough to force several grows,
and looks again:

```
&x before: 0x673fd1ebed20
&x after:  0x673fd275fd20
moved: true, x is still 42
```

The variable **moved** in the middle of the function. This is only possible
because the runtime knows exactly where every pointer is, which is one of the
big payoffs of a precise garbage collector. Some consequences:

- Small **leaf** functions skip the check entirely. Note the `NOSPLIT` on
  `add` above: the compiler proved it can't run out.
- Deep recursion just works. A million frames is fine.
- There is a ceiling. Exceed it and you get a fatal error, not a panic you
  can recover from:

  ```
  runtime: goroutine stack exceeds 1000000000-byte limit
  fatal error: stack overflow
  ```

## 9. Under the hood: inlining

Calling a function has a cost (set up arguments, jump, return), so the
compiler **inlines** small functions by copying their body into the caller.
It decides using a *cost budget*: each function gets a score based on its
size, and anything at or under **80** is inlinable. Ask it what it decided:

```bash
$ go build -gcflags=-m .
./main.go:5:6: can inline add
./main.go:17:30: inlining call to add

$ go build -gcflags=-m=2 .
./main.go:5:6: can inline add with cost 4 as: func(int, int) int { return a + b }
./main.go:7:6: cannot inline big: function too complex: cost 118 exceeds budget 80
```

Inlining matters beyond saving a call. Once `add` is inlined, the compiler can
constant-fold `add(2, 2)` into `4`, and escape analysis can see more, which
keeps more values off the heap. Useful levers:

- `//go:noinline` above a function forbids inlining. Benchmarks and assembly
  demos (like this lesson's `deep`) use it so the call stays visible.
- **Profile-guided optimization** (`go build -pgo=profile.pprof`, Go 1.21+)
  raises the budget for functions that are hot in a real profile.

## 10. Under the hood: how `defer` is implemented

A `defer` used to mean allocating a record and calling into the runtime. Since
**Go 1.14** most defers are **open-coded**: the compiler emits the deferred call
directly at every return point and keeps a small bitmask of which defers
have been reached. The runtime is involved only if a panic happens. Compare the
runtime calls in two functions:

```go
func openCoded() { defer cleanup(); sink++ }   // CALL main.cleanup (direct)

func inLoop(n int) {
    for i := 0; i < n; i++ {
        defer cleanup()                         // CALL runtime.deferproc
    }
}
```

A defer inside a loop can run any number of times, so it can't be open-coded.
Each iteration pushes a record through `runtime.deferproc`. The same applies
to functions with more than 8 defers. Measured with `testing.Benchmark` on an
Apple-silicon Mac:

```
no defer                 1.66 ns/op
open-coded defer         1.88 ns/op
defer in loop (n=1)     12.81 ns/op
```

So `defer mu.Unlock()` is essentially free, and there's no reason to avoid it
for performance. The thing to avoid is `defer` **inside loops**. It's slow,
and the deferred calls pile up until the *function* returns, not the
iteration (see `02-intermediate/06-defer-panic-recover`).


---

## Quick reference

| Feature | Syntax | Notes |
| --- | --- | --- |
| Shared-type params | `func f(a, b int)` | type written once for consecutive same-typed params |
| Multiple returns | `func f() (int, error)` | caller must capture all, or `_` |
| Named returns | `func f() (q, r int)` | pre-declared, zero-valued; bare `return` sends them back |
| Function literal | `func() { ... }` | assignable to a variable |
| Immediately-invoked literal | `func() { ... }()` | defines and calls in one step |
| `defer` | `defer f()` | runs at enclosing-function return; args evaluated now, call runs later; LIFO order |
| Variadic | `func f(xs ...int)` | `xs` is a `[]int`; `f(s...)` shares `s`'s backing array |
| Function type | `var f func(int) int` | zero value `nil`; comparable only to `nil` |
| See the assembly | `go build -gcflags=-S` | args/results in registers (`ABIInternal`) |
| See inlining | `go build -gcflags=-m` / `-m=2` | budget 80; `//go:noinline` opts out |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Divide by zero

Change the call to `q, r := div(20, 0)`. Then, separately, add
`fmt.Println(20 / 0)` to `main`.

<details>
<summary>What happens</summary>

The call compiles, then dies with **`panic: runtime error: integer divide by
zero`**. Inside `div`, `b` is just a variable. But `20 / 0` written with constants
doesn't compile at all (`invalid operation: division by zero`). The compiler catches what it can prove;
everything else is a runtime panic.

</details>

### 2. Ignore a return value

Write `q := div(20, 5)`.

<details>
<summary>What happens</summary>

`assignment mismatch: 1 variable but div returns 2 values`. You must
receive every result, or explicitly discard one with `_`:
`q, _ := div(20, 5)`.

</details>

### 3. Stack the defers

Add `defer fmt.Println("second defer")` right after `defer defered()`.

<details>
<summary>What happens</summary>

`second defer` prints **first**, then `this function is defered`, and both
come after everything else in `main`. Defers run LIFO (last in, first out)
when the function returns.

</details>
