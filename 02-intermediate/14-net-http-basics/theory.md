# net/http: handlers, routing, and middleware without a framework

Almost everything web-shaped in Go — servers, clients, routers, middleware —
composes around one interface from `net/http`. This is the theory companion
to [`main.go`](./main.go), which has a runnable example for every section.

```bash
go run main.go
```

---

## 1. `http.Handler`: the one-method interface everything is built on

```go
type Handler interface {
    ServeHTTP(w http.ResponseWriter, r *http.Request)
}
```

Anything with a `ServeHTTP(w, r)` method can answer an HTTP request. There's
no base class to extend and no framework to install — you can write one by
hand:

```go
type helloHandler struct{}

func (helloHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "hello")
}
```

In practice you almost never implement `Handler` directly. `http.HandlerFunc`
is a function type that implements it for you:

```go
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) { f(w, r) }
```

That one-line adapter is why an ordinary function can be passed anywhere an
`http.Handler` is expected — `http.HandleFunc` wraps it in `HandlerFunc` for
you.

---

## 2. `http.ServeMux`: routing by path

`http.NewServeMux()` builds a router that matches request paths to handlers
— and it is itself an `http.Handler`, which is what makes section 3 possible:

```go
mux := http.NewServeMux()
mux.HandleFunc("/hello", helloHandler)
mux.HandleFunc("/echo", echoHandler)
```

Because `ServeMux` is just another `Handler`, it can be passed straight to
`http.Server`, or wrapped by middleware exactly like any single handler
could be.

---

## 3. Middleware: `func(Handler) Handler`

A middleware is a function that takes a `Handler` and returns a new
`Handler` that wraps it — do something before, call the original, do
something after:

```go
func withLogging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        log.Printf("%s %s -> %s", r.Method, r.URL.Path, time.Since(start))
    })
}

handler := withLogging(mux)
```

Stacking more middleware is just nesting more function calls —
`withLogging(withAuth(mux))` runs the logging wrapper, which calls the auth
wrapper, which calls `mux`. No registration system, no plugin API: it's
ordinary function composition, because `Handler` is small enough (one
method) that wrapping it costs nothing.

---

## 4. The client side: `http.Client`, and always closing the body

```go
client := &http.Client{Timeout: 5 * time.Second}
resp, err := client.Get(url)
```

Two rules matter every time:

1. **Set a timeout.** The zero-value `http.Client{}` has none — a server
   that hangs (or never responds) hangs your program forever.
2. **Always close `resp.Body`.** It's a live connection, not an in-memory
   value; forgetting `defer resp.Body.Close()` leaks the underlying TCP
   connection and eventually exhausts the client's connection pool.

```go
resp, err := client.Get(url)
if err != nil {
    return err
}
defer resp.Body.Close()
body, err := io.ReadAll(resp.Body)
```

For anything beyond a plain `GET` — a custom method, headers, or a request
body — build the request explicitly with `http.NewRequestWithContext` and
send it with `client.Do`:

```go
req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
req.Header.Set("Content-Type", "text/plain")
resp, err := client.Do(req)
```

Threading a `context.Context` through the request is what lets a caller
cancel it or apply a deadline that's shorter than the client's own timeout.

---

## 5. Headers and status codes: order matters

```go
w.Header().Set("Content-Type", "application/json") // 1. headers
w.WriteHeader(http.StatusNotFound)                  // 2. status line
fmt.Fprint(w, `{"error":"not found"}`)               // 3. body
```

`ResponseWriter` sends the response as a stream, not a value you build up
and hand back. Once you write to the body (or call `WriteHeader`), the
status line and headers are flushed — any `Header().Set` call after that
point is silently ignored. If you don't call `WriteHeader` yourself, the
first `Write` implicitly sends `200 OK`.

---

## 6. Graceful shutdown: `Close` vs. `Shutdown`

```go
server.Close()              // drops all connections immediately
server.Shutdown(ctx)        // stops accepting new ones, waits for in-flight to finish
```

`Shutdown` is almost always the right choice for a real service: it closes
listeners right away so no new request starts, but lets requests already in
flight finish — bounded by the deadline on the `ctx` you pass in. `Close` is
a hard stop, useful mainly in tests or when you genuinely need to abandon
everything now.

---

## Summary

- `http.Handler` — one method, `ServeHTTP(w, r)` — is the interface routing,
  middleware, and the server itself are all built from. `http.HandlerFunc`
  adapts a plain function into one.
- `http.ServeMux` routes by path and is itself a `Handler`, so it composes
  with everything else the same way a single handler would.
- Middleware is just `func(Handler) Handler` — wrapping and stacking are
  ordinary function calls, no framework required.
- On the client side: always set an `http.Client` timeout, and always
  `defer resp.Body.Close()` — the body is a live connection, not a value.
- On the server side: set headers before calling `WriteHeader`/`Write` —
  once the body is written, the status line and headers are already sent.
- Prefer `server.Shutdown(ctx)` over `server.Close()` in real services — it
  lets in-flight requests finish instead of dropping them mid-response.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Set the status too late

In `helloHandler`, call `w.WriteHeader(http.StatusInternalServerError)`
*after* writing the body.

<details>
<summary>What happens</summary>

The client still gets **`200`**, and the server logs `http: superfluous
response.WriteHeader call`. The first `Write` sends the headers (with an implicit
`200`), and you can't take them back. Status and headers come first.

</details>

### 2. Restrict the method

Register the route as `mux.HandleFunc("GET /hello", helloHandler)`, then POST
to `/hello`.

<details>
<summary>What happens</summary>

**`405 Method Not Allowed`**, with an `Allow: GET, HEAD` header. Since Go 1.22,
`ServeMux` patterns can include a method (and wildcards like `/items/{id}`),
which removed one of the main reasons people reached for a router library.

</details>

### 3. Drop the client timeout

Remove `Timeout: 5 * time.Second` from the client, and add
`time.Sleep(time.Hour)` to `echoHandler`.

<details>
<summary>What happens</summary>

The POST **hangs for an hour**. `http.DefaultClient` and a zero-value
`http.Client` have **no timeout at all**. One slow server can pin your
goroutines forever, which is why the lesson always sets one.

</details>
