package main

import (
	"fmt"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
// 1. Unbuffered channel: send blocks until someone receives.
// ---------------------------------------------------------------------------
func unbufferedExample() {
	ch := make(chan string) // no capacity -> synchronous handoff

	go func() {
		time.Sleep(50 * time.Millisecond) // prove the sender really waits
		ch <- "hello from goroutine"      // blocks until main receives
	}()

	fmt.Println("main: waiting to receive...")
	msg := <-ch // blocks until the goroutine sends
	fmt.Println("main: got:", msg)
}

// ---------------------------------------------------------------------------
// 2. Buffered channel: send only blocks once the buffer is full.
// ---------------------------------------------------------------------------
func bufferedExample() {
	ch := make(chan int, 3) // capacity 3

	ch <- 1 // doesn't block, buffer has room
	ch <- 2
	ch <- 3
	fmt.Println("buffer full, len:", len(ch), "cap:", cap(ch))

	fmt.Println(<-ch, <-ch, <-ch) // drain it
}

// ---------------------------------------------------------------------------
// 3. Closing a channel + range + the "comma ok" idiom.
// ---------------------------------------------------------------------------
func closingExample() {
	jobs := make(chan int)

	go func() {
		for i := 1; i <= 3; i++ {
			jobs <- i
		}
		close(jobs) // signals "no more values are coming"
	}()

	// range over a channel reads until it's closed AND drained
	for j := range jobs {
		fmt.Println("range received:", j)
	}

	// receiving from an already-closed, already-drained channel:
	// returns the zero value immediately, ok == false
	v, ok := <-jobs
	fmt.Printf("after close: v=%d ok=%v\n", v, ok)
}

// ---------------------------------------------------------------------------
// Directional (unidirectional) channels: send-only and receive-only.
// A bidirectional chan converts implicitly when passed as one of these.
// ---------------------------------------------------------------------------
func producer(out chan<- int, n int) { // out: send-only from this func's view
	for i := range n {
		out <- i
	}
	close(out)
}

func consumer(in <-chan int) int { // in: receive-only from this func's view
	sum := 0
	for v := range in {
		sum += v
	}
	return sum
}

func directionalExample() {
	ch := make(chan int) // declared bidirectional...

	go producer(ch, 5)    // ...but narrows to chan<- int here
	total := consumer(ch) // ...and to <-chan int here

	fmt.Println("sum:", total)
}

// ---------------------------------------------------------------------------
// 5. "Share memory by communicating" vs "communicate by sharing memory".
//    Same task (sum results from several workers), two different styles.
// ---------------------------------------------------------------------------

// (a) Communicating by SHARING MEMORY: a mutex guards a variable that every
// goroutine reads and writes directly.
func sumWithMutex(nums []int) int {
	var (
		mu    sync.Mutex
		total int
		wg    sync.WaitGroup
	)

	for _, n := range nums {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			mu.Lock()
			total += n // shared variable, protected by lock
			mu.Unlock()
		}(n)
	}
	wg.Wait()
	return total
}

// (b) SHARING MEMORY by communicating: each worker owns its own local state
// and sends the *result* over a channel. Nobody but the sender ever touches
// that memory — ownership is transferred through the channel instead of
// being guarded by a lock.
func sumWithChannel(nums []int) int {
	results := make(chan int, len(nums))

	for _, n := range nums {
		go func(n int) {
			results <- n * 1 // pretend this is real per-worker computation
		}(n)
	}

	total := 0
	for range nums {
		total += <-results // ownership of each result passes through the channel
	}
	return total
}

func sharingStyleExample() {
	nums := []int{1, 2, 3, 4, 5}
	fmt.Println("mutex style ->", sumWithMutex(nums))
	fmt.Println("channel style ->", sumWithChannel(nums))
}

func main() {
	fmt.Println("--- 1. unbuffered channel ---")
	unbufferedExample()

	fmt.Println("\n--- 2. buffered channel ---")
	bufferedExample()

	fmt.Println("\n--- 3. closing + range + comma-ok ---")
	closingExample()

	fmt.Println("\n--- 4. directional channels ---")
	directionalExample()

	fmt.Println("\n--- 5. sharing memory vs sharing by communicating ---")
	sharingStyleExample()
}
