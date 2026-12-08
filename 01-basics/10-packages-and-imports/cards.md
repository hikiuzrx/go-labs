# Flashcards: Packages and Imports

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What's a Go package, physically?

All the `.go` files in **one directory** that share the same `package` clause.

## How is a package's import path determined?

Module path from `go.mod` + the directory's path inside the module, e.g. `pkgdemo/mathutils`.

## What makes an identifier visible to other packages?

Starting with a **capital letter**. Lowercase identifiers are private to their package.

## What does a blank import `import _ "pkg"` do?

Runs the package's `init()` functions for their side effects, without making its names available.

## When do `init()` functions run?

Automatically before `main`, after the package's variables are initialized. Imported packages initialize first.

## How many `init()` functions can a package have?

Any number, even several per file. They run in the order the files are presented to the compiler, and in source order within a file.
