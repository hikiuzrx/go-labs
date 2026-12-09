# Flashcards: Generics

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What does `func Map[T, U any](s []T, f func(T) U) []U` declare?

A generic function with **type parameters** `T` and `U`, both constrained by `any`.

## What does the constraint `~int` mean?

Any type whose **underlying type** is `int`, including named types like `type ID int`.

## What is the built-in `comparable` constraint for?

Types that support `==` and `!=`, which is required for map keys and equality checks.

## Can methods have their own type parameters?

No. Only types and functions can; methods use their receiver type's parameters.

## How does Go compile generics?

**GC shape stenciling**: one instantiation per memory shape (all pointers share one), plus a dictionary of type info. It's partial monomorphization.

## Generics or interfaces: a rule of thumb?

Use **generics** for the same algorithm over different types (containers, `slices.Sort`). Use **interfaces** when the *behavior* differs per type.
