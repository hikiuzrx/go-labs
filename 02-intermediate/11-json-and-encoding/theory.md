# JSON and encoding in Go: values as bytes, again

Chapter 10 established that everything is bytes, and that Go moves bytes
around through two interfaces: `Reader` and `Writer`. `encoding/json` doesn't
introduce a new model — it's the same idea one layer up: turning a **Go
value** into bytes (and back), instead of just relaying bytes verbatim. This
is the theory companion to [`main.go`](./main.go), which has a runnable
example for every section.

```bash
go run main.go
```

---

## 1. Marshal and Unmarshal: the in-memory pair

```go
data, err := json.Marshal(v)        // Go value -> []byte
err := json.Unmarshal(data, &v)     // []byte -> Go value
```

This is the JSON equivalent of `os.ReadFile`/`os.WriteFile` from chapter 10:
convenient, and correct as long as the whole value comfortably fits in
memory. `json.Marshal` walks a struct's fields via reflection and produces
one `[]byte` holding the entire JSON document; `json.Unmarshal` does the
reverse into a value you pass a pointer to.

---

## 2. Struct tags control the shape of the JSON

```go
type Person struct {
    Name     string   `json:"name"`
    Email    string   `json:"email,omitempty"` // dropped from output when ""
    Password string   `json:"-"`               // never marshaled, ever
    Tags     []string `json:"tags,omitempty"`  // dropped when nil/empty
}
```

- The tag's first part renames the field in JSON (`Name` → `"name"`).
- `,omitempty` drops the field entirely from the output when it holds its
  zero value (`""`, `0`, `nil`, an empty slice/map).
- `json:"-"` means "never include this field," full stop — the standard way
  to keep something like a password hash out of any JSON representation
  without needing a second, JSON-only type.
- Unexported fields (lowercase names) are invisible to `encoding/json`
  entirely, tag or no tag — only exported fields participate.

`json.MarshalIndent(v, prefix, indent)` is `Marshal` with pretty-printing;
useful for debugging or human-facing output, at the cost of a larger
payload.

---

## 3. Encoder and Decoder: the streaming pair

```go
json.NewEncoder(w).Encode(v)      // Go value -> straight onto a Writer
json.NewDecoder(r).Decode(&v)     // straight off a Reader -> Go value
```

This is the direct callback to chapter 10's `Reader`/`Writer` abstraction:
`w`/`r` can be a `bytes.Buffer`, an `*os.File`, an HTTP request body, a
network connection — anything implementing the interface. `Encoder`/`Decoder`
don't care, exactly like `fmt.Fprintf` and `io.Copy` didn't care.

One detail worth internalizing: `Encoder.Encode` writes the value followed
by a newline. That's not an accident — it's what makes a stream of
`Encode` calls produce valid **JSON Lines** (one JSON value per line), a
common format for logs and message streams.

---

## 4. Streaming a large JSON array without loading it all into memory

`json.Unmarshal(data, &[]Person{})` or `Decoder.Decode(&[]Person{})` both
allocate a slice sized to hold *every* element — the same problem
`io.ReadAll` had for huge files in chapter 10. For a JSON array too large to
comfortably hold in memory, use `Decoder.Token()` and `Decoder.More()` to
consume it one element at a time:

```go
dec := json.NewDecoder(r)
dec.Token()              // consume the opening '['
for dec.More() {         // true while another element remains
    var item Person
    dec.Decode(&item)    // decode just this one element
    process(item)
}
dec.Token()              // consume the closing ']'
```

Memory use stays proportional to *one element*, not the whole array — the
same shape of fix as `bufio.Scanner` reading a file line by line instead of
`io.ReadAll` + `strings.Split`.

---

## 5. When you don't know the shape ahead of time

Two tools for JSON whose structure isn't a fixed Go type:

**`map[string]interface{}`** — decode anything into a generic map. The
catch: every JSON number becomes a Go `float64`, even `5` or `-1` — there is
no `int` in the JSON spec, only "number." Always type-assert
(`m["radius"].(float64)`) and convert explicitly if you need an integer.

**`json.RawMessage`** — a `[]byte` that `encoding/json` leaves untouched
during decoding. Useful for envelope/payload patterns, where a
discriminator field tells you *how* to interpret another field, and you
don't want to (or can't) decode the payload until you know its shape:

```go
type Event struct {
    Type string          `json:"type"`
    Data json.RawMessage `json:"data"` // parsed later, once Type is known
}

var ev Event
json.Unmarshal(raw, &ev)

switch ev.Type {
case "person":
    var p Person
    json.Unmarshal(ev.Data, &p)
}
```

---

## 6. Taking full control: `MarshalJSON`/`UnmarshalJSON`

Implementing these two methods on a type overrides how `encoding/json`
handles it entirely — useful for enums, custom date formats, or any type
whose natural Go representation isn't the representation you want on the
wire:

```go
func (s Status) MarshalJSON() ([]byte, error) {
    return json.Marshal(s.String()) // encode the int as a string
}

func (s *Status) UnmarshalJSON(data []byte) error {
    var str string
    json.Unmarshal(data, &str)
    *s = parseStatus(str)
    return nil
}
```

Whenever `encoding/json` encounters a value implementing
`json.Marshaler`/`json.Unmarshaler`, it defers to these methods instead of
its default reflection-based behavior — including when the type is a field
inside some larger struct.

---

## 7. JSON errors are typed, not just strings

`json.Unmarshal` returns concrete error types you can inspect with
`errors.As`, rather than a bag of untyped text:

- **`*json.SyntaxError`** — malformed JSON; carries `.Offset`, the byte
  position where parsing failed.
- **`*json.UnmarshalTypeError`** — well-formed JSON, but a value doesn't fit
  the target Go type (e.g. a JSON string where a struct field expects a
  number); carries `.Field`, `.Type`, and `.Value`.

```go
var syntaxErr *json.SyntaxError
if errors.As(err, &syntaxErr) {
    fmt.Println("bad JSON at byte", syntaxErr.Offset)
}
```

---

## Summary

- `encoding/json` turns Go values into bytes and back — the same
  read/write duality from chapter 10, one layer up.
- `Marshal`/`Unmarshal` are the in-memory pair (like `os.ReadFile`); struct
  tags (`json:"name"`, `,omitempty`, `"-"`) control field naming, omission,
  and exclusion.
- `Encoder`/`Decoder` are the streaming pair (like `io.Copy`), working on
  any `Writer`/`Reader` — a buffer, a file, a socket — interchangeably.
- For JSON arrays too large to hold in memory at once, `Decoder.Token()` +
  `Decoder.More()` consume one element at a time, mirroring the
  chunked-reading lesson from chapter 10.
- Unknown JSON shapes: `map[string]interface{}` for fully dynamic data
  (remember — all numbers become `float64`), `json.RawMessage` to defer
  parsing part of a payload until a discriminator field says how.
- `MarshalJSON`/`UnmarshalJSON` let a type fully control its own wire
  representation.
- JSON errors are typed (`*json.SyntaxError`, `*json.UnmarshalTypeError`)
  and inspectable with `errors.As`, not just opaque strings.


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Unexport a field

Rename `Name` to `name` in `Person` (keep the tag).

<details>
<summary>What happens</summary>

`"name"` silently **disappears** from the output, and unmarshaling never fills it.
`encoding/json` uses reflection, and reflection can't touch unexported fields.
`go vet` warns: `struct field name has json tag but is not exported`.

</details>

### 2. Assume numbers are `int`

```go
var m map[string]any
json.Unmarshal([]byte(`{"age":30}`), &m)
age := m["age"].(int)
```

<details>
<summary>What happens</summary>

**`panic: interface conversion: interface {} is float64, not int`**. Decoding
into `any` turns every JSON number into `float64`. Use a struct,
`.(float64)`, or `Decoder.UseNumber()`.

</details>

### 3. Typo a key

Unmarshal `{"nmae":"ann"}` into a `Person`.

<details>
<summary>What happens</summary>

There's **no error**: `Name` is just empty. Unknown keys are ignored by default.
To reject them, decode with `json.NewDecoder(r)` and call
`dec.DisallowUnknownFields()`. Then you get `json: unknown field "nmae"`.

</details>
