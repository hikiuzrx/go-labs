# Channels

A **channel** is a typed conduit through which goroutines send and receive
values — Go's built-in mechanism for goroutines to talk to each other and to
synchronize, instead of coordinating through shared variables and locks. This
file is the theory companion to [`main.go`](./main.go), which has a runnable
example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. What a channel is

```go
ch := make(chan int)     // unbuffered channel of int
ch := make(chan int, 5)  // buffered channel of int, capacity 5
```

A channel is a first-class value with a type — `chan int`, `chan string`,
`chan MyStruct` — so only that type can flow through it. You interact with it
with three operators:

```go
ch <- 5      // send: block until a receiver is ready (or buffer has room)
v := <-ch    // receive: block until a value is available
v, ok := <-ch // receive with "is the channel still open" info (see §4)
```

A channel is a **reference type**, like a slice or map: `ch := make(chan int)`
gives you a handle to a runtime-managed object. Passing `ch` to a function
copies the handle, not the underlying queue — both copies refer to the same
channel.

The Go proverb this whole chapter builds toward:

> Do not communicate by sharing memory; instead, share memory by
> communicating.

Channels are how you do the second half of that sentence. §6 works through
exactly what it means.

---

## 2. Under the hood: `hchan`

`make(chan T, n)` allocates a runtime struct called `hchan` (`runtime/chan.go`).
Simplified, it looks like:

```go
type hchan struct {
    qcount   uint           // number of elements currently queued
    dataqsiz uint           // size of the circular buffer (0 for unbuffered)
    buf      unsafe.Pointer // pointer to the circular buffer, if buffered
    elemsize uint16
    closed   uint32         // 0 = open, 1 = closed
    sendx    uint           // send index into the ring buffer
    recvx    uint           // receive index into the ring buffer
    recvq    waitq          // goroutines parked waiting to *receive*
    sendq    waitq          // goroutines parked waiting to *send*
    lock     mutex          // protects every field above
}
```

Every send and receive briefly takes `lock`, does a small O(1) operation, and
releases it — so a channel op is cheap, but it is a real critical section, not
a lock-free structure like the scheduler's work-stealing queues.

What actually happens on `ch <- v`:

1. Lock the channel.
2. If a goroutine is already parked in `recvq` waiting, hand the value
   **directly** to it (skips the buffer entirely) and wake it.
3. Else, if there's room in `buf` (buffered channel), copy `v` into the
   buffer at `sendx`, advance `sendx`, unlock, return immediately.
4. Else (buffer full or unbuffered with no waiting receiver), park the
   calling goroutine on `sendq`, unlock, and yield to the scheduler. It stays
   parked until a receiver wakes it.

Receiving is the mirror image, checking `sendq`/`buf` in the same order.

The key runtime detail: a goroutine that has to wait isn't spin-looping or
burning a thread. It calls `gopark`, which is the same primitive described in
the [goroutines chapter](../03-goroutines/theory.md) for blocking on I/O — the
goroutine is marked *waiting*, detached from its M, and the scheduler moves on
to other runnable work. When the matching send/receive arrives, the runtime
calls `goready` on the parked goroutine, which puts it back on a run queue.
So blocking on a channel is scheduler-cooperative, not OS-thread-blocking.

```
send on unbuffered chan, no one waiting yet:

  sender goroutine                    channel (hchan)
  ---------------                     ---------------
  ch <- 5   ────────────────────►     lock; sendq empty, recvq empty,
                                       buf has no room (dataqsiz==0)
                                       → park sender on sendq, gopark()
                                       ...
  (blocked, off any M) <──────────────┘

  later, another goroutine:
  v := <-ch ───────────────────────►  lock; sendq has a parked sender
                                       → copy value directly, goready(sender)
                                       unlock; return v
  sender goroutine
  resumes, ch<-5 returns  ◄───────────┘
```

---

## 3. Buffered vs. unbuffered: what actually changes

| | Unbuffered (`make(chan T)`) | Buffered (`make(chan T, n)`) |
| --- | --- | --- |
| `dataqsiz` | 0 | n |
| Send blocks when | no receiver is ready **at all** | the buffer already holds `n` elements |
| Receive blocks when | no sender is ready **at all** | the buffer is empty |
| Handshake | synchronous — send and receive happen at the same instant | asynchronous up to capacity — sender can race ahead of the receiver by up to `n` items |
| Typical use | signaling / rendezvous ("this happened") | decoupling producer/consumer rates, work queues |

An **unbuffered** channel is a synchronization point: the statement after
`ch <- v` in the sender cannot run until the statement `<-ch` in the receiver
has started running. This is why it's called a "rendezvous" — both sides
must show up together.

A **buffered** channel lets the sender deposit up to `n` values and move on
without waiting for anyone to consume them yet. `len(ch)` and `cap(ch)` give
you the current queue length and capacity respectively — `main.go`'s
`bufferedExample` fills and drains one of capacity 3.

A buffered channel is *not* "non-blocking" — it just delays blocking until the
buffer is full (sender) or empty (receiver). Don't reach for a buffer size as
a way to avoid ever thinking about blocking; size it because you have an
actual reason to decouple producer and consumer rates (e.g. a bounded queue).

---

## 4. Closing a channel

`close(ch)` marks a channel as closed — it does **not** delete or destroy it,
and it does **not** clear a buffer that still has values in it.

```go
close(ch)
```

What closing means, precisely:

- **No more sends are allowed.** Sending on a closed channel **panics**:
  `panic: send on closed channel`.
- **Closing twice panics.** `close(ch)` on an already-closed channel panics:
  `panic: close of closed channel`.
- **Closing a `nil` channel panics** (there's no `hchan` to mark).
- **Receiving still works after close** — any values already in the buffer
  are drained normally, in order.
- **Once drained, every subsequent receive returns immediately** with the
  channel element type's zero value, and never blocks again.
- **`range` over a channel exits automatically** once the channel is closed
  and fully drained — no explicit break needed.

The "comma ok" form is how a receiver tells "a real zero value was sent" apart
from "the channel is closed and empty":

```go
v, ok := <-ch
// ok == true  -> v is a genuine value that was sent
// ok == false -> channel is closed and drained; v is the zero value
```

`main.go`'s `closingExample` shows both: a `range` loop that ends cleanly when
the sender closes the channel, followed by an explicit `v, ok := <-jobs` that
proves the channel is now closed (`ok == false`).

### Who should close?

**The sender closes, never the receiver.** A receiver has no way to know
whether more sends are still coming, so it can't safely decide "no one will
ever send again." The sender knows when it's done producing, so it closes.
With multiple senders, none of them individually knows when *all* the others
are done either — that requires an explicit coordinator (e.g. a
`sync.WaitGroup` that closes the channel only after every sender goroutine
has finished, or the fan-in pattern covered in a later chapter).

### Do you even need to close?

Closing is a **signal**, not cleanup — a channel with no more references is
garbage collected like anything else, whether or not it was ever closed. Only
close a channel when a receiver actually needs to know "production has
ended" — typically to end a `range` loop or unblock a `select`. A channel used
purely for a single request/response round-trip is often never closed at all.

---

## 5. Directional channels: bidirectional vs. unidirectional

By default, `make(chan T)` gives you a **bidirectional** channel — it can
both send and receive. A function signature can narrow that to one direction:

```go
func producer(out chan<- int, n int) { ... } // send-only: can only do out <- v
func consumer(in <-chan int) int     { ... } // receive-only: can only do <-in
```

Read `chan<- T` as "the arrow points into the channel" (send) and `<-chan T`
as "the arrow points out of the channel" (receive) — the arrow always points
in the direction data flows relative to the channel.

A **bidirectional channel value converts implicitly** to either directional
type when passed as an argument — you never need an explicit cast:

```go
ch := make(chan int)  // bidirectional
go producer(ch, 5)    // ch narrows to chan<- int for this call
consumer(ch)          // ch narrows to <-chan int for this call
```

The conversion only ever narrows, and only one way: you cannot pass a
`chan<- int` where a `<-chan int` (or a bidirectional `chan int`) is expected,
since the compiler has already erased the capability you're missing.

### Why bother restricting direction?

It's a compiler-enforced contract, not a runtime distinction — `chan<- int`
and `<-chan int` are still backed by the exact same `hchan`. The value is
purely at compile time:

- A function that only produces values can't accidentally receive from its
  own output channel (which could deadlock it).
  a function that only consumes can't accidentally send.
- Reading a signature like `func worker(jobs <-chan Job, results chan<- Result)`
  tells you the data flow at a glance, without reading the body.
- Mistakes move from "runtime bug, maybe a deadlock" to "compile error."

This is the same idea as taking `io.Reader` instead of `*os.File` — accept
the narrowest capability the function actually needs.

---

## 6. Sharing memory by communicating vs. communicating by sharing memory

Two ways to let concurrent goroutines produce a combined result. `main.go`'s
`sharingStyleExample` runs both side by side, computing the same sum.

### (a) Communicate by sharing memory (the traditional approach)

Every goroutine reads and writes the *same* variable directly; a mutex is
what keeps that safe:

```go
var mu sync.Mutex
var total int

go func(n int) {
    mu.Lock()
    total += n // shared memory, access controlled by a lock
    mu.Unlock()
}(n)
```

The memory (`total`) is genuinely **shared** — multiple goroutines have a
pointer to the same word of memory and take turns touching it. Correctness
depends on every single access path remembering to take the lock; forget one
`mu.Lock()` anywhere in the codebase and you have a data race that may not
show up until it corrupts something in production.

### (b) Share memory by communicating (the Go-idiomatic approach)

Each goroutine keeps its own local state and only ever *sends* the finished
result. The receiving goroutine is the sole owner of that memory from the
moment it arrives:

```go
results := make(chan int, len(nums))

go func(n int) {
    results <- n // hand off ownership of this value through the channel
}(n)

total := 0
for range nums {
    total += <-results // this goroutine now exclusively owns the value
}
```

No mutex, because there's nothing *shared* to protect — at any instant, a
given piece of data is owned by exactly one goroutine: the sender, until it's
sent, then the receiver, once it's received. The channel is the mechanism
that transfers ownership; it enforces, by construction, that ownership never
overlaps in a way that produces a race.

### Why the second one is preferred in Go

- **The compiler/runtime don't verify correctness in either style.** But the
  channel style makes the *design intent* — "only one goroutine touches this
  value at a time" — structurally visible in the code, whereas the mutex
  style relies on every future line of code remembering to lock correctly.
- It scales naturally to pipelines: `stage1 -> chan -> stage2 -> chan -> stage3`,
  where ownership of each item flows downstream through the pipeline, is a
  much more direct fit for channels than for shared variables and locks.
- It doesn't mean "never use `sync.Mutex`." Guarding a small, genuinely shared
  piece of state (a cache, a counter) with a mutex is often simpler and
  faster than inventing a channel-based protocol for it. The proverb is a
  *default lean*, not a ban — reach for a mutex when the thing you're
  protecting really is simple shared state; reach for a channel when the
  shape of the problem is "values flowing between stages of work."

---

## Quick reference

| Concept | Meaning |
| --- | --- |
| `make(chan T)` | unbuffered channel — send/receive rendezvous synchronously |
| `make(chan T, n)` | buffered channel — send blocks only once `n` items are queued |
| `ch <- v` | send; blocks per the rules above |
| `v := <-ch` | receive; blocks per the rules above |
| `v, ok := <-ch` | `ok == false` means the channel is closed and drained |
| `close(ch)` | sender signals "no more values"; never call this as a receiver |
| send on closed channel | panics |
| close of closed channel | panics |
| close of nil channel | panics |
| `range ch` | receives until closed and drained, then exits automatically |
| `chan<- T` | send-only view of a channel |
| `<-chan T` | receive-only view of a channel |
| `hchan` | the runtime struct backing every channel: a mutex, a ring buffer, and two wait queues (`sendq`, `recvq`) |
| blocked on a channel | goroutine is parked (`gopark`) off any OS thread, not spinning — woken via `goready` |
| share memory by communicating | pass ownership of data through a channel instead of guarding shared state with a lock |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Send with nobody listening

```go
ch := make(chan int)
ch <- 1
```

<details>
<summary>What happens</summary>

**`fatal error: all goroutines are asleep - deadlock!`**. An unbuffered send
waits for a receiver, and the runtime notices that no goroutine could ever
provide one. It only detects this when *every* goroutine is stuck. In a server
with other goroutines running, the send just hangs forever.

</details>

### 2. Overfill the buffer

In `bufferedExample`, add a fourth `ch <- 4` before draining.

<details>
<summary>What happens</summary>

Deadlock again. A buffered channel only delays blocking until it's full. It's a
bounded queue, not an unlimited one.

</details>

### 3. Use a closed channel

```go
ch := make(chan int, 1)
close(ch)
v, ok := <-ch
fmt.Println(v, ok)
ch <- 1
```

Then try `close(ch)` twice.

<details>
<summary>What happens</summary>

Receiving from a closed channel works forever and returns `0 false`. But
sending **panics** (`send on closed channel`), and so does closing twice
(`close of closed channel`). The rule follows from this: only the *sender*
closes, and only once.

</details>
