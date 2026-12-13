# Reflection: Inspecting Types and Values at Runtime

> **Source:** this lesson's mental model comes from Rob Pike's
> ["The Laws of Reflection"](https://go.dev/blog/laws-of-reflection) (The Go
> Blog, 2011) — the canonical explanation of why `reflect` is shaped the way
> it is. Sections 1, 2, and 5 below are this repo's working-through of its
> three laws; §9 restates them directly.

Go is statically typed — the compiler knows every variable's type before the
program runs, and almost all of the language (methods, struct fields,
interface satisfaction) is resolved at compile time. Reflection, the
`reflect` package, is the deliberate escape hatch from that: code that
receives a value only as `any` (`interface{}`) and needs to ask, *while the
program is running*, "what type is this, what fields does it have, can I
change them, can I call this method on it?" It's how `encoding/json`,
`encoding/xml`, `fmt.Println`, ORMs, dependency-injection containers, and
struct validators all work on types they were never compiled against — and
it's slower and less safe than code that names its types directly, which is
why idiomatic Go reaches for it only when there's genuinely no other way to
express "operate on any struct" ahead of time.

## 1. Why reflection is possible at all: the interface value

Every `interface{}` value in Go is really a pair, carried together wherever
the value goes:

```
  any value  ──►  ┌─────────────┬─────────────┐
                  │  *type      │  *data      │
                  │ (what kind  │ (pointer to │
                  │  of thing)  │  the actual │
                  │             │  value)     │
                  └─────────────┴─────────────┘
```

Assigning a concrete value to an `any` doesn't erase its type the way, say,
a C `void*` would — the runtime keeps a pointer to that type's descriptor
(the same metadata the compiler generates for every named type) glued to the
value. `reflect.TypeOf` and `reflect.ValueOf` are nothing more exotic than
functions that unpack that pair and hand back a usable Go value for each
half:

```go
var x int = 42
var i any = x        // i now carries (type=int, data=42)

t := reflect.TypeOf(i)   // reads the type half  -> int
v := reflect.ValueOf(i)  // reads the value half  -> 42
```

This is also exactly why reflection *starts* from `any`: there is no
`reflect.TypeOf` overload for a concrete `int` that skips the interface
conversion — passing `x` into a function expecting `any` is the interface
conversion, and it's what makes the type descriptor available to inspect in
the first place.

## 2. The two entry points: `Type` and `Value`

`reflect.Type` answers questions about the *shape* — name, kind, fields,
methods — without needing any particular instance. `reflect.Value` wraps one
*specific* value of that shape and lets you read (and sometimes write) it.

```go
type User struct {
    Name string
    Age  int
}

u := User{Name: "Ada", Age: 30}

t := reflect.TypeOf(u)   // reflect.Type:  "User", Struct
v := reflect.ValueOf(u)  // reflect.Value: {Name:Ada Age:30}

fmt.Println(t.Name(), t.Kind())   // User struct
fmt.Println(v.Field(0), v.Field(1)) // Ada 30
```

Every `reflect.Value` also exposes its own type via `v.Type()`, and every
non-nil interface value's `Type` and `Value` agree with each other — they're
just two different views onto the same pair described in §1.

## 3. `Kind` vs `Type` — the distinction that trips people up first

`Type` identifies a *specific named type* (`User`, `MyInt`, `time.Duration`).
`Kind` identifies which of Go's ~26 built-in shapes that type is built out
of (`Struct`, `Int`, `Slice`, `Map`, `Ptr`, ...). Two completely unrelated
named types can share a `Kind`:

```go
type MyInt int

var m MyInt = 5
t := reflect.TypeOf(m)

t.Name()   // "MyInt"
t.Kind()   // reflect.Int  — same Kind as a plain `int`
```

Code that reflects generically almost always has to switch on `Kind`, not
`Type` — there's no way to enumerate every named type a caller might pass,
but there are a fixed, small number of `Kind`s, and a `switch` over
`v.Kind()` is how `encoding/json`, `fmt`, and every other stdlib reflector
handles arbitrary input without knowing the concrete types in advance:

```go
switch v.Kind() {
case reflect.Struct:
    // walk v.NumField() fields
case reflect.Slice, reflect.Array:
    // walk v.Len() elements
case reflect.Map:
    // walk v.MapKeys()
case reflect.Ptr:
    // recurse on v.Elem()
default:
    // a scalar — Int, String, Bool, Float64, ...
}
```

## 4. Walking a struct: fields, tags, and `encoding/json`'s actual job

A struct's fields are reachable from its `Type` (for metadata: name, tag,
exported-ness) and, in parallel, from its `Value` (for the field's actual
data), always at the same index:

```go
t := reflect.TypeOf(u)
v := reflect.ValueOf(u)

for i := 0; i < t.NumField(); i++ {
    field := t.Field(i)          // reflect.StructField — metadata
    value := v.Field(i)          // reflect.Value — the data

    tag := field.Tag.Get("json") // struct tags are just a string reflect parses for you
    fmt.Printf("%s (json:%q) = %v\n", field.Name, tag, value)
}
```

This loop *is*, in miniature, what `json.Marshal` does to every struct it's
handed: for each field, read the `json:"..."` tag to decide the output key
(or skip the field entirely on `json:"-"`), read the field's `Kind` to decide
how to encode its value, and recurse if that value is itself a struct,
slice, or map. `encoding/json` never sees your struct's Go source — struct
tags are ordinary string literals stored in the compiled type descriptor
(§1's "type half"), and `StructField.Tag.Get` is just a small
space-separated-key:"value" parser reading that string back out. This is
the whole reason struct tags exist as a language feature at all: they're a
way to attach metadata a reflector can read, with zero cost for code that
never reflects.

**Unexported fields are visible, but not touchable.** `t.NumField()` and
`t.Field(i)` see every field, exported or not — `Field(i).Name` happily
returns `age` for a lowercase field. But `v.Field(i).Interface()` on an
unexported field panics ("reflect: reflect.Value.Interface: cannot return
value obtained by accessing unexported field"), and `CanSet()` reports
`false` for it. This is reflection respecting the same visibility boundary
the compiler enforces for direct field access — reflection is a way to
inspect and manipulate values through an indirection, not a way to bypass
Go's export rules. (`encoding/json` therefore silently skips unexported
fields, rather than erroring — check `field.PkgPath == ""` to tell whether a
field is exported, which is what `json` and most other reflectors do before
touching a field's value at all.)

## 5. Settability: why `reflect.ValueOf(x)` alone can never mutate `x`

This is the single most common reflection mistake, and it follows directly
from Go's ordinary pass-by-value semantics — reflection doesn't get a
special exemption from them:

```go
x := 10
v := reflect.ValueOf(x)
v.SetInt(20) // panics: reflect: reflect.Value.SetInt using unaddressable value
```

`reflect.ValueOf(x)` receives a *copy* of `x` — exactly like calling
`f(x)` would — so `v` refers to that copy, not to `x` itself. There is
nothing reflection can do after the fact to reach back and mutate the
original; the only fix is to give `reflect.ValueOf` a pointer, then dereference
it with `.Elem()` to reach the addressable value it points to:

```go
x := 10
v := reflect.ValueOf(&x).Elem() // Elem() unwraps the pointer -> addressable
v.SetInt(20)
fmt.Println(x) // 20
```

`CanSet()` reports whether a given `Value` is both addressable *and* wasn't
reached through an unexported field (§4). Calling any `Set*` method when
`CanSet()` is false always panics rather than silently no-oping — this is
the same pattern every reflection API in this file follows: wrong usage
panics immediately and loudly rather than producing a value that's quietly
wrong.

This is also exactly why every `Unmarshal`-shaped stdlib function
(`json.Unmarshal`, `xml.Unmarshal`, `sql.Scan` targets) takes a pointer:
`json.Unmarshal(data, &u)`, never `json.Unmarshal(data, u)`. There's no other
way for a function on the other side of an `any` parameter to write back
into the caller's variable.

## 6. Calling methods through reflection

`reflect.Value` can also look up and invoke a value's methods by name,
without the caller knowing the method's signature at compile time:

```go
type Greeter struct{ Name string }

func (g Greeter) Greet(prefix string) string {
    return prefix + ", " + g.Name
}

v := reflect.ValueOf(Greeter{Name: "Ada"})
m := v.MethodByName("Greet")

args := []reflect.Value{reflect.ValueOf("Hello")}
result := m.Call(args)
fmt.Println(result[0].String()) // "Hello, Ada"
```

`Call` takes `[]reflect.Value` in and returns `[]reflect.Value` out because
reflection has no compile-time knowledge of the method's actual arity or
types — it validates both against the method's real signature *at call
time*, and panics on a mismatch instead of failing to compile. This is how
RPC frameworks and CLI-flag-to-handler dispatchers (`net/rpc`, some router
implementations) invoke a handler chosen by a runtime string (a route path,
a method name) — the alternative would be a giant hand-written
`switch name { case "Greet": ... }` naming every possible handler ahead of
time.

## 7. What this costs: why `encoding/json` caches its reflection

Every operation in §2–§6 — `TypeOf`, `Field(i)`, `Tag.Get`, `Call` — does
real work at the call site: type-assertions, string parsing, bounds
checks, and (for `Call`) an actual dynamic dispatch through the method
table, none of which the compiler can inline or eliminate because the
concrete type isn't known until runtime. Reflection is commonly measured at
one to two orders of magnitude slower than the equivalent direct code for
the same operation, and it also defeats a fair amount of compiler
optimization and inlining that direct field access gets for free.

Rebuilding a struct's field list, tag strings, and exported-ness on every
single `Marshal` call — for the same struct type, called a million times in
a hot loop — would repeat that cost for zero benefit, since a given type's
fields, tags, and kinds never change between calls. `encoding/json`'s actual
source (`encoding/json/encode.go`) exploits exactly this: the first time it
encounters a given `reflect.Type`, it walks the struct once, builds a slice
of pre-resolved `field` descriptors (each already carrying its JSON name,
its tag options, and a direct encoder function for its `Kind`), and stores
that under the `reflect.Type` as a key in a `sync.Map`. Every subsequent
`Marshal` of that same type looks the cached plan up by `reflect.Type`
(itself just a pointer comparison) instead of re-walking the struct:

```go
// (the real code lives in encoding/json/encode.go — this is the shape of it)
var fieldCache sync.Map // map[reflect.Type][]field

func cachedFields(t reflect.Type) []field {
    if f, ok := fieldCache.Load(t); ok {
        return f.([]field)
    }
    f := computeFields(t) // the expensive walk — tags, Kind switches, etc.
    fieldCache.Store(t, f)
    return f
}
```

`sync.Map` specifically (over a `Mutex`-guarded plain map) because this
access pattern is heavily read-dominated with a stable key set after
warm-up — exactly the case `sync.Map` is optimized for (see
`02-sync-primitives/theory.md` for `sync.Map` vs `Mutex`+map in general).
The net effect: the *first* `Marshal` of a given type pays full reflection
cost; every one after that pays one map lookup plus the actual encode —
which is the real reason "define your struct types once, at package level,
and reuse them" outperforms constructing ad hoc anonymous structs in a hot
path when JSON is involved. It isn't the allocation; it's that an anonymous
struct type is, from the cache's point of view, a new key every time.

## 8. Common pitfalls

- **Reflecting on a non-pointer when you intend to mutate.** §5 — `Set*`
  panics on anything not reached through a pointer's `Elem()`. If a function
  takes `any` and is expected to modify the caller's value, it must require
  (and the caller must pass) a pointer, exactly like `json.Unmarshal` does.
- **Calling a `Kind`-specific method on the wrong `Kind`.** `v.Int()` on a
  `Value` whose `Kind()` is `String` panics ("reflect: call of
  reflect.Value.Int on string Value"). Always branch on `Kind()` first (§3)
  rather than assuming what a caller passed.
- **Touching an unexported field's value.** §4 — visible via `Type`, but
  `Value.Interface()`/`Set*` on it panics. Check `field.PkgPath == ""`
  (exported) before attempting to read or write a field's value generically.
- **Forgetting that a nil interface and an interface holding a nil pointer
  are different `reflect.Value`s.** `var p *User; var i any = p` — `i` is
  *not* a nil interface (it has a type, `*User`, glued to a nil data
  pointer — see §1's pair). `reflect.ValueOf(i).IsNil()` is `true`, but
  `i == nil` is `false`. This is the same footgun `fmt.Println(err == nil)`
  famously produces for a typed-nil error; reflection just makes the pair
  from §1 directly visible instead of hiding it.
- **Reflecting in a hot path without caching.** §7 — repeating a `Type`'s
  field walk on every call is the difference between "reflection is fine
  here" and "reflection is a measurable bottleneck." If the set of types
  being reflected on is fixed (it almost always is), cache whatever's
  derived from `reflect.Type` the way `encoding/json` does, keyed by that
  `Type`.
- **Reaching for reflection when a type switch or an interface would do.**
  Reflection is for the case where the set of types truly isn't known ahead
  of time (a general-purpose encoder, an ORM mapping arbitrary structs). If
  the actual set of types is small and known — a handful of concrete types a
  function needs to handle — a `switch v := x.(type)` type switch gets the
  same result with compile-time type safety and none of reflection's cost or
  panic risk. Reach for `reflect` only once a plain type switch stops being
  expressible, not by default.

## 9. Pike's three laws, restated

Everything in §1–§5 is one way of arriving at the three rules the blog post
builds the whole package around. `main.go`'s `law1`/`law2`/`law3` functions
are a direct, runnable demonstration of each:

1. **Reflection goes from an interface value to a reflection object.**
   `reflect.TypeOf`/`reflect.ValueOf` both take `any` — passing a concrete
   value in *is* the interface conversion that glues the type descriptor to
   the value (§1); there's no overload that skips it. See `law1`.
2. **Reflection goes from a reflection object back to an interface value.**
   `Value.Interface()` is the exact inverse of `ValueOf` — it repacks the
   (type, data) pair into an `any`, which is why `fmt.Println(v.Interface())`
   prints the original value correctly without a type assertion. See `law2`.
3. **To modify a reflection object, the value must be settable.**
   `reflect.ValueOf(x)` always holds a *copy* of `x`, the same as passing `x`
   to any ordinary function — so `Set*` panics unless `v` was reached through
   a pointer's `.Elem()` (§5). See `law3`.

The post's own worked example — getting from an unsettable
`reflect.ValueOf(x)` to a settable `reflect.ValueOf(&x).Elem()` — is exactly
§5 above; this repo's version just does it on a struct field instead of a
bare `float64`, which is the shape `encoding/json`'s `Unmarshal` actually
needs (write into caller-owned struct fields by name).

---

## Quick reference

| Task | API |
| --- | --- |
| Get a value's type descriptor | `reflect.TypeOf(x)` |
| Get a wrapper around a value's data | `reflect.ValueOf(x)` |
| Named type identity (`"User"`) | `t.Name()` |
| Underlying shape (`Struct`, `Int`, `Slice`, ...) | `t.Kind()` / `v.Kind()` |
| Number of struct fields | `t.NumField()` |
| One field's metadata (name, tag, exported-ness) | `t.Field(i)` → `reflect.StructField` |
| One field's tag value | `t.Field(i).Tag.Get("json")` |
| One field's actual data | `v.Field(i)` |
| Is a field exported? | `t.Field(i).PkgPath == ""` |
| Unwrap a pointer to reach the addressable value | `v.Elem()` |
| Can this `Value` be mutated? | `v.CanSet()` |
| Mutate a scalar `Value` | `v.SetInt(n)` / `v.SetString(s)` / ... |
| Call a method by name | `v.MethodByName("X").Call([]reflect.Value{...})` |
| Convert a `Value` back to `any` | `v.Interface()` |

| Rule | Why |
| --- | --- |
| `reflect.ValueOf(x)` alone can never mutate `x` | it holds a copy, same as passing `x` to any function |
| Mutating requires a pointer + `.Elem()` | that's the only way to reach an addressable value |
| Branch on `Kind()`, not `Type()`, for generic code | there are a fixed, small number of `Kind`s; there is no fixed set of `Type`s |
| Unexported fields are visible but not settable/readable via `Interface()` | reflection respects Go's export boundary, it doesn't bypass it |
| Cache anything derived from a `reflect.Type` (field lists, tag parses) | the same type's shape never changes between calls — this is exactly what `encoding/json`'s field cache does |
| Prefer a type switch over `reflect` when the type set is small and known | same result, compile-time safety, no runtime panic risk, no reflection overhead |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Set through a copy

```go
reflect.ValueOf(dog{}).FieldByName("Name").SetString("x")
```

<details>
<summary>What happens</summary>

**`panic: reflect: reflect.Value.SetString using unaddressable value`**. This is
Law 3: `ValueOf(dog{})` reflects a *copy*, so setting it would be meaningless.
Pass `&d` and call `.Elem()`, exactly as `law3` does.

</details>

### 2. Read an unexported field

Add `secret string` to `dog`, then call
`reflect.ValueOf(d).FieldByName("secret").Interface()`.

<details>
<summary>What happens</summary>

`walkStruct` prints it fine, but `.Interface()` panics:
**`cannot return value obtained from unexported field or method`**. Reflection can
*see* everything, but it won't hand you a usable value that bypasses Go's export
rules. That's also why `encoding/json` skips lowercase fields.

</details>

### 3. Reflect on a pointer

Call `walkStruct(&dog{Name: "rex"})`.

<details>
<summary>What happens</summary>

**`panic: reflect: NumField of non-struct type *main.dog`**. A pointer's
`Kind` is `Ptr`, not `Struct`. Real reflection code checks `Kind()` and
unwraps with `.Elem()` before assuming anything.

</details>
