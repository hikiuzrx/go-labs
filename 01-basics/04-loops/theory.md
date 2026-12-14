# Loops

Go has exactly one looping keyword: `for`. There is no `while`, no
`do`/`while`, no `until` — every kind of loop other languages spread across
several keywords is a different *shape* of the same `for` statement in Go.
This file is the theory companion to [`main.go`](./main.go), which has a
runnable example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. The classic three-part `for`

```go
for i := 0; i < 10; i++ {
    sum = sum * i
}
```

Same three parts as C's `for` — init; condition; post — but with no
parentheses around them (same rule as `if`/`switch`: parens are legal but not
idiomatic, and braces are mandatory). `i` is declared by the init clause and
scoped to the loop body only; it doesn't leak into the surrounding function.

## 2. Range-over-integer (Go 1.22+)

```go
for i := range 10 {
    fmt.Println(i)
}
```

`range` over a plain integer `n` iterates `i` from `0` to `n-1` — a newer,
more concise alternative to `for i := 0; i < n; i++` when you don't need a
custom start value or step. This is the same `range` keyword used to iterate
slices, maps, channels, and strings elsewhere in this roadmap
(`06-arrays-and-slices`, `07-maps`); ranging over an integer is the simplest
case of it. If you don't need the index at all, `range` still works with the
value discarded implicitly by omitting the variable: `for range 10 { ... }`.

## 3. Omitting the init clause — the "while" shape

```go
sum = 1
for ; sum < 100; {
    sum++
}
```

Any of the three clauses in a classic `for` can be left empty. Dropping the
init clause and keeping only the condition is how Go expresses what other
languages spell `while`. Once you drop *all three* semicolons along with
their clauses, you're left with just:

```go
for sum < 100 {
    sum++
}
```

which is the idiomatic way to write this — the semicolons in the snippet
above are only needed when at least one of init/post is still present. A
bare `for condition { }`, with no semicolons at all, **is** Go's while loop;
there's no separate keyword for it because none is needed.

## 4. Infinite loop

Dropping the condition too — `for { ... }` — loops forever, relying on a
`break`, `return`, or `os.Exit` somewhere inside the body to end it. This is
the standard shape for a server's accept loop, a worker pulling off a queue,
or anything meant to run until externally told to stop.

## 5. `break` and `continue`

Both are standard `for`-loop control statements you'll use constantly from
here on (`main.go` demonstrates them in `labeledLoops`): `break`
exits the innermost loop immediately, `continue` skips straight to the next
iteration's post-clause/condition check without running the rest of the
current iteration's body. A labeled loop (`outer: for { ... break outer }`)
lets `break`/`continue` target an outer loop from inside a nested one — you'll
see this pattern used in `02-intermediate/05-select-statement`.

## 6. `range` evaluates its expression once

The expression after `range` is evaluated **a single time, before the first
iteration**, and that has consequences that surprise people:

```go
arr := [3]int{1, 2, 3}
for i, v := range arr {   // ranges over a COPY of arr
    arr[2] = 100
    if i == 2 { fmt.Println(v) } // 3
}

for i, v := range &arr {  // ranges over arr itself, through the pointer
    arr[2] = 100
    if i == 2 { fmt.Println(v) } // 100
}
```

- **An array is a value**, so `range arr` copies all of it up front (for a
  `[1<<20]int`, that's 8 MB copied before the loop starts). `range &arr` or
  `range arr[:]` iterate the original instead.
- **A slice's length is fixed at the start.** Appending inside the loop doesn't
  add iterations:

  ```go
  s := []int{1, 2, 3}
  for range s { s = append(s, 0) } // runs 3 times; len(s) ends at 6
  ```

- **`v` is a copy of each element**, never a reference to it. That's why
  `for _, pt := range points { pt.X = 100 }` changes nothing
  (`01-basics/08-structs`).

## 7. Ranging over a string decodes UTF-8

`range` over a string doesn't hand you bytes. It **decodes UTF-8 as it goes**:
the index is the *byte offset* where each character starts, and the value is a
`rune` (a Unicode code point).

```go
for i, r := range "a\xffé" {
    fmt.Printf("byte %d: %q  ", i, r)
}
// byte 0: 'a'  byte 1: '�'  byte 2: 'é'
```

`len("a\xffé")` is **4**: `é` takes two bytes, so there's no "byte 3" in the
output. An invalid byte (`\xff`) never panics. It decodes as `U+FFFD`, the
replacement character, and advances by exactly one byte. If you want raw
bytes, index instead: `for i := 0; i < len(s); i++ { s[i] }`.

## 8. One loop variable per iteration (Go 1.22)

Until Go 1.22, a `for` loop had **one** variable `i` shared by every iteration.
Anything that captured `&i` or closed over `i` saw the final value:

```go
var prints []func()
for i := 0; i < 3; i++ {
    prints = append(prints, func() { fmt.Print(i, " ") })
}
for _, p := range prints { p() }
```

The same file prints different things depending on the `go` line in `go.mod`:

```
go 1.21  →  3 3 3
go 1.22  →  0 1 2
```

Since 1.22, **each iteration gets a fresh copy** of the loop variable. In a
three-clause loop, the new copy is made at the start of each iteration from the
previous one, and then the post statement (`i++`) runs on it. The change is
tied to the module's `go` version, not the toolchain, so upgrading your Go
installation can never silently change the behaviour of an old module.

It isn't expensive. The compiler only creates real per-iteration variables
when something can observe the difference, and it will tell you when it does:

```bash
$ go build -gcflags=-d=loopvar=2 .
./main.go:7:6: loop variable i now per-iteration, stack-allocated
```

That becomes `heap-allocated` when a closure capturing `i` outlives the
function. Loops that never capture their variable compile exactly as before.
For the closure side of this story, see `02-intermediate/07-closures`.

## 9. Range over functions: iterators (Go 1.23)

`range` works over slices, arrays, strings, maps, channels, integers, and
since Go 1.23, **functions**. That last one is how Go does custom iterators:

```go
// package iter
type Seq[V any] func(yield func(V) bool)
type Seq2[K, V any] func(yield func(K, V) bool)
```

An iterator is just a function that calls `yield` once per value. Here's
`countdown` from `main.go`, with its trace when the loop breaks at 3:

```go
func countdown(n int) iter.Seq[int] {
    return func(yield func(int) bool) {
        for i := n; i > 0; i-- {
            if !yield(i) {
                return // the loop body did `break`: stop and clean up
            }
        }
    }
}

for v := range countdown(5) {
    if v == 3 { break }
}
```

```
  iterator: yielding 5
  loop body got 5
  iterator: yielding 4
  loop body got 4
  iterator: yielding 3
  loop body got 3
  iterator: consumer broke out, cleaning up
```

**What the compiler does:** it turns the loop body into the `yield` function
and calls `countdown(5)` with it. Each `yield(i)` runs one iteration of the
body. `continue` becomes "return `true` from yield", and `break` becomes "return
`false`". `return`, `goto` or a labeled `break` out of the body are handled
with hidden state the compiler adds around the call, so the loop still *reads*
like an ordinary loop.

**The contract:** once `yield` returns `false`, the iterator must stop. An
iterator that ignores it and calls `yield` again is a bug that the runtime
catches:

```
panic: runtime error: range function continued iteration after function for loop body returned false
```

The standard library is built around these types. `maps.Keys(m)` and
`slices.Values(s)` return iterators, and functions like `slices.Sorted` and
`slices.Collect` consume them:

```go
for _, name := range slices.Sorted(maps.Keys(ages)) { ... } // deterministic order
```

When you need to *pull* values one at a time instead (to merge two sequences,
say), `iter.Pull` converts a push iterator into a `next()` function.

## 10. Under the hood: bounds checks

Every `s[i]` in Go is bounds-checked: if `i` is out of range you get a panic,
not memory corruption. The check costs a compare and a branch, so the compiler
removes it whenever it can **prove** the index is in range. You can ask it
which checks survived:

```go
func sumRange(s []int) (t int) {
    for _, v := range s { t += v }        // no check: range can't go out of bounds
    return
}

func sumIndex(s []int, n int) (t int) {
    for i := 0; i < n; i++ { t += s[i] }  // n could be > len(s)
    return
}
```

```bash
$ go build -gcflags=-d=ssa/check_bce/debug=1 .
./main.go:12:9: Found IsInBounds
```

Only `sumIndex` keeps its check. Rewrite its condition as `i < len(s)` and the
compiler proves the bound itself, and the check disappears. This is one more
reason `range` is the idiomatic default: it's clearer *and* it gives the
optimizer a guarantee for free.


---

## Quick reference

| Form | Equivalent to |
| --- | --- |
| `for i := 0; i < n; i++ { }` | classic C-style for |
| `for i := range n { }` | `for i := 0; i < n; i++ { }`, Go 1.22+ |
| `for cond { }` | `while (cond) { }` |
| `for { }` | `while (true) { }` |
| `break` / `continue` | exit loop / skip to next iteration |
| `break label` / `continue label` | target an outer loop by name |
| `for i, v := range arr` | ranges over a **copy** of the array; use `&arr` to avoid it |
| `for i, r := range str` | `i` = byte offset, `r` = decoded rune |
| `for v := range seq` | `seq` is an `iter.Seq[V]`, Go 1.23+ |
| loop variables | one fresh copy **per iteration** since Go 1.22 |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Explain the zero

Before touching anything: the first loop in `main.go` prints `0`. Why?

<details>
<summary>What happens</summary>

There are two reasons, and either one alone would do it. `sum` starts at `0`, and
`0 * anything` is `0`. And `i` starts at `0`, so the first iteration multiplies by
zero anyway. To compute 9! you'd need `product := 1` and `i := 1`. A bug like this
compiles cleanly, runs, and returns a plausible-looking number.

</details>

### 2. Make an infinite loop

Change the last loop to `for { sum++ }`.

<details>
<summary>What happens</summary>

The program never exits (stop it with <kbd>Ctrl</kbd>+<kbd>C</kbd>). `for` with
no condition is `while (true)`. In real code, a loop like this always contains
a `break`, a `return`, or a channel receive that eventually ends it.

</details>

### 3. Break out of a nested loop

Write two nested `for` loops and try to leave **both** from the inner one when
`i*j == 6`.

<details>
<summary>What happens</summary>

A bare `break` only leaves the inner loop, so the outer one keeps going. Label
the outer loop (`outer: for ...`) and use `break outer`. Labels are how Go
avoids needing `goto` or flag variables for this.

</details>
