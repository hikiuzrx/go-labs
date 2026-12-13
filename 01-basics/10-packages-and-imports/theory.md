# Packages and Imports

## What is a package?

Every Go file starts with a `package` declaration. That declaration is not
decoration — it's the unit Go actually compiles, type-checks, and links
against. A package is a collection of `.go` files that live in the **same
directory** and share the same `package` name. Go enforces a strict rule:

> **One directory = one package.**

Every `.go` file directly inside a given directory must declare the same
package name (the one exception is `_test.go` files, which may additionally
use a `<package>_test` package for black-box tests, and files ending in
`_test.go` are otherwise still normal members of the package under test).
You cannot mix `package foo` and `package bar` in the same directory, and the
compiler will refuse to build if you try.

This repo already shows the pattern: `mathutils/` is one package
(`mathutils`), `importstyles/shapes/` is another (`shapes`), and
`importstyles/sidefx/` is another (`sidefx`). Each subdirectory is its own
self-contained compilation unit. `main.go` at the top level of this folder is
yet another package — `main` — which is special only because it's the entry
point (see the `go run`/`go build`/`go install` section below).

Within a single package, every file can see every other file's declarations
without importing anything — functions, types, and variables declared in
`mathutils/mathutils.go` are automatically visible to any other file you add
inside `mathutils/`. Importing is only needed to reach *across* package
boundaries.

## How Go resolves import paths (go.mod and the module path)

`go.mod` is the file that turns a directory tree into a **module** — a
versioned, addressable unit of Go code. The first line,

```
module pkgdemo
```

declares the **module path**: the name other code uses to refer to anything
inside this tree. It's just a string identifier from Go's point of view —
it becomes meaningful (a real fetchable location) only when it's also a
repository path like `github.com/someuser/somerepo`, which is the convention
for anything meant to be published. Since this lesson folder is a
self-contained sandbox and not meant to be imported by anyone else, a short
local name (`pkgdemo`) is perfectly valid.

Every package inside the module is addressed by joining the module path with
its directory path *relative to the directory containing go.mod*:

```
go.mod says:              module pkgdemo
directory:                 mathutils/
import path:               "pkgdemo/mathutils"

directory:                 importstyles/shapes/
import path:               "pkgdemo/importstyles/shapes"
```

That's the entire algorithm. There's no registry lookup, no config file
mapping names to paths — the import path is *mechanically derived* from
where the file sits relative to go.mod. This is why `go.mod` has to exist at
(or above) the root of everything you want to cross-import: it's the anchor
that every import path is measured from. If you deleted this folder's
go.mod, `import "pkgdemo/mathutils"` would fail immediately with "no
required module provides package pkgdemo/mathutils" — the compiler has no
way to know what `pkgdemo` means without it.

For packages outside your module (e.g. `github.com/some/library`), the same
mechanism applies, except the module path is also a real fetchable location:
`go mod download` (or the automatic fetch on `go build`) clones the
repository, and `go.mod`'s `require` section (plus `go.sum` for checksums)
pins which version. Internal, same-module imports like the ones in this
lesson never need a `require` line — they're resolved purely by path.

The `go` directive (`go 1.24.6` in this folder's go.mod) is unrelated to
import resolution — it declares which language version's semantics the
module was written against, so the toolchain knows which syntax/behavior to
apply.

## The capitalization export rule

Go has no `public`, `private`, or `protected` keywords. Visibility across
package boundaries is instead determined entirely by the first letter of an
identifier's name:

- Starts with an **uppercase** letter → **exported**: visible and usable
  from other packages (`mathutils.Add`, `mathutils.Multiply`).
- Starts with a **lowercase** letter → **unexported**: only visible inside
  the package it's declared in (`mathutils.multiplyCore` — you literally
  cannot type `mathutils.multiplyCore` from `main.go`; it isn't in scope).

See `mathutils/mathutils.go`: `Add` and `Multiply` are exported and are the
only two names `main.go` can call. `multiplyCore` is unexported — it exists
purely as an internal implementation detail that `Multiply` delegates to,
and no code outside the `mathutils` package can see or call it.

This rule applies uniformly to functions, types, struct fields, methods,
constants, and variables — there's exactly one rule to learn instead of a
keyword per visibility level per kind of declaration.

Why Go chose this over a keyword: it's a deliberate simplicity trade-off.
- It's zero extra syntax — the name you were going to write anyway *is* the
  access modifier. No `public func Add` vs `func Add`.
- It's visible at every call site, not just at the declaration. Reading
  `mathutils.Add(...)` tells you it's exported without needing to jump to
  its definition; reading `t.multiplyCore(...)` (if it were legal) would
  immediately look wrong.
- It collapses "can I use this from outside?" into "is this capitalized?" —
  a question answerable by eye, with no IDE or doc lookup required.

The trade-off is coarseness: there's no "visible to this package and its
sub-packages" or "visible to friend packages" tier like in C++/Java. Go's
answer to that gap is the `internal/` directory convention (a package under
a path segment named `internal` can only be imported by code rooted at the
parent of that `internal` directory) — a convention enforced by the
toolchain, not a third capitalization tier.

## Named imports and blank imports

By default, an imported package is referred to by its package name (not the
last element of the import path, though they're conventionally the same).
You can override that in two ways, both shown in `importstyles/main.go`:

**Named (aliased) import** — `geo "pkgdemo/importstyles/shapes"` binds the
`shapes` package to the local identifier `geo` for the rest of that file.
You'd do this to avoid a name collision with another imported package, to
shorten an unwieldy name, or just for local readability. After the alias,
you must use `geo.CircleArea(...)` — the real name `shapes` is no longer in
scope in that file.

**Blank import** — `_ "pkgdemo/importstyles/sidefx"` imports a package
*purely for its side effects* without binding any usable identifier at all.
Go's compiler flags any imported package that's never referenced as an
error ("imported and not used"), so `_` exists specifically to opt out of
that check when you genuinely don't need to call anything in the package —
you only need it to be initialized (see `init()` below). `sidefx/sidefx.go`
in this lesson has an `init()` that just prints a line, so running
`importstyles/main.go` proves the package loaded even though `main.go` never
writes `sidefx.` anywhere.

## `init()` functions

`init()` is a special function every package (and every file within a
package) is allowed to declare, with a fixed signature (`func init()`, no
arguments, no return value, and — unlike `main` — you can define more than
one per file or package). Go calls every `init()` automatically before
`main()` runs; you never call it yourself, and in fact you can't — its name
isn't a legal expression to call directly the way `main` conceptually is.

Ordering rules, in the order Go actually applies them:

1. **Package-level variable initializers run before any `init()` in that
   package** — if a package-level `var` depends on another package-level
   `var`, Go topologically sorts them so dependencies initialize first,
   regardless of source order.
2. **Within one package, files are initialized in the order presented to the
   compiler** — in practice, alphabetical order of filenames within that
   package (variable initializers first, then that file's `init()`s, in the
   order they appear in the file).
3. **Across packages, a package's dependencies are fully initialized
   (variables + all `init()`s) before the importing package's own
   initialization starts.** This falls straight out of the fact that you
   can't import a package without its code existing yet — Go builds a
   dependency graph from imports and initializes leaves first.
4. **`main()` itself runs only after every transitively-imported package has
   finished initializing.**

In this lesson: because `importstyles/main.go` imports `sidefx` (even as a
blank import), `sidefx`'s `init()` is guaranteed to run before `main()`
prints anything — which is exactly what the run output shows.

Typical real-world uses: registering a driver/plugin with a central registry
(the classic example is `database/sql` drivers calling `sql.Register` from
`init()`), validating package-level configuration at startup and panicking
early if it's invalid, or seeding package-level state that can't be
expressed as a simple `var` initializer. It's easy to overuse — `init()`
runs implicitly and can make control flow harder to trace, so most Go style
guides treat it as a tool for unavoidable startup wiring, not general setup.

## `go run`, `go build`, and `go install` with multiple files/packages

All three commands resolve what to compile the same way — via package paths,
using go.mod as the root — but differ in what they do with the result:

- **`go run <path>`** compiles the named package (and everything it
  imports) into a temporary binary, executes it immediately, and discards
  the binary afterward. The named package *must* be `package main` with a
  `func main()`. `go run main.go` (or `go run .`) in this folder builds and
  runs the top-level example; `go run ./importstyles` does the same for the
  second example, because that's a *different* `main` package elsewhere in
  the same module. This module intentionally contains two independent
  `package main` directories — that's completely legal; you just have to
  tell the tool which one you mean, since only Go files, not directories, are
  ever ambiguous about their package name.
- **`go build <path>`** compiles the same way but writes a binary to disk in
  the current directory (or wherever `-o` points) instead of running it.
  Fine for producing an artifact to distribute or invoke later; it does not
  install anything into your `PATH`.
- **`go install <path>`** compiles and then places the resulting binary into
  `$GOBIN` (or `$GOPATH/bin`, or `$HOME/go/bin` by default) so it's runnable
  by name from anywhere, independent of your current directory. This is the
  right tool for "I want this CLI available globally," not just "I want to
  test it once."

Because packages, not directories-full-of-random-files, are the unit of
compilation, none of these commands care how many *non-main* subpackages
exist underneath — `mathutils/`, `shapes/`, and `sidefx/` are all compiled
in as dependencies automatically when something imports them; you never
invoke `go run` or `go build` directly on a non-main package (that would be
meaningless — there's no entry point to run).

## Common mistakes

- **Package name vs. directory name mismatch.** Go does *not* require the
  package name to match its directory name — `import "pkgdemo/mathutils"`
  would still work even if every file inside `mathutils/` declared
  `package mathstuff`. But callers would then have to write
  `mathstuff.Add(...)`, not `mathutils.Add(...)`, which is confusing to
  everyone reading the import list. The convention (and the one this lesson
  follows) is to always name the package after its directory, and tooling,
  linters, and most Go developers will assume that's true unless told
  otherwise.
- **Circular imports.** If package `A` imports `B`, and `B` imports `A`
  (directly, or transitively through `B` → `C` → `A`), the compiler rejects
  it outright with an "import cycle not allowed" error — it won't even
  attempt to compile. This isn't an arbitrary restriction: Go compiles
  package by package, and each package's compiled output depends on already
  having the full compiled output of everything it imports. A cycle would
  mean `A` needs `B` finished to compile, but `B` needs `A` finished to
  compile — there's no valid order to do the work in. (Languages that allow
  circular imports typically compile whole-program or resolve symbols
  lazily; Go's fast, incremental, package-at-a-time model is part of what
  requires forbidding cycles.) The usual fix is to extract the shared piece
  both packages depend on into a third, lower-level package that neither of
  the original two needs to import back.

## Files in this lesson

```
10-packages-and-imports/
├── go.mod                    module pkgdemo — the anchor all import paths are relative to
├── main.go                   package main; imports pkgdemo/mathutils across a real package boundary
├── mathutils/
│   └── mathutils.go          package mathutils; Add/Multiply exported, multiplyCore unexported
└── importstyles/
    ├── main.go                package main; shows a named import (geo) and a blank import (_)
    ├── shapes/
    │   └── shapes.go          package shapes; imported under the alias "geo"
    └── sidefx/
        └── sidefx.go          package sidefx; has an init() that only runs because of the blank import
```

Run them with:

```
go run main.go            # -> Add(3, 4) = 7 / Multiply(3, 4) = 12
go run ./importstyles      # -> sidefx: init() ran before main() / CircleArea(2) = 12.56636
```


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Call an unexported function

In `main.go`, call `mathutils.multiplyCore(3, 4)`.

<details>
<summary>What happens</summary>

`name multiplyCore not exported by package mathutils`. A lowercase first letter
means package-private. That one rule is Go's entire visibility system.

</details>

### 2. Create an import cycle

Make `mathutils` import `pkgdemo/importstyles/shapes`, and make `shapes` import
`pkgdemo/mathutils` (a `var _ = shapes.CircleArea` line is enough to use it).

<details>
<summary>What happens</summary>

`import cycle not allowed`, and Go prints the whole chain. Package imports must
form a DAG. The fix is usually to move the shared piece into a third package that
both import.

</details>

### 3. Drop the blank identifier

In `importstyles/main.go`, change `_ "pkgdemo/importstyles/sidefx"` to a plain
import.

<details>
<summary>What happens</summary>

`"pkgdemo/importstyles/sidefx" imported and not used`. Nothing in the file
references `sidefx`, so the only legal way to import it purely for its `init()`
is the blank `_`.

</details>
