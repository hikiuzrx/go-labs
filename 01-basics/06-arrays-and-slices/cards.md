# Flashcards: Arrays and Slices

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## Are `[3]int` and `[4]int` the same type?

No. An array's length is **part of its type**, and arrays are values: assigning one copies every element.

## What three things does a slice header hold?

A **pointer** to the backing array, a **length**, and a **capacity**.

## What does `append` do when the slice is at capacity?

Allocates a **new, larger backing array**, copies the elements over and returns a slice pointing at it. Always use the returned slice.

## Why can modifying `b := a[1:3]` change `a`?

Slicing doesn't copy: `b` shares `a`'s backing array, so writes through `b` are visible in `a`.

## What does the three-index slice `a[low:high:max]` control?

The new slice's **capacity** (`max − low`), so a later `append` can't overwrite `a`'s elements past `high`.

## What does `copy(dst, src)` copy?

`min(len(dst), len(src))` elements, and returns that count. It never grows `dst`.

## nil slice vs empty slice: what works on a nil slice?

`len`, `cap`, `range` and `append` all work on a nil slice. It behaves like an empty one.
