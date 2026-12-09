# Flashcards: net/http Basics

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What single method does `http.Handler` require?

`ServeHTTP(w http.ResponseWriter, r *http.Request)`.

## What is `http.HandlerFunc`?

An adapter type that lets an ordinary function with the right signature be used as a `Handler`.

## What's the shape of Go HTTP middleware?

`func(http.Handler) http.Handler`: it wraps a handler and returns a new one.

## What must you always do with `resp.Body` from an HTTP client?

**Close it** (`defer resp.Body.Close()`), or connections leak and can't be reused.

## Why must `w.WriteHeader` and header changes come before `w.Write`?

The first `Write` sends the status and headers. Changes after that are ignored.

## `server.Close()` vs `server.Shutdown(ctx)`?

`Close` drops connections immediately. `Shutdown` stops accepting new ones and **waits** for active requests to finish.

## Why avoid `http.Get` / `http.DefaultClient` in production?

The default client has **no timeout**. Create an `http.Client{Timeout: …}`.
