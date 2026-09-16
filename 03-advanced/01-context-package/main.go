package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ---------------------------------------------------------------------------
//
//  1. The Context interface itself.
//
//     context.Context is an interface with exactly four methods:
//     Deadline() (deadline time.Time, ok bool)
//     Done() <-chan struct{}
//     Err() error
//     Value(key any) any
//     You essentially never implement this interface yourself -- you obtain
//     one from context.Background()/context.TODO(), or derive one from an
//     existing Context with the With* functions used throughout this file.
//
// ---------------------------------------------------------------------------
func demoInterface() {
	fmt.Println("--- 1. the Context interface ---")

	ctx := context.Background()
	// Background is the root of every context tree in a program: never
	// cancelled, no deadline, no values. Used at the top of main(), tests,
	// and top-level request handlers -- anywhere there's no parent Context
	// yet to derive from.
	deadline, ok := ctx.Deadline()
	fmt.Println("  Background: deadline set?", ok, deadline)
	fmt.Println("  Background: Done() is nil?", ctx.Done() == nil)
	fmt.Println("  Background: Err():", ctx.Err())

	// context.TODO() is behaviorally identical to Background() -- the
	// difference is pure documentation. It marks "this function should
	// take a real Context from its caller, but one isn't plumbed through
	// yet" -- a placeholder for a refactor in progress, not a production
	// default to leave in finished code.
	_ = context.TODO()

	// A Context with no deadline and nothing to cancel it reports a nil
	// Done() channel. Receiving from a nil channel blocks forever -- which
	// is exactly the right behavior for "this is never cancelled."
}

// ---------------------------------------------------------------------------
//  2. context.WithCancel: manual, caller-driven cancellation.
//
// ---------------------------------------------------------------------------
func demoWithCancel() {
	fmt.Println("--- 2. context.WithCancel ---")

	ctx, cancel := context.WithCancel(context.Background())
	// WithCancel returns a derived Context plus a CancelFunc. Calling
	// cancel() closes ctx.Done(), sets ctx.Err() to context.Canceled, and
	// (see §7) cancels every Context derived from ctx too.
	defer cancel() // always call cancel, even on the happy path -- see §9

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		fmt.Println("  worker: stopping —", ctx.Err())
	}()

	time.Sleep(10 * time.Millisecond)
	cancel()
	wg.Wait()
}

// ---------------------------------------------------------------------------
//  3. Why Done() is a channel, not a `Cancelled() bool` method.
//
//     Three angles on the same question, each with a runnable comparison:
//       a) cost   — a poller must re-check on a timer even when nothing
//                    changed; a channel receive is woken exactly once, at
//                    the instant something does.
//       b) safety — a shared bool needs its own synchronization (atomic,
//                    mutex); a channel receive/close needs none, the
//                    channel operation IS the synchronization.
//       c) fan-out — close() wakes every goroutine blocked on that channel
//                    in one call; broadcasting a bool flip to N independent
//                    pollers needs either N polling loops or a sync.Cond
//                    (which still can't sit in a select next to other work).
//
// ---------------------------------------------------------------------------

// pollBoolFlag is "wait until told to stop" without channels: some other
// goroutine flips `stop` to true, but this loop has no way to be *woken*,
// so it re-checks the flag on a timer, paying for the check whether or not
// anything has actually changed. Returns how many times it had to check.
func pollBoolFlag(stop *atomic.Bool) (checks int) {
	for {
		checks++
		if stop.Load() {
			return checks
		}
		time.Sleep(1 * time.Millisecond) // the only thing bounding CPU usage
	}
}

// watchDoneChannel does the identical job by blocking on a channel receive.
// It costs nothing while waiting -- the goroutine isn't scheduled again
// until close(done) makes the receive ready, and it wakes on the same tick
// that happens. Always exactly one "check": the one that succeeded.
func watchDoneChannel(done <-chan struct{}) (checks int) {
	<-done
	return 1
}

func demoPollingVsChannel() {
	fmt.Println("--- 3. boolean polling vs. a Done() channel ---")

	// (a) cost: flip the flag after ~20ms, count how many times the poller
	// had to wake up and check before it noticed, versus the watcher which
	// is scheduled exactly once.
	var stop atomic.Bool
	pollResult := make(chan int)
	go func() { pollResult <- pollBoolFlag(&stop) }()
	time.Sleep(20 * time.Millisecond)
	stop.Store(true)
	fmt.Printf("  boolean poller: noticed after %d checks (~1 per ms slept)\n", <-pollResult)

	done := make(chan struct{})
	watchResult := make(chan int)
	go func() { watchResult <- watchDoneChannel(done) }()
	time.Sleep(20 * time.Millisecond)
	close(done)
	fmt.Printf("  channel watcher: noticed after %d check (woken directly by close)\n", <-watchResult)

	// (b) safety: notice `stop` above needed sync/atomic to be read and
	// written from different goroutines without a data race. `done` needed
	// nothing extra -- close() and <-done are already safe for concurrent
	// use; that guarantee comes from the language, not from us remembering
	// to reach for atomic/sync.Mutex correctly every time.

	// (c) fan-out: close() is a broadcast. Every goroutine blocked on a
	// receive from that channel -- one, ten, a thousand -- wakes up on the
	// very same close(), with zero coordination between them.
	broadcastDone := make(chan struct{})
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-broadcastDone
			fmt.Printf("    watcher %d woke up\n", id)
		}(i)
	}
	time.Sleep(10 * time.Millisecond)
	close(broadcastDone) // one call, three goroutines wake up
	wg.Wait()

	// This is precisely why context.Context.Done() is a <-chan struct{}
	// closed exactly once: every goroutine downstream of a request --
	// however many there are, however deeply nested -- learns "stop" from
	// the same close(), the instant it happens, without polling anything.
}

// ---------------------------------------------------------------------------
//  4. context.WithTimeout: cancellation on a timer.
// ---------------------------------------------------------------------------

// slowQuery has no idea a Context exists. If the caller stops waiting on
// it, slowQuery keeps running anyway until d elapses -- a leaked goroutine
// doing pointless work. This is the naive version; see slowQueryCtxAware.
func slowQuery(d time.Duration, result chan<- string) {
	time.Sleep(d)
	result <- "rows: 42"
}

// slowQueryCtxAware is the fix: select on ctx.Done() alongside the actual
// work, and stop the moment the caller stops caring. A well-behaved
// function that accepts a Context always does this instead of assuming its
// caller will simply ignore a slow result.
func slowQueryCtxAware(ctx context.Context, d time.Duration, result chan<- string) {
	select {
	case <-time.After(d):
		result <- "rows: 42"
	case <-ctx.Done():
		return // no wasted work, no goroutine left running in the background
	}
}

func demoWithTimeout() {
	fmt.Println("--- 4. context.WithTimeout ---")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel() // release the internal timer now, not whenever it fires

	result := make(chan string, 1)
	go slowQuery(120*time.Millisecond, result)

	select {
	case r := <-result:
		fmt.Println("  naive query finished:", r)
	case <-ctx.Done():
		// the 30ms timeout is shorter than the 120ms query, so this case
		// wins. ctx.Err() is context.DeadlineExceeded here, not Canceled --
		// see the difference below.
		fmt.Println("  naive query abandoned:", ctx.Err())
		fmt.Println("  (slowQuery is still sleeping in the background right now)")
	}

	ctx2, cancel2 := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel2()

	result2 := make(chan string, 1)
	go slowQueryCtxAware(ctx2, 120*time.Millisecond, result2)

	select {
	case r := <-result2:
		fmt.Println("  ctx-aware query finished:", r)
	case <-ctx2.Done():
		fmt.Println("  ctx-aware query abandoned:", ctx2.Err())
		time.Sleep(5 * time.Millisecond) // let the worker's own select exit
		fmt.Println("  (slowQueryCtxAware already returned — no leftover goroutine)")
	}
}

// ---------------------------------------------------------------------------
//  5. context.WithDeadline: the same idea, an absolute time instead of a
//     duration. WithTimeout(parent, d) is implemented as exactly
//     WithDeadline(parent, time.Now().Add(d)) -- reach for WithDeadline
//     directly when you already have an absolute time to honor (e.g. a
//     deadline header from an upstream caller) instead of converting it to
//     a duration yourself.
//
// ---------------------------------------------------------------------------
func demoWithDeadline() {
	fmt.Println("--- 5. context.WithDeadline ---")

	deadline := time.Now().Add(30 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	<-ctx.Done()
	fmt.Println("  Err():", ctx.Err(), "| deadline has passed:", time.Now().After(deadline))
}

// ---------------------------------------------------------------------------
//  6. context.WithValue: request-scoped data, threaded through a call
//     chain without every function in between needing to know it exists.
// ---------------------------------------------------------------------------

// ctxKey is an unexported type used only for context keys in this file. See
// the comment in demoWithValue for why the type matters, not just the value.
type ctxKey int

const requestIDKey ctxKey = 0

func demoWithValue() {
	fmt.Println("--- 6. context.WithValue ---")

	ctx := context.WithValue(context.Background(), requestIDKey, "req-9f2a")
	handleRequest(ctx)

	// Why an unexported custom key TYPE, not a string like "requestID":
	// Value() looks a key up by equality across its dynamic type, not just
	// its underlying value. ctxKey(0) from this package and the plain
	// string "0" some unrelated package might use never collide, because
	// their types differ -- even if the underlying bits matched. A string
	// key has no such protection: two unrelated packages both picking
	// "requestID" as a string key would silently read and overwrite each
	// other's values the moment their contexts share an ancestor.
}

// handleRequest -> logRequest: the value placed in ctx three calls up is
// read here without logRequest's signature ever mentioning "request ID."
func handleRequest(ctx context.Context) {
	logRequest(ctx, "handling request")
}

func logRequest(ctx context.Context, msg string) {
	id, _ := ctx.Value(requestIDKey).(string)
	fmt.Printf("  [%s] %s\n", id, msg)

	// What WithValue is NOT for: anything a function actually needs to do
	// its job belongs in its signature as a real parameter, where a reader
	// (and the compiler) can see it. Reserve Value for request-scoped
	// metadata that genuinely cuts across every layer of a call stack --
	// request IDs, auth principals, trace spans -- never for config or
	// business inputs a caller would expect to find in the parameter list.
}

// ---------------------------------------------------------------------------
//  7. Cancellation propagates DOWN the tree, never up or sideways.
//
// ---------------------------------------------------------------------------
func demoPropagationTree() {
	fmt.Println("--- 7. cancellation propagates down the tree ---")

	parent, cancelParent := context.WithCancel(context.Background())
	child1, cancelChild1 := context.WithCancel(parent)
	child2, cancelChild2 := context.WithCancel(parent)
	defer cancelChild1()
	defer cancelChild2()

	cancelParent()
	time.Sleep(1 * time.Millisecond) // give propagation a moment to happen

	fmt.Println("  parent.Err():", parent.Err())
	fmt.Println("  child1.Err():", child1.Err()) // inherited from parent
	fmt.Println("  child2.Err():", child2.Err()) // same

	// The reverse is NOT true: cancelling a child never touches its parent
	// or its siblings. Fresh tree, uncancelled parent, to show it.
	parent2, cancelParent2 := context.WithCancel(context.Background())
	defer cancelParent2()
	child3, cancelChild3 := context.WithCancel(parent2)
	cancelChild3()

	fmt.Println("  child3.Err():", child3.Err())
	fmt.Println("  parent2.Err() (unaffected by its child):", parent2.Err())
}

// ---------------------------------------------------------------------------
//
//  8. context.WithCancelCause: a reason, not just a signal.
//
//     ctx.Err() only ever tells you context.Canceled or
//     context.DeadlineExceeded -- useful for "should I stop", useless for
//     "why did we stop". WithCancelCause (Go 1.20+) and context.Cause let
//     you attach and later recover the actual reason.
//
// ---------------------------------------------------------------------------
func demoCancelCause() {
	fmt.Println("--- 8. WithCancelCause / context.Cause ---")

	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil) // a nil cause here is fine -- it's a no-op once already cancelled

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel(fmt.Errorf("upstream service returned 503"))
	}()

	<-ctx.Done()
	fmt.Println("  ctx.Err():        ", ctx.Err())           // always context.Canceled
	fmt.Println("  context.Cause(ctx):", context.Cause(ctx)) // the actual reason
}

// ---------------------------------------------------------------------------
//
//  9. Always call cancel, even on the happy path.
//
//     WithCancel/WithTimeout/WithDeadline all start bookkeeping (and, for
//     the timeout/deadline variants, a time.Timer) that lives until EITHER
//     the context is explicitly cancelled OR its deadline arrives on its
//     own. Skip the cancel() call and that resource sits alive for however
//     long is left on the clock, even after the work it belonged to is long
//     done -- multiply that by every request a server handles per second
//     and it is a real, silent goroutine/memory leak.
//
// ---------------------------------------------------------------------------
func demoAlwaysDeferCancel() {
	fmt.Println("--- 9. defer cancel() is not optional ---")

	work := func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, 1*time.Hour) // deliberately generous
		defer cancel()                                       // <- load-bearing, not decorative
		_ = ctx
		fmt.Println("  work finished immediately; deferred cancel releases the timer now")
		fmt.Println("  (without it, that 1-hour timer would sit alive doing nothing until it fires)")
	}
	work(context.Background())
}

func main() {
	demoInterface()
	fmt.Println()
	demoWithCancel()
	fmt.Println()
	demoPollingVsChannel()
	fmt.Println()
	demoWithTimeout()
	fmt.Println()
	demoWithDeadline()
	fmt.Println()
	demoWithValue()
	fmt.Println()
	demoPropagationTree()
	fmt.Println()
	demoCancelCause()
	fmt.Println()
	demoAlwaysDeferCancel()
}
