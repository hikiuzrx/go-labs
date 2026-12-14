# The standard library and well-known packages

Rule of thumb: **start with the standard library**. Add a dependency when
it removes real complexity, is widely used and maintained, and you'd
otherwise rewrite it. Check the module's existing `go.mod` first and match
what the project already uses. Module paths below include the current
major version; confirm against the project's `go.mod`.

## Contents
1. HTTP and APIs
2. Data and storage
3. Logging, config, CLI, observability
4. Concurrency helpers
5. Testing and quality tools

---

## 1. HTTP and APIs

**`net/http` (stdlib, Go 1.22+ routing)** is enough for most services:

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /users/{id}", getUser) // method + wildcard
mux.HandleFunc("POST /users", createUser)  // other methods → 405 with an Allow header

func getUser(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    …
}

srv := &http.Server{
    Addr:              ":8080",
    Handler:           withLogging(mux), // middleware = func(http.Handler) http.Handler
    ReadHeaderTimeout: 5 * time.Second,
    IdleTimeout:       60 * time.Second,
}
// graceful: srv.Shutdown(ctx) on SIGINT/SIGTERM (signal.NotifyContext)
```

Handler rules: set headers, then `WriteHeader`, then the body (status is
locked by the first `Write`, and a late `WriteHeader` logs
`http: superfluous response.WriteHeader call`). `return` after `http.Error`.
Decode JSON with limits (`http.MaxBytesReader`). Use `r.Context()` for
downstream calls.

Clients: reuse one `http.Client` (connection pooling) with a `Timeout`; the
zero `http.Client` has none. Always `defer resp.Body.Close()` and read the body
to reuse connections. Build requests with `http.NewRequestWithContext`.

| Package | Choose it when |
|---|---|
| `github.com/go-chi/chi/v5` | you want stdlib-compatible `http.Handler` middleware chains, route groups and subrouters, with no custom context |
| `github.com/gin-gonic/gin` | a team already uses it; fast, batteries-included, but its own `*gin.Context` ties handlers to it |
| `github.com/labstack/echo/v4` | similar trade-off to gin: its own context, built-in binding and validation |
| `google.golang.org/grpc` | service-to-service RPC with protobuf contracts and streaming; pair with `buf` for codegen and linting |
| `connectrpc.com/connect` | gRPC-compatible APIs that also work over plain HTTP/JSON and in browsers |

Default to stdlib or chi for new services. Frameworks are a lock-in cost.

## 2. Data and storage

| Package | Choose it when |
|---|---|
| `database/sql` | portable baseline; pair with a driver. Manage the pool: `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime` |
| `github.com/jackc/pgx/v5` (`pgxpool`) | PostgreSQL: the fastest and most featureful, supporting COPY, LISTEN/NOTIFY and rich types. Use `pgxpool.New(ctx, url)` directly, or `pgx/v5/stdlib` to get a `*sql.DB` |
| `github.com/sqlc-dev/sqlc` (tool) | you write SQL and want type-safe Go generated from it, with no ORM magic. A great default |
| `github.com/jmoiron/sqlx` | `database/sql` plus struct scanning and named queries, with minimal abstraction |
| `gorm.io/gorm` | rapid CRUD where an ORM's convenience beats explicit SQL; watch N+1 queries and hidden behavior |
| `github.com/redis/go-redis/v9` | Redis; pass `ctx` to every call; use pipelines for batches |

Database rules: always use the `Context` variants (`QueryContext`) and
placeholders (never string-concatenated SQL), `defer rows.Close()` and check
`rows.Err()`, keep transactions short, `sql.ErrNoRows` → your
`ErrNotFound`.

## 3. Logging, config, CLI, observability

| Package | Choose it when |
|---|---|
| `log/slog` (stdlib, 1.21) | **default** structured logging: `slog.New(slog.NewJSONHandler(os.Stdout, nil))`, key/value attrs, `slog.With`, levels |
| `go.uber.org/zap` | extreme logging throughput with an existing zap codebase (can back slog) |
| `github.com/rs/zerolog` | zero-allocation JSON logging, chained API |
| `github.com/spf13/cobra` | CLIs with subcommands, flags, help and completions (kubectl/gh style) |
| `flag` (stdlib) | small tools with a few flags |
| `github.com/spf13/viper` | layered config (files, env, flags) for larger apps. For services, env vars into a struct (`github.com/caarlos0/env`, or a few `os.Getenv` calls) are often simpler |
| `go.opentelemetry.io/otel` | traces and metrics; instrument HTTP with `otelhttp`, propagate `ctx` everywhere |
| `github.com/prometheus/client_golang` | Prometheus metrics endpoints |

Logging rules: log at the boundary that handles the error. Structured keys,
not formatted strings. Never log secrets or full request bodies.

## 4. Concurrency helpers (`golang.org/x/sync`)

- `errgroup`: `g, ctx := errgroup.WithContext(ctx)`, `g.SetLimit(n)`,
  `g.Go(func() error)`, `g.Wait()`. The first error cancels `ctx`.
- `semaphore`: `semaphore.NewWeighted(n)`, `Acquire(ctx, w)` / `Release(w)`,
  for weighted limits (bytes, connections).
- `singleflight`: `var g singleflight.Group; v, err, shared := g.Do(key, fn)`
  collapses duplicate in-flight work.

## 5. Testing and quality tools

| Tool | Use |
|---|---|
| `github.com/stretchr/testify` (`require`, `assert`) | concise assertions. `require` stops the test, `assert` continues. Plain `if` + `t.Errorf` is equally idiomatic |
| `github.com/google/go-cmp/cmp` | deep diffs of structs in tests (`cmp.Diff(want, got)`) |
| `go.uber.org/goleak` | fail tests that leak goroutines |
| `go.uber.org/mock` (mockgen) | generated mocks for interfaces, used sparingly |
| `github.com/testcontainers/testcontainers-go` | real Postgres, Redis, etc. in integration tests |
| `golangci-lint` | one runner for many linters (staticcheck, errcheck, gosec, revive…); configure in `.golangci.yml` and run in CI |
| `honnef.co/go/tools/cmd/staticcheck` | the single highest-value extra linter |
| `govulncheck` (`golang.org/x/vuln/cmd/govulncheck`) | known vulnerabilities in the code paths you actually call |

Install tools per module with `go get -tool <path>` (Go 1.24) and run them
with `go tool <name>`.
