# Maps

A map is Go's built-in hash table: an unordered collection of key/value
pairs with O(1) average-case lookup, insert, and delete. This file is the
theory companion to [`main.go`](./main.go), which has a runnable example for
every section below. For a deep dive into how maps are actually implemented
at the runtime level (buckets, hashing, growth), see
[`HOW_MAPS_WORK.md`](./HOW_MAPS_WORK.md) in this same folder — this file
covers how to *use* maps correctly; that one covers what happens underneath.

Run the examples:

```bash
go run main.go
```

---

## 1. Declaring and creating a map

```go
var nilMap map[string]int      // nil map — safe to READ, panics on WRITE
empty := map[string]int{}      // non-nil, safe to read AND write
byMake := make(map[string]int) // identical to the line above
sized := make(map[string]int, 100) // pre-sized hint, reduces rehashing
scores := map[string]int{"alice": 95, "bob": 80} // literal with initial data
```

This is the one sharp edge that differs from slices: a **nil map** is safe to
*read* from (a lookup on it just returns the zero value, same as an empty
map) but **panics if you write to it** — `nilMap["x"] = 1` crashes at
runtime with "assignment to entry in nil map." A slice's nil zero value is
safe for `append`; a map's nil zero value is not safe for assignment. Always
initialize a map with `make` or a literal before writing to it.

The optional second argument to `make` (`sized` above) is a capacity *hint*,
not a hard limit — it lets the runtime pre-allocate enough buckets to avoid
repeated rehashing while you insert, but the map still grows past that hint
automatically if needed.

## 2. Inserting and updating

```go
scores["alice"] = 100
```

Go doesn't distinguish "insert" from "update" — the same assignment syntax
does both: if the key is new, it's added; if it already exists, its value is
overwritten. There's no separate `Insert`/`Update` method to choose between.

## 3. Reading, and the comma-ok idiom

```go
v := scores["alice"]     // 100
missing := scores["carol"] // 0 — carol doesn't exist, but this doesn't panic
```

Reading a key that isn't present never panics — it silently returns the zero
value for the map's value type. This is convenient, but it creates an
ambiguity: was `missing` `0` because `"carol"` maps to `0`, or because
`"carol"` isn't in the map at all? The **comma-ok idiom** resolves that:

```go
v2, ok := scores["bob"]
if ok {
    fmt.Println("bob found:", v2)
}
```

The second return value, `ok`, is `true` only if the key was actually
present. This is the same two-value pattern you'll see again for channel
receives (`02-intermediate/04-channels`) and type assertions
(`02-intermediate/01-interfaces`) — in all three, the boolean disambiguates
"a real zero-ish value" from "nothing was there." Combined with an `if`
init statement (`03-control-flow`), it's usually written as one line:

```go
if v3, ok := scores["carol"]; ok {
    // only runs if carol is present
}
```

## 4. Deleting

```go
delete(scores, "temp")
```

`delete` is a **built-in function**, not a method on the map — same pattern
as `len`, `cap`, `append`, `copy`. Deleting a key that doesn't exist is a
safe no-op; it never panics.

## 5. Iteration order is randomized

```go
for k, v := range scores {
    fmt.Printf("%s -> %d\n", k, v)
}
```

Go **deliberately** randomizes the starting point of map iteration on every
single run — this is not an implementation detail you happen to observe,
it's an intentional guarantee (enforced by the runtime, see
`HOW_MAPS_WORK.md` section 10) meant to stop code from accidentally
depending on an iteration order that was never promised in the first place.
If you need sorted output, extract the keys into a slice, sort that slice,
then look up each value — there's no shortcut around this.

`for k := range m` (key only) and `for _, v := range m` (value only,
discarding the key) are both legal narrower forms of the same iteration.

## 6. Maps are reference types

```go
func modify(m map[string]int) { m["x"] = 999 }

ref := map[string]int{"x": 1}
modify(ref)
// ref["x"] is now 999 — the function mutated the caller's map
```

Passing a map to a function does **not** copy the underlying hash table —
only the small header (pointing at the same underlying data) is copied, so
writes inside the function are visible to the caller after it returns. This
is the same reference-like behavior slices have, and stands in contrast to
struct/array value semantics (`08-structs`, `06-arrays-and-slices`).

## 7. Maps are not comparable with `==`

```go
m1 := map[string]int{"x": 1}
m2 := map[string]int{"x": 1}
// m1 == m2 is a COMPILE ERROR
reflect.DeepEqual(m1, m2) // true — the only way to compare contents
```

The only `==` comparison Go allows on a map is against the literal `nil`
(`maybeNil == nil`) — checking whether it's uninitialized. Comparing two
maps for equal *contents* requires `reflect.DeepEqual` (or, from Go 1.21,
`maps.Equal` in the standard `maps` package) — there's no operator for it.

## 8. Nested maps

```go
grades := map[string]map[string]int{
    "alice": {"math": 90, "science": 85},
}
```

A map value can itself be a map. The one gotcha: writing into a nested map
that doesn't exist yet panics, exactly like writing into any other nil map —
```go
grades["carol"]["math"] = 100 // PANICS if grades["carol"] doesn't exist yet
```
You have to allocate the inner map explicitly first:
```go
grades["carol"] = map[string]int{}
grades["carol"]["math"] = 100
```

## 9. Struct values in maps aren't addressable

```go
type Point struct{ X, Y int }
points := map[string]Point{"origin": {0, 0}}

// points["origin"].X = 5   // COMPILE ERROR — not addressable
```

A map's values aren't addressable memory the way a slice's elements are —
internally, buckets can be reorganized (rehashed, evacuated — see
`HOW_MAPS_WORK.md`) at any time, so Go refuses to hand out a stable pointer
into one. That rules out mutating a single field of a struct stored in a map
directly. Two ways around it:

- **Read-modify-write the whole value:** pull the struct out, mutate the
  copy, write the whole thing back in.
  ```go
  p := points["origin"]
  p.X = 5
  points["origin"] = p
  ```
- **Store pointers instead of values** (`map[string]*Point`): the map then
  holds addresses, and dereferencing one to mutate the pointee doesn't
  require addressing into the map's internals at all.
  ```go
  ptrPoints := map[string]*Point{"origin": {0, 0}}
  ptrPoints["origin"].X = 5 // fine
  ```

---

## Quick reference

| Operation | Syntax | Notes |
| --- | --- | --- |
| Create (empty, writable) | `make(map[K]V)` or `map[K]V{}` | |
| Create (nil, read-only) | `var m map[K]V` | writing to it panics |
| Insert/update | `m[k] = v` | same syntax for both |
| Read (safe) | `v := m[k]` | zero value if missing, never panics |
| Read + existence check | `v, ok := m[k]` | comma-ok idiom |
| Delete | `delete(m, k)` | no-op if key absent |
| Compare | `reflect.DeepEqual(m1, m2)` | `==` only works against `nil` |
| Pass to function | copies the header, not the data | mutations are visible to caller |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Write to a nil map

```go
var m map[string]int
m["a"] = 1
```

<details>
<summary>What happens</summary>

**`panic: assignment to entry in nil map`**. *Reading* a nil map is fine (you get
the zero value) and so is `len`, but writing needs a real hash table behind it.
Use `make` or a literal.

</details>

### 2. Mutate a struct field in place

With a `map[string]Point`, try `m["a"].X = 2`.

<details>
<summary>What happens</summary>

`cannot assign to struct field m["a"].X in map`. Map values aren't addressable,
because the map can move them when it grows. Read, modify, write back, or store
`*Point` instead (section 9 of this lesson).

</details>

### 3. Write from two goroutines

```go
m := map[int]int{}
var wg sync.WaitGroup
for g := range 2 {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for i := range 1_000_000 { m[i] = g }
    }()
}
wg.Wait()
```

<details>
<summary>What happens</summary>

**`fatal error: concurrent map writes`**. That's a *fatal error*, not a panic:
`recover` can't catch it. Maps aren't safe for concurrent use. Guard them with
a `sync.Mutex` (see `03-advanced/02-sync-primitives`) or use `sync.Map`.

</details>
