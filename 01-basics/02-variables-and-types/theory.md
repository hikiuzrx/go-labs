# Variables and Types

Go is statically typed: every variable has a fixed type, known at compile
time, that never changes for the life of that variable. This file is the
theory companion to [`main.go`](./main.go), which has a runnable example for
every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. Scope

A pair of curly braces creates a scope. A variable declared inside a block is
only visible inside that block (and any nested blocks within it) — it stops
existing, as far as the compiler is concerned, the moment execution leaves
the closing `}`. `main.go`'s single top-level `func main() { ... }` block is
itself a scope; every variable it declares is local to `main` and invisible
to any other function.

Variables can also be declared at **package level**, outside any function —
those are visible to every file in the same package (see
`10-packages-and-imports` for how visibility then extends, or doesn't, across
package boundaries via capitalization).

## 2. Declaring variables

Go gives you two ways to introduce a variable, and they are not
interchangeable:

```go
var t string      // explicit form: keyword + name + type
t = "test variable"

t2 := 1            // short form: name + := + value, type inferred
```

- **`var name Type`** works anywhere (package level or function level), can
  be written without an initial value (see zero values, below), and can
  optionally carry an explicit initializer: `var t3 bool = false`.
- **`name := value`** (short variable declaration) only works **inside a
  function** — it's illegal at package level. It always needs an initial
  value, and the type is **inferred** from that value, not written out.

Both forms produce an ordinary, mutable variable — `:=` is not a `const`-like
declaration, and the "short" in the name refers only to the syntax, not to
any restriction on later reassignment (`t2 = 5` is fine after `t2 := 1`).

A subtlety worth internalizing early: once a variable's type is fixed —
whether by an explicit `var t string` or by inference through `:=` — that
type can never change. `t2 := 1` locks `t2` in as `int` for its entire
lifetime; there's no dynamic retyping.

## 3. Numeric types

Go has a deliberately explicit set of integer types, named by their exact
bit width:

```
int8, int16, int32, int64      — signed
uint8, uint16, uint32, uint64  — unsigned
int, uint                       — platform-width signed/unsigned (typically 64-bit)
```

The number is the size in bits, and it directly determines the range of
values the type can hold before overflowing. For a signed `N`-bit type, the
range is `-2^(N-1)` to `2^(N-1) - 1` — for `int8`, that's `-128` to `127` (the
asymmetry is because zero takes up one of the positive slots). An unsigned
type of the same width has no negative half, so it covers `0` to `2^N - 1`.
Assigning a value outside a type's range doesn't error at compile time in
every case, but it does wrap around — this is the kind of bug that only shows
up at runtime, so picking a type wide enough for your actual data matters.

Two extra names exist for convenience/clarity rather than introducing new
behavior:

- **`byte`** is an alias for `uint8` — used by convention wherever you're
  handling raw binary data (files, network payloads, images), because "a
  byte" is a more meaningful name there than "an unsigned 8-bit integer."
- Floating point comes in two widths: **`float32`** (less memory, roughly
  6-9 significant decimal digits of precision) and **`float64`** (more
  memory, roughly 15-17 digits) — `float64` is the default choice unless
  you have a specific reason (typically memory-constrained bulk storage) to
  reach for `float32`.

## 4. Strings, bytes, and runes

Go has no dedicated "character" type the way C has `char`. A **string** is
Go's only text type, and it's an immutable sequence of bytes (not
necessarily one byte per visible character — see `06-arrays-and-slices` for
what iterating a string with `range` actually yields, since UTF-8 characters
outside the ASCII range take more than one byte).

When you need to talk about a single unit of text, Go gives you two
different types depending on what "a character" means in context:

- **`byte`** (`uint8`) — one raw byte. Fine for ASCII text or binary data
  where 8 bits is genuinely the unit you care about.
- **`rune`** (an alias for `int32`) — one Unicode code point. Since a single
  code point can require more than 8 bits to represent, `rune` is 32 bits
  wide so it can hold any of them.

## 5. Zero values

A `var` declared without an initializer is not left in a garbage/undefined
state the way an uninitialized variable can be in C — Go always zero-fills
it, deterministically, based on its type:

| Type category | Zero value |
| --- | --- |
| numeric (`int`, `float64`, ...) | `0` (or `0.0`) |
| `string` | `""` |
| `bool` | `false` |
| pointers, slices, maps, channels, funcs, interfaces | `nil` |
| structs | every field set to *its own* zero value |

This is why `var i int` followed by using `i` immediately is always safe in
Go — `i` is guaranteed to be `0`, never uninitialized memory.

## 6. Type conversion and type inference

Go does **not** implicitly convert between numeric types, even when the
conversion would be "obviously" safe (`int` to `float64`, for instance). You
always convert explicitly, using the target type as a conversion function:
`T(v)`.

```go
var i int
var f float64 = float64(i) // explicit conversion required
```

Leaving out `float64(...)` and writing `var f float64 = i` is a compile
error — Go considers `int` and `float64` different types full stop, with no
automatic promotion, precisely so that a narrowing or precision-losing
conversion is never silent.

Type **inference** is a separate, narrower mechanism: it only decides the
type of a *new* variable from the value used to initialize it, it never
converts an existing value's type. `j := i` makes `j` an `int` because `i` is
an `int` — no conversion function needed here, because no cross-type
assignment is happening; `j` is simply typed to match what it's being
initialized from.

## 7. Constants

`const name Type = value` declares a compile-time constant. Two things
distinguish it from a `var`:

- Its value must be known at compile time (a literal, or an expression built
  purely from other constants) — never the result of a function call or
  anything computed at runtime.
- It can **never** be reassigned, anywhere, for any reason — this is enforced
  by the compiler, not just a convention.

Constants cannot be declared with `:=` — that syntax is reserved for regular,
mutable variable declarations, so `const` always needs the full `const name
Type = value` (or `const name = value`, letting the type be inferred) form.

---

## Quick reference

| Declaration | Where legal | Type | Reassignable |
| --- | --- | --- | --- |
| `var t string` | package or function scope | explicit or zero value | yes |
| `var t string = "x"` | package or function scope | explicit | yes |
| `t := "x"` | function scope only | inferred | yes |
| `const c = "x"` | package or function scope | inferred, fixed at compile time | no |

| Type | Zero value |
| --- | --- |
| numeric types | `0` |
| `string` | `""` |
| `bool` | `false` |
| pointer / slice / map / chan / func / interface | `nil` |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Overflow an `int8`

```go
var n int8 = 127
n++
fmt.Println(n)
```

Then try `var n int8 = 128`.

<details>
<summary>What happens</summary>

The first prints **`-128`**. Arithmetic on a variable silently wraps around in
two's complement, with no panic. The second doesn't compile:
`cannot use 128 (untyped int constant) as int8 value in variable declaration (overflows)`.
Constants are checked at compile time; runtime arithmetic isn't.

</details>

### 2. Mix `int` and `float64` without converting

Replace `var f float64 = float64(i)` with `var f float64 = i`.

<details>
<summary>What happens</summary>

`cannot use i (variable of type int) as float64 value`. Go has no implicit
numeric conversions, not even widening ones that can't lose data. Every
conversion is written out.

</details>

### 3. Redeclare with `:=`

Add `t2 := 2` right after `t2 := 1`.

<details>
<summary>What happens</summary>

`no new variables on left side of :=`. `:=` must introduce at least one new
name *in the current scope*. Put the second one inside `{ }` and it compiles,
because now it **shadows** the outer `t2`, which is a classic source of bugs.

</details>
