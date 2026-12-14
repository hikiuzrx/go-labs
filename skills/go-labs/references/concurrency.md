# Concurrency

## Contents
1. Choosing a primitive
2. Channel semantics table
3. select
4. context
5. sync
6. Patterns: worker pool, pipeline, fan-in, errgroup, semaphore, singleflight
7. Leaks and how to avoid them
8. The memory model and the race detector
9. Testing concurrent code

---

## 1. Choosing a primitive

| Need | Use |
|---|---|
| Protect shared state | `sync.Mutex` (or `RWMutex` if reads dominate *and* critical sections are long) |
| A counter or flag | `sync/atomic` typed values (`atomic.Int64`, `atomic.Bool`) |
| Wait for N goroutines | `sync.WaitGroup` (`wg.Go(f)` in Go 1.25+) |
| Wait for N goroutines that can fail, and cancel the rest | `errgroup.WithContext` (`golang.org/x/sync/errgroup`) |
| Limit concurrency | `errgroup` `SetLimit(n)`, a buffered-channel semaphore, or `x/sync/semaphore` (weighted) |
| Hand data between goroutines, signal completion | channels |
| Cancellation and deadlines across API boundaries | `context.Context` |
| Lazy one-time init | `sync.Once`, `sync.OnceValue`, `sync.OnceValues` (Go 1.21+) |
| Collapse duplicate concurrent calls | `x/sync/singleflight` |
| Reuse short-lived buffers | `sync.Pool` (only with a profile showing allocation pressure) |

"Share memory by communicating" is a guideline, not a law. A mutex around a
map is often simpler and faster than a goroutine-owned map behind channels.

## 2. Channel semantics table

| Operation | nil channel | open channel | closed channel |
|---|---|---|---|
| send `ch <- v` | blocks forever | blocks until received (unbuffered) or buffer has room | **panic**: `send on closed channel` |
| receive `<-ch` | blocks forever | blocks until a value is available | returns zero value immediately, `ok == false` |
| `close(ch)` | **panic** | ok | **panic**: `close of closed channel` |

Rules that follow:
- Only the **sender** closes, and only once. Receivers detect the end with
  `for v := range ch` or `v, ok := <-ch`.
- Unbuffered channels are a rendezvous: send and receive complete together.
  Buffered channels only delay blocking until the buffer is full.
- When every goroutine is blocked, the runtime reports
  `fatal error: all goroutines are asleep - deadlock!`. In a server with other
  live goroutines you get a silent hang instead.

## 3. select

- With several ready cases, `select` picks one uniformly at random. There's no
  priority by order.
- `default` makes it non-blocking.
- **Disable a finished case by setting its channel to `nil`.** A closed channel
  is always ready, so forgetting this spins a CPU core forever:

```go
for a != nil || b != nil {
    select {
    case v, ok := <-a:
        if !ok { a = nil; continue }
        out <- v
    case v, ok := <-b:
        if !ok { b = nil; continue }
        out <- v
    }
}
```

- Timeouts: `case <-ctx.Done():` or `time.After(d)`. If the timeout wins, a
  worker blocked on an unbuffered result channel leaks. Make that channel
  buffered (`make(chan T, 1)`) so the late sender can finish.
- A plain `break` inside `select` (or `switch`) leaves only the select. Label the
  loop to exit it.
- `time.Ticker` must be stopped (`defer t.Stop()`).

## 4. context

- First parameter, named `ctx`. Never stored in structs, never `nil`
  (`context.TODO()` when unsure).
- Always call `cancel`: `ctx, cancel := context.WithTimeout(parent, d); defer cancel()`.
  `go vet` flags a discarded cancel:
  `the cancel function returned by context.WithCancel should be called, not discarded, to avoid a context leak`.
- Cancellation flows down the tree only. A child can't outlive its parent's
  deadline (a 1-hour child of a 50 ms parent is done after 50 ms with
  `context deadline exceeded`).
- `context.Cause` / `WithCancelCause` (Go 1.20+) carry a reason;
  `context.AfterFunc` (1.21) runs cleanup on cancellation;
  `context.WithoutCancel` (1.21) detaches background work from a request.
- Values are for request-scoped data (request IDs, auth), keyed by an
  unexported type. Not for optional parameters.
- Long loops and blocking calls must check `ctx.Done()` / `ctx.Err()` to
  actually stop.

## 5. sync

- `Mutex` is not reentrant: locking twice in one goroutine deadlocks. Split
  into locked public methods and unlocked internal helpers.
- Never copy a value containing a lock. `go vet` reports
  `passes lock by value`. Use pointer receivers.
- `WaitGroup`: `Add` before starting the goroutine. An extra `Done` panics
  (`sync: negative WaitGroup counter`). Go 1.25: `wg.Go(func(){…})` does
  Add/Done for you.
- `sync.Map` wins only for keys written once and read many times, or disjoint
  key sets per goroutine. Otherwise a `Mutex` plus a map is simpler and usually faster.
- `sync.Cond` is rarely the right tool; prefer channels or a mutex plus state.
- `sync.Pool` objects can vanish at any GC. Use it for buffers, never for
  state, and `Reset` objects before `Put`.

## 6. Patterns

**errgroup: bounded, cancel-on-first-error fan-out** (preferred default)

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(8)
for _, url := range urls {
    g.Go(func() error { // Go 1.22+: url is per-iteration
        return fetch(ctx, url)
    })
}
if err := g.Wait(); err != nil {
    return err
}
```

**Worker pool with results**

```go
jobs := make(chan Job)
results := make(chan Result)
var wg sync.WaitGroup
for range workers {
    wg.Go(func() { // Go 1.25+; otherwise wg.Add(1) + defer wg.Done()
        for j := range jobs {
            results <- process(j)
        }
    })
}
go func() { wg.Wait(); close(results) }() // exactly one closer
go func() {
    defer close(jobs)
    for _, j := range all {
        select {
        case jobs <- j:
        case <-ctx.Done():
            return
        }
    }
}()
for r := range results { … }
```

**Pipeline stage:** each stage takes `ctx` and an input channel, returns an
output channel, closes its output when done, and selects on `ctx.Done()`
around every send, so abandoning the pipeline doesn't leak goroutines.

**Semaphore:** `sem := make(chan struct{}, n)`; acquire `sem <- struct{}{}`,
release `<-sem`. Capacity 0 deadlocks. For weighted limits use
`semaphore.NewWeighted(n)` with `Acquire(ctx, w)`.

**singleflight:** `g.Do(key, fn)` collapses concurrent identical requests
(cache stampede protection).

## 7. Leaks

A goroutine blocked forever on a send, receive or lock is never collected.
Taking one value from 100 infinite generators left **101** goroutines alive.
Prevent leaks with:
- a cancellation path (`ctx.Done()`) in every blocking select,
- buffered result channels when a reader may give up,
- clear ownership: whoever starts a goroutine knows how it stops.

Detect them with `runtime.NumGoroutine()` in tests, `goleak`
(`go.uber.org/goleak`), or the goroutine profile (`/debug/pprof/goroutine?debug=2`).

## 8. Memory model and the race detector

- Without a happens-before edge (channel operation, mutex, `sync/atomic`,
  `WaitGroup`, `Once`), another goroutine may never see your write, or see it
  torn. `n++` from 1,000 goroutines printed 963 in one run; `-race` reports
  `WARNING: DATA RACE`.
- Run `go test -race ./...` in CI. It finds races on executed paths only, so
  test concurrent paths.
- Don't fix races with `time.Sleep`.

## 9. Testing concurrent code

- `testing/synctest` (Go 1.25+): `synctest.Test(t, func(t *testing.T){…})`
  runs goroutines in a bubble with a fake clock, so time-based code
  (timeouts, tickers) is tested deterministically and instantly.
- Use `t.Context()` (Go 1.24+) for test-scoped cancellation.
- Run with `-race` and `-count=N` to shake out flakiness.
