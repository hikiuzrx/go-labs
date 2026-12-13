# The `select` Statement

`select` lets a goroutine wait on multiple channel operations at once,
proceeding with whichever one becomes ready first. It's the tool that turns
individual channels (`04-channels`) into actual concurrent coordination —
timeouts, cancellation, merging streams, polling without blocking. This file
is the theory companion to [`main.go`](./main.go), which has a runnable
example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. Basic `select`: race the cases

```go
select {
case msg1 := <-ch1:
    fmt.Println("received:", msg1)
case msg2 := <-ch2:
    fmt.Println("received:", msg2)
}
```

`select` blocks until **at least one** of its cases can proceed, then runs
that case's body — and only that one. If two goroutines are racing to send
on `ch1` and `ch2`, whichever channel actually has a value ready first
"wins"; `main.go`'s example makes this concrete by sleeping the two sender
goroutines for different durations and observing that the shorter sleep
wins. Critically, `select` has **no preference for the case written first**
— it's not evaluated top-to-bottom like a `switch`; every case is a
candidate simultaneously (see section 6 for exactly how ties are broken).

## 2. `select` + `default`: non-blocking channel ops

```go
select {
case v := <-ch:
    fmt.Println("received:", v)
default:
    fmt.Println("no value ready, moving on")
}
```

A `select` with a `default` case never blocks: if no other case is ready
*immediately*, `default` runs instead of parking the goroutine to wait. This
is how you make an otherwise-blocking channel operation into a poll — "check
if there's something, and if not, move on" — for both receiving (shown
above) and sending:

```go
select {
case ch <- 42:
    fmt.Println("sent 42")
default:
    fmt.Println("no receiver ready, dropping the send")
}
```

Since `ch` is unbuffered and nothing is receiving, the send case can't
proceed, so `default` fires instead of blocking forever waiting for a
receiver.

## 3. Timeout pattern: race against `time.After`

```go
select {
case r := <-result:
    fmt.Println("got result:", r)
case <-time.After(50 * time.Millisecond):
    fmt.Println("timed out waiting for result")
}
```

`time.After(d)` returns a channel that receives a single value once, after
duration `d` has elapsed — it exists specifically to be dropped straight
into a `select` case. Racing the real work's result channel against
`time.After`'s channel is *the* idiomatic way to bound how long you're
willing to wait for something in Go — there's no separate `select`-with-timeout
syntax; this pattern *is* the timeout mechanism.

## 4. `select` in a loop: ticker + done channel

```go
ticker := time.NewTicker(20 * time.Millisecond)
defer ticker.Stop() // always stop a ticker, or its goroutine leaks

done := make(chan struct{})
// ...
loop:
for {
    select {
    case <-ticker.C:
        fmt.Println("tick")
    case <-done:
        fmt.Println("stop signal received")
        break loop
    }
}
```

Wrapping a `select` in a `for` loop is the standard shape for "do X
repeatedly until told to stop." `ticker.C` fires on a fixed interval;
`done` is closed exactly once, elsewhere, as the stop signal.

Two details worth calling out:

- **Always `Stop()` a ticker.** A `time.Ticker` runs an internal goroutine
  that keeps firing until stopped — forgetting `Stop()` leaks it for the
  life of the program. (`time.After`, by contrast, fires once and needs no
  cleanup — it's fine for a single-shot timeout but wasteful to use
  repeatedly inside a loop instead of a `Ticker`.)
- **Closing `done` is what makes the `<-done` case win reliably.** A closed
  channel is immediately, permanently ready to receive (yielding the zero
  value), so once `close(done)` runs, that case stays ready on every
  subsequent loop iteration until `break loop` actually exits — it can't be
  "missed."
- **`break loop`** uses a labeled loop (`loop:` before the `for`) because a
  plain `break` inside a `select` only breaks out of the `select` itself,
  not the enclosing `for` — the label is what lets `break` reach the outer
  loop directly.

## 5. A nil channel case blocks forever — and that's useful

```go
for values != nil {
    select {
    case v, ok := <-values:
        if !ok {
            values = nil // disable this case
            continue
        }
        fmt.Println("value:", v)
    }
}
```

A `nil` channel is never ready for either send or receive — a `select` case
on one simply never fires, permanently. That sounds useless until you use it
deliberately: setting a channel *variable* to `nil` at runtime is the
standard way to **disable a `select` case** once it's no longer relevant —
here, once `values` reports closed (`ok == false`), nilling the variable
stops that case from ever matching again (and firing repeatedly on a closed
channel, which would otherwise spin), letting the surrounding `for
values != nil` loop condition end things cleanly.

## 6. Fairness: ties are broken uniformly at random

```go
for i := range 10 {
    ch1 <- 1
    ch2 <- 2
    select {
    case <-ch1:
        counts["ch1"]++
        <-ch2
    case <-ch2:
        counts["ch2"]++
        <-ch1
    }
}
```

When **multiple cases are ready at the same instant**, `select` picks one
**uniformly at random** among them — not the first one written, not a
round-robin. `main.go` demonstrates this by filling both `ch1` and `ch2`
before every `select`, so both cases are always ready, and tallying which
one wins over 10 iterations — the counts land roughly even between the two,
confirming there's no positional bias to rely on (or accidentally depend
on).

## 7. Fan-in: merging channels with `select`

```go
func fanIn(a, b <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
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
    }()
    return out
}
```

**Fan-in** merges two (or more) channels into one, forwarding whatever
arrives on either into a shared output channel — combining the non-blocking
disable trick (section 5) with the loop-until-both-done shape (section 4).
Each source gets nilled out independently as it closes, so the loop
condition (`a != nil || b != nil`) only becomes false once *both* sources
are exhausted, at which point `defer close(out)` closes the merged channel
so downstream `range out` loops terminate correctly. This is a genuinely
common concurrency pattern — combining several producers into one consumable
stream — and `select` in a loop with nil-to-disable is the idiomatic way to
build it.

---

## Quick reference

| Pattern | Shape | Use for |
| --- | --- | --- |
| Basic select | `select { case <-ch1: ...; case <-ch2: ... }` | wait on whichever channel is ready first |
| Non-blocking | add `default:` | poll a channel without blocking |
| Timeout | race against `<-time.After(d)` | bound how long to wait |
| Repeating | `select` inside `for` | tick/poll/wait-for-stop loops |
| Disable a case | set the channel variable to `nil` | stop watching a source once it's done |
| Tie-breaking | uniformly random among ready cases | don't rely on case order |
| Fan-in | merge N inputs into 1 output via select-in-a-loop | combine multiple producers |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. The empty select

Put `select {}` at the end of `main`.

<details>
<summary>What happens</summary>

**`fatal error: all goroutines are asleep - deadlock!`** with
`goroutine 1 [select (no cases)]`. A `select` with no cases blocks forever.
In a real server (with other goroutines alive), it's an idiom for "park `main`".

</details>

### 2. Forget to disable a closed case

In `fanIn`, delete the `a = nil` and `b = nil` lines (keep the `continue`s).

<details>
<summary>What happens</summary>

The program **hangs with a CPU core at 100%**. A closed channel is *always* ready,
so `select` keeps picking it, and the loop condition `a != nil || b != nil` can
never become false. The `nil` channel trick exists for exactly this.

</details>

### 3. Let the work win the race

In `timeoutExample`, change the worker's sleep to `10 * time.Millisecond`.
Then set it back and make the timeout `500 * time.Millisecond`.

<details>
<summary>What happens</summary>

Both print `got result: work done`. Note what happens in the original
version, where the timeout wins: the worker goroutine is **still blocked forever**
on `result <- ...`, because nobody will ever receive. That's a goroutine leak.
Making `result` buffered (`make(chan string, 1)`) lets the late sender finish.

</details>
