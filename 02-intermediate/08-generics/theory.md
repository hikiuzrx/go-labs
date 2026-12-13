# Generics in Go

**Generics** (added in Go 1.18) let you write functions and types that work
over many concrete types while the compiler still checks everything at
**compile time** — no `interface{}`, no type assertions, no runtime boxing
overhead. This is the theory companion to [`main.go`](./main.go), which has a
runnable example for every section.

```bash
go run main.go
```

---

## 1. Why generics exist

Before Go 1.18, you had two options for "write this once, use it for many
types":

1. **Duplicate the code** per type (`IntMin`, `Float64Min`, `StringMin`, ...).
2. **Use `interface{}`** and type-assert inside — you lose compile-time type
   safety, and every call pays for a runtime type check / allocation.

Generics give a third option: one definition, checked and specialized per
type by the compiler.

```go
func Min[T cmp.Ordered](a, b T) T {
    if a < b { return a }
    return b
}
```

`T` is a **type parameter**. `cmp.Ordered` is its **constraint** — the set of
types allowed to stand in for `T`. The compiler rejects `Min(true, false)` at
compile time because `bool` isn't `Ordered`; with `interface{}`, that same bug
would only surface at runtime.

---

## 2. Constraints: controlling what a type parameter can do

A constraint is just an interface that lists the type set (and/or methods)
`T` must satisfy.

| Constraint | Meaning |
| --- | --- |
| `any` | no restriction — but then you can only do what *every* type supports (assign, pass around); no `+`, `<`, arithmetic |
| `comparable` | supports `==` / `!=` — required for map keys |
| `int \| float64` (union) | `T` must be exactly one of these — unlocks their shared operators |
| `~int \| ~float64` | same, but also matches any **named type whose underlying type** is `int`/`float64` (e.g. `type Meters float64`) |
| `cmp.Ordered` (stdlib `cmp` package) | ready-made constraint for everything supporting `<`, `<=`, `>`, `>=` |

```go
type Number interface {
    ~int | ~float64
}

func Sum[T Number](values []T) T {
    var total T
    for _, v := range values { total += v }
    return total
}
```

Without the `~`, a distinct named type like `Meters` would **not** satisfy
`int | float64` — the union lists exact types, not underlying types.

---

## 3. Real-world use cases

### 3.1 Generic containers (Stack, Cache)

The classic motivating case: a container's logic doesn't care about the
element type, so write it once.

```go
type Stack[T any] struct { items []T }
func (s *Stack[T]) Push(v T)       { s.items = append(s.items, v) }
func (s *Stack[T]) Pop() (T, bool) { /* ... */ }
```

A `Cache[K comparable, V any]` needs **two** type parameters: `K` must be
`comparable` because it's a map key; `V` can be `any` since map values have no
such restriction.

### 3.2 Data pipelines: Map / Filter / Reduce

These are *the* textbook generics use case because the shape of the operation
never changes — only the element type and the function passed in do:

```go
func Map[T, R any](in []T, fn func(T) R) []R
func Filter[T any](in []T, keep func(T) bool) []T
func Reduce[T, R any](in []T, initial R, fn func(acc R, v T) R) R
```

`Map` needs two type parameters because the input and output element types
can legitimately differ (e.g. `[]int` → `[]string`).

### 3.3 Repository / DAO pattern

```go
type Repository[T any] struct { items []T }
func (r *Repository[T]) Save(item T) { r.items = append(r.items, item) }
func (r *Repository[T]) GetAll() []T { return r.items }
```

One implementation serves `Repository[User]`, `Repository[Order]`,
`Repository[string]` — no per-entity boilerplate, and `Save` only accepts the
right type (unlike `Repository` built on `interface{}`).

### 3.4 Compile-time generics + runtime interfaces, together

Generics and interfaces aren't rivals — they compose. A type parameter can be
constrained *by* an interface, so the generic function is picked at compile
time, while the method call inside it still dispatches dynamically:

```go
type Shape interface{ Area() float64 }

func TotalArea[T Shape](shapes []T) float64 {
    var total float64
    for _, s := range shapes { total += s.Area() } // ordinary interface dispatch
    return total
}
```

`TotalArea[Circle]` and `TotalArea[Square]` are two compiler-generated
specializations, but each still calls `Area()` through the interface method
set.

---

## 4. Monomorphization: how the compiler implements this

When you call a generic function with a concrete type, the compiler generates
a **specialized version** of that function for that type — this is called
monomorphization.

```go
func Identity[T any](v T) T { return v }

Identity(1)       // compiler emits an int-specialized version
Identity("hello") // compiler emits a string-specialized version
```

Consequences:

- **Performance:** calls are direct, no interface indirection or dynamic
  dispatch — comparable to hand-written per-type code.
- **Binary size:** every distinct type instantiated adds a specialized copy.
  A generic function called with 20 different types is heavier in the binary
  than one called with 2.
- **Compile time:** more instantiations mean more code for the compiler to
  generate and optimize.

---

## 5. Generics vs. interfaces — when to use which

| Use **generics** when... | Use **interfaces** when... |
| --- | --- |
| You want compile-time type safety with no runtime cost | You need runtime polymorphism (the concrete type is chosen dynamically) |
| The same algorithm/structure applies to many types, unchanged | Different types need genuinely different *behavior* behind one contract |
| You're writing containers, pipelines (Map/Filter/Reduce), or type-safe wrappers | You want to add new implementations later without touching existing code |
| The type is known at compile time | You need type switches, reflection, or dynamic dispatch |

Trade-offs to keep in mind:

- **Readability:** a function generic over 3+ type parameters with layered
  constraints is often harder to read than an interface-based equivalent.
  Prefer splitting into smaller, concrete helpers over one "does everything"
  generic function.
- **Binary size:** each concrete instantiation is a copy in the binary;
  interfaces have one shared implementation.
- **No operator overloading:** generics don't grant new operators. A
  constraint like `Number` only works because `int`/`float64` already support
  `+`. A struct like `Money` still needs an explicit `AddMoney(a, b Money)
  Money` function — `a + b` never compiles for a struct, generic or not.

---

## 6. Gotchas & things to remember

- **`~T` matters** when you want named types (based on a builtin) to satisfy
  a constraint — plain unions (`int | float64`) only match those exact types.
- **`comparable` ≠ `cmp.Ordered`.** `comparable` only guarantees `==`/`!=`
  (needed for map keys); `cmp.Ordered` guarantees `<`, `<=`, `>`, `>=`.
- **Two type parameters are common**, not exotic — anything keyed (`Cache[K,
  V]`) or transforming (`Map[T, R]`) needs them.
- **Generics ≠ runtime polymorphism.** `T` is resolved at compile time; if you
  need to swap behavior at runtime based on a value you don't know until then,
  that's an interface, not a type parameter.
- **Don't over-abstract.** If a function only ever needs to work on `int` and
  `float64`, a small union constraint is fine — reaching for `any` plus
  reflection, or a constraint with five clauses, usually signals it should be
  simplified or split.

---

## Summary

- Generics add **compile-time** polymorphism: type-safe, reusable code with
  no boxing or assertion overhead.
- **Constraints** (`any`, `comparable`, unions, `~T`, `cmp.Ordered`, custom
  interfaces) define what operations a type parameter supports.
- The best real-world fits are **containers**, **Map/Filter/Reduce
  pipelines**, and **repository-style wrappers** — anywhere the *shape* of
  the code is identical across types.
- Generics and interfaces **compose**: a type parameter can be constrained by
  an interface, giving compile-time selection with runtime dispatch inside.
- They don't replace interfaces (no runtime polymorphism) and don't add
  operator overloading — know the boundaries before reaching for `[T any]`.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Order something unorderable

Call `Min(User{Name: "a"}, User{Name: "b"})`.

<details>
<summary>What happens</summary>

`User does not satisfy cmp.Ordered (User missing in ~int | ~int8 | … | ~string)`.
The constraint is checked at compile time, and the error spells out the
whole type set. There's no runtime surprise and no `interface{}` casting.

</details>

### 2. Remove a `~`

Change `Number` to `int | float64`, then call `Sum` on a
`[]Celsius` where `type Celsius float64`.

<details>
<summary>What happens</summary>

`Celsius does not satisfy Number (possibly missing ~ for float64 in Number)`.
Without `~`, the constraint accepts *exactly* `float64`. With it, any type whose
*underlying* type is `float64` qualifies. The compiler even suggests the fix.

</details>

### 3. Mix the type argument

Try `Add(1, 2.5)`, then `a := 1; Add(a, 2.5)`.

<details>
<summary>What happens</summary>

The first **works** and returns `3.5`: both are untyped constants, so
inference picks `float64`. The second fails with
`cannot use 2.5 (untyped float constant) as int value in argument to Add (truncated)`.
`a` already fixed `T = int`. One `T` means one type for every argument.

</details>
