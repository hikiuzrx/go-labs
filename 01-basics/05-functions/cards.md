# Flashcards: Functions

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## How does Go report failure from a function?

By returning an `error` as the **last** return value: `func f() (T, error)`. Callers check `if err != nil`.

## What are named return values?

Return parameters with names, like `func f() (n int, err error)`. They start at their zero values and a bare `return` returns them.

## Can you assign a function to a variable?

Yes. Functions are first-class values with types like `func(int) int`, so you can store, pass and return them.

## When does a deferred call run?

When the surrounding function **returns** (normally or by panic), in **LIFO** order.

## When are a deferred call's arguments evaluated?

Immediately, at the `defer` statement, not when the deferred call finally runs.

## What's a variadic parameter and how do you pass a slice to one?

`func sum(nums ...int)` receives `nums` as a `[]int`. Pass an existing slice with `sum(s...)`.

## Where are function arguments and results passed in Go 1.17+?

In **CPU registers** (the internal register-based ABI). On amd64, integers go in `AX, BX, CX, DI, SI, R8…`. `add(a, b)` compiles to just `ADDQ BX, AX; RET`.

## How does a goroutine's stack grow?

A check in each function's prologue calls `runtime.morestack` when space runs out. The runtime allocates a stack **twice as big**, **copies** the old one over, and fixes pointers into it. Stack variables can change address.

## What happens if a goroutine's stack hits its limit?

`fatal error: stack overflow` (1 GB limit on 64-bit). It's a fatal error, so `recover` can't catch it.

## How do you see what the compiler inlined?

`go build -gcflags=-m`. Add `-m=2` to see each function's cost against the budget of **80**. `//go:noinline` opts a function out.

## Why is `defer` nearly free since Go 1.14, and when isn't it?

Most defers are **open-coded**: the compiler emits the call directly at each return. A defer **inside a loop** (or more than 8 in one function) falls back to `runtime.deferproc`, which is several times slower.

## Why can't you compare two function values with `==`?

A func value is a pointer to a runtime record (code pointer plus any captured variables), so "equal" functions may be different records. Go only allows comparing to `nil`.
