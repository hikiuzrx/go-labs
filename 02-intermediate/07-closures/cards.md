# Flashcards: Closures

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What is a closure?

A function value that **captures variables** from its enclosing scope and keeps them alive as long as it exists.

## Does a closure capture a variable's value or the variable itself?

The **variable itself**, by reference. Later changes are visible inside the closure, and the closure's writes are visible outside.

## Why did closures in a loop all see the last value before Go 1.22?

Every iteration shared **one** loop variable. Since 1.22 each iteration gets its own.

## How can a closure implement a counter or generator?

Return a func that increments a captured local, like `func() int { n++; return n }`, so each call sees the updated `n`.

## Closure vs struct with methods: when to prefer the struct?

When the state is non-trivial, needs **several operations**, or should be inspectable and testable.

## Does a captured variable live on the stack?

Usually not. Escape analysis moves captured variables that outlive their function to the heap.
