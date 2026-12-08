# Flashcards: Maps

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What does reading a missing key from a map return?

The **zero value** of the value type, with no panic. Use `v, ok := m[k]` to tell "missing" apart from "stored zero".

## What happens when you write to a nil map?

It **panics**. Reading from a nil map is fine, but initialize with `make` or a literal before writing.

## Is map iteration order stable?

No. The runtime **randomizes** it on purpose so code can't depend on it. Sort the keys if you need an order.

## If you pass a map to a function and it adds a key, does the caller see it?

Yes. A map value is a reference to the runtime's hash table, so both share the same data.

## Can you compare two maps with `==`?

No, only against `nil`. Use `maps.Equal` (Go 1.21+) or compare manually.

## Why doesn't `m["k"].Field = 1` compile for `map[string]Point`?

Map elements **aren't addressable**: the runtime may move them. Read, modify and store back, or use `map[string]*Point`.

## What does `delete(m, k)` do if `k` isn't present?

Nothing. It's a no-op, not an error.
