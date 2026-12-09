# Flashcards: cgo

<!-- Each "## " heading is the front of a card; everything under it is the back. -->

## What enables cgo in a Go file?

`import "C"` placed **immediately** after a comment holding C code (the preamble), with no blank line between.

## Who must free the memory returned by `C.CString`?

**You** must, with `C.free(unsafe.Pointer(p))`. It's allocated with C's `malloc` and invisible to Go's GC.

## Can C code keep a Go pointer after the call returns?

No. Under the cgo pointer-passing rules, C must not **retain** Go pointers, and Go memory passed to C must not contain Go pointers.

## How do you make a Go function callable from C?

Mark it with `//export FuncName`. That file's preamble can then only contain declarations, not definitions.

## How do you safely give C a handle to a Go value?

`cgo.NewHandle(v)` gives an integer handle C can store. Call `h.Delete()` when done.

## What does `CGO_ENABLED=0` do?

Disables cgo. The build is pure Go: fully static and trivially cross-compilable.

## Why are cgo calls expensive compared to Go calls?

Each call switches stacks and coordinates with the scheduler, costing tens of nanoseconds or more. Batch work per call.
