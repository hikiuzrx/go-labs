# Flashcards: Variables and Types

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## When can you use `:=` instead of `var`?

Only **inside functions**. Package-level declarations must use `var` (or `const`).

## What's the zero value of an `int`, a `string`, a `bool`, and a pointer?

`0`, `""`, `false`, and `nil`. Every variable is initialized; there's no "uninitialized" memory.

## What's the zero value of a struct?

A struct with **every field set to its own zero value**. It is *not* `nil`.

## What's the range of an `int8`?

−128 to 127. An `intN` holds −2ⁿ⁻¹ to 2ⁿ⁻¹ − 1.

## Does Go convert between `int` and `float64` automatically?

Never. Conversions are always explicit: `float64(i)`. Even `int` and `int64` need a conversion.

## What are `byte` and `rune` aliases for?

`byte` = `uint8` (one raw byte); `rune` = `int32` (one Unicode code point).

## What does `len("héllo")` return, and why?

**6**: `len` on a string counts **bytes**, and `é` is 2 bytes in UTF-8. Count characters with `utf8.RuneCountInString`.

## What's special about an untyped constant like `const x = 5`?

It has no fixed type until used, so it can be assigned to any compatible numeric type without a conversion.
