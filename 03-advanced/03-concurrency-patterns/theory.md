# Concurrency Patterns: Fan-Out, Fan-In, Worker Pools, Pipelines, Pub/Sub, Timeouts, and Semaphores

Channels and goroutines are primitives; fan-out, fan-in, the worker pool,
the pipeline, publish-subscribe, the select-with-timeout race, and the
semaphore are the shapes people actually build out of them once real work
needs distributing across, collecting back from, broadcasting to, bounding
how long to wait on, or capping concurrent access to, more than one
goroutine. This file is the theory companion to [`main.go`](./main.go),
which has a runnable, race-detector-clean example for every section below.

Run the examples:

```bash
go run main.go
# or, to see the race detector confirm there's nothing to catch:
go run -race main.go
```

---

## 1. Fan-out: one source, many workers

**Fan-out** means multiple goroutines all reading from the *same* channel,
so a stream of work gets divided among them automatically.

```
                       ┌───────────┐
                 ┌────►│ worker 0  │
                 │      └───────────┘
   jobs channel  │      ┌───────────┐
  ───[1..9]──────┼─────►│ worker 1  │
                 │      └───────────┘
                 │      ┌───────────┐
                 └─────►│ worker 2  │
                        └───────────┘
   one source, N consumers — each value is delivered to exactly ONE worker
```

The mechanism is just an ordinary property of channels, not a special API:
a channel hands each value it carries to exactly one receiver. `demoFanOut`
in `main.go` starts three goroutines that all `range jobs` over the same
channel:

```go
for w := 0; w < numWorkers; w++ {
    go func(id int) {
        for range jobs {
            atomic.AddInt32(&handled[id], 1)
        }
    }(w)
}
for i := 1; i <= 9; i++ {
    jobs <- i
}
close(jobs)
```

No value is ever delivered twice, and no coordination code is needed to
decide *which* worker gets which job — the runtime's channel implementation
already does that (whichever goroutine is parked waiting on a receive gets
woken with the next value; see `01-context-package/theory.md` §3 for the
`gopark`/`goready` mechanics behind that). Running `main.go` repeatedly
shows exactly this: the `handled` split between workers changes every run
(whoever's scheduled first grabs more), but the **total always comes out to
9** — every job lands somewhere, exactly once.

**Use cases for fan-out:**

- CPU-bound work that can be split across cores — image resizing, hashing,
  parsing a batch of files — where you want roughly
  `runtime.NumCPU()` workers actually running in parallel.
- I/O-bound work where the bottleneck is waiting, not computing — many
  concurrent HTTP requests, database queries, or file reads, where having
  more in flight than CPU cores is fine (and often the entire point) because
  the workers spend most of their time blocked, not running.
- Any situation where the *number of jobs* is far larger than the number of
  goroutines you want handling them at once — see §4's worker pool for why
  that count is usually bounded rather than "one goroutine per job."

## 2. Fan-in: many sources, one destination

**Fan-in** is the mirror image: multiple independent channels, merged so a
single consumer can read from what looks like one stream.

```
  channel 1 ───┐
  channel 2 ───┼───► merged output
  channel 3 ───┘

   N sources, one consumer — every value from every channel ends up here
```

`02-intermediate/05-select-statement/theory.md` §7 already showed a fan-in
for exactly two channels, using a `select` loop that watches both at once.
That works fine for two — it does **not** scale cleanly to an arbitrary
number, because a `select` statement's cases are written out by hand; there
is no "select over a slice of channels" syntax. The general pattern (from
the Go blog's "Pipelines and Cancellation" article) sidesteps that entirely:
spin up one small forwarding goroutine **per input channel**, all writing
into one shared output channel, and use a `sync.WaitGroup` to know when
every forwarder has finished so the output can be closed exactly once.
`main.go`'s `merge` is that pattern, written to take any number of channels:

```go
func merge(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    wg.Add(len(channels))
    for _, c := range channels {
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v
            }
        }(c)
    }
    go func() {
        wg.Wait()
        close(out)
    }()
    return out
}
```

Two details worth calling out explicitly, because getting either one wrong
is the most common way to break this pattern:

- **The close happens in its own goroutine.** `wg.Wait()` blocks until every
  forwarder is done, but `merge` has to return a *live, already-open*
  channel immediately so its caller can start ranging over it. If the
  `wg.Wait(); close(out)` pair ran directly inside `merge` instead of inside
  `go func() { ... }()`, `merge` would never return — it'd deadlock waiting
  for forwarders that are themselves waiting for someone to start receiving
  from `out`.
- **Only `close`s once.** Exactly one goroutine (the one running
  `wg.Wait(); close(out)`) ever calls `close(out)`, no matter how many input
  channels there are. Closing a channel more than once is a runtime panic —
  which is exactly why each *input* channel gets its own forwarder that only
  ever *sends* to `out`, never closes it; only the count reaching zero via
  the shared `WaitGroup` triggers the single close.

`demoFanIn` proves the ordering really is unpredictable while the totals
stay exact: merging `gen(1,2,3)`, `gen(10,20,30)`, and `gen(100,200,300)`
always yields 9 values summing to 666, in whatever interleaving the three
generator goroutines happened to race in that run.

**Use cases for fan-in:**

- Collecting results back from a fan-out stage — see §4, this is the other
  half of a worker pool.
- Merging several independent event/data sources that should be treated as
  one logical stream downstream — multiple sensors, multiple upstream
  services' response channels, multiple log sources.
- Any "wait for all of these background operations, process whatever comes
  back, in whatever order it arrives" scenario, without wanting to write a
  hand-rolled `select` per source.

## 3. Fan-out vs. fan-in, side by side

They're often used together (§4), but they solve opposite problems and it's
worth being able to name which one a piece of code is doing at a glance:

| | Fan-out | Fan-in |
| --- | --- | --- |
| Direction | one channel → many goroutines | many channels → one channel |
| Goroutine count | **readers**: many (the workers) | **writers**: many (one forwarder per input) |
| What it solves | "I have more work than I want to process serially" | "I have several independent results/streams I need as one" |
| Coordination needed | none — channel receive already delivers each value once | a `WaitGroup` (or equivalent) to know when it's safe to close the merged output |
| Failure mode if done wrong | a slow/stuck worker just processes less — others keep going | closing the output too early (before every source is drained) panics on the next send |
| Typical use | distributing jobs across workers | collecting workers' results, or merging independent sources |

The two are complementary, not competing choices — a real pipeline stage
almost always fans work *out* to be processed and then fans the results
*back in* to whatever consumes them next, which is precisely what a worker
pool is.

## 4. Worker pool: fan-out and fan-in, bundled

A **worker pool** is a fixed-size group of goroutines that share one `jobs`
channel (fan-out) and send everything they produce into one `results`
channel (fan-in) — the two patterns above, combined into a single reusable
shape:

```
  jobs ──┬──► worker 0 ──┐
         ├──► worker 1 ──┼──► results
         └──► worker 2 ──┘
         └─────── fan-out ────┘  └── fan-in ──┘
```

`demoWorkerPool` in `main.go` wires this up with 4 workers processing 12
jobs:

```go
jobs := make(chan job)
results := make(chan result)
var wg sync.WaitGroup

wg.Add(numWorkers)
for w := 1; w <= numWorkers; w++ {
    go worker(jobs, results, &wg)
}

go func() {
    for i := 1; i <= numJobs; i++ {
        jobs <- job{id: i, input: i}
    }
    close(jobs)
}()

go func() {
    wg.Wait()
    close(results)
}()
```

Notice the shutdown sequence, because it's the part that's easy to get
wrong: `close(jobs)` tells every worker's `for j := range jobs` loop to
exit once the channel drains — but that only stops the *workers*, it
doesn't touch `results`. Closing `results` too early, before every worker
has actually finished (and thus stopped sending), would panic the next
worker that tries to send on a closed channel. That's exactly why closing
`results` is gated on `wg.Wait()` in its own goroutine, the same "wait for
completion, then close, off in a goroutine that isn't the one blocking on
`range`" shape as `merge` in §2 — a worker pool's shutdown really is just
`merge`'s shutdown, reused.

**Why bound the pool size at all** — instead of just doing `go process(j)`
for every job, unbounded? For a handful of jobs it genuinely doesn't matter.
It matters once the job count gets large: firing off one goroutine per job
against, say, a database or an external API can open more concurrent
connections than the target can handle, exhaust memory holding all of them,
or blow past a rate limit — a fixed-size pool caps how much concurrent work
is ever in flight at once, regardless of how many jobs are queued up behind
it. Choosing the pool size is then a real tuning question: CPU-bound work
usually wants a pool close to `runtime.NumCPU()`; I/O-bound work (mostly
waiting, not computing) can often run usefully larger pools since workers
spend most of their time blocked rather than competing for CPU.

**Use cases for a worker pool specifically** (as opposed to a one-off
fan-out or fan-in): rate-limited or resource-limited processing (API
clients, DB connection pools, external services with concurrency caps),
background job queues, and any "process N things, but never more than K at
once" requirement.

## 5. Pipeline: chaining stages, output → input

Because a worker pool is just fan-out + fan-in wrapped around a channel-in,
channel-out function, it composes naturally into a **pipeline**: chain
several such stages together, each one's output feeding the next one's
input.

```
  gen(1..5) ──► square (2 workers, fan-out/fan-in) ──► double (1 goroutine) ──► sum
               "stage 1"                              "stage 2"

   each stage: <-chan int in, <-chan int out — nothing more
```

This is the same pattern `merge` used in §2 (from the Go blog's "Pipelines
and cancellation"), taken to its natural conclusion: a pipeline is nothing
more than several independent stages connected by channels, where each
stage's *only* contract is "receive from one channel, send to another." A
stage doesn't need to know what produced its input or what will consume its
output — and it doesn't even need to look like the other stages internally.
`main.go`'s `square` fans out across multiple workers (fan-out + fan-in,
exactly like §4's worker pool):

```go
func square(workers int, in <-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    wg.Add(workers)
    for i := 0; i < workers; i++ {
        go func() {
            defer wg.Done()
            for v := range in {
                out <- v * v
            }
        }()
    }
    go func() {
        wg.Wait()
        close(out)
    }()
    return out
}
```

while `double` is the simplest possible stage — a single goroutine, no
fan-out at all:

```go
func double(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for v := range in {
            out <- v * 2
        }
    }()
    return out
}
```

`demoStagedPipeline` chains them:

```go
source := gen(1, 2, 3, 4, 5)
squared := square(2, source) // stage 1: fan-out across 2 workers
doubled := double(squared)   // stage 2: a single goroutine
```

`squared`'s values start flowing into `double` as soon as `square`'s workers
produce them — the stages run concurrently with each other, not one fully
finishing before the next starts. Because both stages share the identical
`<-chan int` in, `<-chan int` out shape, they're freely reorderable and
individually reusable: `square` could just as easily sit in the middle of a
longer chain (`gen → filter → square → double → sum`), unmodified, and
`double` never needs to know whether its input came from a single generator
or from a 4-worker fan-out stage.

`demoPipeline` (§4) is the same idea in its smallest form — a single stage,
`gen` feeding straight into `square` — before §5 chains a second stage onto
it.

## 6. Publish-subscribe: one publisher, many subscribers, each seeing everything

**Publish-subscribe** (pub/sub) looks like fan-out at first glance — one
source, several goroutines reading concurrently — but the delivery
guarantee is the *opposite* one:

```
                         ┌────────────┐
                   ┌────►│ subscriber │  sees 1,2,3,4,5
                   │      └────────────┘
   publish(1..5)   │      ┌────────────┐
  ─────────────────┼─────►│ subscriber │  sees 1,2,3,4,5
                   │      └────────────┘
                   │      ┌────────────┐
                   └─────►│ subscriber │  sees 1,2,3,4,5
                          └────────────┘
   one publisher, N subscribers — EVERY value reaches EVERY subscriber
```

| | Fan-out (§1) | Pub/sub (§6) |
| --- | --- | --- |
| Channels | one shared channel | one channel **per subscriber** |
| Each value goes to | exactly one reader | **every** reader |
| Adding a reader | just start another goroutine `range`ing the same channel | must register first — a reader that shows up late never sees values published before it subscribed |

A single shared channel can't deliver pub/sub semantics — a channel hands
each value to exactly one receiver, full stop, so if three goroutines
`range`d over the same channel they'd still just be splitting the stream,
not each seeing everything. Getting "every subscriber sees every value"
means each subscriber needs its *own* channel, and something that knows
about all of them to write into each one on every publish. `main.go`'s
`broker` is that something:

```go
type broker struct {
    mu          sync.Mutex
    subscribers map[int]chan int
    nextID      int
}

func (b *broker) subscribe() (int, <-chan int) {
    b.mu.Lock()
    defer b.mu.Unlock()
    id := b.nextID
    b.nextID++
    ch := make(chan int, 4)
    b.subscribers[id] = ch
    return id, ch
}

func (b *broker) publish(v int) {
    b.mu.Lock()
    defer b.mu.Unlock()
    for _, ch := range b.subscribers {
        ch <- v
    }
}
```

The `sync.Mutex` is doing different work here than the `WaitGroup`s in §2–§5:
those patterns coordinate *shutdown* (when is it safe to close?); this one
protects the `subscribers` map itself, since `subscribe`, `unsubscribe`, and
`publish` can all run concurrently and a plain Go map is not safe for
concurrent read/write. Holding the lock for the *entire* broadcast loop in
`publish` also gives a subscriber-count-consistency guarantee: nobody
subscribing or unsubscribing mid-broadcast can end up with an ambiguous
"did I get that value or not" — they either registered before the lock was
taken (and get it) or after it was released (and don't).

`demoPubSub` subscribes 3 goroutines that stay subscribed for all 5
published values, plus a 4th that calls `unsubscribe` partway through:

```go
for v := 1; v <= 5; v++ {
    if v == 3 {
        b.unsubscribe(earlyID) // happens-before publish(3) — deterministic
    }
    b.publish(v)
}
```

Because `unsubscribe` and `publish` are both called from the same
goroutine, in sequence, there's no race to reason about: the early
subscriber deterministically sees `1, 2` and nothing after — its sum comes
out to `3` every run, while the 3 persistent subscribers each sum to `15`.

**The tradeoff worth naming:** `publish` holds the lock while sending into
every subscriber's buffered channel. That's fine as long as subscribers
keep up — but if one subscriber's buffer (size 4 here) fills up because it's
slow to drain, the *send itself* blocks, and since it's happening under the
lock, it blocks `publish` for every other subscriber too, and blocks any
concurrent `subscribe`/`unsubscribe` call as well. A production broker
typically avoids this with a non-blocking send (`select { case ch <- v:
default: /* drop or count as slow */ }`) or by giving each subscriber its
own forwarding goroutine reading from an internal queue, so one slow
consumer can't stall the whole broadcast.

**Use cases for pub/sub:** event systems where multiple independent parts
of a program need to react to the same event (config changes, cache
invalidation, UI state updates), broadcasting shutdown/cancellation signals
to several goroutines at once, and any "many listeners, one source of
truth" design — the in-process version of what Kafka topics or Redis
Pub/Sub do across process boundaries.

## 7. Select with timeout: bound how long you're willing to wait

Every pattern so far quietly assumes whatever's on the other end of a
channel eventually shows up. Real systems don't get that guarantee — a
server can simply never answer. Go's idiomatic answer isn't a special
"receive with a deadline" method on channels (there isn't one); it's
racing the real operation against `time.After` inside a `select`:

```go
select {
case <-dial(dialDelay):
    fmt.Println("connected")
case <-time.After(timeout):
    fmt.Println("timed out — giving up")
}
```

`time.After(d)` returns a channel that fires exactly once, `d` after it was
called. `select` blocks until *either* case is ready and takes whichever
wins — so the timeout case winning means the real work simply took too
long, and the caller moves on instead of blocking forever. This is the same
select-races-two-channels idea `02-intermediate/05-select-statement`
covers in isolation (see its theory.md §3); here it's the pattern applied to
a realistic scenario.

`demoSelectTimeout`'s `dial` stands in for a network client connecting to a
server — work that finishes after some delay, delivered on a channel, just
like a real `net.DialTimeout` or `http.Client.Do` would eventually deliver a
connection or an error:

```go
connect("fast server", 100*time.Millisecond, 1*time.Second)        // wins the race, connects
connect("unresponsive server", 2*time.Second, 200*time.Millisecond) // loses, times out
```

**The pitfall this pattern doesn't solve by itself:** losing the race
doesn't stop the losing side. In `demoSelectTimeout`, the `dial` goroutine
for the "unresponsive server" case is still out there, sleeping for the
full 2 seconds and then sending into a channel nobody will ever read from
again — a leaked goroutine (and, for a real network call, a connection
attempt that keeps running in the background) that `select`'s timeout alone
does nothing to cancel. `time.After` bounds how long the *caller* waits; it
doesn't reach into the other goroutine and stop it. Actually cancelling the
losing side needs an explicit cancellation signal threaded through it — a
`context.Context` passed into `dial` so it can `select` on `ctx.Done()`
internally and abandon its own work, exactly the mechanism
`01-context-package/theory.md` covers in depth.

**Real-world use cases:** a network client that gives up dialing a
non-responsive server rather than hanging indefinitely, bounding how long
an RPC call or database query is allowed to take, and any "try this, but
don't wait more than N seconds" requirement — which is most operations that
cross a process or network boundary.

## 8. Semaphore: capping concurrent access with a buffered channel

A **semaphore** bounds how many goroutines can be inside some section of
code — or holding some limited resource — at the same time. §4's worker
pool already bounds concurrency, but it does so by controlling *how many
goroutines exist*: exactly `numWorkers` of them, for the whole run. A
semaphore bounds it the other way around: goroutines can be created freely
(one per task, as many tasks as there are), but each one must acquire a
slot before doing the limited part and release it afterward.

```
   10 goroutines exist immediately           semaphore, capacity 3
   ┌───┐┌───┐┌───┐┌───┐┌───┐┌───┐        ┌─────────────────────┐
   │ 1 ││ 2 ││ 3 ││ 4 ││ 5 ││...│ ──────► │ [●][●][●]  (3 slots)│
   └───┘└───┘└───┘└───┘└───┘└───┘        └─────────────────────┘
                                           only 3 acquire() calls
                                           succeed at once — the
                                           rest block until a
                                           release() frees a slot
```

The implementation leans entirely on a channel property already used
elsewhere in this file (§1's fan-out: a channel hands off exactly one value
per receive) combined with the fact that a **buffered** channel's send
blocks once the buffer is full:

```go
type semaphore chan struct{}

func newSemaphore(n int) semaphore { return make(semaphore, n) }

func (s semaphore) acquire() { s <- struct{}{} } // blocks once n slots are taken
func (s semaphore) release() { <-s }             // frees one slot
```

`acquire` sending into a channel of capacity `n` succeeds instantly for the
first `n` callers — each send just adds one more `struct{}{}` to the
buffer — and blocks the `(n+1)`th caller until some earlier goroutine calls
`release`, which receives one value out and makes room. The buffer's
capacity *is* the limit; there's no counter to get out of sync because the
channel's internal length is the counter. `struct{}{}` (the empty struct)
is the conventional value to use here — it takes zero bytes, since nothing
about *which* value is in the channel matters, only how many are.

`demoSemaphore` spawns all 10 task goroutines up front — nothing bounds
*how many exist* — but the semaphore's capacity of 3 bounds how many are
ever inside the guarded section simultaneously:

```go
sem := newSemaphore(3)
for i := 1; i <= 10; i++ {
    go func(id int) {
        sem.acquire()
        defer sem.release()
        // ... the limited work happens here ...
    }(i)
}
```

Tracking a high-water mark with an atomic counter confirms it: however the
scheduler happens to interleave the 10 goroutines on a given run, the
number holding a slot at once never exceeds 3.

**Semaphore vs. worker pool** — both bound concurrency to the same number,
but answer a different question:

| | Worker pool (§4) | Semaphore (§8) |
| --- | --- | --- |
| Goroutine count | fixed at `numWorkers`, reused across all jobs | one per task, created and discarded per task |
| What's bounded | how many goroutines exist | how many goroutines are inside the guarded section at once |
| Natural fit | a queue of homogeneous jobs, one channel in, one channel out | an existing goroutine-per-request/per-task shape (e.g. an HTTP handler) that just needs to throttle one particular call inside it |

A semaphore is usually the better fit when the concurrency you want to
limit is only *part* of a goroutine's work — e.g. an HTTP handler
goroutine that Go's `net/http` already creates one of per request, where
only the outbound call to a rate-limited downstream API needs throttling,
not the whole handler.

**Use cases:** capping concurrent outbound requests to a rate-limited API,
limiting how many files are open or how many DB connections are checked out
at once, and any "let as many goroutines run as want to, but never more
than N doing *this specific thing* at the same time" requirement.

## 9. Common pitfalls

- **Forgetting to close the jobs channel.** If nothing ever closes `jobs`,
  every worker's `range jobs` loop blocks forever once the real jobs run
  out — a permanent goroutine leak, one per worker, that never gets cleaned
  up because nothing ever tells them to stop.
- **Closing a channel from more than one goroutine, or more than once.**
  Both panic at runtime ("close of closed channel"). This is precisely why
  `merge` and the worker pool above route every close through a single
  `wg.Wait(); close(...)` call site — never let multiple producers each try
  to close the channel they're sharing.
- **Closing a shared output channel before every sender has finished.**
  Sending on a closed channel also panics ("send on closed channel"). A
  `WaitGroup` sized to the exact number of senders, waited on before the
  close, is what prevents this — not a fixed `time.Sleep`, not "close it
  after the loop that started the goroutines," since neither of those
  actually guarantees every sender is done.
- **Sizing a worker pool without a reason.** "More workers" isn't free —
  past the point where workers are competing for CPU (for CPU-bound work)
  or overwhelming whatever they're calling (for I/O-bound work), adding more
  just adds contention. Pick the size based on what's actually being
  bottlenecked, not by guessing.
- **Broadcasting under a lock with no escape hatch for a slow subscriber.**
  §6's `publish` sends to every subscriber while holding the broker's
  mutex; if one subscriber's buffered channel is full and nobody's draining
  it, that send blocks — and since it's under the lock, it stalls every
  other subscriber's delivery and every concurrent `subscribe`/
  `unsubscribe` call too. Either size buffers generously for the expected
  load, or make `publish` non-blocking per subscriber (`select` with a
  `default` that drops or counts the message) so one stuck consumer can't
  freeze the whole broker.
- **Assuming a lost `select`/`time.After` race stops the loser.** §7's
  timeout only stops the *caller* from waiting — the goroutine doing the
  actual work (a `dial`, an RPC, a query) keeps running unless it's
  explicitly told to stop via something like a `context.Context`. A timeout
  without a cancellation signal threaded into the losing side just leaks
  that goroutine instead of blocking on it.
- **Forgetting to `release` a semaphore slot.** §8's `acquire`/`release`
  pair only bounds concurrency if every `acquire` is matched by exactly one
  `release`, on every code path — including early returns and panics. That
  is exactly why `demoSemaphore` calls `sem.release()` via `defer`,
  immediately after `acquire()` succeeds: a slot leaked by a goroutine that
  returned early without releasing it permanently shrinks the effective
  limit by one, for the lifetime of the program.

---

## Quick reference

| Pattern | Shape | Solves | Built from |
| --- | --- | --- | --- |
| Fan-out | 1 channel → N goroutines | distribute work across workers | channels' built-in one-receiver-per-value delivery |
| Fan-in | N channels → 1 channel | merge independent results/streams | one forwarder goroutine per input + `WaitGroup` + a single close |
| Worker pool | fan-out (jobs) + fan-in (results) | bounded, reusable job processing | §1 and §2, combined |
| Pipeline | independent stages chained, output→input | multi-stage processing | channel-in/channel-out stages (§1–§4), connected end to end |
| Publish-subscribe | 1 publisher → N per-subscriber channels, every value to every one | broadcast to independent listeners | one channel per subscriber + a `Mutex`-protected registry |
| Select with timeout | real work raced against `time.After(d)` in a `select` | bound how long to wait before giving up | `select`'s "first ready case wins" semantics |
| Semaphore | N goroutines hold a slot at once, out of any number that exist | cap concurrent access to a limited resource | a buffered channel of capacity N, `acquire` = send, `release` = receive |

| Rule | Why |
| --- | --- |
| Close `jobs` once every value has been sent | lets every worker's `range` loop exit — no leaked goroutines |
| Never close a channel from more than one goroutine | closing twice panics |
| Only close a shared output after a `WaitGroup` confirms every sender is done | sending on a closed channel panics |
| Do the `wg.Wait(); close(...)` pair in its own goroutine | lets the function return a live channel immediately instead of deadlocking |
| Guard a shared subscriber registry with a `Mutex` | plain maps aren't safe for concurrent read/write |
| Pair a `select`/`time.After` timeout with real cancellation (e.g. `context.Context`) if the losing side must actually stop | a lost race alone doesn't stop the abandoned goroutine — it just stops the caller from waiting on it |
| Match every semaphore `acquire` with exactly one `release`, via `defer` | a leaked slot permanently shrinks the effective concurrency limit |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. A semaphore with zero slots

In `demoSemaphore`, set `limit = 0`.

<details>
<summary>What happens</summary>

**`fatal error: all goroutines are asleep - deadlock!`**. `make(chan struct{}, 0)`
is unbuffered, so `acquire()` can only succeed if someone is receiving at that
moment, and nobody ever is. The channel's capacity *is* the semaphore's count.

</details>

### 2. Never close `results`

In `demoWorkerPool`, delete `close(results)`.

<details>
<summary>What happens</summary>

All jobs complete, then the program dies with a **deadlock**: `range results`
is waiting for a close that never comes. Every `range` over a channel needs
exactly one closer, usually a goroutine that does `wg.Wait(); close(ch)`.

</details>

### 3. Abandon a pipeline

```go
func gen() <-chan int {
    out := make(chan int)
    go func() { for i := 0; ; i++ { out <- i } }()
    return out
}

for range 100 { ch := gen(); <-ch } // take one value, walk away
fmt.Println(runtime.NumGoroutine())
```

<details>
<summary>What happens</summary>

It prints **`101`**. Every generator is stuck forever on its next send. That's
a goroutine leak, and the GC will never collect a blocked goroutine. This is why
the pipeline stages in this lesson take a `done` channel or a `context`.

</details>
