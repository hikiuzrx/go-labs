# How Go Maps Work Internally

Go maps are hash tables under the hood — but with a specific design called **bucket hashing** that differs from a naive open-addressing or chained approach. This document walks through the full internal mechanics.

---

## Table of Contents

1. [High-Level Overview](#1-high-level-overview)
2. [The hmap Structure](#2-the-hmap-structure)
3. [Buckets and bmap](#3-buckets-and-bmap)
4. [Hashing and Key Routing](#4-hashing-and-key-routing)
5. [Lookup Walkthrough](#5-lookup-walkthrough)
6. [Insertion Walkthrough](#6-insertion-walkthrough)
7. [Overflow Buckets](#7-overflow-buckets)
8. [Load Factor and Growing](#8-load-factor-and-growing)
9. [Incremental Evacuation](#9-incremental-evacuation)
10. [Iteration and Map Non-Determinism](#10-iteration-and-map-non-determinism)
11. [Key Takeaways](#11-key-takeaways)

---

## 1. High-Level Overview

When you write:

```go
m := make(map[string]int)
```

Go allocates an **`hmap`** struct on the heap. This struct points to an array of **buckets**, where each bucket holds up to **8 key-value pairs**.

```
  make(map[string]int)
         │
         ▼
   ┌─────────────────────┐
   │       hmap          │
   │  count    = 0       │
   │  B        = 0       │  ← log₂(number of buckets)
   │  buckets  ──────────┼──► [ bucket 0 | bucket 1 | ... | bucket 2^B-1 ]
   │  oldbuckets = nil   │
   └─────────────────────┘
```

---

## 2. The hmap Structure

Defined in `runtime/map.go`, the key fields are:

```go
type hmap struct {
    count     int            // number of live key-value pairs
    flags     uint8          // state flags (e.g. iterator running, writing)
    B         uint8          // log₂ of the number of buckets
    noverflow  uint16        // approximate number of overflow buckets
    hash0     uint32         // hash seed (randomized per map, per process)

    buckets    unsafe.Pointer // array of 2^B buckets
    oldbuckets unsafe.Pointer // old bucket array during growing (nil otherwise)
    nevacuate  uintptr        // progress counter for bucket evacuation

    extra *mapextra           // optional overflow bucket pool
}
```

### Why `B` instead of a direct count?

The number of buckets is always a power of two: `2^B`. This lets Go extract the bucket index from a hash using a **bitmask** (`hash & (1<<B - 1)`) — a single AND instruction instead of a division. Fast.

```
  B = 3  →  2^3 = 8 buckets
  mask   =  0b00000111

  hash   =  0b10110101
  index  =  0b00000101  = bucket 5
```

---

## 3. Buckets and bmap

Each bucket is a **`bmap`** (bucket map):

```go
type bmap struct {
    tophash [8]uint8
    // followed in memory by:
    //   keys   [8]KeyType
    //   values [8]ValueType
    //   overflow *bmap
}
```

The compiler generates a concrete type for each `map[K]V` instantiation.

### Memory layout of one bucket

```
  ┌──────────────────────────────────────────────────────┐
  │                       bmap                          │
  ├──────────────────────────────────────────────────────┤
  │  tophash[0..7]  (8 bytes)                           │
  │  ┌────┬────┬────┬────┬────┬────┬────┬────┐          │
  │  │ t0 │ t1 │ t2 │ t3 │ t4 │ t5 │ t6 │ t7 │          │
  │  └────┴────┴────┴────┴────┴────┴────┴────┘          │
  ├──────────────────────────────────────────────────────┤
  │  keys[0..7]     (8 × sizeof(K))                     │
  │  ┌────┬────┬────┬────┬────┬────┬────┬────┐          │
  │  │ k0 │ k1 │ k2 │ k3 │ k4 │ k5 │ k6 │ k7 │          │
  │  └────┴────┴────┴────┴────┴────┴────┴────┘          │
  ├──────────────────────────────────────────────────────┤
  │  values[0..7]   (8 × sizeof(V))                     │
  │  ┌────┬────┬────┬────┬────┬────┬────┬────┐          │
  │  │ v0 │ v1 │ v2 │ v3 │ v4 │ v5 │ v6 │ v7 │          │
  │  └────┴────┴────┴────┴────┴────┴────┴────┘          │
  ├──────────────────────────────────────────────────────┤
  │  overflow *bmap  (pointer to next bucket in chain)  │
  └──────────────────────────────────────────────────────┘
```

> **Why keys-then-values instead of key-value pairs?**  
> Grouping all keys together and all values together avoids padding waste. A `map[int64]bool` pair would need 7 bytes of padding per slot in an interleaved layout, but in the grouped layout the booleans pack tightly.

### The `tophash` array

Each slot in `tophash` stores the **top 8 bits** of the full hash for the key in that slot. Special sentinel values mark empty or evacuated slots:

| tophash value | Meaning |
|---|---|
| 0 | Empty slot |
| 1 | Empty, was occupied (tombstone during evacuation) |
| 2–4 | Reserved evacuation states |
| 5+ | Valid: top 8 bits of the key's hash |

This lets a lookup **skip a full key comparison** when `tophash[i]` doesn't match — a very cheap 1-byte check before any pointer dereference.

---

## 4. Hashing and Key Routing

When you access `m[key]`, Go performs:

```
full_hash = hash(hash0, key)   // hash0 is the per-map random seed
```

The full hash is split into two parts:

```
  full_hash (64-bit on amd64)
  ┌──────────────────────────────────────────────────────────────┐
  │ 63                           B bits              0           │
  │  ┌──────────────────────────┬──────────────────────────────┐ │
  │  │   top 8 bits (tophash)   │  low B bits (bucket index)   │ │
  │  └──────────────────────────┴──────────────────────────────┘ │
  └──────────────────────────────────────────────────────────────┘
```

- **Low B bits** → which bucket to go to
- **Top 8 bits** → `tophash` fingerprint used inside the bucket

```
  Example: B=3, hash = 0xA7C3_8D42_F1B9_6E05

  Low 3 bits  → 0b101 = bucket 5
  Top 8 bits  → 0xA7   (stored in tophash to speed up slot matching)
```

---

## 5. Lookup Walkthrough

```go
v := m["hello"]
```

```
  ┌─────────────────────────────────────────────────────────────────┐
  │  LOOKUP: key = "hello"                                         │
  └─────────────────────────────────────────────────────────────────┘

  1. Compute hash
     full_hash = hash(hash0, "hello") = 0xD4A2...7B

  2. Extract bucket index
     bucket_idx = full_hash & (1<<B - 1)
     e.g. B=3 → bucket_idx = 3

  3. Navigate to hmap.buckets[3]
     ┌──────┬──────┬──────┬──────┬──────┬──────┬──────┬──────┐
     │  b0  │  b1  │  b2  │ [b3] │  b4  │  b5  │  b6  │  b7  │
     └──────┴──────┴──────┴──────┴──────┴──────┴──────┴──────┘
                                    ▲
                             we land here

  4. Extract tophash from full_hash → th = 0xD4

  5. Scan tophash[0..7] in bucket 3:
     ┌─────┬─────┬─────┬─────┬─────┬─────┬─────┬─────┐
     │0x91 │0xD4 │0x00 │0x3F │0x00 │0x00 │0x00 │0x00 │
     └─────┴─────┴─────┴─────┴─────┴─────┴─────┴─────┘
                ▲
           slot 1 matches th!

  6. Compare keys[1] == "hello"  ✓

  7. Return values[1]  ✓

  If no slot matches or key comparison fails → follow overflow pointer
  If overflow == nil → key not found → return zero value
```

### Lookup decision tree

```
  hash(key)
      │
      ▼
  bucket index (low B bits)
      │
      ▼
  ┌──────────────────────┐
  │  Scan tophash[0..7]  │◄──────────────────────┐
  └──────────────────────┘                       │
      │                                          │
      ├── tophash[i] != th ──► next slot         │
      │                                          │
      └── tophash[i] == th                       │
              │                                  │
              ▼                                  │
         keys[i] == key?                         │
              │                                  │
              ├── NO ──► next slot               │
              │                                  │
              └── YES ──► return values[i]  ✓    │
                                                 │
  All 8 slots checked? → follow overflow ────────┘

  overflow == nil? → return zero value, false
```

---

## 6. Insertion Walkthrough

```go
m["world"] = 42
```

```
  1. Compute hash, find bucket (same as lookup)

  2. Scan tophash looking for:
     a) An existing slot where keys[i] == "world"  → UPDATE values[i]
     b) A slot where tophash[i] == 0 (empty)       → INSERT here

  3. If bucket is full (all 8 slots occupied):
     → Allocate or reuse an overflow bucket
     → Chain it via the overflow pointer
     → Insert into the overflow bucket

  4. Increment hmap.count

  5. Check load factor → trigger grow if needed
```

---

## 7. Overflow Buckets

When a bucket's 8 slots are all full, Go **chains** an overflow bucket rather than probing to another bucket. This keeps all entries for a given bucket index together.

```
  Bucket 5 (full):
  ┌────────────────────────────────────────────────┐
  │ tophash: [t0][t1][t2][t3][t4][t5][t6][t7]    │
  │ keys:    [k0][k1][k2][k3][k4][k5][k6][k7]    │
  │ values:  [v0][v1][v2][v3][v4][v5][v6][v7]    │
  │ overflow ──────────────────────────────────────┼──►
  └────────────────────────────────────────────────┘
                                                    Overflow bucket:
                                                   ┌──────────────────┐
                                                   │ tophash: [t8]... │
                                                   │ keys:    [k8]... │
                                                   │ values:  [v8]... │
                                                   │ overflow ────────┼──► nil
                                                   └──────────────────┘
```

Long overflow chains degrade lookup to O(n). This is why Go triggers a map grow when the load factor gets too high.

---

## 8. Load Factor and Growing

Go uses a **load factor threshold of 6.5** (average entries per bucket). When `count > 6.5 * 2^B`, the map grows.

```
  Load factor = count / 2^B

  count = 60, B = 3 (8 buckets)
  load  = 60 / 8 = 7.5  >  6.5  → GROW
```

There are **two growth strategies**:

| Condition | Strategy | New size |
|---|---|---|
| Load factor too high | **Double** the bucket count | `B += 1` → `2^(B+1)` buckets |
| Too many overflow buckets (keys deleted, same-hash clustering) | **Same-size rehash** | `B` unchanged, new array |

Same-size rehash reclaims memory fragmentation without changing the bucket count.

```
  BEFORE GROW (B=2, 4 buckets):

  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐
  │Bucket 0 │  │Bucket 1 │  │Bucket 2 │  │Bucket 3 │
  │[k][k][k]│  │[k][k][k]│  │[k][k]   │  │[k][k][k]│
  │overflow─┼─►│...      │  │         │  │overflow─┼─►...
  └─────────┘  └─────────┘  └─────────┘  └─────────┘

  AFTER GROW (B=3, 8 buckets):

  ┌────┐┌────┐┌────┐┌────┐┌────┐┌────┐┌────┐┌────┐
  │ b0 ││ b1 ││ b2 ││ b3 ││ b4 ││ b5 ││ b6 ││ b7 │
  └────┘└────┘└────┘└────┘└────┘└────┘└────┘└────┘
    ▲              ▲
   keys from old bucket 0 split:
   low bit of hash = 0 → new bucket 0
   low bit of hash = 1 → new bucket 4
```

When B increases by 1, each old bucket's keys split between exactly **two** new buckets. A key that lived in old bucket `i` goes to new bucket `i` or `i + 2^(B-1)` depending on one additional hash bit.

---

## 9. Incremental Evacuation

Go does **not** rehash all entries at once — that would cause a latency spike. Instead, it evacuates **two old buckets per map write** until all old buckets are moved.

```
  hmap.oldbuckets ──► [ old 0 | old 1 | old 2 | old 3 ]
                                  ▲
                          nevacuate = 1 (next to evacuate)

  On each map write:
    evacuate(oldbuckets[nevacuate])      // bucket 1
    evacuate(oldbuckets[nevacuate + 1])  // bucket 2 (if exists)
    nevacuate += 2
```

During evacuation, **lookups check both** `buckets` and `oldbuckets`:

```
  LOOKUP during grow:
      │
      ▼
  Is bucket_idx already evacuated?
      │
      ├── YES → search new hmap.buckets[bucket_idx]
      │
      └── NO  → search old hmap.oldbuckets[old_bucket_idx]
```

Once `nevacuate == len(oldbuckets)`, the old array is freed.

---

## 10. Iteration and Map Non-Determinism

Go **randomizes** the start bucket and start slot on every `range` over a map. This is intentional — it prevents programs from accidentally depending on insertion order.

```go
for k, v := range m {
    // start bucket is random each time
}
```

During a grow, the iterator must handle keys that haven't been evacuated yet. The runtime checks both old and new buckets and skips duplicates. This makes iteration during concurrent modification undefined and is why Go panics on **concurrent map writes**.

```
  Concurrent write detection:
  hmap.flags has a "writing" bit.
  On every write:  set writing bit → do work → clear bit
  On every read:   if writing bit set → panic("concurrent map read and map write")
```

Use `sync.Map` or protect with a `sync.RWMutex` for concurrent access.

---

## 11. Key Takeaways

| Property | Detail |
|---|---|
| Underlying structure | Hash table with bucket array |
| Bucket capacity | 8 key-value pairs per bucket |
| Hash splitting | Low B bits = bucket index; top 8 bits = tophash fingerprint |
| Lookup speed | O(1) average — tophash avoids most key comparisons |
| Overflow | Chained overflow buckets (not open addressing) |
| Load factor limit | 6.5 entries per bucket |
| Growth | Doubles bucket count OR same-size rehash |
| Rehash strategy | Incremental — 2 buckets per write |
| Iteration order | Randomized intentionally |
| Concurrency | Not safe — use `sync.Map` or `sync.RWMutex` |
| Key requirement | Must be **comparable** (`==` must be defined) |

### Memory layout summary

```
  hmap
  ├── hash0          (random seed, set at make-time)
  ├── B              (log₂ bucket count)
  ├── count          (live entries)
  ├── buckets ───────► [bmap][bmap][bmap]...[bmap]   (2^B buckets)
  │                      │
  │                      ├── tophash[8]
  │                      ├── keys[8]
  │                      ├── values[8]
  │                      └── overflow ──► [bmap] ──► nil
  └── oldbuckets ────► old array (non-nil only during grow)
```

---

> **Source references:**  
> `src/runtime/map.go` in the Go standard library  
> `src/runtime/map_fast*.go` — optimized fast paths for common key types (int, string, pointer)
