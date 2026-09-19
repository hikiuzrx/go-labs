# Concurrency Patterns: Fan-Out, Fan-In, and Worker Pools

Channels and goroutines are primitives; fan-out, fan-in, and the worker pool
are the shapes people actually build out of them once real work needs
distributing across, or collecting back from, more than one goroutine. This
file is the theory companion to [`main.go`](./main.go), which has a
runnable, race-detector-clean example for every section below.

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

## 5. Composing stages into a pipeline

Because a worker pool is just fan-out + fan-in wrapped around a channel-in,
channel-out function, it composes naturally into a **pipeline**: chain
several such stages together, each one's output feeding the next one's
input. `main.go`'s `square` is written exactly this way — take a channel,
return a channel, fan out across `workers` goroutines internally:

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

`demoPipeline` chains a generator straight into it:

```go
source := gen(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
squared := square(4, source)
```

Each stage only needs to know "receive from one channel, send to another" —
it doesn't need to know anything about what produced its input or what will
consume its output. That's what makes pipeline stages composable: `square`
here could just as easily sit in the middle of a longer chain
(`gen → filter → square → sum`), unmodified, because its entire contract is
`<-chan int` in, `<-chan int` out.

## 6. Common pitfalls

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

---

## Quick reference

| Pattern | Shape | Solves | Built from |
| --- | --- | --- | --- |
| Fan-out | 1 channel → N goroutines | distribute work across workers | channels' built-in one-receiver-per-value delivery |
| Fan-in | N channels → 1 channel | merge independent results/streams | one forwarder goroutine per input + `WaitGroup` + a single close |
| Worker pool | fan-out (jobs) + fan-in (results) | bounded, reusable job processing | §1 and §2, combined |
| Pipeline | worker pools chained, output→input | multi-stage processing | repeated §4, one stage per step |

| Rule | Why |
| --- | --- |
| Close `jobs` once every value has been sent | lets every worker's `range` loop exit — no leaked goroutines |
| Never close a channel from more than one goroutine | closing twice panics |
| Only close a shared output after a `WaitGroup` confirms every sender is done | sending on a closed channel panics |
| Do the `wg.Wait(); close(...)` pair in its own goroutine | lets the function return a live channel immediately instead of deadlocking |
