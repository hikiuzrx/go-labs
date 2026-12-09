# Flashcards: Synchronization Primitives

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What's the zero value of `sync.Mutex`?

An **unlocked**, ready-to-use mutex. No constructor is needed.

## Why must you never copy a `sync.Mutex` after first use?

The copy carries the lock's state separately, so the two copies no longer guard the same thing. Pass pointers; `go vet` catches copies.

## Where must `wg.Add(1)` be called?

**Before** starting the goroutine, not inside it, or `Wait` might return first.

## When is `sync.Map` better than a map + mutex?

Only for keys written once and read many times, or disjoint goroutines touching disjoint keys. Otherwise use a plain map with a mutex.

## What does `sync.Once` guarantee?

Its function runs **exactly once**, even with concurrent callers, and every caller waits until it has finished.

## Why must `sync.Cond.Wait()` be called in a loop?

Wake-ups can be spurious, or the condition may change before you reacquire the lock, so re-check it: `for !cond { c.Wait() }`.
