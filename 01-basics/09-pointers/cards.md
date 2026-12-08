# Flashcards: Pointers

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What do `&x` and `*p` do?

`&x` gives the **address** of `x`; `*p` **dereferences** `p`, reading or writing the value it points to.

## What's the zero value of a pointer, and what happens if you dereference it?

`nil`. Dereferencing nil **panics** at runtime instead of silently reading garbage.

## Does Go have pointer arithmetic?

No (outside `unsafe`). Pointers can't be incremented or offset.

## What does `new(T)` return?

A `*T` pointing to a freshly allocated, **zero-valued** `T`.

## Is it safe to return a pointer to a local variable?

Yes. Escape analysis moves it to the heap if it outlives the function.

## When are two pointers equal?

When they point to the **same variable** (or both are nil), not when the values they point to are equal.
