# Structs

A struct groups named fields, each with its own type, into one unit — Go's
way of representing "a thing with several properties." This file is the
theory companion to [`main.go`](./main.go), which has a runnable example for
every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. Declaring and creating

```go
type Point struct {
    X, Y int
}
```

Creating a value can be done several ways, all shown in `main.go`:

```go
p  := Point{1, 2}        // positional — fragile, breaks silently if field order changes
p2 := Point{Y: 2, X: 3}   // keyed — order-independent, preferred
p3 := Point{X: 4}         // partial keyed — Y defaults to its zero value (0)
```

Keyed literals are the idiomatic default: a positional literal like
`Point{1, 2}` silently assigns to whatever order the fields happen to be
declared in, so if someone later reorders or inserts a field in the struct
definition, every positional literal elsewhere in the codebase now populates
the wrong fields — with no compiler error, since the types still line up.
Keyed literals (`Point{X: 3, Y: 2}`) are immune to that because they name
each field explicitly.

A struct declared with `var p Point` (no literal at all) gets its **zero
value** — every field set to *its own* type's zero value (`0` for `X` and
`Y` here), the same rule covered in `02-variables-and-types`.

## 2. Accessing and modifying fields

```go
p.X          // read
p.Y = 10     // write — same dot syntax
```

## 3. Structs are value types

Assigning a struct, or passing one to a function, **copies every field**.
There is no shared underlying data the way there is with slices or maps
(`06-arrays-and-slices`, `07-maps`) — a struct copy is a real, independent
duplicate.

```go
p4 := p
p4.X = 6
// p is unchanged — p4 has its own copy
```

`main.go` demonstrates this with a slice of structs too: `for _, pt := range
points { pt.X = 100 }` mutates nothing, because `range` copies each element
into `pt` on every iteration — the loop variable is a throwaway copy, not an
alias into the slice. To mutate in place, you have to index back into the
slice itself: `for i := range points { points[i].X *= 2 }`, which reaches
the real element rather than a copy of it.

To make a change to a struct passed into a function stick, pass a pointer
instead (`*Point`) — this is covered fully in `09-pointers`, and reused again
in `11-methods` for pointer-receiver methods. `main.go` shows the minimal
version of it directly: `pa := &p; pa.X = 5` modifies `p` through its
address, where `p4 := p; p4.X = 6` (no pointer) does not.

## 4. Why value semantics?

This is a deliberate, consistent choice, not an accident:

- **Predictability** — nothing can silently mutate your struct unless you
  explicitly hand out a pointer to it. A struct value passed around is
  guaranteed not to change underneath you.
- **Cheap for small data** — most structs are a handful of fields; copying
  them is fast and involves no garbage collector interaction, unlike
  allocating on the heap.
- **Consistency with arrays** — arrays are value types for exactly the same
  reason (`06-arrays-and-slices`). Slices and maps are the deliberate
  exception to this pattern, because they're meant to represent large,
  resizable, *shared* collections rather than small fixed bundles of data.

## 5. Storage in memory

A struct's fields sit contiguously, inline, wherever the variable itself
lives — there's no hidden pointer or separate allocation per field the way
some languages implicitly box object fields. That's exactly why copying a
struct copies real bytes: there's nothing indirect to "share" instead.
(Whether a given struct value ends up on the stack or the heap is a compiler
decision driven by escape analysis — not something to reason about yet; see
`03-advanced/11-escape-analysis-and-gc` much later in the roadmap.)

## 6. Nested structs

```go
type Address struct {
    City string
    Zip  string
}

type Person struct {
    Name    string
    Age     int
    Address Address
}

p.Address.City // chained dot access
```

Copying a `Person` copies its whole `Address` inline too — nesting doesn't
change the value semantics, it just means "copy everything" recurses one
level deeper.

## 7. Embedding (composition, not inheritance)

```go
type Animal struct {
    Name string
}

type Dog struct {
    Animal // embedded — no field name
    Breed  string
}

d := Dog{Animal: Animal{Name: "Rex"}, Breed: "Labrador"}
d.Name // "Rex" — promoted from the embedded Animal
```

Embedding a type (writing its type name with no field name of its own) gives
the outer struct direct, dot-syntax access to the embedded type's fields (and
methods, once methods enter the picture in `11-methods` and
`03-advanced/08-embedding`) — this is called **promotion**. It's important to
be clear about what this is *not*:

- There is no dynamic dispatch or overriding involved — embedding is purely
  field/method forwarding, resolved at compile time.
- `Dog` is not "a kind of" `Animal` in the type system — there's no implicit
  upcasting, and you can't pass a `Dog` where an `Animal` is expected.
- A `Dog` simply *contains* a complete, independent `Animal` value as one of
  its fields (an unnamed one); `d.Name` is really shorthand for
  `d.Animal.Name`.

This is Go's answer to "inheritance" in other languages — composition with
automatic field promotion, deliberately without the is-a relationship or
override semantics that come with class inheritance.

## 8. Comparing with `==`

Two struct values are comparable with `==` if **every** field is itself
comparable — numbers, strings, bools, and other comparable structs all
qualify; slices, maps, and functions do not (attempting to compare a struct
containing one of those is a compile error).

```go
Point{1, 2} == Point{1, 2} // true — compared field by field
```

## 9. Anonymous structs

```go
p := struct {
    X int
    Y int
}{X: 1, Y: 2}
```

A struct type doesn't need a name — useful for a one-off grouping of values
that doesn't warrant a reusable, named type declaration (a common case:
building an ad-hoc row of test-table data).

## 10. Struct tags

```go
type Person struct {
    Name string `json:"name"`
}
```

The backtick-quoted text after a field is a **struct tag** — plain string
metadata attached to the field, read via reflection by libraries that care to
look for it. It has no effect on the struct itself; `encoding/json`
(`02-intermediate/11-json-and-encoding`) is the standard-library example that
uses tags to control how a field is (de)serialized. Just knowing tags exist
and where they attach is enough for now.

---

## Quick reference

| Operation | Syntax | Notes |
| --- | --- | --- |
| Declare a type | `type P struct { X, Y int }` | |
| Keyed literal (preferred) | `P{X: 1, Y: 2}` | order-independent |
| Positional literal | `P{1, 2}` | fragile — breaks if fields reorder |
| Zero value | `var p P` | every field zero-valued |
| Copy | `p2 := p1` | full, independent field-by-field copy |
| Mutate through a pointer | `pa := &p; pa.X = 5` | needed for changes to stick across a call |
| Field/method promotion | embed a type with no field name | composition, not inheritance |
| Equality | `p1 == p2` | only if every field is comparable |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Make `Point` incomparable

Add a field `Tags []string` to `Point`, then try `p == p2` and
`map[Point]string{}`.

<details>
<summary>What happens</summary>

Two errors:
`invalid operation: p == p2 (struct containing []string cannot be compared)`
and `invalid map key type Point`. A struct is comparable only if **every** field
is, and slices aren't. Adding one field can break code anywhere the type is
compared or used as a key.

</details>

### 2. Leave out a positional field

Change `{5, 6}` in `points` to `{5}`.

<details>
<summary>What happens</summary>

`too few values in struct literal of type Point`. Positional literals must
list every field, in order, which is why keyed literals (`Point{X: 5}`) are
preferred for anything outside the package: adding a field never breaks them.

</details>

### 3. Mutate through `range`

The lesson already shows `pt.X = 100` inside `for _, pt := range points` doing
nothing. Change it to `for i := range points { pt := &points[i]; pt.X = 100 }`.

<details>
<summary>What happens</summary>

Now it sticks. The `range` value is a **copy** of each element. Taking the
address of `points[i]` gives you the real element in the backing array.

</details>
