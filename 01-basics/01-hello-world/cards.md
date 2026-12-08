# Flashcards: Hello, World

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What does `package main` tell the Go compiler?

That this package builds an **executable**, not a library. Its `func main()` is the program's entry point.

## Can a program have more than one `func main()`?

No. There is exactly one `main` function, in package `main`. It takes no arguments and returns nothing.

## How do you exit with a non-zero status, given `main` returns nothing?

Call `os.Exit(code)`. Note that it skips deferred calls.

## What happens if you import a package and never use it?

It's a **compile error**, not a warning. Use the blank import `_ "pkg"` only when you want its side effects (`init`).

## Why is `fmt.Println` capitalized?

Capitalized identifiers are **exported** (visible outside their package). Lowercase ones are package-private.

## What's the difference between `go run main.go` and `go build`?

`go run` compiles to a temporary binary and runs it. `go build` writes the binary to disk. Both compile; Go is never interpreted.
