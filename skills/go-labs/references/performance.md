# Performance: measure, then change

## Contents
1. The workflow
2. Benchmarks you can trust
3. Profiling with pprof and trace
4. Reading the compiler's decisions
5. Optimizations that usually pay off
6. Optimizations that usually don't
7. Production settings

---

## 1. The workflow

1. **Define the goal** (latency p99, throughput, memory) and measure the
   baseline in realistic conditions.
2. **Profile** to find where time and allocations actually go. Intuition is
   wrong more often than right.
3. **Change one thing**, re-measure with enough samples (`-count=10`) and
   compare with `benchstat`.
4. **Keep it only if it's significant** and the code stays readable.

By Amdahl's law, speeding up a function that takes 5% of the time can save at
most 5%.

## 2. Benchmarks you can trust

```go
func BenchmarkParse(b *testing.B) {
    data := loadFixture()        // setup: excluded from timing automatically with b.Loop
    for b.Loop() {               // Go 1.24+: prevents dead-code elimination, times only the loop
        _ = Parse(data)
    }
}
```

- Prefer `b.Loop()` (Go 1.24+) over `for i := 0; i < b.N; i++`. With the old
  form, store results in a package-level sink, or the compiler may delete the
  work.
- Report allocations: `b.ReportAllocs()` or `go test -bench=. -benchmem`.
- Compare statistically:

```bash
go test -run='^$' -bench=Parse -count=10 > old.txt
# change the code
go test -run='^$' -bench=Parse -count=10 > new.txt
go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt
```

  `benchstat` reports the change with a p-value. "~" means no significant
  difference: don't claim a win.
- Quiet the machine (close browsers, plug in laptops). Noise easily exceeds
  10%.
- Micro-benchmarks lie about caches and inlining. Confirm wins in a macro
  benchmark or a production profile.

## 3. Profiling

```bash
go test -bench=Parse -cpuprofile=cpu.out -memprofile=mem.out
go tool pprof -http=:0 cpu.out          # flame graph, top, source view
go tool pprof -sample_index=alloc_space mem.out
```

Services: `import _ "net/http/pprof"` on an **internal-only** port, then
`go tool pprof http://host:6060/debug/pprof/profile?seconds=30`. Other
profiles: `heap`, `allocs`, `goroutine`, `mutex`, `block` (the last two need
`runtime.SetMutexProfileFraction` / `SetBlockProfileRate`).

How CPU profiling works: the kernel delivers `SIGPROF` about 100 times a
second; the handler records the current goroutine's stack. Samples are
statistical, so profile long enough (about 30 s).

`go test -trace=trace.out` / `go tool trace` shows scheduling, GC and
blocking over time. Use it when goroutines are waiting rather than computing.

**PGO:** save a representative CPU profile as `default.pgo` in the main package;
`go build` uses it automatically (Go 1.21+) for better inlining and
devirtualization, typically a few percent faster.

## 4. Reading the compiler's decisions

| Question | Command |
|---|---|
| What escapes to the heap? | `go build -gcflags=-m ./pkg` |
| Why didn't this inline? | `go build -gcflags=-m=2 ./pkg 2>&1 \| grep -i inline` |
| Which bounds checks remain? | `go build -gcflags=-d=ssa/check_bce/debug=1 ./pkg` |
| What does the code compile to? | `go build -gcflags=-S ./pkg` or `go tool objdump -s Func binary` |
| Closure capture strategy | `go build -gcflags=-m=2 ./pkg 2>&1 \| grep capturing` |

`scripts/go-perf.sh` wraps these.

## 5. Optimizations that usually pay off

1. **Better algorithm or data structure**: O(n²) to O(n log n), a map lookup
   instead of a scan, batching I/O.
2. **Fewer allocations in hot paths:**
   - preallocate slices and maps (`make([]T, 0, n)`, `make(map[K]V, n)`),
   - `strings.Builder` (with `Grow`) / `bytes.Buffer` instead of `+=`,
   - reuse buffers across iterations (`buf = buf[:0]`),
   - `strconv` instead of `fmt.Sprintf` for numbers,
   - avoid boxing into `any` and `interface` parameters in tight loops
     (consider generics),
   - return small structs by value, pass caller-owned buffers in.
3. **Less contention:** shorter critical sections, sharding a hot map, atomics
   for counters, avoiding a global lock.
4. **Less GC scanning:** pointer-free structs in big slices, `[]T` instead of
   `[]*T`, IDs or indices instead of pointers in large graphs.
5. **Buffered I/O:** `bufio.Writer` (and remember `Flush`), `bufio.Scanner` or
   `Reader`; reuse HTTP clients (connection pooling).
6. **Faster JSON:** `encoding/json/v2` (Go 1.27) or streaming
   `Decoder`/`Encoder` instead of whole-document `Unmarshal` for large inputs.

## 6. Optimizations that usually don't

- Reordering `switch` cases (the compiler builds tables or search trees).
- Removing `defer` (open-coded defers are nearly free, outside loops).
- `sync.Pool` without allocation pressure in a profile.
- Manual loop unrolling, or `unsafe` string/byte tricks (`unsafe.String` and
  `unsafe.StringData` exist, but correctness risk is high).
- Replacing mutexes with channels "for speed".

## 7. Production settings

- `GOMEMLIMIT` around 90% of the container memory limit; leave `GOGC` at
  100 unless profiles say otherwise.
- `GOMAXPROCS` is container-aware since Go 1.25. Don't set it by hand.
- Set server timeouts (`ReadHeaderTimeout`, `IdleTimeout`) and client
  timeouts. Unbounded waits are latency bugs.
