# Goroutines & GMP — Diagrams

Companion to [`theory.md`](./theory.md). Same concepts, rendered as Mermaid
diagrams instead of ASCII art. GitHub, GitLab, and most modern Markdown
viewers render these natively.

---

## 1. GMP overview

`GOMAXPROCS` Ps exist, each holding a local run queue; each P pairs with one
M to actually execute goroutines on a CPU. A shared global queue backs
every P.

```mermaid
flowchart TB
    subgraph P0["P0 — local queue"]
        G1((G1)) --- G2((G2)) --- G3((G3))
    end
    subgraph P1["P1 — local queue"]
        G4((G4)) --- G5((G5))
    end

    M0["M0 — OS thread"]
    M1["M1 — OS thread"]
    CPU0[["CPU core"]]
    CPU1[["CPU core"]]

    P0 <--> M0 --> CPU0
    P1 <--> M1 --> CPU1

    GQ[("Global queue\nG6, G7, G8 ...")]
    GQ -. overflow / fallback .-> P0
    GQ -. overflow / fallback .-> P1
```

---

## 2. Scheduling priority: local → steal → global

When a P needs work, it checks three places in strict order — only falling
back to the expensive, lock-protected global queue as a last resort.

```mermaid
flowchart LR
    A["P is idle,\nneeds a goroutine"] --> B{"Own local\nqueue has work?"}
    B -- yes --> R1["Run it\n(no lock needed)"]
    B -- no --> C{"Can steal from\nanother P's tail?"}
    C -- yes, CAS succeeds --> R2["Run stolen goroutine\n(atomic, no lock)"]
    C -- no candidates / CAS fails --> D{"Global queue\nhas work?"}
    D -- yes --> R3["Lock, pull batch,\nrun one"]
    D -- no --> E["Park the M\n(no work anywhere)"]
```

---

## 3. Work stealing between two Ps

```mermaid
sequenceDiagram
    participant P0 as P0 (local: empty)
    participant P1 as P1 (local: G4, G5)
    participant GQ as Global queue

    Note over P0: P0's local queue is empty
    P0->>P1: attempt steal from tail (CAS)
    alt CAS succeeds
        P1-->>P0: hands over G5
        Note over P0: runs G5
    else CAS fails (raced with another stealer)
        P0->>GQ: lock + pull from global
        GQ-->>P0: G7
        Note over P0: runs G7
    end
```

---

## 4. Blocking syscall: P detaches from a blocked M

A goroutine making a blocking syscall must not stall the whole P. The
runtime hands the P off to a different M so other goroutines keep running.

```mermaid
sequenceDiagram
    participant P0 as P0
    participant M0 as M0 (running G1)
    participant Pool as Idle M pool
    participant M2 as M2 (new/reused)

    Note over M0: G1 makes a blocking syscall
    P0-->>M0: detaches (P0 no longer paired with M0)
    Note over M0: M0 blocks in the kernel with G1
    P0->>Pool: request a thread to keep running
    Pool-->>M2: wake idle thread (or spawn new one)
    P0->>M2: pairs with M2
    Note over P0,M2: P0 keeps scheduling G2, G3, ... on M2

    Note over M0: syscall returns
    M0->>P0: try to reacquire a P for G1
    alt a P is free
        P0-->>M0: G1 resumes immediately
    else no P free
        M0->>Pool: G1 queued, M0 parks in idle pool
    end
```

---

## 5. Goroutine lifecycle

```mermaid
stateDiagram-v2
    [*] --> Runnable: go f()
    Runnable --> Running: picked up by an M (via a P)
    Running --> Runnable: preempted / yields<br/>(e.g. long-running loop)
    Running --> Waiting: blocks on channel, mutex,<br/>syscall, network, timer
    Waiting --> Runnable: unblocked<br/>(data arrives, lock freed, timer fires)
    Running --> [*]: function returns
    Running --> Dead: unrecovered panic
    Dead --> [*]
```

---

## 6. `main` exits → everything stops

The `main` goroutine finishing ends the process immediately — other
goroutines are not waited for, drained, or given a chance to clean up.

```mermaid
sequenceDiagram
    participant Main as main goroutine
    participant G as lazyCounter("hello")
    participant RT as Go runtime / OS process

    Main->>G: go lazyCounter("hello")
    activate G
    Main->>Main: lazyCounter("world") runs synchronously
    Note over G: still sleeping / looping
    Main->>RT: main() returns
    RT-->>G: process exits — G is killed mid-flight
    deactivate G
    Note over G: "did I make it?" is never printed
```

This is why real concurrent code needs an explicit handshake back to
`main` — a `sync.WaitGroup`, a channel receive, or `context` cancellation —
never an assumption that a spawned goroutine will simply finish in time.

