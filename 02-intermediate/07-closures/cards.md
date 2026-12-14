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

## What does a closure look like in memory?

A pointer to a record holding the **code pointer** (first word) followed by the **captured variables**, or pointers to them. The body is a normal function named like `main.makeCounter.func1`.

## How does a closure body find its captured variables at run time?

The caller passes the closure record's address in a **context register** (`DX` on amd64). The body loads captures from it, e.g. `MOVQ 8(DX), CX`.

## When does the compiler capture a variable by value instead of by reference?

When it's **never reassigned**, never has its address taken, and is small (≤128 bytes). Copying is then unobservable. See it with `-gcflags=-m=2 | grep capturing`.

## Does creating a closure always allocate?

No. Only if it **escapes**: then the record and any by-reference captures go on the heap (e.g. 2 allocs for a returned counter). Local-only or inlined closures allocate nothing.
