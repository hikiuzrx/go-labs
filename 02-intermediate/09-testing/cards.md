# Flashcards: Testing

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What does `go test` look for?

Files ending in `_test.go`, and functions named `TestXxx(t *testing.T)` in them.

## What's a table-driven test?

A slice of input/expected cases looped over, usually with `t.Run(name, …)` so each case is its own **subtest**.

## What does `t.Helper()` do?

Marks a helper function so failures are reported at the **caller's** line, not inside the helper.

## `t.Error` vs `t.Fatal`?

`Error` records a failure and **continues**; `Fatal` records it and **stops** the test immediately.

## How do you write and run a benchmark?

`func BenchmarkXxx(b *testing.B)` with the work inside the loop, then run `go test -bench=.`.

## What makes an Example test a real test?

An `// Output:` comment. `go test` compares the example's stdout with it.

## `package calc` vs `package calc_test` in a test file?

The same package = **white-box** (sees unexported names). `_test` = **black-box** (uses only the public API).
