package main

import (
	"fmt"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
//  1. sync.Mutex: mutual exclusion around a shared variable.
//
// ---------------------------------------------------------------------------
func demoMutex() {
	fmt.Println("--- 1. sync.Mutex ---")

	var mu sync.Mutex
	counter := 0

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Without Lock/Unlock this is a classic data race: counter++ is
			// really "read counter, add 1, write counter" -- three separate
			// steps that two goroutines can interleave, silently losing
			// increments. mu.Lock() makes the three steps atomic with
			// respect to every other goroutine also locking mu.
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("  counter after 100 concurrent increments:", counter)

	// TryLock (Go 1.18+) attempts the same fast-path CAS Lock() uses, but
	// returns false instead of blocking if it can't win immediately -- for
	// the rare case where "skip this if it's busy" is the right behavior.
	mu.Lock()
	fmt.Println("  TryLock while already held:", mu.TryLock()) // false, would block
	mu.Unlock()
	fmt.Println("  TryLock while free:", mu.TryLock()) // true, acquired it
	mu.Unlock()
}

// ---------------------------------------------------------------------------
//  2. sync.WaitGroup: wait for a fixed batch of goroutines to finish.
//
// ---------------------------------------------------------------------------
func demoWaitGroup() {
	fmt.Println("--- 2. sync.WaitGroup ---")

	var wg sync.WaitGroup
	results := make([]int, 5)

	for i := 0; i < 5; i++ {
		wg.Add(1) // Add happens BEFORE the goroutine starts -- see theory.md
		// for why calling Add from inside the goroutine is a race.
		go func(id int) {
			defer wg.Done() // always Done, even on early return/panic path
			time.Sleep(time.Duration(id) * time.Millisecond)
			results[id] = id * id
		}(i)
	}

	wg.Wait() // blocks until the internal counter drops back to zero
	fmt.Println("  results:", results)

	// The documented misuse this section's comment warns about, shown only
	// as text (deliberately not executed -- it's flaky/racy by nature):
	//
	//   var wg sync.WaitGroup
	//   go func() {
	//       wg.Add(1)      // BUG: may run after Wait() already saw count 0
	//       defer wg.Done()
	//       doWork()
	//   }()
	//   wg.Wait()          // can return immediately, before Add ever runs
}

// ---------------------------------------------------------------------------
//  3. sync.Map: a map safe for concurrent use without an external Mutex.
//
// ---------------------------------------------------------------------------
func demoSyncMap() {
	fmt.Println("--- 3. sync.Map ---")

	var m sync.Map

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			m.Store(id, id*10) // safe to call from many goroutines at once
		}(i)
	}
	wg.Wait()

	if v, ok := m.Load(2); ok {
		fmt.Println("  Load(2):", v)
	}

	// LoadOrStore: atomically "get it if it's there, otherwise set it" --
	// the concurrent-safe way to do a cache's "compute once" lookup without
	// a separate check-then-act race.
	actual, loaded := m.LoadOrStore(2, 999)
	fmt.Println("  LoadOrStore(2, 999): value =", actual, "| was already present:", loaded)

	m.Delete(0)

	count := 0
	m.Range(func(key, value any) bool {
		count++
		return true // return false to stop iterating early
	})
	fmt.Println("  entries remaining after Delete(0):", count)

	// sync.Map is a deliberate special case, not a default choice -- see
	// theory.md for exactly which access patterns it's built for, and why
	// a plain map + sync.Mutex/RWMutex is usually still the right call.
}

// ---------------------------------------------------------------------------
//  4. sync.Cond: wait for an arbitrary condition, not just "unlocked" or
//     "counter is zero". Two shapes: Signal (wake exactly one waiter) and
//     Broadcast (wake all of them).
// ---------------------------------------------------------------------------

// demoCondSignal: a tiny single-item mailbox. The consumer waits until an
// item exists; the producer fills it and Signals exactly one waiter.
func demoCondSignal() {
	fmt.Println("--- 4a. sync.Cond — Signal (wake one) ---")

	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	var mailbox []string
	done := false

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		mu.Lock()
		defer mu.Unlock()
		for {
			// Always re-check the condition in a loop, never a plain `if`
			// -- see theory.md for why a woken goroutine can't assume its
			// specific condition is what became true.
			for len(mailbox) == 0 && !done {
				cond.Wait() // atomically: unlock mu, sleep, re-lock mu
			}
			if len(mailbox) == 0 && done {
				return
			}
			item := mailbox[0]
			mailbox = mailbox[1:]
			fmt.Println("  consumer received:", item)
		}
	}()

	for i := 1; i <= 3; i++ {
		time.Sleep(5 * time.Millisecond)
		mu.Lock()
		mailbox = append(mailbox, fmt.Sprintf("item-%d", i))
		mu.Unlock()
		cond.Signal() // wake exactly the one waiting consumer
	}

	mu.Lock()
	done = true
	mu.Unlock()
	cond.Signal() // wake it one last time so it can observe `done` and return

	wg.Wait()
}

// demoCondBroadcast: several goroutines all wait for the same one-time
// "ready" flag. A single Broadcast wakes every one of them together --
// unlike Signal, and unlike a channel close, this can be done again later
// on the same Cond if the flag gets reset.
func demoCondBroadcast() {
	fmt.Println("--- 4b. sync.Cond — Broadcast (wake all) ---")

	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			mu.Lock()
			for !ready {
				cond.Wait()
			}
			mu.Unlock()
			fmt.Printf("  goroutine %d saw ready == true\n", id)
		}(i)
	}

	time.Sleep(10 * time.Millisecond) // let all three reach cond.Wait() first
	mu.Lock()
	ready = true
	mu.Unlock()
	cond.Broadcast() // every one of the three wakes up from this single call

	wg.Wait()
}

// ---------------------------------------------------------------------------
//  5. sync.Once: run exactly one initializer, no matter how many goroutines
//     call Do concurrently.
//
// ---------------------------------------------------------------------------
func demoOnce() {
	fmt.Println("--- 5a. sync.Once ---")

	var once sync.Once
	initCount := 0

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			once.Do(func() {
				initCount++ // safe: Do guarantees only one caller ever
				// gets inside this function, even across goroutines.
				time.Sleep(2 * time.Millisecond) // simulate slow setup
			})
		}()
	}
	wg.Wait()
	fmt.Println("  initializer actually ran:", initCount, "time(s), out of 10 Do() calls")
}

// demoOncePanicGotcha proves a genuinely surprising, documented behavior:
// if the function passed to Do panics, Once still considers itself "done" --
// a later Do() call will NOT retry the initializer. See theory.md for why.
func demoOncePanicGotcha() {
	fmt.Println("--- 5b. sync.Once — the panic gotcha ---")

	var once sync.Once

	func() {
		defer func() { recover() }() // swallow the panic so main keeps running
		once.Do(func() {
			panic("boom: initialization failed")
		})
	}()

	ranSecondTime := false
	once.Do(func() {
		ranSecondTime = true
	})

	fmt.Println("  second Do() ran its function:", ranSecondTime) // false
}

func main() {
	demoMutex()
	fmt.Println()
	demoWaitGroup()
	fmt.Println()
	demoSyncMap()
	fmt.Println()
	demoCondSignal()
	fmt.Println()
	demoCondBroadcast()
	fmt.Println()
	demoOnce()
	fmt.Println()
	demoOncePanicGotcha()
}
