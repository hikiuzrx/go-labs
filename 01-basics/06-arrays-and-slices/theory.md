# Arrays and Slices

Arrays and slices look similar at first glance — both are indexed sequences
written `T[]` / `[N]T` — but they behave very differently: arrays are fixed-size
value types, slices are dynamically-sized views into an underlying array. This
file is the theory companion to [`main.go`](./main.go), which has a runnable
example for every section below.

Run the examples:

```bash
go run main.go
```

---

## 1. Arrays: fixed size, part of the type

```go
var a [3]int              // zero-valued: [0 0 0]
b := [3]int{10, 20, 30}   // literal
c := [...]int{1, 2, 3, 4} // compiler counts the elements
```

An array's length is part of its **type** — `[3]int` and `[4]int` are
different types, full stop, not just different values of the same type. You
can't assign a `[4]int` where a `[3]int` is expected, and you can't resize an
array after declaring it. `[...]int{...}` lets the compiler count the
elements from the literal instead of you writing the number yourself, but the
length is still fixed once compiled.

**Arrays are value types.** Assigning one copies every element:

```go
d := b
d[0] = 999
// b is unchanged — d has its own independent backing storage
```

This mirrors struct value semantics (`01-basics/08-structs`) — in fact a
`[3]int` is just as "flat" in memory as a struct with three `int` fields.
Because a copy duplicates the entire backing array, arrays are rarely used
directly in everyday Go code for anything beyond fixed-size data (a 2D
transformation matrix, a hash digest); slices are the default choice for
"a list of things" precisely because they avoid that copy cost.

Multi-dimensional arrays are just arrays of arrays: `[2][3]int` is an array
of 2 elements, each of which is a `[3]int`.

## 2. Slices: a view, not a container

A slice is a small struct-like descriptor — **(pointer, length, capacity)** —
pointing at a backing array that lives somewhere else. It doesn't hold data
itself; it describes a *window* onto data.

```go
var s []int                    // nil slice — no backing array yet
s2 := []int{10, 20, 30, 40, 50} // literal — backing array created automatically
s3 := make([]int, 3, 6)         // explicit: length 3, capacity 6
```

- **`len(s)`** — how many elements the slice currently exposes.
- **`cap(s)`** — how many elements the backing array can hold *starting from
  this slice's first element*, before a reallocation would be needed.
- A **nil slice** (`var s []int`) has no backing array at all — `len` and
  `cap` are both `0`, and `s == nil` is `true`. Crucially, a nil slice is
  still safe to read and range over (zero iterations) and safe to `append`
  to; it's only maps where reading-a-nil-value and writing-to-a-nil-value
  have different rules (`07-maps`).

## 3. Slicing: `s[low:high]` and the three-index form

```go
slice := s2[1:4]   // elements at indices 1,2,3 — includes low, excludes high
```

`s[low:high]` selects a **half-open range**: `low` is included, `high` is
not, so the result has `high - low` elements. Omitting `low` defaults to `0`;
omitting `high` defaults to `len(s)`; `s[:]` takes the whole thing.

The critical, often-surprising part: **a sub-slice shares the same backing
array as its parent.** `slice[0] = 999` mutates `s2` too, because `slice` and
`s2` are two different descriptors pointing at overlapping memory — there was
no copy. This is a deliberate design (slicing is O(1), never O(n)), but it
means passing a slice around and mutating it can have action-at-a-distance
effects unless you're deliberate about when you actually want a copy (see
`copy`, below).

The **three-index form**, `s[low:high:max]`, additionally caps the resulting
slice's *capacity* at `max - low`, instead of letting it inherit capacity all
the way to the end of the backing array. This is the tool for preventing a
sub-slice from being able to `append` into memory the original slice still
considers "its own" — capping capacity forces the next `append` past `high`
to allocate a fresh backing array rather than silently overwriting data the
parent slice can still see.

## 4. `append` and capacity growth

```go
nums = append(nums, 1)
nums = append(nums, 2, 3, 4)
nums = append(nums, extra...) // spread another slice's elements with ...
```

`append` **always returns a slice** — usually the same underlying array with
`len` bumped, but if there isn't enough spare capacity, Go allocates a new,
larger backing array, copies the old elements over, and returns a slice
pointing at the new array instead. This is why the return value must always
be captured (`nums = append(nums, ...)`, never just `append(nums, ...)` on
its own) — if growth happened, the old `nums` variable would otherwise be
left pointing at stale, smaller memory.

Growth is **amortized O(1)**: Go doesn't grow by one element at a time; it
roughly doubles capacity (for smaller slices; the growth factor tapers for
larger ones) so that the expensive "copy everything to a new array" step
happens exponentially less often as the slice gets bigger. Watching `len`/`cap`
across repeated appends (as the capacity-growth section of `main.go` does)
makes the doubling pattern directly visible.

## 5. `copy`

```go
n := copy(dst, src) // copies min(len(dst), len(src)) elements; returns count copied
```

`copy` is how you deliberately break the aliasing that slicing creates: it
copies element values from `src` into `dst`'s *existing* backing array (it
never allocates), stopping at whichever of the two is shorter. After a
`copy`, `dst` and `src` have fully independent backing arrays — mutating one
never affects the other, unlike a plain sub-slice.

## 6. Deleting and inserting

Go has no built-in `delete`/`insert` for slices (`delete` the built-in
function is for maps only — `07-maps`). Both are expressed via `append`:

```go
// delete index i, order-preserving
s = append(s[:i], s[i+1:]...)

// insert v at index i
s = append(s[:i], append([]T{v}, s[i:]...)...)
```

Deletion works by re-slicing everything *after* the deleted index and
appending it onto everything *before* it — `append` overwrites the deleted
element's slot in place because the destination (`s[:i]`) and the source
(`s[i+1:]`) share the same backing array, so no separate allocation is
needed. Insertion is the mirror image: build the new element(s) plus the
tail as one slice, then append that after the head.

## 7. Strings, `[]byte`, and runes

A `string` is immutable — you cannot assign to `str[0]`. To mutate text,
convert to `[]byte` (a real, independent copy of the string's bytes), mutate
that, then convert back:

```go
bs := []byte("hello")
bs[0] = 'H'
string(bs) // "Hello"
```

Ranging over a `string` with `for i, r := range s` does **not** yield one
byte per iteration — it decodes UTF-8 and yields one **rune** (a Unicode code
point, `int32` — see `02-variables-and-types`) per iteration, with `i` being
the *byte offset* the rune started at, not a sequential index. For an
all-ASCII string those two things happen to coincide; for something like
`"café"`, the `é` is a multi-byte UTF-8 sequence, so the byte offsets skip
by more than 1 across that character.

---

## Quick reference

| Operation | Array | Slice |
| --- | --- | --- |
| Length | fixed, part of the type | dynamic, tracked at runtime (`len`) |
| Assignment | copies all elements | copies the (pointer, len, cap) descriptor only |
| Backing storage | is the storage | points at separate storage, possibly shared |
| Zero value | all elements zero-valued | `nil` — safe to read/range/append |
| Grow | impossible | `append` (may reallocate) |

| Slice expression | Result |
| --- | --- |
| `s[low:high]` | elements `[low, high)`, shares backing array |
| `s[low:high:max]` | same, capacity additionally capped at `max-low` |
| `s[:]` | the whole slice, same backing array |
| `copy(dst, src)` | value copy — independent backing arrays afterward |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Append through a sub-slice

After `slice := s2[1:4]`, add:

```go
slice = append(slice, 777)
fmt.Println(s2)
```

<details>
<summary>What happens</summary>

`s2`'s **last element becomes `777`**. `slice` has `len 3, cap 4`, so `append`
had room and wrote into the shared backing array instead of allocating.
Do the same with `safe := s2[1:3:3]` and `s2` is untouched: capacity is
exhausted, so `append` has to copy. This is what the full slice expression is
for.

</details>

### 2. Watch "delete" corrupt the original

Before the delete, save `orig := sl`. Print both afterwards.

<details>
<summary>What happens</summary>

`orig` is **`[1 2 4 5 5]`**. `append(sl[:i], sl[i+1:]...)` shifts elements left
*in place*, in the same array `orig` still points at, leaving a stale copy of
the last element behind. In Go 1.21+, `slices.Delete` does the same shift and
zeroes the tail.

</details>

### 3. Mutate a string

Try `str[0] = 'H'`, and print `len("café")`.

<details>
<summary>What happens</summary>

`cannot assign to str[0] (neither addressable nor a map index expression)`.
Strings are immutable, which is why the lesson converts to `[]byte`
first. And `len("café")` is **5**, not 4, because `len` counts **bytes** and `é` is
two bytes in UTF-8.

</details>
