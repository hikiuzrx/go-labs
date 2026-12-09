# Flashcards: defer, panic, and recover

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## In what order do multiple deferred calls run?

**LIFO**: last deferred, first run.

## Can a deferred function change a function's return value?

Yes, if the return value is **named**: the deferred closure can modify it after `return` sets it.

## Why is `defer f.Close()` inside a long loop a problem?

Defers run when the **function** returns, not each iteration, so files pile up open until the loop ends.

## Where does `recover()` actually work?

Only when called **directly inside a deferred function** during a panic. Anywhere else it returns nil.

## Can `recover` in `main` catch a panic from another goroutine?

No. Recovery is **per-goroutine**, and an unrecovered panic in any goroutine crashes the whole program.

## What's the idiomatic use of `recover`?

At a boundary (like an HTTP handler or library API), turn a panic into an **error** so one bad request doesn't kill the process.
