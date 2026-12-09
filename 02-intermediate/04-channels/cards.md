# Flashcards: Channels

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What does a send on an unbuffered channel wait for?

A receiver. Send and receive **rendezvous**, which synchronizes the two goroutines.

## When does a send on a buffered channel block?

Only when the buffer is **full**. Receives block only when it's empty.

## What happens when you receive from a closed channel?

You get the zero value immediately. `v, ok := <-ch` reports `ok == false` once it's drained.

## What happens when you send on a closed channel?

It **panics**. So does closing a channel twice.

## Who should close a channel?

The **sender**, and only to tell receivers no more values are coming. Receivers shouldn't close.

## What do `chan<- int` and `<-chan int` mean?

Send-only and receive-only channels. They let function signatures restrict how a channel is used.

## Go's concurrency proverb about memory?

"Don't communicate by sharing memory; share memory by communicating."
