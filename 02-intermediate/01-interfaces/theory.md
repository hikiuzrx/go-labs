# Interfaces

An interface is a set of method signatures. Any type that has those methods
satisfies the interface automatically — there's no `implements` keyword, no
declared relationship. Underneath, an interface value is always a two-word
pair: **(type descriptor, data pointer)**. Nearly every behavior in this
lesson — satisfaction, method sets, `any`, type assertions, the typed-nil
gotcha — is really a story about what ends up in those two words. This file
is the theory companion to [`main.go`](./main.go), which has a runnable
example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. Implicit / structural satisfaction

```go
type Greeter interface {
    Greet() string
}

type English struct{ Name string }
func (e English) Greet() string { return "Hello, " + e.Name }

type French struct{ Name string }
func (f French) Greet() string { return "Bonjour, " + f.Name }
```

Go interfaces are **structural**, not nominal: a type satisfies an interface
simply by having the right methods, full stop. `English` and `French` are
completely unrelated types — neither mentions `Greeter` anywhere in its
declaration — yet both can be stored in a `Greeter` variable, because the
compiler checks method sets, not declared ancestry.

```go
greeters := []Greeter{English{Name: "Ada"}, French{Name: "Simone"}}
for _, g := range greeters {
    fmt.Println(g.Greet())
}
```

Under the hood, each slice element is an `iface`: a pair of (itab for
`<English, Greeter>` or itab for `<French, Greeter>`, pointer to the
underlying struct data) — see section 7 for what an itab actually is.

## 2. Method sets: value vs. pointer receivers

This is where interface satisfaction and `11-methods`' receiver rules
directly collide:

```go
type Resettable interface { Reset() }

type Counter struct{ n int }
func (c Counter) Value() int { return c.n }  // value receiver
func (c *Counter) Reset()    { c.n = 0 }      // pointer receiver

c := Counter{n: 5}
var r Resettable = &c // OK — *Counter's method set is {Value, Reset}
r.Reset()
```

`Counter`'s method set is `{Value}` only — `Reset` lives on `*Counter`, not
`Counter` (`11-methods` section 5). So:

```go
// var r2 Resettable = c
```

fails to compile with `Counter does not implement Resettable (method Reset
has pointer receiver)`. The exact reasoning: an interface variable can only
hold a concrete type whose method set is a *superset* of the interface's,
checked statically at the assignment — before any itab even exists. Storing
a `Counter` value inside a `Resettable` would give an interface value whose
`Reset()` has nothing sensible to mutate, since the interface only ever
holds a **copy** of `c`, with no path back to the original variable.

This also means the auto-addressing convenience from `11-methods` section 3
(`rect.Scale(2)` silently becoming `(&rect).Scale(2)`) applies **only to
direct method calls**, never to interface assignment — there's no "original
variable" for the compiler to silently borrow the address of once `c` has
already been copied into an interface.

## 3. Empty interface (`any`) vs. type switch

`any` (an alias for `interface{}`) has zero methods, so **every** type
trivially satisfies it — the method-set check is vacuously true. Internally
it's represented as the simpler of Go's two interface shapes, an `eface`
(see section 7): just (type descriptor, data pointer), no method table,
because there are no methods to look up.

```go
values := []any{42, "a string", 3.14, English{Name: "Grace"}, true}

for _, v := range values {
    switch x := v.(type) {
    case int:
        fmt.Println("int:", x*2)
    case string:
        fmt.Println("string:", strings.ToUpper(x))
    case Greeter:
        fmt.Println("greeter:", x.Greet())
    default:
        fmt.Printf("other (%T): %v\n", x, x)
    }
}
```

A **type switch** inspects the type-descriptor half of the interface value
at runtime and branches on it — the only thing an `eface` gives you "for
free," since there's no method table to call through directly. Note the
`case Greeter:` branch: you can type-switch an `eface` against a *non-empty*
interface type too — it asks "does the stored concrete type's method set
satisfy `Greeter`?", not "was the static type literally `Greeter`."

## 4. Type assertions: panicking vs. comma-ok

```go
var v any = "hello"

s, ok := v.(string) // comma-ok: "hello", true
n, ok := v.(int)     // comma-ok: 0, false — never panics
```

The **comma-ok form** is safe by design: on a mismatch it hands back the
**zero value** of the target type plus `ok = false` — never a panic, and
never leftover garbage from reinterpreting the bytes. This is the same
two-value disambiguation pattern as map lookups (`01-basics/07-maps`) and
channel receives (`04-channels`).

```go
s2 := v.(string) // fine — succeeds
bad := v.(int)    // PANICS: interface conversion: interface {} is string, not int
```

The **single-result form**, `x.(T)`, panics immediately if the assertion
fails — the runtime compares the interface's stored type descriptor against
the requested type and, on mismatch, panics rather than returning anything.

**Rule of thumb:** use `x.(T)` only when a mismatch would mean a bug in your
own code — an invariant you're certain holds. Use comma-ok whenever the
value genuinely might be a different type at runtime: data decoded from
JSON, a value from a plugin, or anything else crossing an `any` boundary.

## 5. The typed-nil-inside-interface gotcha

```go
type MyError struct{ msg string }
func (e *MyError) Error() string { return e.msg }

func doWork(fail bool) error {
    var err *MyError // a nil *MyError — a nil pointer, but a TYPED one
    if fail {
        err = &MyError{msg: "it broke"}
    }
    return err // BUG: always returns a non-nil `error`, even when err == nil
}
```

```go
err := doWork(false)
err != nil // true — surprises nearly everyone the first time
```

**Why:** an interface value is the two-word pair (type, data). Returning the
local `err` — nil, but statically typed as `*MyError` — as an `error` boxes
it into `(type = *MyError, data = nil pointer)`. That is **not** the same as
a truly nil interface, `(type = nil, data = nil)`. Comparing an interface to
the bare `nil` literal checks **both words**; it's only true when the type
word is also nil. Here the type word is `*MyError` — non-nil — so `err ==
nil` is false even though the pointer it wraps is nil.

The fix: never return a typed nil pointer through an interface-typed return
value. Either return a bare `nil` literal, or don't hold the concrete
pointer type locally in the first place:

```go
func doWorkFixed(fail bool) error {
    if fail {
        return &MyError{msg: "it broke"}
    }
    return nil // a bare nil literal — a truly nil interface
}
```

`errors.Is`/`errors.As` (`02-error-handling`) operate on this same interface
machinery — they're the idiomatic way to inspect errors in real code, rather
than raw type assertions.

## 6. Idiomatic small-interface design

The standard library's `io.Reader` is the canonical example: one method,
`Read(p []byte) (n int, err error)`. Designing a function to accept a
*narrow* interface — instead of a concrete type like `*os.File` — means any
type satisfying that one method can be passed in, with zero coupling to
which concrete source was chosen:

```go
type WordCounter interface { Words() []string }

func CountWords(wc WordCounter) int { return len(wc.Words()) }

type TextBlock struct{ Body string }
func (t TextBlock) Words() []string { return strings.Fields(t.Body) }

type FakeWordCounter struct{ words []string }
func (f FakeWordCounter) Words() []string { return f.words }
```

`CountWords` depends only on the interface, never on `TextBlock` or any
other concrete source — which is what makes it both flexible and trivially
testable: a unit test can hand it `FakeWordCounter` with zero setup and no
real I/O, and (thanks to structural typing, section 1) `FakeWordCounter`
needs no declared relationship to `TextBlock` at all.

`main.go` shows the exact same principle with a real standard-library type:
`strings.NewReader(...)` satisfies `io.Reader` even though `strings.Reader`
and `bytes.Reader` share nothing in their type hierarchies — both simply
have a matching `Read` method.

## 7. `eface` vs. `iface`, precisely

The Go runtime uses two different internal representations for interface
values (`runtime/runtime2.go`):

```
eface { _type *_type; data unsafe.Pointer }
  — used for the EMPTY interface (any / interface{})
  — only needs the concrete type; no methods to dispatch, so no method table

iface { tab *itab; data unsafe.Pointer }
  — used for any NON-EMPTY interface (one or more methods)
  — tab (the itab) caches: the concrete type, the interface type, and a
    table of function pointers — one per method the interface declares —
    resolved once and reused on every call through that interface value
```

```go
var a any = English{Name: "Marie"}
// a is an EFACE: (type descriptor for English, pointer to the data). No itab.

var g Greeter = English{Name: "Marie"}
// g is an IFACE: (itab for <English, Greeter>, pointer to the data).
// g.Greet() is an indirect call through tab.fun[0], not a lookup by name.

var e error = doWork(true)
// error is a one-method interface, same shape as Greeter — its itab is for
// <*MyError, error>. This is the same mechanism behind the typed-nil gotcha
// in section 5: the itab half can be non-nil while the data half is nil.
```

Converting **from** a non-empty interface **to** `any` (or the reverse)
doesn't touch the data pointer at all — only the descriptor half changes
shape (`itab` → its embedded `_type`, or `_type` → a freshly looked-up
`itab`) — which is why these conversions are cheap and common in practice.

---

## Quick reference

| Concept | Rule |
| --- | --- |
| Satisfaction | structural — matching methods, no `implements` keyword |
| `T`'s method set | value-receiver methods only |
| `*T`'s method set | value-receiver **and** pointer-receiver methods |
| `any` | zero methods — every type satisfies it; represented as `eface` |
| non-empty interface | represented as `iface` — has an itab (method table) |
| `v.(T)` | panics on mismatch — use when a mismatch means a bug |
| `v, ok := v.(T)` | never panics — zero value + `false` on mismatch |
| typed nil in an interface | `(NonNilType, nil data) != nil` — always return bare `nil`, not a typed nil pointer |
| narrow interfaces | depend on the smallest method set that does the job (`io.Reader`-style) |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Call a method on the typed nil

In `demoTypedNil`, take the result of `doWork(false)` and call `.Error()` on it.

<details>
<summary>What happens</summary>

`err != nil` is `true`, so the "error" branch runs, and then `Error()`
dereferences a nil `*MyError` and panics with **`invalid memory address or nil
pointer dereference`**. The interface holds `(type=*MyError, data=nil)`, which
counts as non-nil, but there is nothing behind the pointer.

</details>

### 2. Assert the wrong type

```go
var x any = "hi"
n := x.(int)
```

<details>
<summary>What happens</summary>

**`panic: interface conversion: interface {} is string, not int`**. A
single-value type assertion panics on mismatch. The two-value form
`n, ok := x.(int)` never panics, it just gives you `ok == false`.

</details>

### 3. Compare two interfaces holding slices

```go
var a, b any = []int{1}, []int{1}
fmt.Println(a == b)
```

<details>
<summary>What happens</summary>

It **compiles**, then panics: **`runtime error: comparing uncomparable type
[]int`**. Interfaces are always comparable to the compiler. Whether the
*dynamic* types are comparable is only discovered at run time. Watch out for this
with `any`-keyed maps too.

</details>
