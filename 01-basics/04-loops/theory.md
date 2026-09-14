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

Though not shown explicitly in this lesson's `main.go`, both are standard
`for`-loop control statements you'll use constantly from here on: `break`
exits the innermost loop immediately, `continue` skips straight to the next
iteration's post-clause/condition check without running the rest of the
current iteration's body. A labeled loop (`outer: for { ... break outer }`)
lets `break`/`continue` target an outer loop from inside a nested one — you'll
see this pattern used in `02-intermediate/05-select-statement`.

---

## Quick reference

| Form | Equivalent to |
| --- | --- |
| `for i := 0; i < n; i++ { }` | classic C-style for |
| `for i := range n { }` | `for i := 0; i < n; i++ { }`, Go 1.22+ |
| `for cond { }` | `while (cond) { }` |
| `for { }` | `while (true) { }` |
| `break` / `continue` | exit loop / skip to next iteration |
