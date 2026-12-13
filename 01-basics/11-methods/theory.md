# Methods

A method is a function with a **receiver** — an extra binding between `func`
and the method name that associates the function with a specific type. Go
has no classes, so this is the entire mechanism by which behavior gets
attached to data. This file is the theory companion to
[`main.go`](./main.go), which has a runnable example for every section
below.

Run the examples:

```bash
go run main.go
```

---

## 1. What a method actually is

```go
type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}
```

`(r Rectangle)` between `func` and `Area` is the receiver — it reads "`Area`
is a method on `Rectangle`, and inside the method body, `r` refers to the
`Rectangle` it was called on." Under the hood this is syntactic sugar: a
method is a regular function that takes the receiver as an implicit first
argument. `rect.Area()` and (conceptually) `Area(rect)` do the same work;
the dot syntax is what lets you attach behavior to a type without a class
keyword.

## 2. Value receivers vs. pointer receivers

This is the single most important distinction in this lesson, and it's a
direct extension of value-vs-pointer semantics from `09-pointers`:

```go
func (r Rectangle) Area() float64 { ... }        // value receiver: gets a COPY
func (r *Rectangle) Scale(f float64) { ... }      // pointer receiver: gets the ADDRESS
```

- A **value receiver** copies the whole struct into the method, exactly like
  passing a struct to a regular function by value. Mutating fields on `r`
  inside the method only changes the copy — `main.go`'s
  `TryScaleByValue` demonstrates this directly: it multiplies `r.Width` and
  `r.Height`, and the caller's `Rectangle` is completely unaffected
  afterward.
- A **pointer receiver** gives the method the caller's actual address.
  Mutations through it (`r.Width *= factor`, shorthand for
  `(*r).Width *= factor`) reach the original struct. `Scale` uses this to
  actually resize the caller's rectangle.

**Rule of thumb:** if *any* method on a type needs to mutate the receiver
(or the struct is large enough that copying it on every call would be
wasteful — same cost argument as `09-pointers` section 5), give **all** of
that type's methods pointer receivers, for consistency. Mixing value and
pointer receivers on the same type is legal but easy to get tripped up by,
especially at the interface-satisfaction step below.

## 3. Automatic addressing for direct calls

```go
rect := Rectangle{Width: 3, Height: 4}
rect.Scale(2) // not (&rect).Scale(2)
```

`Scale` has a pointer receiver, but `main.go` calls it as `rect.Scale(2)`,
not `(&rect).Scale(2)`. Go inserts the `&` for you automatically — but only
because `rect` is **addressable** (a local variable has a real memory
location the compiler can take the address of). This is compiler sugar for
convenience at the call site, not a rule that erases the value/pointer
distinction underneath; the method still receives a `*Rectangle`.

## 4. Addressability limits

Not every expression can have its address taken, and that directly limits
where a pointer-receiver method can be called from:

```go
rects := []Rectangle{{1, 1}, {2, 2}}
rects[0].Scale(10) // fine — indexing a slice is addressable
```

```go
// m := map[string]Rectangle{"a": {1, 1}}
// m["a"].Scale(10) // COMPILE ERROR — map values aren't addressable
```

A map value isn't addressable (see `07-maps` section 9 for why: the runtime
can move entries around internally, so Go won't hand out a stable pointer
into one) — you can't call a pointer-receiver method on `m["a"]` directly.

```go
Rectangle{5, 6}.Area()       // fine — Area has a value receiver, no address needed
(&Rectangle{5, 6}).Scale(2)  // fine — explicit & gives Scale something to point at
// Rectangle{5, 6}.Scale(2)  // COMPILE ERROR — the literal itself isn't addressable
```

A struct literal isn't addressable on its own, either — but writing `&` in
front of it (`&Rectangle{5, 6}`) explicitly creates an addressable temporary,
which is why the parenthesized form works while the bare literal doesn't.

## 5. Method sets and interfaces

The **method set** of a type is the list of methods you can call on it — and
it's the exact rule Go uses to decide whether a type satisfies an interface
(the full interface mechanics are in `02-intermediate/01-interfaces`; this is
the piece of that story that depends on receivers):

- `T`'s method set contains only methods declared with a **value** receiver.
- `*T`'s method set contains **both** value-receiver and pointer-receiver
  methods.

```go
type Shape interface {
    Area() float64
}
type Scalable interface {
    Scale(factor float64)
}

var s Shape = rect        // OK: Area has a value receiver
// var sc Scalable = rect  // COMPILE ERROR: Rectangle doesn't satisfy Scalable
var sc Scalable = &rect    // OK: *Rectangle's method set includes Scale
```

`Rectangle`'s method set is `{Area}` — `Scale` has a pointer receiver, so
it's simply not in it. `*Rectangle`'s method set is `{Area, Scale, String}`.
An interface variable can only hold a concrete type whose method set is a
**superset** of the interface's — which is exactly why `rect` (a plain
`Rectangle`) satisfies `Shape` but not `Scalable`, while `&rect` satisfies
both.

The reasoning behind excluding pointer-receiver methods from `T`'s method
set: storing a `Rectangle` value inside an interface only ever gives that
interface a *copy* — there's no original variable left to mutate, so a
pointer-receiver method called through it would have nothing sensible to
reach. Go's spec makes this a compile-time rule rather than allowing a
silently useless call.

## 6. The `Stringer` interface

```go
func (r *Rectangle) String() string {
    return fmt.Sprintf("Rectangle{%.1f x %.1f}", r.Width, r.Height)
}
```

`fmt.Println` (and friends) check, at runtime, whether a value satisfies
`fmt.Stringer` — the single-method interface `interface { String() string }`
— and call it automatically to format the value if so, instead of printing
its raw field dump. Because `String` here has a **pointer** receiver, `fmt`
only picks it up when printing a `*Rectangle` — `fmt.Println(&rect)` uses it;
`fmt.Println(rect)` (a plain value) falls back to the default `{6 8}`-style
struct formatting, since `Rectangle`'s method set doesn't include `String`.

## 7. Methods on non-struct types

```go
type Celsius float64

func (c Celsius) ToFahrenheit() float64 {
    return float64(c)*9/5 + 32
}
```

Methods aren't limited to structs — **any named type** declared in the same
package can have methods, including one built on top of a primitive type
like `float64`. This is a common pattern for small, self-documenting value
types (a `Celsius` is more meaningful in a signature than a bare `float64`),
and value receivers are the natural choice for them, since they're typically
small and immutable by convention.

---

## Quick reference

| Receiver | Gets | Mutates caller? | In method set of |
| --- | --- | --- | --- |
| `(t T)` value | a copy | no | `T` and `*T` |
| `(t *T)` pointer | the address | yes | `*T` only |

| Call site | Addressable? | Pointer-receiver method callable directly? |
| --- | --- | --- |
| local variable (`rect.Scale(2)`) | yes | yes (Go auto-takes `&`) |
| slice element (`rects[0].Scale(2)`) | yes | yes |
| map value (`m["a"].Scale(2)`) | no | no — compile error |
| struct literal (`Rectangle{}.Scale(2)`) | no | no — use `&Rectangle{}.Scale(2)` |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Drop the `&` on the interface assignment

Change `var sc Scalable = &rect` to `var sc Scalable = rect`.

<details>
<summary>What happens</summary>

`Rectangle does not implement Scalable (method Scale has pointer receiver)`.
The method set of `Rectangle` contains only value-receiver methods. `Scale`
belongs to `*Rectangle`.

</details>

### 2. Call a pointer method on a temporary

Change `(&Rectangle{5, 6}).Scale(2)` to `Rectangle{5, 6}.Scale(2)`.

<details>
<summary>What happens</summary>

`cannot call pointer method Scale on Rectangle`. The automatic `&` only works on
**addressable** values, like variables and slice elements. A composite literal
or a map element (`m["a"].Scale(2)`) isn't one.

</details>

### 3. Lose your `String()` method

Change the last print to `fmt.Println("stringer:", rect)`, without the `&`.

<details>
<summary>What happens</summary>

It prints the default `{3 4}` instead of `Rectangle{3.0 x 4.0}`. `String` is
defined on `*Rectangle`, so a plain `Rectangle` value doesn't satisfy
`fmt.Stringer`. This is the same method-set rule as challenge 1.

</details>
