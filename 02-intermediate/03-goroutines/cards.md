# Flashcards: Goroutines

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What happens to running goroutines when `main` returns?

The whole program exits immediately. Other goroutines are not waited for.

## What are G, M and P in the scheduler?

**G** = goroutine, **M** = OS thread, **P** = processor context. An M must hold a P to run Gs.

## How many Ps are there by default?

`GOMAXPROCS`, which defaults to the number of CPUs the process can use.

## What is work stealing?

When a P's local run queue is empty, it **steals half** of another P's queue (and checks the global queue) to stay busy.

## Why are goroutines cheap compared to OS threads?

They start with a **small, growable stack** (a few KB) and are scheduled in user space, so switching avoids kernel calls.

## What happens to its P when a goroutine makes a blocking syscall?

The M blocks with it, but the P is **handed off** to another M so the remaining goroutines keep running.
