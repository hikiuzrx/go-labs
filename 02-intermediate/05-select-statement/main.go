package main

import (
	"fmt"
	"time"
)

// ---------------------------------------------------------------------------
//  1. Basic select: block until ONE of several channels is ready, then run
//     only that case's body. Whichever channel fires first "wins".
//
// ---------------------------------------------------------------------------
func basicSelectExample() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(30 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	// select has no order of preference among cases: it picks whichever
	// case can proceed. Here ch2's goroutine sleeps less, so it wins.
	select {
	case msg1 := <-ch1:
		fmt.Println("received:", msg1)
	case msg2 := <-ch2:
		fmt.Println("received:", msg2)
	}
}

// ---------------------------------------------------------------------------
//  2. select + default: makes a channel op non-blocking. If no case is ready
//     immediately, default runs instead of parking the goroutine.
//
// ---------------------------------------------------------------------------
func selectWithDefaultExample() {
	ch := make(chan int)

	// non-blocking receive: nobody is sending, so default fires at once.
	select {
	case v := <-ch:
		fmt.Println("received:", v)
	default:
		fmt.Println("no value ready, moving on")
	}

	// non-blocking send: same idea, but on the send side. Since ch is
	// unbuffered and nothing is receiving, the send case can't proceed.
	select {
	case ch <- 42:
		fmt.Println("sent 42")
	default:
		fmt.Println("no receiver ready, dropping the send")
	}
}

// ---------------------------------------------------------------------------
//  3. Timeout pattern: race the real work against time.After. This is the
//     idiomatic way to bound how long you're willing to wait on a channel.
//
// ---------------------------------------------------------------------------
func timeoutExample() {
	result := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond) // simulate slow work
		result <- "work done"
	}()

	select {
	case r := <-result:
		fmt.Println("got result:", r)
	case <-time.After(50 * time.Millisecond):
		// time.After returns a channel that fires once, after the given
		// duration. Losing this race means the work took too long.
		fmt.Println("timed out waiting for result")
	}
}

// ---------------------------------------------------------------------------
//  4. select in a loop, driven by a time.Ticker, stopped via a "done" channel.
//     This is the standard shape for "do X every N ms until told to stop".
//
// ---------------------------------------------------------------------------
func tickerExample() {
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop() // always stop a ticker, or its goroutine leaks

	done := make(chan struct{})
	go func() {
		time.Sleep(70 * time.Millisecond) // let a few ticks fire
		close(done)
	}()

	ticks := 0
loop:
	for {
		select {
		case <-ticker.C:
			ticks++
			fmt.Println("tick", ticks)
		case <-done:
			// closed channel: this case becomes immediately ready and
			// stays that way, so it reliably wins once done is closed.
			fmt.Println("stop signal received")
			break loop
		}
	}
}

// ---------------------------------------------------------------------------
//  5. A nil channel in a select case is never ready — it blocks forever.
//     That's not useless: setting a channel variable to nil is a common way
//     to *disable* a select case at runtime.
//
// ---------------------------------------------------------------------------
func nilChannelExample() {
	values := make(chan int)
	go func() {
		for i := 1; i <= 3; i++ {
			values <- i
		}
		close(values)
	}()

	for values != nil { // loop until we disable the only live case
		select {
		case v, ok := <-values:
			if !ok {
				// channel closed: nil it out so this case is disabled
				// instead of spinning on a closed channel forever.
				fmt.Println("values closed, disabling that case")
				values = nil
				continue
			}
			fmt.Println("value:", v)
		}
	}
}

// ---------------------------------------------------------------------------
//  6. Fairness: when multiple cases are ready at the same time, select picks
//     one uniformly at random. It does NOT favor the first case written.
//
// ---------------------------------------------------------------------------
func randomSelectionExample() {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	counts := map[string]int{}
	for i := range 10 {
		// fill both every iteration so both cases are ready when select runs
		ch1 <- 1
		ch2 <- 2
		select {
		case <-ch1:
			counts["ch1"]++
			<-ch2 // drain the loser so both start empty next iteration
		case <-ch2:
			counts["ch2"]++
			<-ch1
		}
	}
	fmt.Println("selection counts over 10 runs:", counts)
}

// ---------------------------------------------------------------------------
//  7. Fan-in: merge two channels into one using select in a loop, tracking
//     when each source has closed so the merged channel closes correctly.
//
// ---------------------------------------------------------------------------
func fanIn(a, b <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil // disable this case, don't forward zero values
					continue
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- v
			}
		}
	}()

	return out
}

func fanInExample() {
	a := make(chan int)
	b := make(chan int)

	go func() {
		for i := 1; i <= 3; i++ {
			a <- i
		}
		close(a)
	}()
	go func() {
		for i := 101; i <= 103; i++ {
			b <- i
		}
		close(b)
	}()

	merged := fanIn(a, b)
	for v := range merged {
		fmt.Println("merged:", v)
	}
}

func main() {
	fmt.Println("--- 1. basic select ---")
	basicSelectExample()

	fmt.Println("\n--- 2. select with default (non-blocking) ---")
	selectWithDefaultExample()

	fmt.Println("\n--- 3. timeout with time.After ---")
	timeoutExample()

	fmt.Println("\n--- 4. select loop with ticker + done ---")
	tickerExample()

	fmt.Println("\n--- 5. nil channel disables a case ---")
	nilChannelExample()

	fmt.Println("\n--- 6. random selection among ready cases ---")
	randomSelectionExample()

	fmt.Println("\n--- 7. fan-in with select ---")
	fanInExample()
}
