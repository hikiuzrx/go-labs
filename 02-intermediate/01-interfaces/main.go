package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// An interface value is a two-word pair at runtime:
//   (type descriptor, data pointer)
// The type descriptor says what concrete type is stored; the data pointer
// points at (or holds, for word-sized values) the actual value. Every example
// below is really a story about what ends up in those two words, and what
// happens when the compiler or runtime inspects them.

// === 1. Implicit / Structural Satisfaction ===
//
// Go interfaces are structural, not nominal: a type satisfies an interface
// simply by having the right methods. There is no "implements" keyword, no
// declared relationship between the type and the interface at all. The
// compiler checks method sets, full stop.

type Greeter interface {
	Greet() string
}

// English satisfies Greeter. Nothing in this type mentions Greeter.
type English struct{ Name string }

func (e English) Greet() string {
	return "Hello, " + e.Name
}

// French also satisfies Greeter -- a completely unrelated type, same trick.
type French struct{ Name string }

func (f French) Greet() string {
	return "Bonjour, " + f.Name
}

func demoImplicitSatisfaction() {
	fmt.Println("--- 1. implicit satisfaction ---")

	// Both English and French can be stored in a Greeter variable because
	// the compiler found a matching Greet() string method on each -- it
	// never checked for a shared ancestor or a declared contract.
	greeters := []Greeter{
		English{Name: "Ada"},
		French{Name: "Simone"},
	}
	for _, g := range greeters {
		fmt.Println(g.Greet())
	}
	// Under the hood: each slice element is an iface -- (itab for English/Greeter
	// or itab for French/Greeter, pointer to the underlying struct data).
}

// === 2. Method Sets: Value vs Pointer Receivers ===
//
// The METHOD SET of a type determines which interfaces it satisfies.
//   - T's method set includes only methods declared with receiver T.
//   - *T's method set includes methods declared with receiver T AND *T.
// This is not a formatting quirk -- it exists because a value receiver copies
// the value into the method, so there is no way to call a mutating (pointer
// receiver) method through a plain T and have it do anything meaningful
// through an interface; Go's spec simply excludes it from T's method set
// rather than allow a silently-useless call.

type Resettable interface {
	Reset()
}

type Counter struct{ n int }

// Increment has a value receiver: reads/returns are fine to do on a copy.
func (c Counter) Value() int { return c.n }

// Reset has a POINTER receiver: it must mutate the caller's actual struct.
func (c *Counter) Reset() { c.n = 0 }

func demoMethodSets() {
	fmt.Println("--- 2. method sets ---")

	c := Counter{n: 5}

	// OK: &c is *Counter, whose method set is {Value, Reset}.
	var r Resettable = &c
	r.Reset()
	fmt.Println("after Reset via *Counter:", c.n) // 0

	// --- THE FAILING CASE (commented out on purpose) ---
	//
	//   var r2 Resettable = c
	//
	// This fails to compile with:
	//   cannot use c (variable of type Counter) as type Resettable in variable declaration:
	//   Counter does not implement Resettable (method Reset has pointer receiver)
	//
	// WHY exactly: Counter's method set is {Value} only -- Reset is declared
	// on *Counter, so it is NOT in Counter's method set. An interface variable
	// is only allowed to hold a concrete type whose method set is a superset
	// of the interface's method set. The compiler checks this statically, at
	// the assignment, before any itab even exists. It refuses specifically
	// because storing a Counter value inside a Resettable would give you an
	// interface value whose Reset() call has nothing sensible to mutate --
	// the interface only ever holds a COPY of the Counter, with no path back
	// to the original variable c.
	//
	// Contrast with method-set-satisfying calls directly on a value: Go will
	// auto-take &c for you when you write c.Reset() directly (because c is an
	// addressable local variable) -- but that auto-addressing sugar applies
	// only to direct method calls, never to interface assignment. The
	// interface conversion has no "original variable" to silently borrow the
	// address of once c has been copied into it.

	fmt.Println("value:", c.Value())
}

// === 3. Empty Interface (any) vs Non-Empty Interface ===
//
// `any` (alias for `interface{}`) has zero methods, so EVERY type satisfies
// it trivially -- the method-set check is vacuously true. Internally this is
// represented as an "eface": just (type descriptor, data pointer), with no
// itab, because there are no methods to look up.
//
// A non-empty interface additionally needs an itab: a table mapping the
// interface's method set to the concrete type's actual function pointers,
// built once per (concrete type, interface type) pair.

func demoEmptyInterface() {
	fmt.Println("--- 3. any vs type switch ---")

	values := []any{
		42,
		"a string",
		3.14,
		English{Name: "Grace"},
		true,
	}

	for _, v := range values {
		// A type switch inspects the type descriptor half of the eface at
		// runtime and branches on it -- this is the *only* thing an eface
		// gives you for free, since there's no method table to call through.
		switch x := v.(type) {
		case int:
			fmt.Println("int:", x*2)
		case string:
			fmt.Println("string:", strings.ToUpper(x))
		case float64:
			fmt.Printf("float64: %.2f\n", x)
		case Greeter:
			// You CAN type-switch an eface against a non-empty interface
			// type too -- it asks "does the stored concrete type's method
			// set satisfy Greeter?", not "is the static type Greeter".
			fmt.Println("greeter:", x.Greet())
		default:
			fmt.Printf("other (%T): %v\n", x, x)
		}
	}
}

// === 4. Type Assertions: Panicking vs Comma-Ok ===

func demoTypeAssertions() {
	fmt.Println("--- 4. type assertions ---")

	var v any = "hello"

	// --- comma-ok form: safe, never panics ---
	s, ok := v.(string)
	fmt.Println("comma-ok on string:", s, ok) // "hello" true

	n, ok := v.(int)
	// On failure, comma-ok gives you the ZERO VALUE of the target type plus
	// ok=false -- it never panics, because it's designed for the "I'm not
	// sure" case. Note n is 0 here, NOT some garbage or the string's bytes;
	// the assertion machinery simply hands back T's zero value untouched.
	fmt.Println("comma-ok on int:", n, ok) // 0 false

	// --- panicking form: asserts you as the programmer are certain ---
	s2 := v.(string) // fine, v really is a string
	fmt.Println("panicking form (succeeds):", s2)

	// The single-result form x.(T) panics at runtime if the assertion fails.
	// Demonstrated via recover so the program keeps running:
	func() {
		defer func() {
			if r := recover(); r != nil {
				// exact message: "interface conversion: interface {} is
				// string, not int" -- the runtime compares the eface's
				// stored type descriptor against the requested type T and,
				// finding a mismatch, panics rather than returning garbage.
				fmt.Println("recovered panic:", r)
			}
		}()
		bad := v.(int) // PANICS: v's dynamic type is string, not int
		fmt.Println("unreachable:", bad)
	}()

	// Rule of thumb: use x.(T) only when a mismatch would mean a bug in your
	// own code (an invariant you're certain holds); use comma-ok whenever
	// the value genuinely might be a different type at runtime (e.g. data
	// from JSON, a plugin, or anything crossing an any boundary).
}

// === 5. The Typed-Nil-Inside-Interface Gotcha ===

type MyError struct{ msg string }

func (e *MyError) Error() string { return e.msg }

// GOTCHA: this function LOOKS like it returns nil on success, but it
// actually always returns a non-nil error interface value.
func doWork(fail bool) error {
	var err *MyError // err is a nil *MyError -- a nil pointer, typed
	if fail {
		err = &MyError{msg: "it broke"}
	}
	return err // BUG: always returns a non-nil `error`, even when err == nil
}

// The fixed version: only wrap into the interface when there's really an error.
func doWorkFixed(fail bool) error {
	if fail {
		return &MyError{msg: "it broke"}
	}
	return nil // a bare nil literal -- a truly nil interface, (nil type, nil data)
}

func demoTypedNil() {
	fmt.Println("--- 5. typed nil inside an interface ---")

	err := doWork(false)
	// GOTCHA: this prints "err != nil: true", which surprises almost every
	// Go beginner (and plenty of experienced Gophers) at least once.
	fmt.Println("doWork(false) -> err != nil:", err != nil)
	fmt.Println("doWork(false) -> err:", err)
	// note
	// WHY: an interface value is the TWO-WORD pair (type, data). When we
	// returned the *MyError variable `err` (nil, but statically typed as
	// *MyError) as an `error`, the interface value became:
	//     (type = *MyError, data = nil pointer)
	// That is NOT the same as the truly nil interface value (type = nil,
	// data = nil). Comparing an interface to the bare literal `nil` checks
	// BOTH words -- it's only true when the type word is also nil. Here the
	// type word is *MyError, a non-nil type descriptor, so `err == nil` is
	// false even though the pointer it wraps is nil.
	//
	// This is exactly why the standard advice is: never return a typed nil
	// pointer through an interface-typed return value. Either return a bare
	// `nil` literal (as doWorkFixed does), or don't declare the local as the
	// concrete pointer type in the first place.

	err2 := doWorkFixed(false)
	fmt.Println("doWorkFixed(false) -> err2 != nil:", err2 != nil) // false, correctly
	fmt.Println("doWorkFixed(false) -> err2:", err2)

	err3 := doWorkFixed(true)
	fmt.Println("doWorkFixed(true) -> err3 != nil:", err3 != nil) // true
	fmt.Println("doWorkFixed(true) -> err3:", err3)

	// errors.Is / errors.As operate on the same interface machinery -- worth
	// a nod here since they're the idiomatic way to inspect errors instead
	// of raw type assertions in real code.
	var target *MyError
	if errors.As(err3, &target) {
		fmt.Println("errors.As unwrapped msg:", target.msg)
	}
}

// === 6. Idiomatic Small-Interface Design (io.Reader-style) ===
//
// The standard library's io.Reader is the canonical example: one method,
// Read(p []byte) (n int, err error). Designing your own function to accept
// a narrow interface -- instead of a concrete type like *os.File or *bytes.Buffer
// -- means ANY type satisfying that one method can be passed in: real files,
// in-memory buffers, network connections, or test fakes, with zero coupling
// to which one you picked.

// WordCounter is deliberately as small as io.Reader: one method, one job.
type WordCounter interface {
	Words() []string
}

// CountWords depends only on the interface, not on any concrete source.
// That's what makes it flexible AND trivially testable: a unit test can hand
// it a fake in-memory WordCounter with zero setup, no real I/O required.
func CountWords(wc WordCounter) int {
	return len(wc.Words())
}

// TextBlock is a real, "production" source of words.
type TextBlock struct{ Body string }

func (t TextBlock) Words() []string {
	return strings.Fields(t.Body)
}

// FakeWordCounter is a test double -- no relation to TextBlock at all, and
// none needed, because Go's interfaces are structural (see section 1).
type FakeWordCounter struct{ words []string }

func (f FakeWordCounter) Words() []string { return f.words }

func demoIdiomaticInterface() {
	fmt.Println("--- 6. idiomatic small interfaces ---")

	real := TextBlock{Body: "the quick brown fox jumps"}
	fmt.Println("real source word count:", CountWords(real))

	fake := FakeWordCounter{words: []string{"a", "b", "c"}}
	fmt.Println("fake/test source word count:", CountWords(fake))

	// Same idea, using the real io.Reader: strings.Reader and bytes.Reader
	// share nothing in their type hierarchies, yet both work anywhere an
	// io.Reader is expected.
	var r io.Reader = strings.NewReader("interfaces all the way down")
	buf := make([]byte, 11)
	n, _ := r.Read(buf)
	fmt.Println("read via io.Reader:", string(buf[:n]))
}

// === 7. eface vs iface, Annotated ===
//
// Go's runtime uses two different internal representations for interface
// values (see runtime/runtime2.go: `eface` and `iface`):
//
//	eface { _type *_type; data unsafe.Pointer }
//	  -- used for the EMPTY interface (any / interface{}).
//	  -- only needs to know the concrete type; there are no methods to
//	     dispatch, so no method table is required.
//
//	iface { tab *itab; data unsafe.Pointer }
//	  -- used for any NON-EMPTY interface (one or more methods).
//	  -- `tab` (the itab) caches: the concrete type, the interface type,
//	     and a table of function pointers -- one per method the interface
//	     declares -- resolved once and reused on every call through that
//	     interface value. This is what makes `g.Greet()` in section 1 an
//	     indirect call through tab.fun[0] rather than a lookup by name.
//
// Annotating a few of this file's own values:
func demoEfaceVsIface() {
	fmt.Println("--- 7. eface vs iface (see comments; both act the same at print time) ---")

	var a any = English{Name: "Marie"}
	// `a` is an EFACE: any has no methods, so its runtime shape is just
	// (type descriptor for English, pointer to the English data). No itab.
	fmt.Println("eface example:", a)

	var g Greeter = English{Name: "Marie"}
	// `g` is an IFACE: Greeter has one method, so its runtime shape is
	// (itab for <English, Greeter>, pointer to the English data). Calling
	// g.Greet() indirects through that itab's function-pointer table rather
	// than through any per-value lookup.
	fmt.Println("iface example:", g.Greet())

	var e error = doWork(true)
	// `e` is also an IFACE -- error is a one-method interface (Error() string)
	// just like Greeter. Its itab is for <*MyError, error>. This is the same
	// mechanism responsible for the typed-nil gotcha in section 5: the itab
	// half of the pair can be non-nil (pointing at a real <*MyError, error>
	// itab) even while the data half is a nil pointer.
	fmt.Println("iface example (error):", e)

	// Converting FROM a non-empty interface TO `any` (or vice versa) doesn't
	// require touching the underlying data pointer -- only the descriptor
	// half changes shape (itab -> its embedded _type, or _type -> looking up
	// a fresh itab), which is why these conversions are cheap and common.
	var anyG any = g
	fmt.Printf("g reboxed into any, dynamic type still: %T\n", anyG)
}

func main() {
	demoImplicitSatisfaction()
	fmt.Println()
	demoMethodSets()
	fmt.Println()
	demoEmptyInterface()
	fmt.Println()
	demoTypeAssertions()
	fmt.Println()
	demoTypedNil()
	fmt.Println()
	demoIdiomaticInterface()
	fmt.Println()
	demoEfaceVsIface()
}
