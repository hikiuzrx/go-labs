package main

import (
	"fmt"
	"sync"
	"sync/atomic"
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

func main() {
	demoFanOut()
	fmt.Println()
	demoFanIn()
	fmt.Println()
	demoWorkerPool()
	fmt.Println()
	demoPipeline()
}
