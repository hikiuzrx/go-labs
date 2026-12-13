# Profiling and Benchmarks: Measuring Before Optimizing

This chapter is about answering performance questions with evidence instead of
intuition. Before writing any Go code, this document explains **what**
benchmarking and profiling are and **how they work underneath**: what the
machine is doing while you measure, why measurements lie, and how the Go
runtime manages to watch a running program without slowing it down much.

You already know goroutines, channels, sync primitives and `testing.T`. That is
everything you need.

---

## 1. Benchmarking vs. profiling: two different questions

These two words get used interchangeably, but they answer different questions.

| | Benchmarking | Profiling |
|---|---|---|
| Question | "How fast is this code, and did my change make it faster?" | "Where does my program spend its time or memory?" |
| Output | **A number** (e.g. 820 ns per operation) | **A map** (e.g. 40% of CPU time is in `json.Unmarshal`) |
| Scope | Usually one function, run in isolation | The whole program, doing real work |

They are used **together**:

1. A **benchmark** (or a production metric) shows there is a problem.
2. A **profiler** shows where the problem is.
3. A **benchmark** confirms that your fix actually helped.

> **Analogy:** a benchmark is a stopwatch on one sprinter. A profiler is a
> camera on the whole relay race, showing which handoff lost time.

The stopwatch tells you exactly how fast that one runner is, but nothing about
whether they are why the team lost. The camera shows where the race was lost,
but it is less precise about any single runner.

---

## 2. Benchmarking: a controlled stopwatch

### Why the code runs N times

A single call to a small function takes a few nanoseconds. That is below the
precision of the clock you would time it with, and far below the background
"jitter" of the system (an interrupt, a context switch, a cache miss). Timing
one call gives you mostly noise.

The fix is to run the code **many times**, time the whole batch, and divide:

```
time per operation = total time / N
```

Go does not ask you to pick N. It picks it for you by growing N until the total
runtime is long enough to trust (by default, about one second):

| Attempt | N | Total time | Long enough? |
|---|---|---|---|
| 1 | 1 | 0.0000008 s | No |
| 2 | 100 | 0.00008 s | No |
| 3 | 10,000 | 0.008 s | No |
| 4 | 1,000,000 | 0.82 s | Close enough, final N chosen around here |

That is what the `b.N` loop in a Go benchmark is: "run my code `b.N` times",
where the testing framework decides `b.N`. Your benchmark must not assume any
particular value of it.

### What is measured

A Go benchmark reports up to three numbers per operation:

| Metric | Meaning |
|---|---|
| `ns/op` | Nanoseconds per operation: how long one run of your code takes |
| `B/op` | Bytes allocated on the heap per operation |
| `allocs/op` | Number of separate heap allocations per operation |

`ns/op` is the obvious one. Why care about allocations?

Because **every heap allocation is future work for the garbage collector**. The
allocation itself is fairly cheap, but each object you put on the heap is
something the GC must later find, scan and free. A function that runs fast in
a benchmark but allocates heavily can make the *whole program* slower, because
it makes GC cycles happen more often for everyone. Reducing `allocs/op` is
often the cheapest real-world win available.

### A benchmark only means something when compared

"`Concat` takes 2,300 ns/op" tells you almost nothing on its own. Is that good?
On which machine? Under what load?

Benchmarks become useful when you **compare two versions on the same machine**:

| Version | ns/op | B/op | allocs/op |
|---|---|---|---|
| Concatenating 100 strings with `+` | slow | many | ~one per `+` |
| Concatenating 100 strings with `strings.Builder` | much faster | far fewer | a handful |

Each `+` on strings creates a brand-new string and copies both sides into it,
so building a long string piece by piece allocates and copies over and over.
`strings.Builder` grows one buffer and appends into it. The interesting result
is the *ratio* between the rows, not any absolute number.

### Pitfall: dead code elimination

The Go compiler removes work whose result is never used. If your benchmark
calls a pure function and throws the result away, the compiler is allowed to
decide the call does nothing observable and delete it.

The benchmark still runs, still prints a number, and that number is gorgeous,
something like `0.3 ns/op`. You measured an empty loop.

> **Warning sign:** a result that is suspiciously close to zero, or far faster
> than the work could possibly take, usually means the compiler optimized your
> code away. The cure, which we will see in code later, is to make sure the
> result is *used* in a way the compiler cannot prove is pointless.

### Pitfall: noise

The same code measured twice gives different numbers. This is big enough to
get its own section: see [section 3](#3-noise-and-why-one-run-cant-be-trusted).

### Pitfall: micro vs. macro

A function can get 3× faster in its benchmark while your program gets no
faster at all. See [section 4](#4-micro-vs-macro-amdahls-law).

---

## 3. Noise, and why one run can't be trusted

**Noise** is when the same code, benchmarked twice, gives different numbers
because **the machine changed, not the code**.

### Where noise comes from

#### CPU frequency scaling

Modern CPUs do not run at a fixed speed. They:

- **slow down when idle** to save power (e.g. 1.2 GHz),
- **boost under load** (e.g. 4.5 GHz),
- **throttle when hot**, dropping the clock to protect the chip.

The same instructions take a different amount of time depending on which state
the CPU is in. A benchmark that starts on a cool, idle CPU might run partly at
boost and partly throttled. **Laptops on battery are the worst**, because power
saving modes keep the clock low and change it aggressively.

#### Other processes

Your benchmark is not alone. The OS scheduler shares the CPU cores between
every running process: your browser, Docker, an IDE indexing files, a backup
job. When the scheduler pauses your benchmark to run something else, the clock
keeps ticking, and **that pause lands in your measurement**.

#### CPU caches

The CPU keeps recently used data in small, fast caches close to the cores:

| Where the data is | Approximate access time |
|---|---|
| L1 / L2 / L3 cache hit | about 1 ns |
| Main memory (RAM) | about 100 ns |

A cache hit can be around 100× faster than going to RAM. Whether your data is
already in cache depends on **what ran before**: the previous benchmark, the
previous iteration, another process that evicted your data. Same code,
different cache state, different time.

#### The garbage collector

The GC runs when the heap has grown enough. During one benchmark run, a GC
cycle might happen; in the next run it might not. A run that happens to include
a GC cycle pays for it.

### Worked example: a fake 8% improvement

You benchmark your code once, change it, and benchmark again:

| | ns/op |
|---|---|
| Before | 1200 |
| After | 1100 |

That looks like an 8% speedup. Now, you run the **old** code five times:

```
1200, 1150, 1080, 1230, 1110
```

The old code alone ranges from 1080 to 1230. The "new" result of 1100 is
**inside the old code's own range**. You cannot conclude anything: the change
might have helped, hurt or done nothing.

> **Analogy:** you weigh yourself once before a diet and once after, on a scale
> that randomly varies by ±2 kg. Seeing 1 kg less means nothing. You need many
> weighings to know.

### The fix: many runs, compared as groups

1. Run each version **many times**, e.g. `-count=10`.
2. Treat each version's results as a **group**.
3. Ask: **is the difference between the groups bigger than the noise inside
   each group?**

If the old code's runs spread over ±5% and the new code is 30% faster, the
difference clearly beats the noise. If the new code is 2% faster, it probably
does not. Doing this comparison properly takes a little statistics, which is
exactly what the `benchstat` tool does for you ([section 5](#5-reading-benchstat-output)).

### Practical tips to reduce noise

- **Plug in your laptop.** Battery mode is the noisiest environment there is.
- **Close heavy apps**: browsers, Docker, video calls, IDE indexing.
- **Don't benchmark right after a big compile.** The CPU may be hot and
  throttling.
- **Always use `-count`.** One run is never enough.
- **Never compare runs from different machines.** Laptop vs. CI, or your
  machine vs. a colleague's, measures the machines, not the code.

---

## 4. Micro vs. macro (Amdahl's law)

A benchmark measures **one function by itself**. A program is **many functions
together**. Speeding up a part only helps as much as **that part's share of the
total time**. This idea is known as **Amdahl's law**.

Take an API request that takes 100 ms:

| Step | Time | Share |
|---|---|---|
| Database query | 70 ms | 70% |
| JSON encoding | 20 ms | 20% |
| Validating input | 9 ms | 9% |
| Formatting a log line | 1 ms | 1% |

### Case A: a big improvement to a tiny part

You optimize the log formatting. The microbenchmark looks fantastic: **3×
faster**, from 1000 ns/op to 333 ns/op.

In the real request, that step goes from 1 ms to 0.33 ms. You saved 0.67 ms
out of 100 ms. **The request is only 0.67% faster.**

### Case B: a small improvement to a big part

You make the database query **only 1.5× faster**, from 70 ms to about 47 ms.

The request goes from 100 ms to 77 ms. **The request is 23% faster.**

### The lesson

> A small improvement to a big part beats a big improvement to a tiny part.

Even if you made log formatting **infinitely fast** (0 ms), the gain is capped
at 1%, because that is all the time it ever used.

> **Analogy:** your commute is a 50-minute drive plus a 1-minute walk to the
> car. Walking twice as fast saves 30 seconds. Finding a faster road saves 15
> minutes.

The benchmark in Case A was not wrong: the function really did get 3× faster.
A benchmark simply **cannot tell you whether the function matters**. Only
profiling the whole program gives you the "Share" column.

---

## 5. Reading `benchstat` output

`benchstat` is the standard tool for comparing two groups of benchmark runs
statistically. The workflow:

```bash
go test -bench=Parse -count=10 > old.txt
# make the change
go test -bench=Parse -count=10 > new.txt
benchstat old.txt new.txt
```

### A significant improvement

```
         │  old.txt   │              new.txt               │
         │   sec/op   │   sec/op     vs base               │
Parse-8    1.15µ ± 4%   0.82µ ± 3%  -28.70% (p=0.000 n=10)
```

Field by field:

| Field | Meaning |
|---|---|
| `old.txt`, `new.txt` (header row 1) | The source files. The **first** file is the **base** everything is compared against. |
| `sec/op` (header row 2) | Seconds per operation. |
| `Parse-8` | The benchmark `BenchmarkParse` without the `Benchmark` prefix. `-8` means it ran with `GOMAXPROCS=8`. |
| `1.15µ` | The **median** of the 10 runs. µ means microseconds: 1.15 µs = 1150 ns. |
| `± 4%` | The 95% confidence interval: how much the runs vary, i.e. **the noise**. |
| `vs base` | The change relative to the base file (`old.txt`). |
| `-28.70%` | Computed as (0.82 − 1.15) / 1.15. **Negative = less time = faster.** |
| `p=0.000` | The probability of seeing a difference this large if both versions were actually equally fast. |
| `n=10` | Number of runs used per side. It can be lower than `-count` if outliers were removed. |

A few of these deserve more explanation.

**Why the median, not the mean?** One run that got hit by a GC cycle or a
browser tab waking up could be 3× slower than the rest. That single outlier
drags the **mean** up noticeably, but barely moves the **median** (the middle
value when the runs are sorted). The median describes the "typical" run.

**Reading `± 4%`.** A small number means the runs were consistent. A large
one, like `± 20%`, means your machine was noisy during the benchmark: close
things, plug in, and rerun before believing anything.

**Reading `p`.** Rule of thumb: **if p < 0.05, trust the difference.** Here
`p=0.000` means the chance that this is just noise is essentially zero.

Read the whole row as one sentence:

> "Parse took 1.15 µs ±4% before and 0.82 µs ±3% after, 28.7% faster, and with
> 10 runs each the chance this is noise is essentially zero."

### The "no difference" case

```
Parse-8    1.15µ ± 4%   1.13µ ± 5%  ~ (p=0.481 n=10)
```

The `~` means **no statistically significant difference**. The medians differ
by about 2%, but `p=0.481` is far above 0.05: differences this size show up
all the time from noise alone.

This is exactly the case `benchstat` protects you from. Without it, you would
have looked at 1.15 vs. 1.13 and believed in a fake 2% gain.

### With `-benchmem`

If you run the benchmarks with `-benchmem`, `benchstat` prints extra tables for
memory:

```
         │  old.txt   │              new.txt               │
         │    B/op    │    B/op     vs base                │
Parse-8    512.0 ± 0%   128.0 ± 0%  -75.00% (p=0.000 n=10)

         │  old.txt   │              new.txt               │
         │ allocs/op  │ allocs/op   vs base                │
Parse-8    8.000 ± 0%   2.000 ± 0%  -75.00% (p=0.000 n=10)
```

Notice the `± 0%`. Allocations are **deterministic**: the same code allocates
the same bytes the same number of times on every run. Unlike time, they are
not affected by CPU frequency, caches or other processes, which makes them a
very stable signal to optimize against.

---

## 6. Profiling: an X-ray of a running program

A profiler watches the **whole, real program** (a server under load, a CLI
processing real input) and **attributes resource usage to functions**: this
much CPU here, this much memory there.

### Sampling vs. instrumentation

There are two ways to find out where time goes:

| Approach | How | Cost |
|---|---|---|
| **Instrumentation** | Record a timestamp on entry and exit of every function call | Overhead on *every* call; millions of calls → large slowdown that distorts the very behavior you are measuring |
| **Sampling** | Periodically interrupt the program and note what it is doing right now | Fixed, small cost regardless of how many calls happen |

Go's profiler **samples**. At 100 samples per second, the overhead is a few
percent at most. That is why it is safe to expose `net/http/pprof` on a
production server and grab a 30-second profile from it.

### How a CPU profile becomes percentages

During a 30-second CPU profile:

```
~100 samples/s × 30 s ≈ 3,000 samples
```

Each sample is a **call stack**: the chain of functions that were running at
that instant, e.g. `main → handleRequest → json.Unmarshal`.

If `json.Unmarshal` appears in 40% of those 3,000 stacks, it was running about
40% of the time the program was on the CPU. So it **used about 40% of the CPU
time**.

This is **statistical**: a function that runs very briefly might be missed
entirely, and the percentages are estimates. But with thousands of samples, the
big consumers, which are the ones you care about, show up reliably.

### Heap profile

The heap profile also samples, but it samples **allocations** rather than time:
roughly **one sample per 512 KB allocated**. For each sample, it records the
stack that made the allocation.

From that, it can show two different things:

- **Who allocates the most** (total bytes allocated over time): the source of
  GC pressure.
- **Who holds live memory** (bytes still in use right now): the source of high
  memory usage or leaks.

### Profile types

| Profile | Question it answers |
|---|---|
| CPU | Where is CPU time spent? |
| Heap | Who allocates memory, and who holds it? |
| Goroutine | What is each goroutine doing right now? (finds leaks) |
| Block | Where do goroutines wait on channels or locks? |
| Mutex | Which locks are contended? |
| Execution trace | A timeline of scheduling, GC pauses and syscalls |

**Block** and **Mutex** connect directly to the earlier concurrency chapters.
A program can be **slow without using much CPU** at all: if goroutines spend
most of their time waiting on each other (a full channel, a contended
`sync.Mutex`), the CPU is idle while the user waits. A CPU profile of such a
program looks calm. The Block and Mutex profiles are what reveal it
([section 7](#7-under-the-hood-signals-and-sigprof) explains why the CPU
profile cannot).

### Flame graphs

A flame graph is the most common way to visualize a CPU or heap profile:

```
┌───────────────────────────────────────────────────────────┐
│                          main                             │
├─────────────────────────────────────────┬─────────────────┤
│              handleRequest              │    logRequest   │
├──────────────────────────┬──────────────┼─────────────────┘
│       json.Unmarshal     │  validate    │
└──────────────────────────┴──────────────┘
```

- **Each box** is a function.
- **Width** = its share of the samples (wider = more time or memory).
- **Boxes stacked on top** of a box are the functions it called.

How to read one: **look for wide boxes**. A wide box near the top that has no
children is a function burning time in its own code. A wide box whose width
comes from its children tells you which call path to follow.

---

## 7. Under the hood: signals and SIGPROF

How does the runtime "periodically interrupt the program" 100 times a second?
With **signals**.

### What a signal is

A signal is the kernel's way of **interrupting a process to notify it of
something**. You already use several:

| Signal | When it's sent |
|---|---|
| `SIGINT` | You press Ctrl+C |
| `SIGTERM` | `kill <pid>`, `docker stop` (polite "please shut down") |
| `SIGKILL` | `kill -9` (cannot be caught or ignored) |
| `SIGSEGV` | The process accessed invalid memory |
| `SIGPROF` | A profiling timer expired |

### What happens when a signal is delivered

1. The kernel **pauses a thread** of the process, right in the middle of
   whatever function it was executing.
2. It runs the **handler** that the process registered for that signal.
3. When the handler returns, the thread **resumes exactly where it stopped**,
   with no idea anything happened.

This is what makes signals ideal for sampling. The interruption is invisible to
the code being sampled, and at the moment the handler runs, the thread's
current call stack is precisely "what the program was doing right now".

### Who receives SIGPROF?

**The program being profiled, itself.** Nobody else is sending it. When you
call `pprof.StartCPUProfile` (or run `go test -cpuprofile`), the Go runtime
asks the kernel: *"send me a SIGPROF every 10 ms of CPU time I consume."*

### The three Linux interval timers

The kernel offers three kinds of interval timer, which differ in **what kind of
time they count**:

| Timer | Counts | Signal |
|---|---|---|
| `ITIMER_REAL` | Wall-clock time | `SIGALRM` |
| `ITIMER_VIRTUAL` | CPU time in user code only | `SIGVTALRM` |
| `ITIMER_PROF` | CPU time in user code + kernel on the process's behalf | `SIGPROF` |

Profiling uses the `SIGPROF` kind. The key consequence:

> A CPU profile counts **CPU time, not wall-clock time**.

A goroutine that is sleeping, or blocked on a channel, a lock, a network call
or a database query, is not using CPU, so its timer never advances and it
**never triggers a sample**. It is **invisible in a CPU profile**.

If your request takes 100 ms and 70 ms of that is waiting for the database, the
CPU profile only sees the other 30 ms. That is exactly why the **Block** and
**Mutex** profiles exist: they measure waiting, which the CPU profile
structurally cannot.

### Step by step: a CPU profile in Go

1. **Setup.** The runtime asks the kernel for a SIGPROF every 10 ms of CPU
   time (100 Hz by default; configurable with `runtime.SetCPUProfileRate`).
2. **Handler.** The runtime registers its signal handler, `runtime.sigprof`.
3. **Tick.** A thread uses 10 ms of CPU → the kernel sends SIGPROF to it.
4. **Sample.** The handler runs on the interrupted thread. It finds the
   goroutine that was running, walks its call stack
   (e.g. `main → handleRequest → json.Marshal`) and writes that stack into an
   in-memory buffer. It does this **without taking locks and without
   allocating**, because it has interrupted arbitrary code that might itself
   be holding a lock or in the middle of allocating.
5. **Resume.** The handler returns and the goroutine continues as if nothing
   happened.
6. **Drain.** A background goroutine periodically copies the buffer's contents
   into the profile file.
7. **Stop.** `pprof.StopCPUProfile()` turns the timers off and finalizes the
   file.

### The multi-core detail

Older versions of Go used a single **process-wide** timer (`setitimer`). That
had two problems on busy multi-core programs:

- **Wrong attribution.** The kernel could deliver SIGPROF to *any* thread of
  the process, not necessarily the one that consumed the CPU time.
- **Lost samples.** If several signals of the same type become pending at the
  same moment, the kernel merges them into one. With 8 cores all busy, many
  timer expirations collapsed into a single delivered signal, and samples were
  silently dropped. The profile under-reported CPU usage.

**Since Go 1.18 on Linux**, the runtime uses **per-thread timers**: it calls
`timer_create` on each thread's own CPU clock. Each thread gets its own SIGPROF
when *it* has used 10 ms of CPU, so samples land on the right thread and are
not lost. Other operating systems may still use the process-wide timer.

---

## 8. The optimization workflow

Everything above fits into one loop:

```
1. Measure     → is it actually slow? (benchmark or real metrics)
2. Profile     → where is the time/memory going?
3. Hypothesize → e.g. "this function allocates a new slice every loop"
4. Fix         → change one thing
5. Re-measure  → benchmark before vs. after with -count, compare with benchstat
```

Two details matter:

- **Change one thing at a time.** If you change three things and the benchmark
  improves, you don't know which one helped, or whether one of them made
  things worse and was hidden by the others.
- **Re-measure properly.** Use `-count` and `benchstat`, not a single run.

The core principle:

> **Don't guess, measure.**

Developers, including experienced ones, are often wrong about where the
bottleneck is. The function that "looks slow" is frequently fine, and the real
cost hides somewhere unexpected: an allocation in a hot loop, a lock everyone
waits on, a log line that formats a huge struct.

### Coming up in this chapter

- Writing benchmarks with `testing.B`, which lives right next to `testing.T` in
  your `_test.go` files.
- Reporting allocations with `-benchmem`.
- Comparing runs with `benchstat`.
- Profiling with `pprof`:
  - from tests with `go test -cpuprofile` / `-memprofile`,
  - from any program with `runtime/pprof`,
  - from a live server with `net/http/pprof`,
  - analyzing the results with `go tool pprof`, including flame graphs.

---

## 9. TL;DR

- **Benchmarking** gives a number ("how fast?"); **profiling** gives a map
  ("where does time go?"). Benchmark to detect, profile to locate, benchmark to
  confirm.
- Benchmarks run code `b.N` times and divide, reporting `ns/op`, `B/op` and
  `allocs/op`. Allocations matter because every one is future GC work.
- A benchmark number only means something **compared** to another version on
  the same machine. Watch for dead code elimination (suspiciously tiny
  results).
- **Noise** (CPU frequency, other processes, caches, GC) makes single runs
  untrustworthy. Use `-count=10` and `benchstat`, and trust results with
  **p < 0.05**; `~` means no real difference.
- **Amdahl's law:** speeding up a part helps only as much as its share of the
  total. Only a profile of the whole program shows that share.
- Go's profiler **samples** (100 Hz CPU, ~one heap sample per 512 KB
  allocated), so it is cheap enough for production.
- CPU sampling works via **SIGPROF**: the runtime asks the kernel for a signal
  every 10 ms of **CPU time**, so blocked or sleeping goroutines are invisible.
  Use Block/Mutex profiles for waiting. Since Go 1.18 on Linux, per-thread
  timers keep multi-core samples accurate.
- Workflow: **measure → profile → hypothesize → fix one thing → re-measure.**
  Don't guess, measure.
