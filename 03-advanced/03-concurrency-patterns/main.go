package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ---------------------------------------------------------------------------
//
//  1. Fan-out: many workers draining ONE job channel.
//
//     A channel hands each value it carries to exactly one receiver. So if N
//     goroutines all `range` over the SAME channel, the values naturally get
//     split between them -- no manual assignment, no locking, no explicit
//     load balancing. That's fan-out.
//
// ---------------------------------------------------------------------------
func demoFanOut() {
	fmt.Println("--- 1. Fan-out: N workers draining one job channel ---")

	jobs := make(chan int)
	var wg sync.WaitGroup

	const numWorkers = 3
	handled := make([]int32, numWorkers) // how many jobs each worker actually got

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for range jobs {
				// simulate doing something with the job
				atomic.AddInt32(&handled[id], 1)
			}
		}(w)
	}

	for i := 1; i <= 9; i++ {
		jobs <- i // blocks until whichever worker is free next picks it up
	}
	close(jobs) // every worker's `range jobs` loop exits once the channel drains

	wg.Wait()

	total := int32(0)
	for _, c := range handled {
		total += c
	}
	// handled itself varies run to run (whichever worker happens to be
	// scheduled first grabs more) -- the total handled is what's guaranteed.
	fmt.Println("  jobs handled per worker:", handled, "| total handled:", total)
}

// ---------------------------------------------------------------------------
//  2. Fan-in: merging N independent channels into ONE.
//
//     02-intermediate/05-select-statement's fanIn merges two channels with a
//     select loop -- fine for two, but a select statement doesn't grow
//     cleanly to an arbitrary number of channels. The general pattern (from
//     the Go blog's "Pipelines and cancellation") instead spins up one
//     forwarding goroutine PER input channel, all writing into a single
//     shared output channel, with a sync.WaitGroup tracking when every
//     forwarder is done so the output can be closed exactly once.
// ---------------------------------------------------------------------------

// merge fans multiple <-chan int into one. Works for any number of inputs.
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

	// Closing out has to happen in its own goroutine: wg.Wait() blocks until
	// every forwarder above has finished, but this function must return
	// immediately with a live, still-open channel for the caller to range
	// over -- so the "wait, then close" step runs concurrently with that.
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// gen turns a fixed list of values into a channel that yields them and
// closes -- a minimal stand-in for "some independent source of values",
// used by both the fan-in and pipeline demos below.
func gen(vals ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, v := range vals {
			out <- v
		}
	}()
	return out
}

func demoFanIn() {
	fmt.Println("--- 2. Fan-in: merging N independent channels into one ---")

	c1 := gen(1, 2, 3)
	c2 := gen(10, 20, 30)
	c3 := gen(100, 200, 300)

	sum, count := 0, 0
	for v := range merge(c1, c2, c3) {
		sum += v
		count++
	}
	// The ORDER values arrive in is unpredictable (three goroutines racing
	// to send into the same channel) -- but exactly 9 values totaling 666
	// always come out, regardless of which order they arrive in.
	fmt.Println("  merged", count, "values from 3 channels, sum:", sum)
}

// ---------------------------------------------------------------------------
//  3. Worker pool: a fixed-size pool of workers, jobs in, results out.
//
//     A worker pool is fan-out (a fixed number of workers sharing one jobs
//     channel) plus fan-in (all of them sending into one results channel),
//     bundled into a single reusable shape. The "fixed-size" part matters:
//     it bounds concurrency deliberately, instead of spawning one goroutine
//     per job -- for 12 jobs that distinction barely matters, but for
//     100,000 jobs hitting a database or an external API, an unbounded
//     "goroutine per job" approach can exhaust connections/memory/rate
//     limits in a way a small, fixed pool never does.
// ---------------------------------------------------------------------------

type job struct {
	id    int
	input int
}

type result struct {
	jobID  int
	output int
}

func worker(jobs <-chan job, results chan<- result, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		results <- result{jobID: j.id, output: j.input * j.input}
	}
}

func demoWorkerPool() {
	fmt.Println("--- 3. Worker pool: bounded concurrency, jobs in, results out ---")

	const numWorkers = 4
	const numJobs = 12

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
		close(jobs) // each worker's range loop exits once this drains
	}()

	// Same "wait then close, in a separate goroutine" shape as merge()
	// above -- results has to stay open and receivable while the workers
	// are still running, so nothing here can call wg.Wait() synchronously
	// before the range below starts consuming.
	go func() {
		wg.Wait()
		close(results)
	}()

	sum, received := 0, 0
	for r := range results {
		sum += r.output
		received++
	}
	// Deterministic regardless of scheduling: 1^2 + 2^2 + ... + 12^2 = 650.
	fmt.Println("  processed", received, "jobs | sum of squares 1..12:", sum)
}

// ---------------------------------------------------------------------------
//
//  4. Composing them: fan-out and fan-in as one pipeline stage.
//
//     square() IS a worker pool, just shaped as a reusable pipeline stage:
//     it fans a single input channel out across `workers` goroutines, and
//     fans their output back into one channel -- the same two patterns from
//     §1 and §2, composed, which is exactly what §3's worker pool already
//     was under the hood.
//
// ---------------------------------------------------------------------------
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

func demoPipeline() {
	fmt.Println("--- 4. A small pipeline: generator -> fan-out/fan-in stage ---")

	source := gen(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	squared := square(4, source) // 4 workers fan out from source, fan back into squared

	sum := 0
	for v := range squared {
		sum += v
	}
	// Deterministic: 1^2 + ... + 10^2 = 385, however the 4 workers happened
	// to divide the 10 values between them.
	fmt.Println("  sum of squares 1..10 via a 4-worker pipeline stage:", sum)
}

// ---------------------------------------------------------------------------
//
//  5. Pipeline: chaining independent stages, each one's output feeding the
//     next one's input.
//
//     §4 showed a single stage (fan-out/fan-in bundled into one function).
//     The actual "pipeline" pattern -- from the same Go blog article as
//     merge() above -- is chaining several such channel-in/channel-out
//     stages back to back: gen()'s output becomes square()'s input, whose
//     output becomes double()'s input, and so on. Each stage only knows
//     "receive from one channel, send to another" -- it has no idea what
//     produced its input or what will consume its output, which is exactly
//     what makes the stages independently reusable and freely reorderable.
//     A stage doesn't even have to look the same internally: square() below
//     fans out across multiple workers, while double() is a single plain
//     goroutine -- the pipeline doesn't care, because both share the same
//     <-chan int in, <-chan int out contract.
//
// ---------------------------------------------------------------------------

// double is a minimal single-goroutine pipeline stage -- the simplest
// possible shape a stage can take: read one value, send one value, close
// when the input closes.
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

func demoStagedPipeline() {
	fmt.Println("--- 5. Pipeline: chaining stages, output of one -> input of next ---")

	source := gen(1, 2, 3, 4, 5)
	squared := square(2, source) // stage 1: fans out across 2 workers, squares each value
	doubled := double(squared)   // stage 2: a single goroutine, doubles each value

	sum := 0
	for v := range doubled {
		sum += v
	}
	// Deterministic regardless of how stage 1's 2 workers split the work:
	// sum((v^2)*2) for v in 1..5 = 2*(1+4+9+16+25) = 110.
	fmt.Println("  sum of (v^2 * 2) for 1..5 via a 2-stage pipeline:", sum)
}

// ---------------------------------------------------------------------------
//
//  6. Publish-subscribe: one publisher, many independent subscribers, each
//     one seeing EVERY message.
//
//     Fan-out (§1) looks similar at a glance -- one source, many goroutines
//     reading -- but the delivery guarantee is the opposite. Fan-out is
//     built on ONE shared channel, and a channel hands each value to
//     exactly one receiver: workers split the stream between them. Pub/sub
//     needs each message to reach EVERY subscriber, which a single shared
//     channel can never give you (once one receiver takes a value, it's
//     gone). So a broker gives each subscriber its own channel, and
//     publishing means writing the same value into every subscriber's
//     channel in turn.
//
// ---------------------------------------------------------------------------

// broker is a minimal in-process pub/sub hub: subscribers register to get
// their own channel, and publish writes every value into all of them.
type broker struct {
	mu          sync.Mutex
	subscribers map[int]chan int
	nextID      int
}

func newBroker() *broker {
	return &broker{subscribers: make(map[int]chan int)}
}

// subscribe registers a new subscriber and returns an id (for unsubscribe)
// plus a receive-only channel of every value published from now on. The
// channel is buffered so one slow subscriber doesn't stall publish for
// everyone else -- up to the buffer size, at least (see theory.md for the
// tradeoff this leaves in place).
func (b *broker) subscribe() (int, <-chan int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	id := b.nextID
	b.nextID++
	ch := make(chan int, 4)
	b.subscribers[id] = ch
	return id, ch
}

// unsubscribe removes and closes one subscriber's channel; its range loop
// exits on its own once it drains whatever was already buffered.
func (b *broker) unsubscribe(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.subscribers[id]; ok {
		close(ch)
		delete(b.subscribers, id)
	}
}

// publish delivers v to every CURRENTLY subscribed channel. Holding the
// lock for the whole broadcast keeps it consistent with subscribe/
// unsubscribe -- no subscriber added or removed mid-broadcast sees a torn
// view of "did I get this value or not".
func (b *broker) publish(v int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subscribers {
		ch <- v
	}
}

// close shuts every remaining subscriber down, closing their channels so
// each one's range loop exits.
func (b *broker) close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for id, ch := range b.subscribers {
		close(ch)
		delete(b.subscribers, id)
	}
}

func demoPubSub() {
	fmt.Println("--- 6. Publish-subscribe: every subscriber sees every message ---")

	b := newBroker()
	var wg sync.WaitGroup

	// 3 subscribers stay subscribed for the whole run -- each should see
	// every one of the 5 published values.
	sums := make([]int, 3)
	for i := 0; i < 3; i++ {
		_, ch := b.subscribe()
		wg.Add(1)
		go func(idx int, ch <-chan int) {
			defer wg.Done()
			for v := range ch {
				sums[idx] += v
			}
		}(i, ch)
	}

	// A 4th subscriber unsubscribes partway through, so it should see
	// strictly fewer messages than the other three.
	earlyID, earlyCh := b.subscribe()
	earlyDone := make(chan struct{})
	earlySum := 0
	go func() {
		defer close(earlyDone)
		for v := range earlyCh {
			earlySum += v
		}
	}()

	for v := 1; v <= 5; v++ {
		if v == 3 {
			b.unsubscribe(earlyID) // deterministic: happens before publish(3) below
		}
		b.publish(v)
	}
	b.close()

	wg.Wait()
	<-earlyDone

	// The 3 persistent subscribers each got all 5 values: 1+2+3+4+5=15.
	// The 4th unsubscribed right before v==3 was published, so it only
	// ever saw 1+2=3.
	fmt.Println("  persistent subscribers' sums (each 15):", sums,
		"| early-unsubscribed subscriber's sum (3):", earlySum)
}

// ---------------------------------------------------------------------------
//
//  7. Select with timeout: race real work against time.After so a caller
//     never blocks indefinitely.
//
//     Every pattern above quietly assumes whatever's on the other end of a
//     channel eventually shows up. Real systems don't get that guarantee --
//     a server can simply never answer. `select`ing between the real
//     operation and `time.After(d)` is Go's idiomatic answer: there's no
//     separate "receive with a deadline" API on channels themselves, this
//     race IS the timeout mechanism (see also
//     02-intermediate/05-select-statement/theory.md §3 for the same pattern
//     in isolation).
//
// ---------------------------------------------------------------------------

// dial simulates a network client connecting to a server: work that
// finishes after some delay, delivered on a channel like every other stage
// in this file. A real dial would be net.DialTimeout or an http.Client
// call; the shape of the caller's select below doesn't change either way.
func dial(delay time.Duration) <-chan string {
	conn := make(chan string, 1)
	go func() {
		time.Sleep(delay)
		conn <- "connected"
	}()
	return conn
}

func demoSelectTimeout() {
	fmt.Println("--- 7. Select with timeout: abort a connection that's too slow ---")

	connect := func(label string, dialDelay, timeout time.Duration) {
		select {
		case <-dial(dialDelay):
			fmt.Printf("  %s: connected (within %v timeout)\n", label, timeout)
		case <-time.After(timeout):
			// Losing the race means dial took too long -- give up rather
			// than block forever. Note the dial goroutine above is still
			// out there, sleeping and about to send into a channel nobody
			// will ever read again; a real client would pass a
			// context.Context into dial so losing this race could actually
			// cancel it, not just stop waiting on it (see
			// 01-context-package/theory.md).
			fmt.Printf("  %s: timed out after %v -- giving up\n", label, timeout)
		}
	}

	// A responsive server: the dial finishes well inside the timeout.
	connect("fast server", 100*time.Millisecond, 1*time.Second)

	// A server that never responds in time: the client gives up instead of
	// blocking on <-dial(...) forever.
	connect("unresponsive server", 2*time.Second, 200*time.Millisecond)
}

// ---------------------------------------------------------------------------
//
//  8. Semaphore: cap how many goroutines run a section of code at once,
//     using a buffered channel as a counting semaphore.
//
//     §3's worker pool bounds concurrency by having a FIXED number of
//     long-lived goroutines pull from a jobs channel -- the bound is baked
//     into how many workers exist. A semaphore bounds concurrency a
//     different way: spawn a goroutine per unit of work as usual (one per
//     task, however many tasks there are), but have each one acquire a
//     "slot" before running the part that needs limiting and release it
//     after. A buffered channel of capacity N is exactly that: sending
//     into it fills a slot and blocks once N are already taken; receiving
//     from it frees one for the next goroutine waiting to acquire.
//
// ---------------------------------------------------------------------------

// semaphore is a counting semaphore built directly on a buffered channel --
// the channel's capacity IS the limit, and an empty struct costs no memory
// per slot since only presence/absence of a value matters.
type semaphore chan struct{}

func newSemaphore(n int) semaphore {
	return make(semaphore, n)
}

func (s semaphore) acquire() { s <- struct{}{} }
func (s semaphore) release() { <-s }

func demoSemaphore() {
	fmt.Println("--- 8. Semaphore: cap concurrent access to a limited resource ---")

	const limit = 3     // e.g. "at most 3 connections to this API at once"
	const numTasks = 10 // far more tasks than the limit allows to run together

	sem := newSemaphore(limit)
	var wg sync.WaitGroup
	var current, maxSeen int32

	for i := 1; i <= numTasks; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			sem.acquire() // blocks here once `limit` goroutines already hold a slot
			defer sem.release()

			n := atomic.AddInt32(&current, 1)
			for { // track the high-water mark of concurrent holders
				old := atomic.LoadInt32(&maxSeen)
				if n <= old || atomic.CompareAndSwapInt32(&maxSeen, old, n) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond) // simulate the limited resource being used
			atomic.AddInt32(&current, -1)
		}(i)
	}

	wg.Wait()

	// All 10 goroutines existed from the start, but the semaphore's
	// capacity guarantees maxSeen never exceeded `limit`, no matter how the
	// scheduler interleaved them.
	fmt.Println("  10 goroutines ran, max concurrently active (must be <=", limit, "):", maxSeen)
}

func main() {
	demoFanOut()
	fmt.Println()
	demoFanIn()
	fmt.Println()
	demoWorkerPool()
	fmt.Println()
	demoPipeline()
	fmt.Println()
	demoStagedPipeline()
	fmt.Println()
	demoPubSub()
	fmt.Println()
	demoSelectTimeout()
	fmt.Println()
	demoSemaphore()
}
