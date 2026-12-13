# Control Flow: if/else and switch

Go's conditionals will look immediately familiar from C-family languages,
with a few deliberate simplifications: no parentheses around the condition,
no ternary operator, and a `switch` that doesn't fall through by default.
This file is the theory companion to [`main.go`](./main.go), which has a
runnable example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. Basic `if`/`else`

```go
if i > 5 {
    fmt.Println("above the average")
} else {
    fmt.Println("under the average")
}
```

The condition needs no surrounding parentheses (`if (i > 5)` would still
compile, but it's not idiomatic Go and `gofmt` won't add them for you) — but
the braces around the body are **mandatory**, even for a single statement.
There's no C-style `if (x) doThing();` without braces.

Go also has no ternary operator (`x > 5 ? a : b`). This is a deliberate
omission: the language designers considered the ternary's compactness not
worth the readability cost, and pushed everyone toward a plain `if`/`else`
(or, for the common "pick a default" case, a short helper function) instead.

## 2. The `if` init statement and its scope

```go
if j := i * 2; j > 10 {
    fmt.Println("j is greater than 10:", j)
} else {
    fmt.Println("j is less than 10:", j)
}
```

An `if` can run a short statement — almost always a `:=` declaration —
*before* the condition, separated from it by a semicolon. The variable it
declares (`j` here) is scoped to the entire `if`/`else` chain: visible in the
condition, the `if` body, and every `else`/`else if` branch, but invisible
once the chain ends.

This exists to let you compute a value used only for the check without
leaking it into the enclosing function's scope — a small but consistent
pattern you'll see again with `switch` (below) and with the comma-ok idiom in
map lookups and type assertions later in the roadmap.

## 3. `switch`

```go
switch os := runtime.GOOS; os {
case "darwin":
    fmt.Println("macOS.")
case "linux":
    fmt.Println("Linux.")
default:
    fmt.Printf("%s.\n", os)
}
```

Go's `switch` has the same init-statement-before-a-semicolon shape as `if`:
`switch os := runtime.GOOS; os` declares `os` and then switches on it, with
`os` scoped to the whole switch statement.

Two things make Go's `switch` different from C/Java's:

- **No implicit fall-through.** Each `case` runs its body and then exits the
  switch automatically — there's no need for (and in fact no way to
  accidentally forget) a `break` at the end of a case. If you genuinely want
  a case to continue into the next one, you opt in explicitly with the
  `fallthrough` keyword.
- **A `case` can list multiple values**, comma-separated (`case "linux",
  "freebsd":`), matching if the switch value equals *any* of them — no need
  to stack empty cases the way C requires for the same effect.

`switch` without any expression after it (`switch { case cond1: ...; case
cond2: ... }`) is also legal, and is effectively a cleaner-looking chain of
`if`/`else if` — each `case` holds a boolean condition instead of a value to
match.

## 4. `default`

`default` matches when no other `case` does. Unlike C, it doesn't have to be
the last case textually (though writing it last is the near-universal
convention, and what `main.go` does) — Go evaluates cases in source order and
only falls back to `default` if none matched, regardless of where `default`
sits.

---

## Quick reference

| Construct | Key behavior |
| --- | --- |
| `if cond { }` | no parens around `cond`; braces always required |
| `if init; cond { }` | `init` runs once, its vars scoped to the whole if/else chain |
| `switch v { case x: }` | no fall-through by default; multiple values per case allowed |
| `switch init; v { }` | same init-statement pattern as `if` |
| `switch { case cond: }` | expression-less switch — reads like if/else if chain |
| `fallthrough` | explicit opt-in to fall into the next case |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Use `j` after the `if`

Add `fmt.Println(j)` after the `if j := i * 2; ...` block.

<details>
<summary>What happens</summary>

`undefined: j`. A variable declared in an `if`'s short statement lives only
inside that `if`/`else` chain, which is exactly why the pattern exists.

</details>

### 2. Add `fallthrough`

Put `fallthrough` as the last line of the `case "darwin":` branch and run it on
macOS (on Linux, add it to `case "linux":` instead).

<details>
<summary>What happens</summary>

It prints **`macOS.`** *and* **`Linux.`**. `fallthrough` jumps into the next
case's body **without checking its condition**. Go's cases don't fall through
by default (unlike C), so you have to ask for it explicitly, and it is almost
never what you want.

</details>

### 3. Use a number as a condition

Change `if i > 5 {` to `if i {`.

<details>
<summary>What happens</summary>

`non-boolean condition in if statement`. There is no "truthy" in Go: `0`,
`""` and `nil` are not `false`. Conditions must be of type `bool`.

</details>
