# Flashcards: Concurrency Patterns

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What is fan-out?

Several worker goroutines reading from **one** channel, so the work is distributed among them.

## What is fan-in?

Merging **many** channels into one, usually with a goroutine per input and a `WaitGroup` to close the output.

## What's a worker pool?

A fixed number of goroutines pulling jobs from a channel and sending results to another: fan-out plus fan-in, bounded.

## How does a pipeline stage look?

A function taking an input `<-chan` and returning an output `<-chan`. It owns and closes its output when the input ends.

## How do you cap concurrency with a channel?

A **semaphore**: a buffered channel of size N. Send before work, receive after, so at most N run at once.

## What's the most common pitfall in these patterns?

**Goroutine leaks**: senders blocked forever because nobody reads. Use cancellation (`ctx.Done()`) so every goroutine can exit.
