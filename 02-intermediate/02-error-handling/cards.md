# Flashcards: Error Handling

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What is `error` in Go?

A built-in interface with one method: `Error() string`.

## What's a sentinel error?

A package-level error value like `io.EOF` that callers compare against, ideally with `errors.Is`.

## What does `%w` do in `fmt.Errorf("read: %w", err)`?

**Wraps** `err`, so `errors.Is` and `errors.As` can still find it through the new error.

## `errors.Is` vs `errors.As`?

`Is` checks whether any error in the chain **equals** a target value. `As` finds the first error of a **type** and assigns it.

## What does `errors.Join` (Go 1.20+) return?

One error wrapping several. `errors.Is`/`As` match any of them, and its message joins them with newlines.

## When is `panic` appropriate instead of returning an error?

For **programmer bugs** and impossible states, not expected failures like bad input or I/O errors.
