# Flashcards: File I/O

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What are the single methods of `io.Reader` and `io.Writer`?

`Read(p []byte) (n int, err error)` and `Write(p []byte) (n int, err error)`.

## How does a Reader signal that there's no more data?

By returning `io.EOF`. Note it may still return `n > 0` bytes in the same call.

## What's the classic mistake after `os.Open`?

Forgetting `defer f.Close()`, or deferring it **before** checking `err` (it's nil on failure).

## How do you process a huge file without loading it all?

Stream it with `bufio.Scanner` (line by line) or `io.Copy`, instead of `os.ReadFile`.

## `os.Create` vs `os.OpenFile`?

`Create` truncates or creates a file for writing. `OpenFile` takes flags (`O_APPEND`, `O_CREATE`…) and permissions for full control.

## Why does so much of the standard library compose around `io.Reader`?

Files, network connections, buffers, gzip and HTTP bodies are all Readers, so any code that takes one works with all of them.
