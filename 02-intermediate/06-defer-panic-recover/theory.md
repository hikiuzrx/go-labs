# defer, panic, and recover

Go has no `try`/`catch`/`finally`. In its place are three tightly related
keywords: **`defer`** schedules cleanup, **`panic`** is what an unrecoverable
error looks like, and **`recover`** is the one narrow escape hatch for
stopping a panic before it kills the program. This file is the theory
companion to [`main.go`](./main.go), which has a runnable example for every
section below.

Run the examples:

```bash
go run main.go
```

---

## 1. `defer`: schedule a call for "when this function returns"

```go
defer fmt.Println("cleanup")
```

`defer` takes a function call and postpones running it until the *surrounding
function* returns — whether it returns normally, via an early `return`, or by
panicking. It exists for the same reason `finally` does in other languages:
guaranteed cleanup, written right next to the code that made cleanup
necessary, instead of duplicated at every exit point.

```go
f, err := os.Open(path)
if err != nil {
    return err
}
defer f.Close() // guaranteed to run, no matter how this function later exits
```

### Deferred calls run LIFO

Every `defer` pushes onto a **stack** private to that function call. When the
function returns, that stack unwinds top to bottom — last deferred, first
run:

```go
for i := 1; i <= 3; i++ {
    defer fmt.Println("deferred:", i)
}
// prints: deferred: 3, deferred: 2, deferred: 1
```

```
defer fmt.Println(1)      defer stack (top = next to run)
defer fmt.Println(2)      ┌─────────────┐
defer fmt.Println(3)      │ Println(3)  │ <- runs 1st
                           ├─────────────┤
function returns  ──────► │ Println(2)  │ <- runs 2nd
                           ├─────────────┤
                           │ Println(1)  │ <- runs 3rd
                           └─────────────┘
```

LIFO order matches how you'd want nested resources released: whatever was
acquired *last* (and might depend on something acquired earlier) is released
*first* — the same discipline as unwinding a call stack, or closing a file
before closing the directory that contains it.

`main.go`'s `deferOrderExample` runs exactly this loop.

---

## 2. Arguments are evaluated at `defer`-time, not call-time

This is the single most common `defer` surprise. Only the **call itself** is
postponed — its **arguments are evaluated immediately**, at the point the
`defer` statement executes:

```go
x := 1
defer fmt.Println("x is", x) // "x" is copied out RIGHT NOW: locks in 1
x = 2
fmt.Println("live x:", x)    // 2
// later, deferred call runs with the value it captured: "x is 1"
```

A deferred **closure** behaves differently, because closures capture
*variables*, not values (see the [closures chapter](../07-closures)) — so it
sees whatever the variable holds when the closure actually runs, not when it
was deferred:

```go
y := 1
defer func() { fmt.Println("y is", y) }() // captures the variable y
y = 2
// later, deferred closure runs and reads the CURRENT y: "y is 2"
```

| Form | What's captured | When |
| --- | --- | --- |
| `defer f(x)` | the value of `x` | at the `defer` statement |
| `defer func(){ f(x) }()` | the variable `x` | when the closure runs, later |

`main.go`'s `deferArgumentEvaluationExample` runs both side by side.

---

## 3. Deferred calls can rewrite a named return value

If a function has a **named** return value, a deferred closure can read *and
write* it after the `return` statement has already "run," but before the
caller actually receives it:

```go
func f() (result int) {
    defer func() { result *= 10 }() // runs after "return 4", before caller sees it
    return 4
}
// f() returns 40, not 4
```

What actually happens: `return 4` assigns `4` to `result`, *then* the
deferred stack runs (which can still see and mutate `result`), and only
*after* every deferred call has run does the function truly hand control back
to the caller. This ordering — assign named returns, then run defers, then
return for real — is exactly what makes `recover()` able to turn a panic into
a returned `error` (§7): the deferred closure sets the named `err` after the
panic has already blown past the normal `return` path.

`main.go`'s `deferModifiesNamedReturn` is the minimal version of this trick.

---

## 4. defer inside a loop doesn't release per-iteration

Because the defer stack belongs to the *whole function call*, not to each
loop iteration, deferring cleanup inside a loop means **nothing is released
until the function returns** — not as each iteration finishes:

```go
for i := 1; i <= 3; i++ {
    r := acquire(i)
    defer r.close() // piles up 3 deep; none of them run until the function exits
}
// all 3 resources are still open here
```

If the loop runs many times, or the function keeps doing meaningful work
after the loop, this is a real leak: every file handle / lock / connection
stays held for the rest of the function's lifetime instead of being released
as soon as that particular iteration is done with it. The fix, when this
matters, is to give each iteration its own scope to defer *into* — typically
by pulling the loop body into a helper function, so each call gets its own
independent defer stack that unwinds when *it* returns, not when the loop
does:

```go
for i := 1; i <= 3; i++ {
    func() {
        r := acquire(i)
        defer r.close() // this defer stack unwinds at the end of THIS closure call
        // ... use r ...
    }()
}
```

`main.go`'s `deferInLoopExample` shows all three resources still open right
before the function returns, then all three closing at once, in LIFO order,
as it finally unwinds.

---

## 5. `panic`: unwinding instead of returning

`panic(v)` abandons normal execution of the current function immediately.
Instead of returning, it starts **unwinding the call stack**: the current
function's deferred calls run, then it returns (abnormally) to its caller,
whose deferred calls run, and so on up the stack — until either something
calls `recover()` (§6) or the unwinding reaches the top of the goroutine's
stack, at which point the runtime prints the panic value and a stack trace
and the **whole program exits** with a non-zero status.

```
stepA()  ──► stepB()  ──► stepC()  ──► panic("boom")
   │             │             │
   │             │             └─ stepC's defers run, then unwind continues
   │             └─ stepB's defers run, then unwind continues
   └─ stepA's defers run, then unwind continues
                                              │
                                              ▼
                          nothing recovered -> runtime prints trace, exits
```

Every frame's deferred calls still run on the way out — panic doesn't skip
cleanup, it just skips the *rest of each function's normal body*. In
`main.go`'s `panicUnwindExample`, `stepA` calls `stepB` calls `stepC`, and
`stepC` panics. The trace it prints is:

```
stepC: about to panic
stepC: deferred cleanup runs      <- stepC's own defer, "never reached" line skipped
stepB: deferred cleanup runs      <- stepB's own defer, "never reached" line skipped
stepA: deferred cleanup runs      <- stepA's own defer, "never reached" line skipped
panicUnwindExample: recovered -> something went wrong in stepC
```

Each function's own "never reached" `fmt.Println` after the call really is
never reached — the unwind jumps straight past it to that frame's defers.

### `panic` vs returning an `error`

| | `error` return | `panic` |
| --- | --- | --- |
| For | expected failure: bad input, missing file, a closed connection | *unexpected*, programmer-facing failure: nil map write, index out of range, "this should be impossible" |
| Caller's job | check it, decide what to do | nothing, by default — it keeps propagating |
| Cost of ignoring | a silently wrong result | the whole program stops |

Go's own standard library panics for things like slice index out of range,
nil pointer dereference, integer divide by zero, and map writes on a `nil`
map — all bugs, not conditions a caller is expected to plan a code path
around. Reach for `panic` the same way: for states that indicate a bug, not
for ordinary failure handling (that's still what `error` is for — see the
[error-handling chapter](../02-error-handling/theory.md)).

---

## 6. `recover`: the one place a panic can be stopped

`recover()` stops an in-progress panic and returns the value that was passed
to `panic(...)` — but it only has an effect under one very specific
condition: **it must be called directly by a function invoked via a `defer`
statement.**

```go
defer func() {
    if r := recover(); r != nil {
        fmt.Println("recovered:", r)
    }
}()
panic("boom")
```

"Directly" is the load-bearing word. It's fine for the deferred call to *be*
a named function, not just a closure —

```go
func handlePanic() {
    if r := recover(); r != nil { ... } // this function IS the deferred call: works
}
defer handlePanic()
```

— but it breaks the moment `recover()` is one call **further away** from the
`defer` statement than that:

```go
func helper() {
    recover() // called FROM a deferred closure, not directly by defer: does NOT work
}
defer func() {
    helper() // the deferred function is this closure, not helper
}()
panic("boom")
```

Here `recover()` runs inside `helper`, which was called *by* the deferred
closure — one frame too deep. It returns `nil`, does nothing, and the panic
keeps unwinding right past it. `main.go`'s `recoverMustBeDirectExample` runs
both versions back to back: the direct one stops the panic and execution
continues normally; the indirect one lets the panic escape, only caught by a
*second*, correctly-direct `recover()` one level further out.

Outside of this narrow window, `recover()` is a no-op that always returns
`nil` — calling it when nothing is panicking, or calling it anywhere other
than directly inside a deferred function, has no effect.

```
                    call stack while unwinding a panic
                    ┌───────────────────────────────┐
                    │ defer func() { recover() }()   │ <- recover() called here: STOPS the panic
                    ├───────────────────────────────┤
                    │ defer helper()                 │ <- helper IS the deferred call: recover() inside it also works
                    ├───────────────────────────────┤
                    │ defer func() { helper() }()    │ <- recover() inside helper here does NOT work: one frame too deep
                    └───────────────────────────────┘
```

---

## 7. The idiomatic use: convert panic to error at a boundary

Combining §3 (a deferred closure can set a named return) with `recover()`
gives you the standard pattern for containing a panic at the edge of a
function or package, so a bug three calls deep doesn't take down the entire
caller:

```go
func safeDivide(a, b int) (result int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered from panic: %v", r)
        }
    }()
    result = a / b // panics: "integer divide by zero" when b == 0
    return result, nil
}
```

Called with `b == 0`, this doesn't crash — it returns `(0, error)` like any
other failed call. `main.go`'s `recoverAtBoundaryExample` runs it both ways.

This pattern belongs at **boundaries** — the outermost call in a goroutine,
an HTTP handler wrapping a request, a job runner around a task — not
sprinkled through ordinary code. Recovering everywhere turns real bugs into
silently swallowed failures instead of loud, fixable crashes; recovering at
one well-known boundary keeps the failure visible (as a logged error) while
stopping it from being catastrophic.

---

## 8. `recover` is per-goroutine

`defer` and `recover` are scoped to **the goroutine that's executing them.**
A `recover()` in one goroutine can only ever catch a panic unwinding through
*that same goroutine's* call stack — never a different goroutine's, and that
includes main.

### A worker goroutine can safely recover its own panic

```go
go func() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("worker recovered:", r)
        }
    }()
    panic("boom inside worker")
}()
```

This is completely safe: the deferred `recover()` lives in the same
goroutine as the `panic`, so it catches it, and nothing else in the program
is affected. `main.go`'s `recoverInWorkerGoroutineExample` shows main
carrying on afterward, none the worse for it.

### An unrecovered panic in any goroutine kills the whole process

Flip it around — a goroutine panics and **doesn't** recover itself:

```go
go func() {
    panic("boom, and nobody in this goroutine catches it")
}()
time.Sleep(time.Second)
// the process crashed already; main's own recover() (if any) never even ran
```

There is no `defer`/`recover` anywhere else — not in `main`, not in any
other goroutine — that can reach in and save it. Once a goroutine's stack
finishes unwinding without anything recovering, the Go runtime terminates the
**entire process**, immediately, regardless of what any other goroutine is
doing.

```
   main goroutine                    worker goroutine
   ───────────────                   ─────────────────
   go func() { panic(...) }()  ────► panic starts unwinding
   time.Sleep(1 * time.Second)       worker's own stack has no recover()
        │                            unwind reaches the top
        │                                    │
        │                                    ▼
        │                     runtime prints trace, kills the ENTIRE PROCESS
        ▼
   (never resumes — whole program is already gone)
```

This is why a long-lived worker goroutine (a background job processor, a
connection handler spun up per request) should almost always have its own
top-level `defer`/`recover`, exactly like §7's API-boundary pattern — without
one, a single panic anywhere in that goroutine takes the entire program down
with it, no matter how solid the rest of the codebase is.

`main.go`'s `unrecoveredGoroutinePanicCrashesProcess` demonstrates the actual
crash safely: since triggering it for real would end the demo program, it
re-executes the same binary as a child process (via a hidden internal flag),
lets *that* process crash, and prints back its captured output — a real
`panic:` trace and a non-zero exit status — proving main's own `recover()`
in the child never even fires.

---

## Quick reference

| Concept | Meaning |
| --- | --- |
| `defer f(x)` | schedules `f` to run when the surrounding function returns; `x` is evaluated now |
| defer order | LIFO — last deferred, first run |
| `defer func(){ f(x) }()` | closure form — captures the *variable* `x`, read when the closure runs |
| named return + defer | a deferred closure can read/write the named result after `return` "runs" |
| `defer` in a loop | all pile onto one stack, none run until the *function* returns, not per-iteration |
| `panic(v)` | abandons normal flow, runs deferred calls up the stack, crashes the program if nothing recovers |
| panic vs error | panic = bug / impossible state; error = expected, recoverable failure |
| `recover()` | stops an in-progress panic; returns the panicked value |
| recover's one rule | only works when called **directly** by a function invoked via `defer` |
| idiomatic recover | at a boundary (goroutine entry, request handler): convert panic into a returned `error` |
| recover scope | per-goroutine — one goroutine's recover cannot catch another goroutine's panic |
| unrecovered goroutine panic | kills the **entire process**, immediately, no matter what other goroutines are doing |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Exit past your defers

```go
defer fmt.Println("cleanup")
os.Exit(1)
```

<details>
<summary>What happens</summary>

`cleanup` **never prints**. `os.Exit` ends the process immediately, without
unwinding the stack, so no deferred calls run. The same goes for `log.Fatal`,
which calls `os.Exit(1)`. Don't use them in code that holds locks, temp files or
buffered output.

</details>

### 2. Panic with `nil`

```go
defer func() {
    r := recover()
    fmt.Printf("%T: %v\n", r, r)
}()
panic(nil)
```

<details>
<summary>What happens</summary>

It prints **`*runtime.PanicNilError: runtime error: panic called with nil
argument`**. Before Go 1.21, `recover()` returned `nil` here, which made a real
panic indistinguishable from "no panic". Now the runtime substitutes a real error.

</details>

### 3. Recover in the wrong goroutine

Put a `defer func() { recover() }()` at the top of `main`, then
`go func() { panic("boom") }()` and sleep briefly.

<details>
<summary>What happens</summary>

The whole program **crashes** with `panic: boom`. The recover in `main`
doesn't help, because `recover` only works for panics in its *own* goroutine. Every
goroutine that might panic needs its own deferred recover.

</details>
