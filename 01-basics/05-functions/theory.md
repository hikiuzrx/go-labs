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
