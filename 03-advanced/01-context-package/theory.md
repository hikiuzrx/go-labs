# The `context` Package

`context.Context` is Go's standard way to carry three things across a call
chain and across goroutine boundaries: a cancellation signal, a deadline,
and request-scoped values. This file is the theory companion to
[`main.go`](./main.go), which has a runnable example for every section
below.

Run the examples:

```bash
go run main.go
```

---

## 1. The `Context` interface

```go
type Context interface {
    Deadline() (deadline time.Time, ok bool)
    Done() <-chan struct{}
    Err() error
    Value(key any) any
}
```

Four methods, and that's the entire contract. You essentially never
implement this interface yourself — you obtain a `Context` from
`context.Background()` or `context.TODO()`, then derive new ones from it
with the `With*` functions covered below. Each derivation wraps the parent
and returns a *new* `Context`; nothing mutates in place, so a `Context`
value is always safe to hand to as many goroutines as you like.

- **`context.Background()`** is the root of every context tree in a
  program: never cancelled, no deadline, no values. Used at the top of
  `main()`, in tests, and in top-level request handlers — anywhere there's
  no parent `Context` yet to derive from.
- **`context.TODO()`** is behaviorally identical to `Background()`. The
  difference is pure documentation: it marks "this function should take a
  real `Context` from its caller, but one isn't plumbed through yet" — a
  placeholder for a refactor in progress, not something to leave in
  finished code.
- A `Context` with nothing to cancel it reports a **nil `Done()` channel**.
  Receiving from a nil channel blocks forever, which is exactly the right
  behavior for "this is never cancelled" — no special-casing needed at the
  call site.

## 2. `context.WithCancel`: manual cancellation

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()
```

`WithCancel` returns a derived `Context` plus a `CancelFunc`. Calling
`cancel()`:

- closes `ctx.Done()`,
- sets `ctx.Err()` to `context.Canceled`,
- and cancels every `Context` derived from `ctx` too (§7).

`cancel` is idempotent — calling it more than once is a safe no-op, so
`defer cancel()` right after creating the context is always correct, even
if you also call `cancel()` explicitly somewhere earlier on a different
path.

## 3. Why `Done()` is a channel, not a `Cancelled() bool` method

This is the design decision worth actually understanding, not just
memorizing. `main.go`'s `demoPollingVsChannel` runs all three comparisons
below side by side.

**a) Cost.** A boolean flag can't wake anyone up — nothing about setting a
`bool` to `true` causes another goroutine to notice. The only option is
**polling**: loop, sleep a bit, check the flag, repeat, forever paying for
the check whether or not anything has changed.

```go
for {
    if stop.Load() {
        return
    }
    time.Sleep(1 * time.Millisecond)
}
```

A channel receive, by contrast, is how you ask the Go **runtime scheduler**
to wake your goroutine up. `<-done` costs nothing while nothing is
happening — the goroutine isn't scheduled again until `close(done)` makes
the receive ready, and it wakes on the very same tick that happens. In
`main.go`'s run, the boolean poller needs ~20 checks (one per millisecond
slept) to notice a flag flip after 20ms; the channel watcher needs exactly
**one** — the one that succeeded, because it was asleep for the rest.

**b) Safety.** The boolean version needs its own synchronization to avoid a
data race — `main.go` uses `atomic.Bool` for exactly this reason; a plain
`bool` read and written from different goroutines is undefined behavior.
The channel version needs nothing extra: `close()` and `<-done` are already
safe for concurrent use by any number of goroutines, by the language's own
guarantee — not because we remembered to reach for `sync/atomic` correctly
every single time.

**c) Fan-out.** This is the one that matters most for `Context` specifically.
`close()` is a **broadcast**: every goroutine blocked on a receive from that
channel — one, ten, a thousand — wakes up on the exact same `close()` call,
with zero coordination between them.

```go
broadcastDone := make(chan struct{})
for i := 1; i <= 3; i++ {
    go func(id int) {
        <-broadcastDone
        fmt.Println("watcher", id, "woke up")
    }(i)
}
close(broadcastDone) // one call, every watcher wakes
```

**Why, mechanically.** When a goroutine executes `<-ch` and there's nothing
ready to receive, the runtime doesn't spin-wait for it — it calls
`gopark()`, which takes that goroutine off the scheduler entirely (no CPU
time charged to it, not sitting on any P's run queue) and appends a small
record (a `sudog`, holding a pointer back to the goroutine) onto the
channel's internal **receiver wait queue**, `recvq`. That goroutine is now
truly asleep; nothing about it runs again until something explicitly wakes
it.

A **send** on that channel can wake at most one of them: the runtime pops a
single `sudog` off the front of `recvq`, copies the sent value directly
into that one goroutine's stack, and calls `goready()` on it — which is the
inverse of `gopark()`, putting the goroutine back onto a run queue so the
scheduler will run it again. One value, one waiting receiver satisfied, in
one send.

**`close()` does something categorically different: it walks the *entire*
`recvq` and calls `goready()` on every `sudog` in it, in one operation.**
There's no value to copy per-receiver — a receive from a closed channel
always yields the same thing, the zero value plus `ok == false` — so the
runtime doesn't need to hand anything individually to each goroutine the
way a send does. It just has to mark the channel closed and wake everyone
who was waiting, which is exactly what `closechan()` (in the runtime's
`chan.go`) does: set `c.closed = 1`, then drain `recvq`, `goready()`-ing
every parked receiver it finds. That's the entire mechanism — "wakes every
goroutine blocked on it" isn't a special broadcast feature bolted onto
channels, it's just what happens when you resolve an entire wait queue at
once instead of one entry at a time.

This also explains why it doesn't matter whether a goroutine was already
blocked on `<-ch` *before* `close()` ran, or calls `<-ch` for the first
time *after* it: once `c.closed` is set, every future receive sees it
immediately and returns without blocking at all — there's nothing left to
park on. A closed channel is permanently "ready," which is exactly the
"stay stopped forever" behavior cancellation needs.

Getting the same "wake everyone, right now" behavior out of a shared
boolean needs either every reader running its own polling loop (multiplying
problem **a** by however many readers you have), or a `sync.Cond` — and
`sync.Cond` still can't sit inside a `select` alongside other channel
operations the way `ctx.Done()` can (§4 depends on exactly that).

Put together: **a request's cancellation signal has to reach an unknown,
dynamically-growing set of goroutines — the handler, every downstream call
it makes, every goroutine any of those spawn — the instant it happens, with
no polling and no per-listener bookkeeping.** A closed channel is the one
primitive that does all of that for free. This is not an incidental
implementation detail of `context.Context` — it's the entire reason `Done()`
returns `<-chan struct{}` instead of a method you'd have to call
repeatedly.

## 4. `context.WithTimeout`: cancellation on a timer

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
defer cancel()
```

Same derived-`Context`-plus-`CancelFunc` shape as `WithCancel`, except the
context also cancels itself automatically once the duration elapses — no
explicit `cancel()` call required for that to happen, though you must still
`defer cancel()` yourself to release the timer early if the work finishes
first (§9).

`main.go`'s `demoWithTimeout` shows the idiomatic consumer-side shape:

```go
select {
case r := <-result:
    // work finished first
case <-ctx.Done():
    // the deadline won — ctx.Err() is context.DeadlineExceeded here,
    // not context.Canceled
}
```

But that `select` only protects the *caller* — it doesn't stop
`slowQuery` itself from continuing to run in the background until its own
sleep finishes, wasting work on a result nobody is waiting for anymore.
`slowQueryCtxAware` fixes that by giving the **worker** its own `select` on
`ctx.Done()`:

```go
select {
case <-time.After(d):
    result <- "rows: 42"
case <-ctx.Done():
    return // stop the moment the caller stops caring
}
```

**Rule of thumb:** any function that accepts a `Context` and does
meaningful work should select on `ctx.Done()` internally, not rely on its
caller to simply stop listening. A caller abandoning a channel receive
doesn't stop whatever's on the other end from still running.

## 5. `context.WithDeadline`: the same idea, an absolute time

```go
ctx, cancel := context.WithDeadline(context.Background(), someTime)
defer cancel()
```

`WithTimeout(parent, d)` is implemented as exactly
`WithDeadline(parent, time.Now().Add(d))`. Reach for `WithDeadline`
directly when you already have an absolute time to honor — an
`X-Request-Deadline` header from an upstream caller, for instance — instead
of converting it to a duration yourself and reintroducing clock-skew bugs.

## 6. `context.WithValue`: request-scoped data

```go
ctx := context.WithValue(context.Background(), requestIDKey, "req-9f2a")
```

`WithValue` threads a value through a call chain without every function in
between needing to know it exists. In `main.go`, `handleRequest` calls
`logRequest`, and `logRequest` reads a request ID that was placed on `ctx`
three calls up — nothing in `handleRequest`'s signature mentions it.

**Always use an unexported custom key type, never a bare string:**

```go
type ctxKey int
const requestIDKey ctxKey = 0
```

`Value()` looks a key up by equality across its **dynamic type**, not just
its underlying value. `ctxKey(0)` from this package and the string `"0"`
some unrelated package might independently choose as a key never collide,
because their types differ — even though the underlying bits could match. A
plain string key has no such protection: two unrelated packages both
picking `"requestID"` as a string key would silently read and overwrite
each other's values the moment their contexts share an ancestor, with no
compiler warning and no runtime panic — just a wrong value read somewhere
downstream.

**What `Value` is *not* for:** anything a function actually needs to do its
job belongs in its signature as a real, explicit parameter, where both a
human reader and the compiler can see it and check it. Reserve
`context.Value` for data that is genuinely request-scoped and cuts across
every layer of a call stack regardless of that layer's specific job —
request IDs, authenticated-principal info, trace spans. It is not a
substitute for normal function parameters, optional config, or dependency
injection; overusing it turns a function's real inputs invisible.

## 7. Cancellation propagates down the tree, never up or sideways

```go
parent, cancelParent := context.WithCancel(context.Background())
child1, _ := context.WithCancel(parent)
child2, _ := context.WithCancel(parent)

cancelParent()
// child1.Err() and child2.Err() are now both context.Canceled too
```

Every `With*` function builds a **tree**: cancelling a node cancels that
node and everything derived from it, recursively, but never propagates
upward to its parent or sideways to its siblings. `main.go`'s
`demoPropagationTree` demonstrates both directions — cancelling a shared
parent cancels both its children, while cancelling one child afterward, in
a fresh tree, leaves its parent and any siblings completely untouched.

This is exactly the shape a real request-handling tree needs: a server
cancels one incoming request's root `Context` (client disconnected, request
timed out) and every goroutine that request spawned — however many layers
deep — stops together, without that cancellation reaching any *other*
request's context, since each request's tree is independent from the
moment it's created off `Background()`.

## 8. `context.WithCancelCause` and `context.Cause`: a reason, not just a signal

```go
ctx, cancel := context.WithCancelCause(context.Background())
defer cancel(nil)

cancel(fmt.Errorf("upstream service returned 503"))

ctx.Err()           // always context.Canceled — the *what*
context.Cause(ctx)  // the error passed to cancel() — the *why*
```

`ctx.Err()` only ever reports one of two sentinel values —
`context.Canceled` or `context.DeadlineExceeded` — which is enough to
decide *whether* to stop, but useless for logging or debugging *why*.
`WithCancelCause` (Go 1.20+) accepts an `error` when cancelling, and
`context.Cause(ctx)` recovers it later — from anywhere downstream, not just
at the call site of `cancel()`. If `cancel(nil)` is called, or the context
expires from a deadline instead, `Cause` falls back to the same value
`Err()` would return.

## 9. Always call `cancel`, even on the happy path

`WithCancel`, `WithTimeout`, and `WithDeadline` all start internal
bookkeeping — the timeout/deadline variants also start a real
`time.Timer` — that stays alive until **either** the context is explicitly
cancelled **or** its own deadline arrives on its own. Skip the `cancel()`
call and that resource sits alive for however long is left on the clock,
even after the work it belonged to finished successfully long ago:

```go
ctx, cancel := context.WithTimeout(parent, 1*time.Hour)
defer cancel() // <- load-bearing, not decorative
```

Forgetting this isn't a hypothetical concern — multiply "one leaked timer
goroutine per request" by every request a server handles per second, and it
becomes a real, silent memory and goroutine leak that only shows up under
load. `defer cancel()` immediately after every `With*` call is the idiom
specifically because it guarantees the release happens on every exit path —
early return, panic, or falling off the end — not just the one you were
thinking about when you wrote the function.

## 10. Conventions and pitfalls

- **`ctx` is always the first parameter**, and it is never stored inside a
  struct for later use. A `Context` describes the lifetime of *one call*,
  not of the object that happens to be handling it — storing one turns a
  request-scoped cancellation into a field nobody remembers to check, and
  makes it unclear which request a stored `Context` even belongs to.
  ```go
  func DoWork(ctx context.Context, arg string) error
  ```
- **Never pass a `nil` Context.** If you genuinely don't have one yet, pass
  `context.TODO()` — it documents the gap instead of risking a nil-pointer
  panic the first time something calls `.Done()` on it.
- **A function that receives a `Context` should respect it**, not just
  accept one for show — see `slowQueryCtxAware` in §4. Accepting a
  `Context` parameter and never selecting on `ctx.Done()` anywhere in the
  function is a common, easy-to-miss half-implementation.
- **Don't use `context.Value` in place of real parameters** — covered fully
  in §6, worth repeating because it's the single most common misuse.
- **A cancelled context is still a valid, usable value.** Reading
  `ctx.Err()`, deriving further contexts from it, or checking `ctx.Value`
  after cancellation is all fine — cancellation doesn't make the `Context`
  itself invalid, it just means `Done()` is already closed and any new work
  started under it should stop immediately.

---

## Quick reference

| Function | Adds | Cancels when |
| --- | --- | --- |
| `context.Background()` | nothing — the root | never |
| `context.TODO()` | nothing — a documented placeholder | never |
| `context.WithCancel(parent)` | a `CancelFunc` | `cancel()` is called, or parent is cancelled |
| `context.WithTimeout(parent, d)` | a deadline `d` from now | timer fires, `cancel()` is called, or parent is cancelled |
| `context.WithDeadline(parent, t)` | an absolute deadline `t` | clock reaches `t`, `cancel()` is called, or parent is cancelled |
| `context.WithValue(parent, k, v)` | a key/value pair | never on its own — inherits parent's cancellation |
| `context.WithCancelCause(parent)` | a `CancelCauseFunc` | `cancel(err)` is called, or parent is cancelled |

| Method | Answers |
| --- | --- |
| `ctx.Done()` | a channel, closed exactly once, when this context is done |
| `ctx.Err()` | `nil`, `context.Canceled`, or `context.DeadlineExceeded` |
| `context.Cause(ctx)` | the specific error passed to a `CancelCauseFunc`, if any |
| `ctx.Deadline()` | `(time.Time, bool)` — whether this context has a deadline at all |
| `ctx.Value(key)` | the value for `key`, or `nil` if absent — checked up the parent chain |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Throw away `cancel`

Write `ctx, _ := context.WithCancel(context.Background())` and run `go vet`.

<details>
<summary>What happens</summary>

`the cancel function returned by context.WithCancel should be called, not
discarded, to avoid a context leak`. Every `With*` call registers the child with
its parent. Until `cancel` runs (or the parent ends), that child and its timer
stay reachable. This is why `defer cancel()` goes on the very next line.

</details>

### 2. Pass a `nil` context

Call `slowQueryCtxAware(nil, ...)`.

<details>
<summary>What happens</summary>

**`panic: runtime error: invalid memory address or nil pointer dereference`**
the moment it touches `ctx.Done()`. If you don't have a context yet, pass
`context.TODO()`. Never pass `nil`.

</details>

### 3. Try to outlive your parent

```go
parent, c1 := context.WithTimeout(context.Background(), 50*time.Millisecond)
defer c1()
child, c2 := context.WithTimeout(parent, time.Hour)
defer c2()
<-child.Done()
fmt.Println(child.Err())
```

<details>
<summary>What happens</summary>

The child is done after **50 ms** with `context deadline exceeded`, and
`child.Deadline()` equals the parent's. A child's deadline can only get
*shorter*. Cancellation flows down the tree, never up.

</details>
