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
