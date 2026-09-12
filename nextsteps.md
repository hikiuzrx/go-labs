

# Next Steps After This Roadmap

A curated list of directions and resources to explore once you've finished the roadmap.

---

## Web & Backend Development

- **net/http deep dive** — middleware chains, custom routers, HTTP/2
- **Gin** — https://github.com/gin-gonic/gin
- **Echo** — https://echo.labstack.com
- **Fiber** — https://gofiber.io
- **Chi** — https://github.com/go-chi/chi
- **gRPC + Protocol Buffers** — https://grpc.io/docs/languages/go/
- **GraphQL with gqlgen** — https://gqlgen.com
- **WebSockets** — https://github.com/nhooyr/websocket

---

## Databases

- **sqlx** (extensions on top of database/sql) — https://github.com/jmoiron/sqlx
- **pgx** (native PostgreSQL driver) — https://github.com/jackc/pgx
- **sqlc** (generate type-safe Go from SQL) — https://sqlc.dev
- **GORM** — https://gorm.io
- **go-redis** — https://github.com/redis/go-redis
- **Migrations** — https://github.com/golang-migrate/migrate

---

## Architecture & Design

- **Clean Architecture in Go** — https://github.com/bxcodec/go-clean-arch
- **Standard Go Project Layout** — https://github.com/golang-standards/project-layout
- **Kafka with Go** — https://github.com/segmentio/kafka-go
- **NATS messaging** — https://github.com/nats-io/nats.go

---

## CLI Tools

- **Cobra** (commands, flags, subcommands) — https://github.com/spf13/cobra
- **Viper** (config management) — https://github.com/spf13/viper

---

## DevOps & Cloud-Native

- **Docker SDK for Go** — https://docs.docker.com/engine/api/sdk/
- **Kubernetes client-go** — https://github.com/kubernetes/client-go
- **kubebuilder** (build Kubernetes operators) — https://book.kubebuilder.io
- **Terraform plugin SDK** — https://github.com/hashicorp/terraform-plugin-sdk

---

## Observability

- **OpenTelemetry Go SDK** — https://opentelemetry.io/docs/languages/go/
- **Prometheus client** — https://github.com/prometheus/client_golang
- **slog** (structured logging, stdlib Go 1.21+) — https://pkg.go.dev/log/slog
- **zap** (high-performance logging) — https://github.com/uber-go/zap
- **zerolog** — https://github.com/rs/zerolog

---

## Systems Programming

- **eBPF with Go** — https://github.com/cilium/ebpf
- **golang.org/x/sys** (OS-level syscalls) — https://pkg.go.dev/golang.org/x/sys
- **WebAssembly** — https://go.dev/wiki/WebAssembly

---

## Testing & Quality

- **testcontainers-go** (real DBs in tests) — https://golang.testcontainers.org
- **mockery** (auto-generate mocks from interfaces) — https://github.com/vektra/mockery
- **gomock** — https://github.com/uber-go/mock
- **Fuzzing** (built-in) — https://go.dev/doc/fuzz/
- **gopter** (property-based testing) — https://github.com/leanovate/gopter

---

## Essential Books (Theory-First Path)

These three are the closest thing Go has to a canonical reading list. Read them alongside the roadmap, not after.

| Book | When to Read | Why |
|---|---|---|
| **The Go Programming Language** — Donovan & Kernighan | During basics/intermediate | Written by people who helped design C. The definitive reference. Covers the language properly, not just syntax. |
| **Concurrency in Go** — Katherine Cox-Buday | When you hit goroutines/channels | The deep dive. Explains why things work the way they do, not just how to use `sync.Mutex`. |
| **The Go Language Specification** | After basics, read end to end | https://go.dev/ref/spec — short by design (Go's whole point). Most people never read it; doing so is what separates expert from "someone who's used Go." |

---

## Learning Resources

| Resource | Type | Link |
|---|---|---|
| Go Tour | Interactive | https://go.dev/tour |
| Effective Go | Official guide | https://go.dev/doc/effective_go |
| Go by Example | Code examples | https://gobyexample.com |
| Go Patterns | Design patterns | https://github.com/tmrts/go-patterns |
| 100 Go Mistakes | Book | https://100go.co |
| Let's Go (Alex Edwards) | Book | https://lets-go.alexedwards.net |
| Learn Go with Tests | TDD approach | https://quii.gitbook.io/learn-go-with-tests |
| Ardan Labs Blog | Deep dives | https://www.ardanlabs.com/blog/ |
| The Go Blog | Official | https://go.dev/blog |

---

## Recommended Learning Order After This Roadmap

1. gRPC + Protocol Buffers
2. PostgreSQL with pgx + sqlc
3. OpenTelemetry (traces + metrics)
4. Build a real production-grade REST or gRPC service combining all three
5. Pick a specialization: cloud-native (kubebuilder), systems (eBPF), or CLI tooling (Cobra)
