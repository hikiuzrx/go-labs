# Pointers

A pointer is a value that holds the *address* of another value, rather than
the value itself. Go has pointers but, deliberately, no pointer arithmetic —
you get indirection without the class of bugs C-style pointer math invites.
This file is the theory companion to [`main.go`](./main.go), which has a
runnable example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. `&` and `*`: two operators, opposite directions

```go
x := 42
p := &x // "give me the address where x lives" -> p is of type *int

fmt.Println(x)  // 42        — the value itself
fmt.Println(p)  // 0xc0000...— a memory address
fmt.Println(*p) // 42        — dereference: "what's stored at address p?"
```

- **`&x`** (address-of) produces a pointer *to* `x`. If `x` has type `T`,
  `&x` has type `*T` — "pointer to `T`."
- **`*p`** (dereference), applied to a pointer, gives you back the value
  stored at that address. It's the inverse operation of `&`.

Once you have `p := &x`, `*p` and `x` are two different ways to name the
**same memory**. Writing through one is visible through the other:

```go
*p = 100
fmt.Println(x) // 100 — x changed too, because *p IS x's memory
```

## 2. Zero value: `nil`

An uninitialized pointer's zero value is `nil` — "points at nothing," not an
address of `0` in any usable sense. `var np *int` gives you a `nil` `*int`;
`np == nil` is `true`.

## 3. The most common pointer bug: dereferencing `nil`

```go
var np *int
fmt.Println(*np) // panics: invalid memory address or nil pointer dereference
```

Dereferencing a `nil` pointer is a runtime panic, not a silently wrong read —
Go has no concept of a null-but-dereferenceable pointer the way C's undefined
behavior can produce garbage instead of a crash. `main.go` demonstrates
recovering from this specific panic with `defer`/`recover`
(`02-intermediate/06-defer-panic-recover` covers that mechanism in full); the
point here is just that this panic is *the* pointer bug to know by name, since
you'll hit it long before you hit anything more exotic.

## 4. Use case 1: mutation through a function call

```go
func double(n *int) {
    *n = *n * 2
}

n := 5
double(&n)
fmt.Println(n) // 10
```

Go passes everything by value — a function normally receives a *copy* of
its argument, so mutating a plain `int` parameter inside a function never
affects the caller's variable (see `modifyByValue` in `main.go`, which
receives a `Point` copy and mutates it uselessly). Passing a **pointer**
gives the function the caller's actual address, so writes through `*n`
reach the original variable. This is the primary reason pointers exist in
everyday Go code: it's the mechanism for "let this function change my
variable."

```go
func modifyByPointer(pt *Point) {
    pt.X = 999 // shorthand for (*pt).X = 999 — Go dereferences automatically
                // for struct field access through a pointer
}
```

Note the syntax convenience: `pt.X`, not `(*pt).X`, works directly on a
struct pointer — Go inserts the dereference for you for field access (and
method calls, see `11-methods`), so you don't need to sprinkle `*` around
every field access on a pointer.

## 5. Use case 2: avoiding an expensive copy

```go
type BigStruct struct {
    Data [1000]int
}

func process(b *BigStruct) {
    b.Data[0] = 1 // mutating through the pointer, not a copy
}
```

Passing a `BigStruct` by value would copy all 1000 `int`s (8000 bytes on a
64-bit platform) on every call. Passing `*BigStruct` copies only the pointer
itself — 8 bytes, regardless of how large the pointed-to struct is. This
matters increasingly as the size of what you're passing grows; for small
structs (a couple of `int` fields) the copy cost is negligible and passing by
value is often simpler and just as fast.

## 6. No pointer arithmetic

```go
// p = p + 1   // COMPILE ERROR — not legal Go
```

Unlike C, you cannot add an integer to a pointer to "walk" to a neighboring
address. This is a deliberate safety choice: Go pointers can only ever point
at a value that legitimately exists (something `&`-taken, or returned from
`new`/`make`), never at arbitrary computed addresses — which is also part of
what makes Go's garbage collector able to reliably track every live pointer.
If you need to walk through a sequence of values, that's exactly what a slice
and indexing are for (`06-arrays-and-slices`).

## 7. `new()`

```go
np2 := new(int) // equivalent to: x := 0; p := &x
*np2 = 5
```

`new(T)` allocates a zeroed value of type `T` and returns a pointer to it —
`new(int)` gives you a `*int` pointing at a freshly zeroed `int`. For structs,
`new(Point)` is equivalent to `&Point{}`, but `&Point{}` is the far more
common, idiomatic spelling in real Go code; `new` shows up rarely once you're
past the basics.

## 8. Pointer to pointer

```go
y := 5
py := &y   // *int
ppy := &py // **int
**ppy      // dereference twice to get back to y
```

Legal, and occasionally useful for things like swapping what an outer
variable's pointer points at from inside a function — but genuinely rare in
everyday Go. Worth recognizing the syntax if you ever encounter it rather
than something to reach for by default.

## 9. Comparing pointers

```go
a, b := 5, 5
pa1, pa2, pb := &a, &a, &b

pa1 == pa2   // true  — same address (both point at a)
pa1 == pb    // false — different variables, different addresses
*pa1 == *pb  // true  — the pointed-to VALUES happen to be equal
```

`==` on pointers compares **addresses**, not the values stored at those
addresses. Two pointers to two separate variables that happen to hold equal
values are still unequal pointers — to compare the underlying values, you
have to dereference both sides first.

---

## Quick reference

| Expression | Meaning |
| --- | --- |
| `&x` | address of `x` — produces a `*T` from a `T` |
| `*p` | dereference `p` — the value stored at that address |
| `pt.X` on a `*Point` | auto-dereferenced field access, no explicit `*` needed |
| `var p *T` | zero value is `nil` |
| `*nilPointer` | panics: nil pointer dereference |
| `new(T)` | allocates a zeroed `T`, returns `*T` |
| `p1 == p2` | compares addresses, not pointed-to values |
| pointer arithmetic (`p + 1`) | not legal in Go |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Remove the safety net

Delete the `defer func() { ... recover() ... }()` around `*np`.

<details>
<summary>What happens</summary>

The program crashes with **`panic: runtime error: invalid memory address or nil
pointer dereference`** and a goroutine stack trace, exit status 2. The
`recover` was the only thing turning it into a printed message.

</details>

### 2. Return the address of a local

```go
func newPoint() *Point {
    p := Point{1, 2}
    return &p
}
```

In C this is a dangling-pointer bug. Predict, then run `go build -gcflags=-m`.

<details>
<summary>What happens</summary>

It works perfectly, and the compiler reports **`moved to heap: p`**. Escape
analysis sees that `p` outlives the function and allocates it on the
garbage-collected heap. Returning `&local` is idiomatic Go.

</details>

### 3. Pointer arithmetic

Try `p++` on the `p := &x` from the top of `main`.

<details>
<summary>What happens</summary>

`invalid operation: p++ (non-numeric type *int)`. Go pointers can't be moved
around memory; that's what makes them safe to garbage-collect. If you truly
need it, there's `unsafe`, and the name is a warning.

</details>
