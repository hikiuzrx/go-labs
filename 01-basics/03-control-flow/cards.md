# Flashcards: Control Flow

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What's the scope of `v` in `if v := f(); v > 0 { … }`?

The `if` statement **and all its `else` branches**, and nothing after it.

## Does a Go `switch` case fall through to the next one?

No. Each case breaks automatically. Use the `fallthrough` keyword to opt in.

## How do you match several values in one `switch` case?

List them with commas: `case 'a', 'e', 'i':`.

## What does a `switch` with no condition do?

It's `switch true`: the first case whose boolean expression is true runs. It's a clean replacement for long if/else chains.

## Do `if` conditions need parentheses? Do bodies need braces?

No parentheses needed. Braces are **mandatory**, even for one-line bodies.

## Where can `default` appear in a `switch`?

Anywhere. It runs only when no other case matches, regardless of its position.

## Are later `case` expressions evaluated after a match?

No. Cases are tried **top to bottom** and evaluation stops at the first match, so function calls in later cases never run.

## In `switch v := x.(type)`, what type is `v`?

The case's type in a **single-type** case. In a **multi-type** case or `default`, `v` keeps the interface type of `x`.

## Does `case nil` in a type switch match an interface holding a nil `*T`?

No. `case nil` matches only a **nil interface** (no dynamic type). A nil `*T` has a type, so it matches `case *T`.

## What does a dense integer `switch` compile to?

A **jump table** (an indirect `JMP` into a table of code addresses), or a **lookup table** of values when every case just returns a constant. Sparse cases become a **binary search**.

## Inside a `for` loop, what does `break` in a `switch` do?

It leaves only the **switch**. To exit the loop from inside a switch or select, label the loop and use `break label`.
