# Goroutines & the Go Scheduler

A **goroutine** is the smallest unit of execution in Go — a function running
concurrently with other functions, managed entirely by the Go **runtime**,
not the operating system. This file is the theory companion to
[`main.go`](./main.go), which has a minimal runnable example.

Run the example:

```bash
go run main.go
```

---

## 1. What a goroutine actually is

You start one with the `go` keyword:

```go
go someFunction()
```

That's it — `someFunction` now runs *concurrently* with whatever comes next
in the calling function. No thread handle, no pool to manage, no explicit
join.

Under the hood, a goroutine is a small runtime-managed struct (Go calls it a
`g`) that holds:

- a **stack** — tiny to start (about 2 KB), growing and shrinking dynamically
  as the call depth changes (an OS thread's stack, by contrast, is fixed-size
  and typically megabytes, reserved up front).
- its **status** (runnable, running, waiting, ...).
- a **program counter** — where to resume if it's paused.

Creating one doesn't create an OS thread. It gets queued as work for the Go
scheduler, which decides *when* and on *which* OS thread it actually runs.

### Why this is cheap

| | OS thread | Goroutine |
| --- | --- | --- |
| Created by | the kernel | the Go runtime (user-space) |
| Initial stack | fixed, ~1–8 MB | ~2 KB, grows/shrinks |
| Creation cost | syscall, kernel bookkeeping | cheap struct allocation |
| Context switch | kernel trap, full register save | userspace, just a few registers |
| Practical ceiling | thousands | millions |

Because goroutines are so much lighter, "one goroutine per request" or "one
goroutine per connection" is normal Go style — spawning a thread per request
would be a bad idea at any real scale, but spawning a goroutine per request
is the idiomatic default.

### Go doesn't map goroutines to OS threads 1:1

This is the core design decision: Go schedules **many goroutines onto few OS
threads** (an M:N model — M goroutines, N threads, typically N ≈ number of
CPU cores). The OS only ever sees a small, roughly-fixed number of threads;
all the concurrency above that is multiplexed by Go's own scheduler in
userspace. That's what the rest of this file — the GMP model — describes.

---

## 2. `main` ends → the program ends, period

The `main` goroutine is special: when the `main` function returns, the
program exits **immediately**. It does **not** wait for other goroutines to
finish. Any goroutine still running is simply killed mid-flight — no
cleanup, no error, nothing.

```go
func main() {
    go func() {
        time.Sleep(1 * time.Second)
        fmt.Println("did I make it?") // never printed
    }()
    fmt.Println("main is done")
    // main returns here — the program exits before the goroutine wakes up
}
```

This is why concurrent Go code almost always needs an explicit way to wait:
a `sync.WaitGroup`, a channel receive, or blocking on a result. Nothing about
`go f()` implicitly synchronizes with the caller — you have to ask for that.

`main.go` in this chapter demonstrates a milder version of the same thing:
`lazyCounter("world")` runs synchronously in `main` while `lazyCounter("hello")`
runs as a goroutine — whichever interleaving happens, once `main` falls off
the end, everything stops.

---

## 3. The GMP model

Go's scheduler is described by three letters:

- **G — Goroutine.** The unit of work: a function plus its stack and state.
- **M — Machine.** An actual OS thread. This is what the kernel schedules
  and what really executes instructions on a CPU core.
- **P — Processor.** A logical, Go-runtime-only resource that holds a queue
  of runnable goroutines and is required for an M to execute Go code.

```
                +-------------------+       +-------------------+
                |        P0         |       |        P1         |
                |  local: [G1,G2,G3]|       |  local: [G4,G5]   |
                +---------|---------+       +---------|---------+
                          |                            |
                +---------v---------+       +----------v--------+
                |        M0         |       |        M1         |
                |     OS thread     |       |     OS thread     |
                +-------------------+       +-------------------+

                                    ⬇
                       +-----------------------+
                       |     Global queue      |
                       |    [G6, G7, G8, ...]  |
                       +-----------------------+
```

The number of **P**s is fixed by `GOMAXPROCS` (default: number of CPU cores).
This is the real limit on how much Go code can run *in parallel* at once —
not the number of goroutines, and not the number of OS threads. An M can
only execute Go code while holding a P; **G:M** can be many-to-many, but
**an M without a P is not running Go code.**

### G — Goroutine

- Created by `go f()`, queued onto a P's local run queue (or the global
  queue if the local one is full or there's no current P context).
- Cheap enough that a program can have hundreds of thousands of them alive
  waiting on channels, timers, or I/O.

### M — Machine (OS thread)

- Wraps a real OS thread; this is the thing the kernel actually runs.
- Go creates threads on demand and reuses them — it does **not** spin up a
  new thread for every goroutine.
- An M must be attached to a P to run goroutines. If more Ms are blocked
  (see §5) than there are Ps, Go creates or wakes another M so a P doesn't
  sit idle.

### P — Processor

- A logical "permission slot" to run Go code, holding a **local run queue**
  (a small fixed-size ring buffer, 256 slots).
- Always paired 1:1 with an M while executing.
- `GOMAXPROCS` Ps exist total — e.g. 8 cores → P0..P7.

In short: **P decides what's runnable next; M is the thing that actually
runs it.**

---

## 4. Local queue, global queue, work stealing

Each P prefers to schedule from its **own** local queue — no locking needed,
since only that P's M pushes/pops the head. New goroutines usually land on
the local queue of the P that created them.

The **global queue** is a single shared list used as overflow (when a local
queue is full) and as a fallback source of work. Because *every* P can touch
it, reading or writing it requires taking a lock — which is comparatively
expensive if it happens constantly.

So when a P runs dry, it doesn't go straight to the global queue. It tries,
in order:

1. **Its own local queue** — free, no contention.
2. **Steal from another P's local queue** — take goroutines from the *tail*
   of a random victim P's queue, using an atomic compare-and-swap rather
   than a lock (see §4.1). Cheap, and doesn't stall the victim.
3. **The global queue** — only as a last resort, since this needs the lock.

```
                             GLOBAL RUN QUEUE
                           +-------------------+
                           |  [G7, G8, G9, G10]|
                           +-------------------+
                                    ▲
                                    │  (lock required)
+------------+      +------------+  │   +------------+
|    P0      |<---->|     M0     |  │   | running G3 |
| local:     |      | OS thread  |  │   +------------+
| [G3, G4]   |      +------------+  │
+------------+                      │
                                    │
+------------+      +------------+  │
|    P1      |<---->|     M1     |--+   P1's queue is empty:
| local: []  |      | OS thread  |      1. try to steal from P0/P2
+------------+      +------------+      2. else, lock + pull from global
```

This ordering — local, then steal, then global — is what keeps the common
case lock-free and only pays the synchronization cost when it's actually
necessary.

### 4.1 Why stealing uses atomics instead of a lock

A local queue has exactly one writer at its **head** (the owning P), so
head operations need no synchronization at all. The **tail** is different:
other Ps are allowed to steal from there, so tail bookkeeping (head/tail
indices into the ring buffer) is updated with an atomic
**compare-and-swap (CAS)**:

```
CAS(address, old, new):
    if *address == old:
        *address = new
        return true   // success — we own that slice of the queue now
    return false       // someone else moved it first — retry or give up
```

CAS is a single CPU instruction: no OS involvement, no thread ever goes to
sleep. If two Ps race to steal from the same victim, one wins and the other
just retries or moves on. That's why work-stealing is "lock-free": failure
just means "try again," not "block."

A **mutex**, by contrast, is a full lock: `Lock()` puts the caller to sleep
if the lock is held, and `Unlock()` wakes a waiter — involving the OS
scheduler, not just a CPU instruction. Mutexes handle arbitrary multi-step
mutations safely (which is why the global queue, a shared linked list where
"pop" means unlinking a node and fixing several pointers, needs one), but
they cost more under contention. CAS only works for simple, single-word
updates (an index, a pointer) — which is exactly what moving the boundary
of a ring buffer is.

---

## 5. Blocking syscalls don't freeze the scheduler

A goroutine can block — a slow syscall, blocking file I/O, cgo calls. If
that blocked the M's only P too, every other goroutine queued on that P
would stall. Go avoids this:

```
Before:                                    After (syscall detected):
+----+      +----+      +--------+         +----+        +----+  blocked
| P0 |<---->| M0 |<---->| G1 sys |         | P0 |         | M0 |<-- on syscall
+----+      +----+      +--------+         +----+         +----+
                                              |
                              detaches, gets picked up by a new/idle M
                                              |
                                              v
                                    +----+      +----+      +----+
                                    | P0 |<---->| M2 |<---->| G2 |
                                    +----+      +----+      +----+
```

1. **Detect** — the runtime notices `G1` is entering a blocking syscall.
2. **Detach** — `P0` is handed off, freed from the now-blocking `M0`.
3. **Reassign** — `P0` pairs with an idle M from Go's thread pool, or a
   brand-new OS thread if none is free, and keeps running `G2`, `G3`, ...
4. **Reintegrate** — once the syscall returns, `M0` (with `G1`) tries to
   grab a P to resume `G1`; if none is free, `G1` goes back on a run queue
   and `M0` returns to the idle thread pool.

This is why blocking I/O in one goroutine doesn't stall unrelated goroutines
running on the same P — the P simply migrates to a thread that isn't stuck.

(Note: pure CPU-bound goroutines that never call into the runtime — e.g. a
tight loop with no function calls or channel ops — are a separate,
much rarer problem; the runtime has cooperative preemption points to handle
most of that too, but it doesn't come up in the syscall path above.)

---

## 6. Why this design pays off

- **Cheap units of concurrency** — thousands to millions of goroutines are
  fine because they're ~2 KB stacks scheduled in userspace, not OS threads.
- **Few, reused OS threads** — the expensive resource (threads) stays
  roughly bounded by `GOMAXPROCS` plus however many are temporarily parked
  on blocking syscalls.
- **Lock-free common path** — local queues need no locking; stealing uses
  atomics; the global queue's lock is the rare fallback, not the norm.
- **Blocking I/O doesn't stall the world** — a P detaches from a blocked M
  and keeps running other goroutines on a different thread.

Together, this is what lets `go someFunc()` be a cheap, idiomatic default in
Go instead of something you reach for sparingly, the way you would with raw
OS threads.

---

## Quick reference

| Term | What it is |
| --- | --- |
| `G` (Goroutine) | A function + stack + state, scheduled by Go, not the OS |
| `M` (Machine) | A real OS thread — what the kernel actually runs |
| `P` (Processor) | Logical slot (count = `GOMAXPROCS`) holding a local run queue; required for an M to run Go code |
| Local run queue | Per-P queue; head touched only by the owner (no lock), tail stealable via CAS |
| Global run queue | Single shared queue; requires a mutex; used as overflow/fallback |
| Work stealing | An idle P takes goroutines from another P's queue tail before touching the global queue |
| CAS | Atomic single-instruction "swap if unchanged" — no blocking, retry on failure |
| Mutex | Full lock — blocks (sleeps) the caller if held; needed for multi-step mutations like the global queue's linked list |
| `main` returns | Program exits immediately — other goroutines are not waited for or completed |

### Further reading

Sarvesh Sharma, ["Understanding the Go Scheduler: The GMP Model Explained"](https://medium.com/@sharmasarvesh826/understanding-the-go-scheduler-the-gmp-model-explained-dee532c15c5f) — the article this chapter's diagrams and explanations were adapted from.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Make both calls concurrent

Change `lazyCounter("world")` to `go lazyCounter("world")`.

<details>
<summary>What happens</summary>

It **prints nothing** and exits immediately. When `main` returns, the program
ends, and running goroutines are killed without being waited for. Something has
to block `main`; `sync.WaitGroup` is the usual tool.

</details>

### 2. Remove the sleep

Delete the `time.Sleep` in `lazyCounter`.

<details>
<summary>What happens</summary>

You'll usually see five `world`s and few or no `hello`s, and it varies between
runs. Without the sleep, `main`'s loop finishes before the scheduler gets the
other goroutine going. Goroutine interleaving is never guaranteed. Don't write code
that depends on it.

</details>

### 3. Start 100,000 of them

```go
var wg sync.WaitGroup
for range 100_000 {
    wg.Add(1)
    go func() { defer wg.Done(); time.Sleep(time.Second) }()
}
fmt.Println(runtime.NumGoroutine())
wg.Wait()
```

<details>
<summary>What happens</summary>

It finishes in about **one second**, not 100,000 seconds, and uses a few hundred
MB at most. Each goroutine starts with a ~2 KB stack and sleeping ones don't
occupy an OS thread. Try the same with 100,000 OS threads in another language.

</details>
