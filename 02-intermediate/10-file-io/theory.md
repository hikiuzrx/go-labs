# File I/O in Go: everything is bytes

Every piece of data your program ever touches — a string, an image, a
network response, a file on disk — is, underneath, just a sequence of
**bytes**. Go's I/O model is built entirely around that fact. This is the
theory companion to [`main.go`](./main.go), which has a runnable example for
every section.

```bash
go run main.go
```

---

## 1. Everything is a bunch of bytes

`len()` on a string doesn't count "characters" — it counts bytes:

```go
str := "ana"
fmt.Println(len(str)) // 3

str = "世界"
fmt.Println(len(str)) // 6, not 2 -- each rune is 3 bytes in UTF-8
```

This only feels surprising if you think of a string as "a row of
characters." In Go (and in computing generally), a string is a read-only
slice of bytes. `"世界"` is 2 *runes* but 6 *bytes*, because Go source files
are UTF-8, and each of those two characters happens to encode to 3 bytes.

The same is true of a JPEG, a JSON payload, or a TCP packet: none of them are
"images" or "documents" to the machine — they're all just `[]byte`. Once you
internalize that, "reading" and "writing" become the same two operations no
matter what the bytes represent.

---

## 2. Readers and Writers: the two fundamental operations

Moving data around always decomposes into the same two steps: **read** bytes
from somewhere, optionally transform them, **write** bytes somewhere else.
Go models both as interfaces:

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}
```

- A **Reader** is something you can read bytes **from**.
- A **Writer** is something you can write bytes **to**.

This trips people up at first because "a Writer" sounds like it should *do*
the writing for you, the way a person who writes is "a writer." In Go, it's
the opposite: a Writer is the *destination* — you call `Write` on it, and it
accepts your bytes.

The important design idea is that Go defines these as **behavior**, not as
concrete types. There's no `File` interface with `Read`/`Write` methods —
instead, `*os.File`, `*bytes.Buffer`, `net.Conn`, `http.ResponseWriter`, and
`os.Stdout` all separately implement `Reader` and/or `Writer`. Code that
only needs to move bytes around never has to know or care which one it got:

```go
func SaveAll(w io.Writer, data []byte) error {
    _, err := w.Write(data)
    return err
}
```

`SaveAll` works identically whether `w` is a file on disk, an HTTP response
body, an in-memory buffer, or a gzip compressor. That's the entire point of
the abstraction: **as long as something implements `Reader`, you can read
from it; as long as it implements `Writer`, you can write to it** — you
never need to know what it actually is.

---

## 3. The minimal I/O toolkit

| Tool | Purpose |
| --- | --- |
| `bytes.Buffer` | An in-memory `[]byte` that implements both `Reader` and `Writer` |
| `bytes.NewReader([]byte)` | Wrap a `[]byte` you only need to *read* from |
| `io.Copy(dst, src)` | Stream everything from a `Reader` to a `Writer` |
| `fmt.Fprintf`/`Fprintln` | Print formatted text straight to any `Writer` |
| `io.ReadAll(r)` | Read every remaining byte from a `Reader` into memory |

A plain `[]byte` does **not** implement `Reader`/`Writer` on its own — that's
exactly what `bytes.Buffer` and `bytes.Reader` are for: they wrap a slice of
bytes and bolt the `Read`/`Write` methods onto it.

`io.ReadAll` is convenient, but note the name: it reads **all** of it into
memory at once. That's fine for a 2 KB config file. It is the wrong tool the
moment "all of it" might be a multi-gigabyte log file — which is exactly the
problem the rest of this document is about.

---

## 4. Handling real files: `os.Open`, `os.Create`, and friends

`*os.File` is Go's concrete type for an open file descriptor, and it
implements both `io.Reader` and `io.Writer` (plus `io.Closer`). Three
functions cover almost every case:

```go
os.Open(name)                       // open an existing file, read-only
os.Create(name)                     // create/truncate a file, read-write
os.OpenFile(name, flag, perm)       // full control: append, exclusive, perms
```

Two rules matter every time you touch a file:

1. **Always check the error from opening** — a missing file, a permissions
   problem, or a full disk all surface here.
2. **Always `defer f.Close()`** right after a successful open, so the file
   descriptor is released even if something later returns early or panics.

```go
f, err := os.Open("data.txt")
if err != nil {
    return err
}
defer f.Close()
```

Because `*os.File` is just another `Reader`/`Writer`, everything from
section 3 works on it unchanged: `io.Copy(dst, f)`, `io.ReadAll(f)`,
`fmt.Fprintln(f, "line")` all apply directly.

### Convenience helpers for small files

When a file is small and you just want its whole content, skip manual
`Open`/`Close`/`ReadAll` entirely:

```go
data, err := os.ReadFile("config.json")   // opens, reads all, closes
err := os.WriteFile("out.txt", data, 0644) // creates/truncates, writes, closes
```

These are the right default for config files, small JSON payloads, etc. —
anything you're comfortable holding entirely in memory.

---

## 5. Handling large data: don't load it all into memory

`io.ReadAll` and `os.ReadFile` both allocate a buffer sized to the *entire*
input. For a 10 GB log file, that either exhausts memory or forces you to
provision a machine sized for your worst-case file, not your typical one.
The fix is to **stream**: process bytes in fixed-size chunks instead of all
at once.

### 5.1 `io.Copy` streams without buffering everything

`io.Copy(dst, src)` already streams internally — it repeatedly calls
`src.Read` into a small internal buffer (32 KB by default) and
`dst.Write`s that chunk, looping until `src` reports `io.EOF`. Copying a
50 GB file with `io.Copy` uses roughly 32 KB of memory, not 50 GB:

```go
in, _ := os.Open("huge.log")
defer in.Close()
out, _ := os.Create("huge-copy.log")
defer out.Close()

io.Copy(out, in) // streams in ~32KB chunks regardless of file size
```

### 5.2 Manual chunked reads with a fixed buffer

When you need to *process* each chunk (not just relay it), read into your
own fixed-size buffer and loop until `Read` returns `io.EOF`:

```go
buf := make([]byte, 4096) // reused every iteration -- no growing allocation
for {
    n, err := r.Read(buf)
    if n > 0 {
        process(buf[:n]) // only the bytes actually filled this call
    }
    if err == io.EOF {
        break
    }
    if err != nil {
        return err
    }
}
```

Two details that matter here and are easy to get wrong:

- **Check `n` before checking `err`.** `Read` can return `n > 0` *and* an
  error (including `io.EOF`) in the same call — the bytes it did read are
  still valid and must be processed.
- **Reuse the buffer.** Allocating `make([]byte, 4096)` once outside the
  loop, instead of per-iteration, is what keeps memory flat regardless of
  file size.

### 5.3 `bufio`: buffered I/O for many small reads/writes

Calling `Read`/`Write` directly on an `*os.File` for every small piece of
data (e.g. one line at a time) means one syscall per call — slow.
`bufio.Reader`/`bufio.Writer` wrap any `Reader`/`Writer` and batch small
operations into fewer, larger syscalls:

```go
w := bufio.NewWriter(f)
for _, line := range lines {
    fmt.Fprintln(w, line) // buffered in memory, not yet on disk
}
w.Flush() // must call -- otherwise buffered data is lost
```

**`Flush` is mandatory.** A `bufio.Writer` only touches the underlying file
when its internal buffer fills up or when you call `Flush()` explicitly. If
your program exits (or the file is closed) before flushing, buffered-but-
unflushed data is silently lost.

### 5.4 `bufio.Scanner`: reading large files line by line

For line-oriented data (logs, CSVs), `bufio.Scanner` gives you streaming
line reads without pulling the whole file into memory:

```go
scanner := bufio.NewScanner(f)
for scanner.Scan() {
    line := scanner.Text() // one line, no trailing newline
    process(line)
}
if err := scanner.Err(); err != nil {
    // handle read error (not io.EOF -- Scan() absorbs that)
}
```

Memory use stays proportional to the *longest line*, not the file size —
that's the whole benefit over `io.ReadAll` + `strings.Split`.

### 5.5 `io.LimitReader`: capping how much you read

Sometimes you want to read from something (a file, an HTTP body) but cap it
defensively — e.g. refuse to buffer more than 1 MB from an untrusted
source:

```go
limited := io.LimitReader(r, 1<<20) // reads at most 1 MiB, then io.EOF
data, _ := io.ReadAll(limited)      // now bounded, safe to ReadAll
```

This turns an unbounded `io.ReadAll(r)` (a memory-exhaustion risk on
attacker-controlled input) into a bounded one, while still reusing the
simple "just read all of it" code path.

---

## 6. Picking the right tool

| Situation | Tool |
| --- | --- |
| Small file, want the whole content | `os.ReadFile` / `os.WriteFile` |
| Copying/relaying bytes from one place to another | `io.Copy` |
| Large file, need to inspect/transform every byte | manual buffer + `Read` loop, or `io.Copy` into a custom `Writer` |
| Large line-oriented file (logs, CSV) | `bufio.Scanner` |
| Many small writes to a file | `bufio.Writer` (+ `Flush`) |
| Reading from an untrusted/unbounded source | `io.LimitReader` before `io.ReadAll` |
| In-memory scratch space that needs Read *and* Write | `bytes.Buffer` |
| Have a `[]byte`, only need to read it | `bytes.NewReader` |

---

## Summary

- Every piece of data is a bunch of bytes — `len()` counts bytes, not
  "characters."
- Go models the two fundamental data-movement operations as interfaces: a
  **Reader** is something you read bytes *from*, a **Writer** is something
  you write bytes *to*. Behavior, not concrete type, is what matters.
- The minimal toolkit — `bytes.Buffer`, `bytes.Reader`, `io.Copy`,
  `fmt.Fprintf`, `io.ReadAll` — covers most small-data cases.
- Real files are opened with `os.Open`/`os.Create`/`os.OpenFile`, always
  paired with `defer f.Close()`; `os.ReadFile`/`os.WriteFile` shortcut the
  common small-file case.
- For **large data**, avoid anything that loads it all into memory at
  once. Stream instead: `io.Copy` for relaying bytes, a manual fixed-size
  buffer loop for per-chunk processing, `bufio.Scanner` for line-oriented
  data, and `bufio.Writer` (with `Flush`!) to batch many small writes.
- `io.LimitReader` bounds how much you'll ever read, turning an unsafe
  `io.ReadAll` on untrusted input into a safe one.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Forget to flush

In `demoBufferedWriter`, delete the `w.Flush()` call.

<details>
<summary>What happens</summary>

The file is **empty**. `bufio.Writer` holds up to 4 KB in memory and only
writes when the buffer fills or you `Flush`. Closing the underlying `*os.File`
doesn't flush the `bufio.Writer` sitting on top of it.

</details>

### 2. Ignore `n` from `Read`

```go
r := strings.NewReader("hello, gopher!")
buf := make([]byte, 8)
for {
    n, err := r.Read(buf)
    if n > 0 { fmt.Printf("%q\n", buf) } // buf, not buf[:n]
    if err != nil { break }
}
```

<details>
<summary>What happens</summary>

The second chunk prints **`"opher! g"`**: the last two bytes are stale data left
over from the first read. `Read` fills *up to* `len(buf)` and tells you how many
bytes it wrote. Always slice with `buf[:n]`.

</details>

### 3. Scan a very long line

Feed a `bufio.Scanner` a single 70,000-character line.

<details>
<summary>What happens</summary>

`Scan()` returns `false` straight away, with no lines, and `scanner.Err()` is
**`bufio.Scanner: token too long`**. The default max token size is 64 KB.
Raise it with `scanner.Buffer(...)`, or switch to `bufio.Reader.ReadString`.
If you never check `Err()`, the file just looks empty.

</details>
