# Flashcards: The select Statement

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## If several `select` cases are ready at once, which runs?

One chosen **uniformly at random**, so no case can starve the others.

## What does a `default` case in `select` do?

Makes the `select` **non-blocking**: if no case is ready, `default` runs immediately.

## How do you put a timeout on a channel receive?

Add `case <-time.After(d):` to the `select`. Whichever finishes first wins.

## What does a case on a nil channel do?

It **never** becomes ready. Setting a channel to nil is a handy way to disable a case dynamically.

## What does an empty `select {}` do?

Blocks forever.

## What is fan-in?

Merging several input channels into one output channel, often with a `select` loop.
