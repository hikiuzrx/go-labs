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

## 5. Cases are evaluated lazily, top to bottom

A `switch` tries its cases **in source order** and stops at the first match.
Case expressions after the match are *never evaluated*, so any side effects
they would have had never happen:

```go
switch {
case check("A", false):
case check("B", true):
    fmt.Println("matched B")
case check("C", true): // never called
}
```

```
  evaluated case A
  evaluated case B
  matched B -- C is never evaluated
```

So an expression-less `switch` really is an `if`/`else if` chain with better
formatting. Put cheap or likely cases first when the case expressions are
function calls.

## 6. Type switches

A **type switch** branches on the *dynamic type* stored in an interface value:

```go
switch v := x.(type) {
case nil:
    // x is a nil interface
case int:
    return v * 2          // v is an int in this case
case string:
    return len(v)         // v is a string in this case
case error:
    return v.Error()      // an interface case: any type with Error() string
case float32, float64:
    // multi-type case: v keeps x's interface type (any)
default:
}
```

The rules that trip people up:

- In a **single-type** case, `v` has exactly that type, so you can use it
  without another assertion.
- In a **multi-type** case or `default`, `v` keeps the interface type. The
  compiler can't pick one concrete type for it.
- `case nil` matches only a **nil interface**, meaning no dynamic type at all.
  An interface holding a nil `*T` has a type, so it goes to `case *T`. That's the
  typed-nil trap from `02-intermediate/01-interfaces`.
- `fallthrough` is not allowed in a type switch.

## 7. Labels and `goto`

Go has `goto`, with guard rails that rule out the classic spaghetti:

```go
attempts := 0
again:
    attempts++
    if attempts < 3 {
        goto again
    }
```

The compiler enforces three rules, each with its own error:

| You write | Error |
|---|---|
| `goto` past a `:=` declaration | `goto done jumps over declaration of x` |
| `goto` into a `{ block }` | `goto inside jumps into block starting at …` |
| a label nothing uses | `label unused defined and not used` |

Labels are mostly used with `break` and `continue` (`01-basics/04-loops`). One
case matters a lot: inside a `for` loop, a plain `break` in a `switch` or
`select` **only leaves the switch**, not the loop. To stop the loop from
there you need `break loopLabel`. You'll see exactly that in
`02-intermediate/05-select-statement`.

## 8. Under the hood: what a `switch` compiles to

The compiler doesn't turn every `switch` into a chain of comparisons. It picks
a strategy based on the cases. You can see the result with
`GOARCH=amd64 go build -gcflags=-S main.go`. Here's what each of the four
example functions in `main.go` becomes.

**Dense integers returning constants → a lookup table** (`httpClass`).
No branches per case at all: one range check, one indexed load.

```asm
CMPQ    AX, $7                 ; digit > 7 (unsigned)? → default
JHI     default
LEAQ    main..stmp_25(SB), CX  ; address of a table of results in read-only data
MOVQ    (CX)(AX*8), AX         ; result = table[digit]
RET
```

**Dense integers doing different work → a jump table** (`opcode`). The table
holds code addresses, and one indirect jump lands on the right case:

```asm
CMPQ    AX, $7
JHI     default
LEAQ    main.opcode.jump3(SB), CX
JMP     (CX)(AX*8)             ; jump to case[op]
```

**Sparse integers → binary search** (`port`). The case values are sorted and
the compiler emits a comparison tree. It starts in the middle (`80`) rather
than with the first case you wrote (`22`), so a 1,000-case switch costs about
10 comparisons, not 1,000:

```asm
CMPQ    AX, $80     ; middle of {22, 80, 443, 5432, 6379}
...
CMPQ    AX, $22
...
CMPQ    AX, $443
```

**Strings → length first, then bytes as integers** (`command`). Comparing
lengths is free (it's in the string header), and the bytes are compared several
at a time as one integer:

```asm
CMPQ    BX, $3              ; len(s) == 3? → candidates "get", "put"
CMPW    (AX), $25959        ; first 2 bytes == 0x6567 == "ge" (little-endian)
CMPB    2(AX), $116         ; third byte == 't'
CMPQ    BX, $4              ; len(s) == 4? → "list", "head"
CMPL    (AX), $1953720684   ; 4 bytes at once == "list"
```

**Type switches** compare type pointers. `case int` is a single pointer
compare against the address of `int`'s type descriptor (`LEAQ type:int(SB)` +
`CMPQ`). An *interface* case like `case error` can't be decided that way,
because any type might implement it. It calls `runtime.interfaceSwitch`,
which caches its answers per switch statement (Go 1.22+) so repeat lookups
stay cheap.

Practical takeaways:

- **Don't reorder integer cases for speed.** The compiler sorts them, builds a
  table or a search tree, and ignores your order.
- Case order *does* matter for expression-less switches and for cases with
  function calls, because evaluation is lazy (section 5).
- A long `if`/`else if` chain over the same integer *doesn't* get this
  treatment, so prefer `switch` when you're matching one value.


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
| case evaluation | top to bottom, stops at first match (lazy) |
| `switch v := x.(type)` | `v` has the case's type; multi-type cases keep the interface type |
| `goto label` | can't jump over declarations or into blocks |
| integer `switch` | compiled to a lookup table, jump table or binary search, never a linear scan |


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
