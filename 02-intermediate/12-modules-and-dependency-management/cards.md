# Flashcards: Modules and Dependency Management

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What does `go.mod` declare?

The **module path**, the Go version, and the required dependency versions (`require`), plus optional `replace`/`exclude`.

## What is `go.sum` for?

Cryptographic **hashes** of each dependency version, so downloads can be verified. It isn't a lockfile of chosen versions.

## What is Minimal Version Selection?

Go picks the **minimum** version that satisfies every `require`, not the newest. Builds are reproducible without a lockfile.

## How must a module at major version 2 or above be imported?

With the major version in the path, e.g. `example.com/mod/v2` (semantic import versioning).

## What does `go mod tidy` do?

Adds missing requirements and removes unused ones, keeping `go.mod` and `go.sum` in sync with the code.

## What is `replace` for, and what's the risk?

Pointing a dependency at a local path or fork. Committing a local-path `replace` breaks everyone else's build.

## What are `GOPROXY` and `GOSUMDB`?

The module download proxy (default `proxy.golang.org`) and the checksum database that verifies `go.sum` hashes.
