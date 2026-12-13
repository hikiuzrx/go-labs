# Hello, World

Every Go program starts from the same three ingredients: a `package`
declaration, an `import`, and a `main` function. This file is the theory
companion to [`main.go`](./main.go) — three lines of code, but each one is
doing something specific.

Run it:

```bash
go run main.go
```

---

## 1. `package main`

Every Go file begins with a `package` declaration — it's not optional, and
it's not decoration. It tells the compiler which compilation unit this file
belongs to (see `01-basics/10-packages-and-imports` for the full picture on
packages).

`package main` is special: it marks this file as belonging to an
**executable** package, as opposed to a **library** package meant to be
imported by other code. Only a `main` package can be compiled into a runnable
binary. A file declaring `package mathutils` can never be `go run` directly —
it has to be imported by something that eventually bottoms out in a `main`
package.

## 2. `import "fmt"`

Go's standard library is organized into packages, and `fmt` (format) is the
one providing formatted I/O — printing to the console, building strings,
scanning input. `import "fmt"` makes the exported names inside that package
(like `Println`) available in this file as `fmt.Println`.

The name before the dot always has to be a package you imported; there's no
way to call `Println` without qualifying it, and no implicit "load everything
into global scope" like some languages have. This is deliberate — reading
`fmt.Println(...)` anywhere in a large codebase tells you immediately which
package the call is coming from, without needing an IDE.

An unused import is a **compile error** in Go, not a warning — the compiler
refuses to build. This is why removing a call sometimes means you also have
to remove the now-unused import.

## 3. `func main()`

`func main()` is the entry point — the one function that, in a `main`
package, the Go runtime calls automatically to start the program. It takes no
arguments and returns nothing. There can be exactly one `main` function per
`main` package; unlike `init()` (see `10-packages-and-imports`), you can't
declare several.

Everything the program does happens by `main` calling out to other functions,
directly or indirectly — there's no separate "framework" driving execution
the way there might be in, say, a web server. A CLI tool's entire behavior is
reachable by reading forward from this one function.

## 4. `fmt.Println`

`fmt.Println(v ...any)` prints its arguments, space-separated, followed by a
newline, to standard output. The `...any` means it's **variadic** — it
accepts any number of arguments of any type (`any` is the built-in alias for
`interface{}`, covered fully in `02-intermediate/01-interfaces`). `fmt` has a
whole family of print functions (`Print`, `Printf`, `Sprintln`, ...) that
you'll meet throughout the rest of this roadmap; `Println` is the simplest
one to start with.

## 5. Compiled, not interpreted

Unlike Python or JavaScript, `go run main.go` doesn't interpret the source
line by line. It compiles the file (and everything it imports) into a real
machine-code binary in a temporary location, runs that binary, and deletes it
afterward. `go build main.go` does the same compilation step but keeps the
binary instead of discarding it — see `01-basics/10-packages-and-imports` for
the full breakdown of `go run` vs `go build` vs `go install`.

---

## Quick reference

| Piece | Purpose |
| --- | --- |
| `package main` | marks this file as belonging to an executable, not a library |
| `import "fmt"` | pulls in the standard library's formatted-I/O package |
| `func main()` | the program's entry point — called automatically at startup |
| `fmt.Println(...)` | prints arguments space-separated with a trailing newline |
| `go run main.go` | compile to a temp binary, run it, discard it |


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Leave an import unused

Keep `import "fmt"` but delete the `fmt.Println` line.

<details>
<summary>What happens</summary>

It won't compile: `"fmt" imported and not used`. Go treats an unused import as
a compile **error**, not a warning, so dead dependencies can't pile up in a file.

</details>

### 2. Rename `main` to `Main`

<details>
<summary>What happens</summary>

The link step fails: `function main is undeclared in the main package`. The
entry point has to be exactly `func main()` in `package main`. Go is
case-sensitive, and capitalising a name changes what it means (it makes it
exported).

</details>

### 3. Move the opening brace to its own line

```go
func main()
{
```

<details>
<summary>What happens</summary>

`syntax error: unexpected semicolon or newline before {`. The lexer inserts a
semicolon automatically after `)` at the end of a line, so the function
declaration ends there and the `{` is left dangling. Go's brace style isn't a
convention, it's grammar.

</details>
