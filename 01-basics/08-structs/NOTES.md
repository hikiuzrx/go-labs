# Structs

## What they are
A struct groups named fields, each with its own type, into one unit — Go's way
of representing "a thing with several properties."

```go
type Point struct {
    X int
    Y int
}
```

## Creating values
```go
var p Point                 // zero value: {0 0}
p := Point{X: 3, Y: 4}      // keyed literal — preferred, order-independent
p := Point{3, 4}            // positional — fragile, breaks silently if field order changes
p := Point{X: 3}            // partial keyed — Y defaults to 0
```
Prefer keyed literals: they don't break if the struct's fields get reordered
or new ones get added.

## Accessing / modifying
```go
p.X          // read
p.Y = 10     // write, same dot syntax
```

## Structs are VALUE types
Assigning a struct or passing it to a function **copies all its fields**.
There's no shared underlying data like there is with slices/maps.

```go
p1 := Point{X: 1, Y: 2}
p2 := p1        // full copy
p2.X = 999
// p1 is still {1 2}
```

```go
func modify(pt Point) {
    pt.X = 999   // only changes the local copy
}
modify(p)        // p is unchanged after this call
```

To make a change stick, pass a pointer instead (`*Point`) — covered in
09-pointers.

## Storage in memory (brief)
A struct's fields sit contiguously, inline, wherever the variable lives — no
hidden pointer or separate allocation per field, unlike slices/maps. That's
exactly why passing a struct copies real bytes: there's nothing else to
"share." (Whether that memory ends up on the stack or heap is a compiler
detail — not something to worry about yet.)

## Nested structs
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
Copying a `Person` copies its whole `Address` inline too.

## Embedding (composition, not inheritance)
```go
type Animal struct {
    Name string
}

type Dog struct {
    Animal   // embedded — no field name
    Breed string
}

d := Dog{Animal: Animal{Name: "Rex"}, Breed: "Labrador"}
d.Name   // "Rex" — promoted from the embedded Animal
```
- No dynamic dispatch / overriding — embedding is just field forwarding.
- `Dog` is not "a kind of" `Animal` in the type system — no implicit upcasting.
- `Dog` just contains a complete, independent `Animal` value.

## Comparing with `==`
Structs are comparable if every field is comparable (numbers, strings, bools,
comparable structs — not slices/maps/functions):
```go
Point{1, 2} == Point{1, 2} // true, field-by-field
```

## Anonymous structs
```go
p := struct {
    X int
    Y int
}{X: 1, Y: 2}
```
Handy for one-off groupings with no reusable name.

## Struct tags (just know they exist)
```go
type Person struct {
    Name string `json:"name"`
}
```
Metadata read by libraries like `encoding/json` — not needed to understand
structs themselves.

## Why value semantics?
- **Predictability** — nothing can silently mutate your struct unless you
  hand out a pointer.
- **Cheap for small data** — most structs are small; copying a few fields is
  fast, no GC involvement.
- **Consistency** — arrays are value types too, for the same reason. Slices
  and maps are the deliberate exception because they represent large,
  resizable, shared collections.
