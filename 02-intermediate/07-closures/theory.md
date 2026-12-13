# Closures in Go

A **closure** is a function value that *remembers* and can *access* variables
from the scope where it was created — even after that scope has returned. This
is the theory companion to [`main.go`](./main.go), which has a runnable example
for every section.

```bash
go run main.go
```

---

## 1. Definition & why it's possible

Two language facts make closures work in Go:

1. **Functions are first-class values** — store them in variables, pass them as
   arguments, return them from other functions.
2. A **function literal** (anonymous function) that references a variable from
   an outer scope **closes over** it — capturing the *variable itself*, not a
   snapshot of its value.

```go
func makeCounter() func() int {
    count := 0
    return func() int {   // closes over `count`
        count++
        return count
    }
}

c := makeCounter()
c(); c(); c() // 1, 2, 3 — state persists
```

`count` would normally die when `makeCounter` returns. Because the returned
function still uses it, the compiler moves it to the **heap** (escape analysis)
and keeps it alive as long as the closure exists.

---

## 2. The one rule that explains everything

> A closure captures the **variable**, not the **value**.

```go
x := 10
f := func() { fmt.Println(x) }
x = 20
f() // 20, not 10
```

The closure and the surrounding code share the *same* `x`. Changes are visible
in both directions — the closure can read *and* mutate the outer variable. Every
behavior below is a consequence of this single rule.

---

## 3. What closures are good for

| Use | Example |
| --- | --- |
| **Stateful generators** | counters, accumulators, ID generators |
| **Callbacks / higher-order funcs** | `filter`, `map`, sort comparators, `http.HandlerFunc` |
| **Encapsulation** | private state behind a function, no exported struct |
| **Deferred logic** | `defer func() { ... }()` capturing local context |

```go
func accumulator(start int) func(int) int {
    sum := start
    return func(n int) int { sum += n; return sum }
}
```

---

## 4. The classic loop-variable gotcha

Historically the #1 Go closure bug:

```go
var funcs []func()
for i := 0; i < 3; i++ {
    funcs = append(funcs, func() { fmt.Print(i) })
}
for _, f := range funcs { f() }
```

- **Go ≤ 1.21:** prints `3 3 3` — all closures captured the *same* `i`, and by
  the time they ran the loop was done (`i == 3`).
- **Go 1.22+ (you're on 1.24.6):** prints `0 1 2` — the loop variable is now a
  **fresh variable each iteration**.

The old fix — shadowing — still works and is still explicit:

```go
for i := 0; i < 3; i++ {
    i := i // new variable per iteration
    funcs = append(funcs, func() { fmt.Print(i) })
}
```

> The language change only affects *loop variables*. The rule "capture the
> variable, not the value" still governs every other case, so you must still
> understand it.

---

## 5. `defer` + closures

A deferred closure runs at function return and reads the **final** value of any
captured variable — not the value when `defer` was written:

```go
x := 1
defer func()      { fmt.Println(x) }() // prints 2 (captured by reference)
defer func(v int) { fmt.Println(v) }(x) // prints 1 (argument frozen now)
x = 2
```

Pass the value as an **argument** when you want it frozen at defer time.

---

## 6. Closures vs. structs with methods

Both bundle state + behavior. Choose based on scale:

| Prefer a closure | Prefer a struct + methods |
| --- | --- |
| One or two behaviors | Many related methods |
| State should be fully hidden | State needs fields / serialization |
| Quick callbacks, one-off generators | Reusable, named type with a clear API |

A counter is a nice closure; a bank account with deposit/withdraw/balance/history
is better as a struct.

---

## 7. Gotchas & things to remember

- **Concurrency:** if multiple goroutines call a closure that mutates a captured
  variable, that's a **data race**. Guard with a mutex or use channels.
- **`defer` timing:** captured variables are read when the deferred func runs,
  not when it's scheduled (see §5).
- **Memory:** captured variables escape to the heap and live as long as the
  closure. Usually negligible; occasionally relevant in hot loops.
- **Each call to a factory makes independent state:** two counters from
  `makeCounter()` don't share `count`.

---

## Summary

- A closure = a function value **+** the variables it references from its
  enclosing scope.
- It captures variables **by reference**, so state persists and is shared.
- Great for generators, callbacks, encapsulated state, and deferred logic.
- The `3 3 3` loop bug is fixed in Go 1.22+, but the capture-the-variable rule
  still governs everything else.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Share a captured counter across goroutines

```go
n := 0
var wg sync.WaitGroup
for range 1000 {
    wg.Add(1)
    go func() { defer wg.Done(); n++ }()
}
wg.Wait()
fmt.Println(n)
```

Then run it with `go run -race main.go`.

<details>
<summary>What happens</summary>

It often prints **less than 1000**, and `-race` reports **`WARNING: DATA RACE`**.
Every closure captures the *same* `n` by reference, and `n++` is a
read-modify-write, not one atomic step.

</details>

### 2. Defer an argument vs. defer a closure

```go
x := 1
defer fmt.Println("arg:", x)
defer func() { fmt.Println("closure:", x) }()
x = 2
```

<details>
<summary>What happens</summary>

`closure: 2` then `arg: 1`. Deferred *arguments* are evaluated when the `defer`
statement runs. A closure reads the variable when it finally executes.

</details>

### 3. A recursive closure

```go
fib := func(n int) int {
    if n < 2 { return n }
    return fib(n-1) + fib(n-2)
}
```

<details>
<summary>What happens</summary>

`undefined: fib`. With `:=`, the name doesn't exist until the right-hand side is
finished. Declare it first: `var fib func(int) int`, then `fib = func...`.

</details>
