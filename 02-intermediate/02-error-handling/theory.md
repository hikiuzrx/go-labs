# Error Handling in Go

Go has **no exceptions**. There is no `try`/`catch`, no throwing. Instead, an
error is an ordinary **value** that a function returns, and the caller is
expected to check it. This file is the theory companion to [`main.go`](./main.go),
which has runnable examples for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. The `error` interface

Everything rests on one interface from the standard library:

```go
type error interface {
    Error() string
}
```

Any type with an `Error() string` method **is** an `error`. That's the whole
contract.

- The zero value of `error` is `nil`.
- By convention, `nil` means **success / no error**.
- Functions return the error as the **last** return value.

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

### The idiom

Check the error **immediately**, before trusting the result:

```go
q, err := divide(10, 0)
if err != nil {
    // handle it — return, log, retry, wrap…
    return err
}
// only now is `q` meaningful
```

Yes  `if err != nil` is everywhere. That verbosity is intentional: every
failure is visible and explicit at the exact point it can happen.

---

## 2. Creating errors

| Helper | Use for |
| --- | --- |
| `errors.New("msg")` | a fixed, static message |
| `fmt.Errorf("...%v", x)` | a message built from other values |
| custom type | when you need to carry **data** with the failure |

```go
errors.New("item not found")
fmt.Errorf("user %d not found", id)
```

---

## 3. Sentinel errors

A **sentinel** is an exported package-level error value that callers compare
against to detect a *specific* condition. Convention: name it `ErrXxx`.

```go
var ErrNotFound = errors.New("item not found")
```

Standard-library examples you'll meet constantly: `io.EOF`, `sql.ErrNoRows`,
`os.ErrNotExist`.

Compare with **`errors.Is`**, not `==`, because the error may have been wrapped
by the time you see it:

```go
if errors.Is(err, ErrNotFound) {
    // create a default instead of failing
}
```

`errors.Is` walks the entire wrap chain looking for a match.

---

## 4. Custom error types

When a failure needs to carry structured data, define a type:

```go
type ValidationError struct {
    Field string
    Value any
    Msg   string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %q: %s", e.Field, e.Msg)
}
```

Recover the concrete type (and its fields) with **`errors.As`**:

```go
var ve *ValidationError
if errors.As(err, &ve) {
    fmt.Println("bad field:", ve.Field)
}
```

> **Rule of thumb:** use `errors.Is` to check for a *known value* (sentinel);
> use `errors.As` to extract a *known type*.

---

## 5. Wrapping errors (`%w`)

As an error travels up the stack, each layer should **add context** without
throwing away the original cause. `fmt.Errorf` with the `%w` verb wraps:

```go
if err != nil {
    return fmt.Errorf("loadConfig(%d): %w", id, err)
}
```

| Verb | Message text | Keeps the cause reachable? |
| --- | --- | --- |
| `%v` | yes | **no** — chain is broken |
| `%w` | yes | **yes** — `Is`/`As`/`Unwrap` still work |

A wrapped chain like `startService → loadConfig → ErrNotFound` produces:

```
startService: loadConfig(99): item not found
```

…and `errors.Is(err, ErrNotFound)` still returns `true`. Peel layers manually
with `errors.Unwrap`.

**Guideline:** wrap when you cross a meaningful boundary and can add context.
Don't wrap the *same* error twice with no new information.

---

## 6. Joining errors (`errors.Join`, Go 1.20+)

When an operation collects several independent failures (validating a whole
form, closing many resources):

```go
err := errors.Join(err1, err2, err3)
```

- `nil` inputs are skipped; if all are `nil`, the result is `nil`.
- `errors.Is` / `errors.As` match against **any** member.
- Prints each contained error on its own line.

---

## 7. `defer`, `panic`, and `recover`

These are **not** the normal error path.

- **`defer`** schedules a call to run when the surrounding function returns
  (LIFO order). Used for guaranteed cleanup: closing files, unlocking mutexes.
- **`panic`** unwinds the stack, running deferred functions on the way up, and
  crashes the program. Reserve it for **unrecoverable / programmer errors**:
  impossible states, nil-map writes, index out of range.
- **`recover`** stops a panic — but **only inside a deferred function**.

The idiomatic use is converting a panic back into an ordinary error at an API
boundary, so a misbehaving subsystem can't crash the whole process:

```go
func safeParse(raw string) (n int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered from panic: %v", r)
        }
    }()
    // …code that might panic…
}
```

### When to panic vs return an error

| Situation | Do this |
| --- | --- |
| Expected, recoverable (bad input, missing file, network) | **return an error** |
| Programmer bug / impossible state | `panic` (or let it panic) |
| Package init that cannot proceed | `panic` is acceptable |
| Deep in a library, want to unwind quickly | panic internally, `recover` at the public boundary, return an error |

---

## 8. Best practices

1. **Never ignore an error.** Don't `_ =` a returned error unless you truly,
   provably don't care (and say so in a comment).
2. **Add context when wrapping**, but don't repeat yourself. `%w` at boundaries,
   not on every line.
3. **Handle an error once.** Either handle it *or* return it — logging *and*
   returning the same error means it gets logged N times up the stack.
4. **Check with `Is`/`As`, not `==`/type assertions**, once wrapping is in play.
5. **Keep `panic` rare.** It's for bugs, not for control flow.
6. **Handle at the boundary.** `main`, a request handler, or a job runner is
   where you finally log, translate to an exit code / HTTP status, and decide
   whether to continue.
7. **Error strings**: lowercase, no trailing punctuation (`"file not found"`,
   not `"File not found."`) — they're often wrapped into larger sentences.

---

## Quick reference

| Function | Purpose |
| --- | --- |
| `errors.New` | make a static error |
| `fmt.Errorf` + `%w` | make/wrap an error with context |
| `errors.Is(err, target)` | is `target` anywhere in the chain? (values) |
| `errors.As(err, &target)` | extract a typed error from the chain (types) |
| `errors.Unwrap(err)` | peel one wrap layer |
| `errors.Join(errs...)` | bundle multiple errors into one |
| `panic` / `recover` | unwind / catch — for bugs, not normal errors |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Compare a wrapped sentinel with `==`

```go
err := fmt.Errorf("load: %w", ErrNotFound)
fmt.Println(err == ErrNotFound, errors.Is(err, ErrNotFound))
```

Then change `%w` to `%v`.

<details>
<summary>What happens</summary>

`false true`: wrapping makes a new error value, so `==` fails, but `errors.Is`
walks the chain. With `%v`, `errors.Is` is `false` too. `%v` only copies the
*message*, so the chain is cut and callers can no longer identify the cause.

</details>

### 2. Give `errors.As` the wrong target

Pass `var ve ValidationError` (a value, not a pointer) as
`errors.As(err, &ve)`.

<details>
<summary>What happens</summary>

`go vet` catches it: *second argument to errors.As must be a non-nil pointer to
either a type that implements error…*. If you run it anyway, it panics:
**`errors: *target must be interface or implement error`**. `Error()` has a
pointer receiver, so only `*ValidationError` is an error, and the target must
be `**ValidationError` (`var ve *ValidationError; errors.As(err, &ve)`).

</details>

### 3. Swallow an error

```go
n, _ := strconv.Atoi("forty-two")
fmt.Println(n * 2)
```

<details>
<summary>What happens</summary>

It prints **`0`**, with no crash and no warning. A discarded error leaves you with
the zero value, which looks perfectly valid. This is the bug `if err != nil`
exists to prevent.

</details>
