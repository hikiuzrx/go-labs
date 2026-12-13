# Synchronization Primitives: Mutex, WaitGroup, Map, Cond, Once

Channels are Go's headline concurrency tool, but `sync` is where the
lower-level, shared-memory primitives live — the ones channels are
themselves partly built from. This file is the theory companion to
[`main.go`](./main.go), which has a runnable, race-detector-clean example
for every section below.

Run the examples:

```bash
go run main.go
# or, to see the race detector confirm there's nothing to catch:
go run -race main.go
```

---

## 1. `sync.Mutex`: mutual exclusion

A `Mutex` guarantees that only one goroutine at a time executes the code
between `Lock()` and `Unlock()` — the **critical section**. `main.go`'s
`demoMutex` shows the canonical reason: `counter++` is not one operation,
it's *read, add one, write back*, and two goroutines can interleave those
three steps and silently lose an increment. `mu.Lock()`/`mu.Unlock()`
around it makes the three steps atomic with respect to every other
goroutine that also locks `mu`.

### What's actually inside it

```go
type Mutex struct {
    state int32
    sema  uint32
}
```

Eight bytes, total. `state` packs four things into one 32-bit word:

```
Mutex.state (int32)
┌──────────────────────────────────────────┬───┬───┬───┐
│         waiter count (29 bits)            │ S │ W │ L │
└──────────────────────────────────────────┴───┴───┴───┘
                                              │   │   └─ mutexLocked   (bit 0)
                                              │   └───── mutexWoken    (bit 1)
                                              └───────── mutexStarving (bit 2)
```

`sema` is a separate runtime semaphore used only when a goroutine actually
has to sleep waiting for the lock.

### The fast path

`Lock()` first tries exactly **one atomic compare-and-swap**: state `0` →
`mutexLocked`. If nothing else holds the lock, this succeeds immediately —
no syscall, no scheduler involvement, just one CPU instruction. This is the
overwhelmingly common case for a lock held briefly and mostly uncontended,
and it's why an uncontended `Mutex` is extremely cheap to use liberally.

### The slow path, spinning, and parking

```
Lock()
  │
  ▼
CAS(state: 0 → locked)?
  │yes                       │no
  ▼                          ▼
 done                  lockSlow():
                          worth spinning? (multicore, few iterations,
                          another P idle) — spin a few times, retry CAS
                              │found it              │still locked
                              ▼                       ▼
                             done          increment waiter count,
                                           runtime_SemacquireMutex
                                           (goroutine parked — 0% CPU,
                                            not on any run queue)
                                                       │
                                          woken later by Unlock's
                                                Semrelease
```

Active **spinning** (busy-looping briefly instead of parking immediately)
exists because parking and re-waking a goroutine has real cost — if the
lock is about to be released in a few nanoseconds anyway, spinning avoids
that round-trip. The runtime only spins under conditions where it's likely
to pay off (a multi-core machine with an idle P available, and only for a
few iterations) — it's not a naive busy-wait.

### Normal mode vs. starvation mode

```
NORMAL MODE — optimizes throughput, deliberately unfair
  Unlock() wakes the oldest waiter, but a brand-new goroutine calling
  Lock() right now can still CAS the lock away before the woken waiter
  gets scheduled ("barging"). Usually fine — fewer context switches,
  higher total throughput.

  G1 (waiting) ◄── woken ──┐
                            │
  G2 (fresh Lock() call) ──┴──► wins the CAS first, barges in
  G1 goes back to sleep; its wait time keeps growing...

STARVATION MODE — a fairness guarantee, entered once some waiter has been
waiting longer than 1ms
  Ownership is handed DIRECTLY to the front of the queue. New arrivals
  don't spin or race a CAS at all — they go straight to the back of the
  line. The mutex drops back to normal mode once the queue empties or the
  front waiter's wait time falls under the threshold.
```

This two-mode design is why Go's `Mutex` can be both "fast in the common
case" and "bounded worst-case latency under contention" — pure barging
(fast but can starve a waiter indefinitely) and pure FIFO (fair but slower
under light contention) are each wrong on their own; switching between them
based on measured wait time gets both.

`RWMutex` is the same primitive extended with a reader count, letting any
number of `RLock()` holders run concurrently as long as no `Lock()` (writer)
is held or waiting; not covered with its own demo here, but everything
above about the underlying wake/park mechanics still applies to it.

## 2. `sync.WaitGroup`: wait for a batch to finish

`demoWaitGroup` spawns 5 goroutines and waits for all of them with exactly
three calls: `Add`, `Done` (deferred in each goroutine), `Wait`.

### What's inside it

```go
type WaitGroup struct {
    noCopy noCopy
    state  atomic.Uint64 // counter (high 32 bits) + waiter count (low 32 bits)
    sema   uint32
}
```

```
WaitGroup.state (uint64, all changes are atomic)
┌─────────────────────────────────┬─────────────────────────────────┐
│      counter (high 32 bits)     │    waiter count (low 32 bits)   │
└─────────────────────────────────┴─────────────────────────────────┘
     ↑ Add(delta) adds delta here      ↑ Wait() increments this,
                                          then parks on `sema`
```

- **`Add(delta)`** atomically adds `delta` to the counter half. A negative
  counter panics ("negative WaitGroup counter") — `Done()` is just
  `Add(-1)`.
- **`Wait()`**: if the counter is already 0, returns immediately — no
  parking at all. Otherwise it atomically increments the waiter-count half
  and parks on `sema` via `runtime_Semacquire`.
- When `Add` drops the counter to exactly 0 **and** the waiter count is
  non-zero, it calls `runtime_Semrelease` once **per waiter**, releasing
  every parked `Wait()` call in that moment — not one at a time, all of
  them:

```
Add(3)              counter: 0 → 3
Wait() (goroutine A) counter != 0 → waiter count 0 → 1, park
Wait() (goroutine B) counter != 0 → waiter count 1 → 2, park

Done()  = Add(-1)   counter: 3 → 2
Done()  = Add(-1)   counter: 2 → 1
Done()  = Add(-1)   counter: 1 → 0   ← hits zero with 2 waiters parked
                     → Semrelease × 2 → A and B both resume together
```

### The pitfall this section's comment demonstrates (without running it)

```
BUGGY: Add() inside the goroutine            CORRECT: Add() before `go`
  main: go func(){ wg.Add(1); work() }()       main: wg.Add(1)
  main: wg.Wait()                              main: go func(){ work() }()
        ↑ counter can still be 0 here —        main: wg.Wait()
          the goroutine hasn't run its                ↑ counter is
          Add(1) yet, so Wait() returns                 already 1 —
          immediately, before work() starts             correctly blocks
```

**Rule:** always call `Add` in the goroutine that's about to spawn the
worker, *before* `go`, never as the first line inside the worker itself.

## 3. `sync.Map`: a map built for two specific concurrent-access patterns

A plain `map` is not safe for concurrent use — concurrent reads and writes
panic at runtime ("concurrent map read and map write"), by design, so bugs
surface immediately instead of corrupting data silently. `sync.Map` is a
specialized alternative for exactly two situations: **(1)** a key is
written once and read many times afterward (a cache that only grows), or
**(2)** many goroutines each read, write, and overwrite *disjoint* sets of
keys, so a single shared `Mutex` around a plain map would become a
contention bottleneck. `demoSyncMap` runs `Store`, `Load`, `LoadOrStore`,
`Delete`, and `Range`.

### The two-map architecture

```
                    ┌───────────────────────────────┐
   Load / Store      │  read: atomic.Pointer[readOnly] │   lock-free fast path
   (key already      │  { m map[any]*entry, amended }  │   — plain atomic load,
    in read)  ───────►│                                  │   no mutex touched
                      └───────────────────────────────┘
                                    │ miss, and amended == true
                                    ▼
                      ┌───────────────────────────────┐
   Store (new key) ──►│  dirty: map[any]*entry          │   guarded by a real
                      │  (plain map, protected by mu)   │   sync.Mutex — slow
                      └───────────────────────────────┘   path
                                    │
                       misses (Load fallthroughs) ≥ len(dirty)?
                                    │ yes
                                    ▼
                     promote: read ← dirty, dirty ← nil, misses ← 0
```

`Load` checks the atomic `read` snapshot first — a single atomic pointer
load, no lock, safe from any number of concurrent goroutines. Only when
the key is missing there *and* the map has been "amended" (meaning newer
keys exist only in `dirty`) does it fall through to lock `mu` and check
`dirty`. Every such fallthrough increments a miss counter; once misses
reach `len(dirty)`, the whole `dirty` map is promoted to become the new
`read` snapshot in one atomic pointer swap. This amortizes the cost of
"syncing" the two maps over many misses instead of paying it on every one.

`Store`ing a value for a key that already exists in `read` can also update
it lock-free — each entry is really a pointer (`*entry` wrapping an
`unsafe.Pointer`) to the value, and updating an *existing* entry in place
is just an atomic pointer swap, no map mutation and no lock required.
`sync.Mutex` is only ever needed for the case that actually requires
touching Go's built-in map internals: adding a brand-new key to `dirty`.

This is exactly why `sync.Map` isn't a drop-in "faster map for everything":
its speed comes from making *reads of existing keys* and *updates of
existing keys* nearly free, at the cost of new-key writes still needing the
mutex-guarded path. A workload that's mostly new keys, or mixed
reads/writes of the *same* small key set from every goroutine, often does
better with a plain `map` behind an `RWMutex` than with `sync.Map` — measure
before reaching for it.

## 4. `sync.Cond`: waiting for an arbitrary condition

A `Mutex` protects a critical section; a `Cond` lets a goroutine sleep
*inside* one until some condition involving the protected data becomes
true, without holding the lock while it sleeps. `main.go` has two demos:
`demoCondSignal` (a single waiting consumer, woken with `Signal`) and
`demoCondBroadcast` (several waiters, all woken together with `Broadcast`).

### Why `Wait()` has to do three things atomically

```go
type Cond struct {
    L      Locker // typically a *Mutex, already held by the caller
    notify notifyList
    // ...
}
```

`Wait()` must be called with `L` already locked. It then, as one atomic
sequence with respect to `notify`:

```
Cond.Wait():
  1. register this goroutine on the notify list (take a ticket)
  2. L.Unlock()
  3. park — sleep until this specific ticket is notified
  4. L.Lock()      (re-acquire before returning to the caller)
```

If you tried to build this yourself from separate `Unlock()`/park/`Lock()`
calls, there's a window between step 2 and step 3 where a `Signal()` from
another goroutine could fire and be **lost** — nobody is registered as
waiting yet, so nothing wakes up, and the signal isn't remembered for
later. This is the classic **lost wakeup** bug. `Cond.Wait()` closes that
window by taking the ticket *before* unlocking, so no `Signal`/`Broadcast`
that happens after `Wait()` is called can ever be missed.

### Signal vs. Broadcast vs. a closed channel

```
Signal()    wakes the ONE longest-waiting goroutine, if any are waiting.
            Nobody waiting right now? The call is simply a no-op — the
            signal is NOT queued for whoever calls Wait() next.

Broadcast() wakes EVERY goroutine currently waiting, all at once — the
            same "resolve the whole queue in one step" idea as close()
            on a channel (03-advanced/01-context-package/theory.md §3
            covers that mechanism in detail).

close(ch)   also wakes every current AND future receiver — but
            permanently. A channel can never be un-closed or closed a
            second time. A Cond has no such one-shot restriction:
            Broadcast can be called again, any number of times, across
            the Cond's whole lifetime, each time some new condition
            becomes true.
```

Because a `Signal`/`Broadcast` sent to nobody is simply dropped, and a
`Broadcast` can wake a goroutine whose *own* specific condition still isn't
satisfied, every `Wait()` caller must re-check its condition in a `for`
loop, never a plain `if` — exactly the shape both demos use:

```go
for len(mailbox) == 0 && !done {
    cond.Wait()
}
```

## 5. `sync.Once`: run an initializer exactly once

```go
type Once struct {
    done atomic.Uint32
    m    Mutex
}
```

`demoOnce` fires `Do` from 10 goroutines concurrently; the initializer body
runs exactly once regardless.

### Fast path / slow path

```
Do(f)
  │
  ▼
atomic load: done == 1 ?
  │yes                        │no
  ▼                           ▼
return                  doSlow(f):
(one atomic read —        Lock(m)
 this is why Do is         done == 0 still?  (double-check under the lock —
 cheap to call             someone else may have just finished)
 forever after the           │yes                      │no
 first time)                 ▼                          ▼
                       defer done.Store(1)        Unlock, return
                       f()
                       Unlock (via the outer defer)
```

The **double-checked locking** (`done` is checked once lock-free, then
again after acquiring the mutex) is what makes the common case — already
initialized — cost only one atomic load, while still being correct: two
goroutines racing to be first both fail the fast check, both take the
lock, but only the first one through actually sees `done == 0` and runs
`f`; the second sees `done == 1` (already flipped by the first, under the
same lock) and skips it.

### The panic gotcha, proven in `demoOncePanicGotcha`

```go
defer o.done.Store(1)
f()
```

`done.Store(1)` is **deferred before `f()` runs**, which means it executes
during panic unwinding too, exactly like any other deferred call
(`02-intermediate/06-defer-panic-recover`). If the function passed to `Do`
panics, `Once` still marks itself done — a later `Do()` call on the same
`Once` will **not** retry the initializer, it will simply do nothing.
`main.go` proves this directly: a `Do` call whose function panics
(recovered so the program keeps running) is followed by a second `Do` call
whose function never runs. If your initializer can fail, do not rely on
`Once` to retry it — decide up front what "the initializer panicked" should
mean for the rest of the program, because `Once` will not give you a second
attempt.

---

## Quick reference

| Primitive | Solves | Internal mechanism |
| --- | --- | --- |
| `sync.Mutex` | one-at-a-time access to a critical section | CAS fast path; spin-then-park slow path; normal vs. starvation mode |
| `sync.WaitGroup` | wait for N tasks to finish | one atomic `uint64` (counter + waiter count) + a semaphore released once per waiter |
| `sync.Map` | concurrent map access without an external lock | atomic lock-free `read` snapshot + mutex-guarded `dirty` map, promoted on miss threshold |
| `sync.Cond` | wait for an arbitrary condition, not just a lock | a ticketed `notifyList`; `Wait()` atomically unlocks+parks+relocks |
| `sync.Once` | run an initializer exactly once | atomic flag fast path; double-checked mutex slow path |

| If you need to... | Reach for |
| --- | --- |
| protect a shared variable/struct field | `sync.Mutex` (or `sync.RWMutex` if reads vastly outnumber writes) |
| wait for a fixed, known number of goroutines to finish | `sync.WaitGroup` |
| a map hit hard by concurrent reads/updates of existing keys | `sync.Map` (measure against `map` + `RWMutex` first) |
| wake a goroutine when a custom condition becomes true | `sync.Cond` |
| run setup code exactly once, however many callers there are | `sync.Once` |
| broadcast "stop" to an unknown, growing set of goroutines | a closed channel (`context.Context.Done()`) — see `01-context-package` |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Lock twice

```go
var mu sync.Mutex
mu.Lock()
mu.Lock()
```

<details>
<summary>What happens</summary>

**`fatal error: all goroutines are asleep - deadlock!`**, stuck in
`sync.Mutex.Lock`. Go's mutexes are **not re-entrant**: the goroutine that holds
the lock blocks on itself. If a locked method calls another locked method,
split out an unlocked helper.

</details>

### 2. Copy a mutex

```go
type Counter struct { mu sync.Mutex; n int }
func (c Counter) Inc() { c.mu.Lock(); c.n++; c.mu.Unlock() }
```

Run `go vet`.

<details>
<summary>What happens</summary>

`Inc passes lock by value: Counter contains sync.Mutex`. The value receiver
copies the whole struct, lock included, so every call locks its *own private
copy*, which protects nothing (and `n` never changes anyway). Use a pointer
receiver.

</details>

### 3. One `Done` too many

```go
var wg sync.WaitGroup
wg.Add(1)
wg.Done()
wg.Done()
```

<details>
<summary>What happens</summary>

**`panic: sync: negative WaitGroup counter`**. The mirror-image bug, calling
`wg.Add(1)` *inside* the goroutine, doesn't panic. It quietly lets `Wait()`
return before the goroutines have even started. Call `Add` before `go`.

</details>
