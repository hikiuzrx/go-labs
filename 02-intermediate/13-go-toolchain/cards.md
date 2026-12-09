# Flashcards: The Go Toolchain

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## `go build` vs `go install`?

`build` writes the binary to the current directory; `install` puts it in `$GOBIN` (default `$GOPATH/bin`).

## How does the build cache decide something is up to date?

By **content hashes** of inputs (source, flags, dependencies), not file timestamps.

## How do you cross-compile for Linux on ARM64?

`GOOS=linux GOARCH=arm64 go build`, with no separate toolchain download.

## What does `go vet` catch?

Code that compiles but is likely wrong, such as a `Printf` format/argument mismatch, copied locks, or unreachable code.

## Does `go build` run `go generate`?

No. `go generate` runs `//go:generate` commands only when you invoke it explicitly.

## What does `go.work` enable?

**Workspace mode**: building across several local modules together without `replace` directives.
