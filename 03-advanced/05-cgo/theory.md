# cgo: Calling C from Go and Go from C

> **Source:** the practical recipes in this lesson (§8–§12) are drawn from the
> Go Wiki article [cgo](https://go.dev/wiki/cgo). Its content is reproduced
> and expanded below. The primary reference is
> [`cmd/cgo`](https://pkg.go.dev/cmd/cgo), and the introductory article is
> [C? Go? Cgo!](https://go.dev/blog/cgo).

cgo lets Go packages call C code, and lets C code call back into Go. It is the
bridge you cross when you need an existing C library (SQLite, OpenSSL, libusb,
a GPU driver, a vendor SDK), a system API that only has a C interface, or a
hot loop you have decided to hand-write in C. It is not free: every crossing
has a cost, you give up easy cross-compilation, and you take on C's memory
model. Idiomatic Go avoids cgo unless there is genuinely no pure-Go option.

> **Runnable code:** every example here has a working counterpart in this
> directory. Run it with `go run .` (a package, since it has `.c`/`.h` files).
> `basics.go` covers §1–§3, `export.go` and `exports.c` the global export,
> `handle.go` the `cgo.Handle` callback, and `gateway.go` with `cfuncs.go` the
> function-pointer gateway (§7).

## 1. The basics

When a Go source file imports the pseudo-package `"C"`, cgo is activated for
that file. The comment block **immediately preceding** `import "C"` is the
*preamble*: it is ordinary C that gets compiled with the file, and everything
it declares is visible as `C.name`.

```go
package cgoexample

/*
#include <stdio.h>
#include <stdlib.h>

void myprint(char* s) {
    printf("%s\n", s);
}
*/
import "C"

import "unsafe"

func Example() {
    cs := C.CString("Hello from stdio\n")
    C.myprint(cs)
    C.free(unsafe.Pointer(cs))
}
```

Rules to remember:

- **No blank line** between the comment and `import "C"`. A blank line makes
  it a detached comment and the preamble silently disappears.
- `import "C"` must be its own import statement, not grouped with others in
  `import ( ... )`.
- C symbols are reached through the `C.` prefix: `C.printf`, `C.int`,
  `C.struct_point`, `C.myprint`.
- **Variadic C functions** (`printf`, `open`, ...) cannot be called directly.
  Write a small C wrapper with fixed arguments (as `myprint` above).
- The preamble can use `#include`, `#define` constants (visible as `C.NAME`),
  `static` functions, types, and global variables.

## 2. Type mapping

| C type | Go type seen through `C.` | Notes |
|---|---|---|
| `char` / `signed char` / `unsigned char` | `C.char` / `C.schar` / `C.uchar` | |
| `short` / `unsigned short` | `C.short` / `C.ushort` | |
| `int` / `unsigned int` | `C.int` / `C.uint` | |
| `long` / `unsigned long` | `C.long` / `C.ulong` | size differs per OS (LLP64 on Windows) |
| `long long` | `C.longlong` / `C.ulonglong` | |
| `float` / `double` | `C.float` / `C.double` | |
| `size_t` | `C.size_t` | |
| `intN_t` / `uintN_t` | `C.int32_t`, `C.uint8_t`, ... | include `<stdint.h>` |
| `void*` | `unsafe.Pointer` | |
| `struct foo` | `C.struct_foo` | |
| `union foo` | `[N]byte` | no direct union access |
| `enum foo` | `C.enum_foo` (underlying `uint32`/`int32`) | |
| `typedef T name` | `C.name` | |

These are **distinct types**: `C.int` is not `int`. You convert explicitly:
`C.int(n)`, `int(r)`. Go has no implicit numeric conversion, and cgo does not
add any.

Other details: a C struct field named like a Go keyword (`type`) is accessed
with a leading underscore (`s._type`); `C.sizeof_T` gives `sizeof(T)`; a C
function that sets `errno` can be called in two-value form:
`n, err := C.sqrt(-1)` returns `err` as a `syscall.Errno`.

## 3. Strings, arrays and memory ownership

Go strings are (pointer, length) and may contain NUL; C strings are
NUL-terminated `char*`. Three helpers convert:

```go
func C.CString(goString string) *C.char              // malloc + copy
func C.GoString(cString *C.char) string               // copy until NUL
func C.GoStringN(cString *C.char, length C.int) string // copy exactly length bytes
func C.GoBytes(cArray unsafe.Pointer, length C.int) []byte
```

`C.CString` allocates with C's `malloc`. **The Go garbage collector knows
nothing about it, so you must free it**:

```go
// #include <stdlib.h>
import "C"
import "unsafe"
...
    var cmsg *C.char = C.CString("hi")
    defer C.free(unsafe.Pointer(cmsg))
    // do something with the C string
```

### C arrays as Go slices

`C.GoBytes` copies. To get a Go slice *backed by* a C array without copying:

```go
var theCArray *C.YourType = C.getTheArray()
length := C.getTheArrayLength()
slice := (*[1 << 28]C.YourType)(unsafe.Pointer(theCArray))[:length:length]
```

Since Go 1.17 prefer `unsafe.Slice`:

```go
slice := unsafe.Slice(theCArray, length) // Go 1.17+
```

The garbage collector does not interact with the underlying C array. If C
frees it while Go still holds the slice, behaviour is undefined. Decide who
owns each buffer, and document it.

## 4. The pointer-passing rules

Go's GC can move and scan memory; C cannot cope with that. The `cmd/cgo` rules,
enforced at runtime by `GODEBUG=cgocheck=1` (the default), are:

1. A Go pointer may be passed to C **only for the duration of the call**. C
   must not retain it after the call returns.
2. The Go memory it points to must **not contain Go pointers** (no passing
   `*struct{ p *int }`, a slice of strings, a slice of pointers, ...). A
   pointer to a struct of plain values, or `&slice[0]` of a `[]byte`, is fine.
3. Never store a Go pointer in C memory.
4. C code must not keep a Go pointer past the return of the call that
   received it.

Violations crash with `panic: runtime error: cgo argument has Go pointer to
unpinned Go pointer`. Escape hatches: allocate in C (`C.malloc`), pin with
`runtime.Pinner` (Go 1.21+), or pass an integer handle (§9).

## 5. The toolchain

### Requirements

- A C compiler on `PATH`: `gcc` or `clang` (the `CC` environment variable
  overrides). On macOS, install the Xcode command line tools; on Windows, as
  the wiki says, "you'll also need to first install a gcc compiler (for
  instance, mingw-w64) and have gcc.exe (etc.) in your PATH environment
  variable before compiling with cgo will work."
- `CGO_ENABLED=1`. It defaults to `1` for native builds when a C compiler is
  found, and to `0` when **cross-compiling** (`GOOS`/`GOARCH` differ from the
  host), so you must opt in and supply a cross C compiler.

### Directives in the preamble

```go
/*
#cgo CFLAGS: -I${SRCDIR}/include -DDEBUG=1 -O2
#cgo LDFLAGS: -L${SRCDIR}/lib -lclibrary -lm
#cgo linux  LDFLAGS: -ldl
#cgo darwin LDFLAGS: -framework CoreFoundation
#cgo pkg-config: openssl
#include "clibrary.h"
*/
import "C"
```

- `#cgo CFLAGS / CPPFLAGS / CXXFLAGS / FFLAGS / LDFLAGS` add compiler and
  linker flags. Constraint prefixes (`linux`, `darwin,amd64`, `!windows`)
  scope them.
- `${SRCDIR}` expands to the absolute directory of the package; use it rather
  than relative `-I .` / `-L .`, since the compiler is not run in your cwd.
- `#cgo pkg-config: name` asks `pkg-config` for the flags.
- For safety, only an allowlist of flags is accepted from source files.
  `CGO_CFLAGS`, `CGO_LDFLAGS` and `CGO_CFLAGS_ALLOW` environment variables
  extend or override that.

### What lives in a cgo package directory

- `*.go` files that `import "C"`.
- `*.c`, `*.h`, `*.cc`/`*.cpp`, `*.m`, `*.s`, `*.S` files in the **same
  directory**: `go build` compiles them with the C compiler and links them in
  automatically. No Makefile needed.
- Prebuilt libraries (`.a`, `.so`, `.dylib`) are linked via `LDFLAGS`.
- C++ is allowed, but the interface exposed to Go must be `extern "C"`
  (cgo cannot see templates, classes, or overloads).

### Useful commands

```sh
go build -x ./...             # print every command, incl. gcc invocations
go build -work                # keep the temp work dir to inspect generated files
go tool cgo file.go           # run only the cgo preprocessor; output in _obj/
go env CGO_ENABLED CC CGO_CFLAGS CGO_LDFLAGS
go vet ./...                  # includes the cgocall analyser
CGO_ENABLED=0 go build ./...  # prove the pure-Go fallback still builds
GODEBUG=cgocheck=2 ./prog     # stricter (slower) pointer checking
```

### Build tags and fallbacks

Pair a cgo file with a pure-Go twin using build constraints, so users without
a C toolchain still build:

```go
//go:build cgo
```
```go
//go:build !cgo
```

## 6. Under the hood: how the build and bindings work

When `go build` sees a file that imports `"C"` it runs a multi-stage pipeline
(see `go build -x -work` to watch it). The whole flow at a glance:

```
x.go (import "C")
   │
   ▼  go tool cgo
   ├── x.cgo1.go        your Go code, C.foo → _Cfunc_foo
   ├── _cgo_gotypes.go  Go mirrors of C types + _Cfunc_* stubs
   ├── x.cgo2.c         C wrappers that unpack args from a struct and call foo
   ├── _cgo_export.c/.h for //export'ed Go funcs
   │
   ▼  gcc/clang compiles the C parts
   ▼  Go compiler compiles the Go parts
   ▼  linker (often external: gcc/ld) glues it all
```

The stages below walk through each step of that diagram.

### Stage 1: discovering what `C.xxx` means

cgo has to learn the real C type of every `C.name` you used, but it is not a C
compiler. It cheats using the real one:

1. It scans your Go file for references `C.foo`, `C.struct_bar`, ...
2. It generates probing C source: your preamble plus lines like
   `__typeof__(foo) *__cgo__1;` and `enum { _cgo_enum_0 = (foo)*1 };`.
3. It compiles that with `gcc`/`clang` with `-g`, then reads the **DWARF**
   debug info and compiler error messages to learn if `foo` is a type, a
   function, a constant, a variable, and what its exact type and size are.

### Stage 2: generating code

For each cgo Go file `x.go`, the tool emits into the work directory:

| Generated file | Purpose |
|---|---|
| `x.cgo1.go` | Your Go file rewritten: `C.add(a, b)` becomes `(_Cfunc_add)(a, b)`, `C.int` becomes `_Ctype_int`. |
| `_cgo_gotypes.go` | Go declarations: `type _Ctype_int int32`, struct layouts, and the Go-side stub `func _Cfunc_add(p0 _Ctype_int, ...) (r1 _Ctype_int)` which calls `runtime.cgocall`. |
| `x.cgo2.c` | C wrapper per function, e.g. `_cgo_xxx_Cfunc_add(void *v)`, which unpacks an argument struct, calls the real `add`, and stores the result back in the struct. |
| `_cgo_export.h` / `_cgo_export.c` | C declarations and glue for every `//export`ed Go function (see §7). |
| `_cgo_main.c`, `_cgo_flags` | Used for the dynamic link/probing step and collected flags. |

The generated Go stub packs arguments into a struct and hands a pointer to the
C wrapper to the runtime. That is why C has no idea what a Go call frame
looks like.

### Stage 3: compile and link

- The Go files compile with the normal Go compiler (`compile`).
- Every `.c` file (yours plus generated `*.cgo2.c`) is compiled with `gcc`/`clang`.
- cgo creates `_cgo_.o` by linking those C objects with the system linker, and
  `go tool cgo -dynimport` reads the symbols it needs from shared libraries and
  writes `_cgo_import.go` with `//go:cgo_import_dynamic` directives.
- The Go **internal linker or the external linker** produces the final binary.
  With cgo, the Go linker typically delegates to the system linker in
  *external linking* mode (`-linkmode=external`) so that C libraries and
  libc resolve normally.

### Stage 4: what happens at run time

A call `C.add(1, 2)` goes through:

```
Go code
  → _Cfunc_add (Go stub, packs args into a struct)
    → runtime.cgocall
        → entersyscall()            (this goroutine's M is now "in C")
        → switch to the g0 / system stack (C needs a big, real stack)
        → _cgo_xxx_Cfunc_add(argsPtr)  → real C add()
        → exitsyscall()             (reacquire a P)
  ← result read back from the struct
```

Consequences:

- A cgo call costs roughly **50–100 ns** (about 30–60× a plain Go call). Do not
  call C in a tight loop for tiny work; batch the work into one C call.
- While a goroutine is in C, the scheduler treats it like a blocking syscall:
  the P is handed off if the call runs long, and a **new OS thread** may be
  created. Thousands of goroutines blocked in C means thousands of threads.
  Bound concurrency with a semaphore (see the sync/concurrency chapters).
- C code runs on a system stack and is **not preemptible** or visible to the
  Go GC; the runtime cannot stop a goroutine in a tight C loop.
- The GC does not scan or free C memory (`malloc`); Go memory handed to C is
  pinned only for the duration of the call.
- Panics do not cross the boundary: a Go panic unwinding through C frames is
  not supported, and a C `abort`/segfault kills the process with no Go
  recover possible.

### Is a cgo call a syscall?

No. A C function call made through cgo is **not** a syscall. The confusion
comes from the runtime's naming: cgo goes through a function called
`entersyscall`, but that is **scheduler bookkeeping**, not a trip into the
kernel.

**What a real syscall is.** A syscall is a request **to the OS kernel**: read a
file, open a socket, allocate pages. The CPU executes a special instruction
(`syscall` on amd64) that switches from **user mode into kernel mode**. The
kernel does the work, then returns control to your program.

**What a C function call is.** Calling `add` is a normal `CALL` instruction: a
jump to another address **in your own program**, still in user mode. The kernel
is not involved; `add` is pure arithmetic.

Some C functions do make syscalls internally. `fopen` calls into libc, which
issues the `open` syscall. That is the C code's own business, exactly as in a C
program. cgo itself adds no syscall.

**Why cgo calls `entersyscall`.** To the **scheduler**, a C call and a syscall
create the same situation: an M is busy running code that Go cannot preempt (no
safe points, no stack checks), cannot inspect, and cannot predict the duration
of. The runtime already had a state machine for that, built for real syscalls,
so cgo reuses it:

1. `entersyscall` marks the goroutine as "in syscall" and its P as detachable.
2. If the call runs long (sysmon checks roughly every 20µs), sysmon **hands the
   P to another M** so other goroutines keep running.
3. `exitsyscall` reacquires a P: the old one if still free, otherwise any idle
   one, otherwise the goroutine waits in the run queue.

`entersyscall` really means "this M is leaving the scheduler's control for a
while." A clearer name would have been `enterforeign`.

**Visible consequence.** Because of this reuse, tools report cgo time **as if it
were syscall time**. In `go tool trace`, a goroutine running C code shows up in
the syscall state, even when the C code is just doing math.

**Takeaway.** A C call is a plain user-space function call. cgo borrows the
runtime's syscall bookkeeping because, to the scheduler, both mean "an M is
temporarily outside my control."

## 7. Calling Go from C (`//export`)

Go functions become callable from C with an `//export` comment directly above
the function. cgo then generates a prototype for it in `_cgo_export.h`.

### Global functions

The wiki's example:

**foo.go**
```go
package gocallback

import "fmt"

/*
#include <stdio.h>
extern void ACFunction();
*/
import "C"

//export AGoFunction
func AGoFunction() {
    fmt.Println("AGoFunction()")
}

func Example() {
    C.ACFunction()
}
```

**foo.c**
```c
#include "_cgo_export.h"
void ACFunction() {
    printf("ACFunction()\n");
    AGoFunction();
}
```

Important constraints:

- **"You can't define any C functions in preamble if you're using exports."**
  A file with `//export` may only have *declarations* in its preamble, because
  the preamble is copied into two generated C files, which would give you
  duplicate definitions at link time. Put definitions in a separate `.c`
  file, or mark them `static inline` (a copy per translation unit is fine).
- C code includes `"_cgo_export.h"` to see the exported prototypes. The header
  is generated in the build work directory, so it is only available to `.c`
  files in the same package.
- Exported function parameters and returns must be C-compatible types. Use
  `C.int`, `*C.char`, `unsafe.Pointer`, `C.uintptr_t`, or plain Go scalars
  (`int` maps to `GoInt`). Passing a Go `string` produces a `GoString`
  struct, which is legal but awkward.
- The exported name is the symbol visible to C, so choose a unique,
  prefixed name (`mylib_on_event`) to avoid collisions.

### Function variables (callbacks with a user context)

"Due to pointer passing restrictions, Go functions cannot be passed directly
to C." The classic workaround is a registry plus an integer id:

```go
package gocallback

import (
    "fmt"
    "sync"
)

/*
extern void go_callback_int(int foo, int p1);

static inline void CallMyFunction(int foo) {
    go_callback_int(foo, 5);
}
*/
import "C"

//export go_callback_int
func go_callback_int(foo C.int, p1 C.int) {
    fn := lookup(int(foo))
    fn(p1)
}

func MyCallback(x C.int) {
    fmt.Println("callback with", x)
}

func Example() {
    i := register(MyCallback)
    C.CallMyFunction(C.int(i))
    unregister(i)
}

var mu sync.Mutex
var index int
var fns = make(map[int]func(C.int))

func register(fn func(C.int)) int {
    mu.Lock()
    defer mu.Unlock()
    index++
    for fns[index] != nil {
        index++
    }
    fns[index] = fn
    return index
}

func lookup(i int) func(C.int) {
    mu.Lock()
    defer mu.Unlock()
    return fns[i]
}

func unregister(i int) {
    mu.Lock()
    defer mu.Unlock()
    delete(fns, i)
}
```

Note the `static inline` helper in the preamble, which is how a "definition"
coexists with `//export`.

### `runtime/cgo.Handle` (Go 1.17+)

`runtime/cgo.Handle` replaces the hand-written registry:

```go
package main

import (
    "fmt"
    "runtime/cgo"
)

/*
#include <stdint.h>

extern void go_callback_int(uintptr_t h, int p1);
static inline void CallMyFunction(uintptr_t h) {
    go_callback_int(h, 5);
}
*/
import "C"

//export go_callback_int
func go_callback_int(h C.uintptr_t, p1 C.int) {
    fn := cgo.Handle(h).Value().(func(C.int))
    fn(p1)
}

func MyCallback(x C.int) {
    fmt.Println("callback with", x)
}

func main() {
    h := cgo.NewHandle(MyCallback)
    C.CallMyFunction(C.uintptr_t(h))
    h.Delete()
}
```

A `Handle` is an integer, so it can sit in C memory, be stored in a C struct
as `void *user_data`, and be returned later. Always `Delete()` it or you leak
the Go value it keeps alive.

### Function-pointer callbacks (gateway functions)

When a C API wants a real function pointer, "we can't take the address of a
Go function and give that to C-code", so you write a C **gateway** that calls
the exported Go function, and pass the gateway's address.

**goprog.go**
```go
package main

/*
#cgo CFLAGS: -I .
#cgo LDFLAGS: -L . -lclibrary

#include "clibrary.h"

int callOnMeGo_cgo(int in); // Forward declaration.
*/
import "C"

import (
    "fmt"
    "unsafe"
)

//export callOnMeGo
func callOnMeGo(in int) int {
    fmt.Printf("Go.callOnMeGo(): called with arg = %d\n", in)
    return in + 1
}

func main() {
    fmt.Printf("Go.main(): calling C function with callback to us\n")
    C.some_c_func((C.callback_fcn)(unsafe.Pointer(C.callOnMeGo_cgo)))
}
```

**cfuncs.go** (a separate Go file, so it has no `//export`)
```go
package main

/*
#include <stdio.h>

// The gateway function
int callOnMeGo_cgo(int in)
{
    printf("C.callOnMeGo_cgo(): called with arg = %d\n", in)
    int callOnMeGo(int);
    return callOnMeGo(in);
}
*/
import "C"
```

**clibrary.h**
```c
#ifndef CLIBRARY_H
#define CLIBRARY_H
typedef int (*callback_fcn)(int);
void some_c_func(callback_fcn);
#endif
```

**clibrary.c**
```c
#include <stdio.h>

#include "clibrary.h"

void some_c_func(callback_fcn callback)
{
    int arg = 2;
    printf("C.some_c_func(): calling callback with arg = %d\n", arg);
    int response = callback(2);
    printf("C.some_c_func(): callback responded with %d\n", response);
}
```

Note: the wiki's snippet omits the `;` after the `printf` in the gateway; add
it when copying.

The gateway lives in its own file precisely because of the "no definitions in
a file with `//export`" rule.

### How exports work under the hood

For each `//export F`, cgo generates in `_cgo_export.c` a C function `F` that
packs its arguments, calls `crosscall2` (assembly) to switch to Go, and enters
`runtime.cgocallback`. That reacquires a P (`exitsyscall`-like), runs the
generated Go wrapper `_cgoexp_..._F`, which calls your Go function, then
unwinds back to the C stack. If the C thread was **not created by Go**, the
runtime attaches a temporary `g`/`m` for it (`needm`) for the duration of the
callback.

## 8. Building Go as a C library (`-buildmode`)

The reverse deployment: ship Go code as a library for C, C++, Python, etc.

```go
package main

import "C"

//export Add
func Add(a, b C.int) C.int { return a + b }

func main() {} // required, but unused in library mode
```

```sh
go build -buildmode=c-shared  -o libadd.so  .   # .dylib / .dll per OS
go build -buildmode=c-archive -o libadd.a   .   # static
```

Both produce a header (`libadd.h`) with the exported prototypes and Go
runtime types (`GoInt`, `GoString`, `GoSlice`, ...). The whole Go runtime
(GC, scheduler) is linked into the library and starts on first call. Rules:
only one Go shared library per process, exported functions must not return
Go pointers to Go memory, and `main` must exist in package `main`.

```c
#include "libadd.h"
int main(void) { return Add(2, 3); }   // cc main.c libadd.a  (+ platform libs)
```

## 9. Passing state safely: patterns

| Need | Pattern |
|---|---|
| Opaque handle to a C object | Wrap `*C.T` in a Go struct with a `Close()`; never copy it by value. |
| C stores a "user data" pointer | Use `cgo.NewHandle(v)` and pass the `uintptr_t`; `Delete()` at teardown. |
| Pass a Go buffer to C temporarily | `(*C.char)(unsafe.Pointer(&b[0]))` for `[]byte`, only for the call. |
| C needs a buffer that outlives the call | `C.malloc` it, or `runtime.Pinner`. |
| Many fields to pass | Define a C struct, fill it in Go, pass `&cs` (no Go pointers inside). |
| Release C memory when Go object dies | `runtime.AddCleanup` (Go 1.24+) or `SetFinalizer` as a *safety net*, plus explicit `Close()`. |

## 10. Pitfalls (from the wiki, plus extras)

- **Struct alignment.** Go lacks packed structs, so C `__attribute__((packed))`
  structs cannot be mapped. Some C types have a lower alignment than the Go
  counterpart; e.g. "Go's complex64 has an alignment of 8-byte, where as C
  has only 4-byte." Fix with `__attribute__((aligned(8)))`, or write C accessor
  functions that read/write the fields.
- **`//export` and the preamble.** A file with `//export` may only hold
  *declarations* in its preamble. Use `static inline` for tiny helpers, or
  move definitions to a `.c` file (§7).
- **Windows.** Needs mingw-w64 (or another gcc) in `PATH`.
- **Environment variables.** Go's `os.Getenv` cannot see variables set by
  `C.setenv()`, because Go copies the environment at startup. Use
  `os.Setenv` on the Go side, or read through `C.getenv`.
- **Tests.** `_test.go` files cannot use `import "C"`. Test through an
  ordinary Go wrapper function in the package, calling the cgo code from a
  regular `.go` file.
- **`C.free` needs `<stdlib.h>`**, and its argument is `unsafe.Pointer`.
- **`C.CString` leaks** unless freed; `C.GoString` copies, so the result is
  safe after C frees the original.
- **Don't keep Go pointers in C.** See §4.
- **Thread affinity.** A goroutine may migrate between OS threads between
  cgo calls. For thread-local C state (OpenGL contexts, some GUI toolkits),
  call `runtime.LockOSThread()`.
- **Signals.** C libraries installing signal handlers can conflict with Go's
  runtime; use `SA_ONSTACK` and preserve existing handlers.

## 11. Using cgo in big projects: tips

1. **Isolate it.** Keep all `import "C"` in one small package (`internal/cwrap`
   or `internal/sqlitec`). The rest of the codebase sees a normal Go API with
   Go types, `error`s, and `io.Closer`s. `C.` types never leak out of the
   package; they cannot be used across package boundaries cleanly anyway
   (`pkgA._Ctype_int` and `pkgB._Ctype_int` are different types).
2. **Make the surface thin and coarse.** Minimise crossings: one call that
   processes a whole buffer beats a thousand per-item calls. Write the loop
   in C and call it once.
3. **Write the C side as a tiny header.** Wrap the third-party library in your
   own `shim.h`/`shim.c` with simple types (ints, `char*`, `void*`, plain
   structs). That makes the binding stable and avoids macros, variadics and
   unions that cgo cannot express.
4. **Own your memory explicitly.** Every C allocation has one named Go owner
   with a `Close()`; guard double-free; add a finalizer/cleanup only as a
   backstop. Run tests with `-race`, `GODEBUG=cgocheck=2`, and ASan
   (`go test -asan`) or MSan (`-msan`) where possible.
5. **Keep a pure-Go fallback** behind `//go:build !cgo` when feasible. CI
   should build with `CGO_ENABLED=0` too. It keeps cross-compiles, scratch
   Docker images, and `go install` for users painless.
6. **Plan for build cost and CI.** cgo packages are rebuilt when C headers
   change, defeat some build caching in `-race` mode, and need a C toolchain
   in every build image. Cross-compile with `zig cc` or a per-target gcc via
   `CC=...`, or build in a container per platform. Static linking:
   `-ldflags '-extldflags "-static"'` (glibc caveats, consider musl).
7. **Vendor or pin C dependencies.** Use `pkg-config` or vendored sources
   in the repo (compile `.c` files directly in the package) so the build is
   reproducible. The `go` tool compiles `.c` files in the package, so vendoring
   SQLite's amalgamation is a single-file drop-in.
8. **Bound concurrency into C.** Blocking C calls pin OS threads. Use a worker
   pool or semaphore sized to what the C library can handle; some libraries
   are not thread-safe at all and need a single goroutine + channel owning
   them (the actor pattern).
9. **Convert errors at the boundary.** Map C return codes or `errno` into Go
   `error` values (sentinel errors, `fmt.Errorf("%w", ...)`), once, in the
   wrapper. Never panic across the boundary.
10. **Profile before and after.** `pprof` shows cgo time as time in
    `runtime.cgocall`; C frames inside are opaque. Use `perf` or Instruments
    for the C side. Confirm that cgo actually made things faster.
11. **Use code generators for large APIs.** For hundreds of functions, tools
    such as [`c-for-go`](https://github.com/xlab/c-for-go),
    [`SWIG`](https://www.swig.org/), or hand-written `go:generate` scripts
    produce the boilerplate; still review the memory semantics by hand.
12. **Consider alternatives.** A separate process over gRPC/pipes, `purego` or
    `ebitengine/purego` (dlopen without cgo), WASM (`wazero`), or rewriting in
    Go all avoid cgo's build and runtime costs. Pick cgo when you need
    in-process, low-latency access.

## 12. Checklist before you commit cgo code

- [ ] Preamble comment directly above `import "C"`, no blank line.
- [ ] Every `C.CString` has a matching `C.free`.
- [ ] No Go pointer is stored in C, nor passed with Go pointers inside.
- [ ] Files with `//export` contain only declarations in the preamble.
- [ ] Callbacks use `cgo.Handle`, not raw pointers to Go values.
- [ ] `#cgo` flags use `${SRCDIR}`, not relative paths.
- [ ] Tests live in plain Go files that call the wrapper.
- [ ] `CGO_ENABLED=0 go build` still works, or the limitation is documented.
- [ ] Concurrency into C is bounded.

## Further reading

- Go Wiki, **cgo**: <https://go.dev/wiki/cgo> (the source of §1, §3, §7, §10)
- `cmd/cgo` reference: <https://pkg.go.dev/cmd/cgo>
- Blog, *C? Go? Cgo!*: <https://go.dev/blog/cgo>
- `runtime/cgo`: <https://pkg.go.dev/runtime/cgo>
- Go runtime source: `src/cmd/cgo/` and `src/runtime/cgocall.go`


---

## 🧨 Break it

Predict what will happen, *then* make the change and run it. Undo each change
before trying the next one.

### 1. Turn cgo off

`CGO_ENABLED=0 go run .`

<details>
<summary>What happens</summary>

`undefined: demoBasics`, `undefined: demoExport`, and so on. Files that
`import "C"` carry an implicit build constraint, so with cgo disabled they're
**silently excluded** and only `main.go` is left. This is also the default
when cross-compiling, which is how cgo surprises people in CI.

</details>

### 2. Skip the conversion

Change `C.sqrt(C.double(n*n))` to `C.sqrt(n*n)`.

<details>
<summary>What happens</summary>

A compile error: `cannot use n * n (variable of type int) as _Ctype_double
value`. `C.double` is its own type, even though it's a `float64` underneath.
Every value that crosses the boundary has to be converted explicitly.

</details>

### 3. Hand C a pointer to a pointer

```go
type S struct{ P *int }
x := 1
s := S{&x}
C.take(unsafe.Pointer(&s)) // any C function taking void*
```

<details>
<summary>What happens</summary>

**`panic: runtime error: argument of cgo function has Go pointer to unpinned Go
pointer`**. C may receive Go memory, but not Go memory that *contains* Go
pointers. The GC can move or free what those inner pointers reference, and C would never know.
This is the rule `cgo.Handle` exists to work around.

</details>
