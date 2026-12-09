# Flashcards: Interfaces

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## How does a type declare that it implements an interface?

It doesn't. Satisfaction is **implicit**: having all the interface's methods is enough.

## If `Speak()` has a pointer receiver, does `Dog{}` satisfy `Speaker`?

No, only `*Dog` does. A value's method set excludes pointer-receiver methods.

## What's the difference between `v := x.(T)` and `v, ok := x.(T)`?

The single-value form **panics** on mismatch; the comma-ok form returns the zero value and `ok == false`.

## Why can `var p *MyErr = nil; var err error = p` make `err != nil` true?

An interface is (type, value). Here the type is `*MyErr`, so the interface itself isn't nil even though the pointer inside is.

## What is `any`?

An alias for `interface{}`, the empty interface that every type satisfies.

## What's the idiomatic size for an interface?

Small, often one method (`io.Reader`). Define interfaces where they're **used**, not where they're implemented.

## What two words make up a non-empty interface value (`iface`)?

A pointer to an **itab** (type + method table) and a pointer to the **data**.
