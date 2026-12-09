# Flashcards: The context Package

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What are the four methods of `context.Context`?

`Deadline()`, `Done()`, `Err()` and `Value(key)`.

## Why is `Done()` a channel instead of a `Cancelled() bool`?

A channel can be **waited on in a `select`** alongside other work, and closing it broadcasts to every listener at once.

## Why must you always call the `cancel` func, even on success?

Otherwise the context's resources (timers, child links) leak until the parent is cancelled. Use `defer cancel()`.

## Does cancelling a child context cancel its parent?

No. Cancellation flows **down** the tree to children, never up or sideways.

## `WithTimeout` vs `WithDeadline`?

The same thing: `WithTimeout(ctx, d)` is `WithDeadline(ctx, time.Now().Add(d))`.

## What should `context.WithValue` carry?

Only **request-scoped** data such as trace or request IDs, keyed by an unexported key type. It's not for optional parameters.

## Where does `ctx` go in a function signature?

As the **first** parameter, named `ctx`. Don't store contexts in structs.
