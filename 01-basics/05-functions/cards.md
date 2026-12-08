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
