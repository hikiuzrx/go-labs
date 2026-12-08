# Flashcards: Loops

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## How many loop keywords does Go have?

Exactly one: `for`. While loops, infinite loops and range loops are all forms of `for`.

## Write a "while" loop in Go.

`for cond { … }`: a `for` with only a condition.

## What does `for i := range 5` do (Go 1.22+)?

Iterates `i` = 0, 1, 2, 3, 4. Range over an integer counts from 0 up to n−1.

## How do you break out of an *outer* loop from inside a nested one?

Label the outer loop (`outer: for …`) and use `break outer` (or `continue outer`).

## What changed about loop variables in Go 1.22?

Each iteration gets a **fresh copy** of the loop variable, so closures and goroutines no longer all capture the same one.

## When ranging over a string, what are the two values?

The **byte index** where each rune starts, and the **rune** itself, decoded from UTF-8.
