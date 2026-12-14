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

## What does `for i, v := range arr` iterate over when `arr` is an array?

A **copy** of the array, made once before the loop. Writes to `arr` inside the loop aren't seen by `v`. Range over `&arr` or `arr[:]` to iterate the original.

## What is an `iter.Seq[V]`?

`func(yield func(V) bool)`. `for v := range seq` turns the loop body into `yield`. `break` makes yield return `false`, and the iterator must stop then, or the runtime panics.

## Why can `range` loops be faster than `for i := 0; i < n; i++ { s[i] }`?

The compiler can prove `range` indexes are in bounds and **removes the bounds check**. With an arbitrary `n` it can't, so a check stays. Inspect with `-gcflags=-d=ssa/check_bce/debug=1`.
