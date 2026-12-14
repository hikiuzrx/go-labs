package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// A closure is a function VALUE that remembers and can access variables from
// the scope where it was created -- even after that scope has returned. Two
// language facts make closures possible in Go:
//
//   1. Functions are first-class values: you can store them in variables, pass
//      them as arguments, and return them from other functions.
//   2. A function literal (anonymous function) that references an outer
//      variable "closes over" it -- it captures the VARIABLE itself, not a
//      snapshot of its value.
//
// The whole chapter is really one idea seen from many angles: the closure and
// the surrounding code share the *same* variable, and the compiler keeps that
// variable alive (on the heap) for as long as the closure needs it.

// === 1. First-class functions & the simplest closure ===
//
// makeCounter returns a func. The returned func references `count`, which is
// local to makeCounter. Normally `count` would die when makeCounter returns --
// but because the returned closure still uses it, Go moves it to the heap and
// keeps it alive. Each call to makeCounter creates a FRESH, independent count.

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func demoBasicClosure() {
	fmt.Println("--- 1. the simplest closure (a counter) ---")

	c := makeCounter()
	fmt.Println(c(), c(), c()) // 1 2 3 -- state persists between calls

	// A second counter has its OWN count -- closures don't share state unless
	// they capture the same variable.
	d := makeCounter()
	fmt.Println(d(), c()) // 1 4  -- d starts fresh, c keeps going
}

// === 2. Captures the VARIABLE, not the value ===
//
// The most important rule. A closure holds a reference to the variable, so
// changes made outside the closure are visible inside it, and vice versa.

func demoCaptureByReference() {
	fmt.Println("--- 2. capture is by reference, not by value ---")

	x := 10
	print := func() { fmt.Println("  x is", x) }

	print() // x is 10
	x = 20  // mutate the shared variable AFTER creating the closure
	print() // x is 20  -- the closure sees the new value

	// It works the other way too: a closure can mutate the outer variable.
	inc := func() { x++ }
	inc()
	inc()
	fmt.Println("  after two inc():", x) // 22
}

// === 3. Stateful generators: bundle behavior + private state ===
//
// A closure is a lightweight alternative to a struct when you just need some
// private state behind a function. Nothing outside can touch `sum`.

func accumulator(start int) func(int) int {
	sum := start
	return func(n int) int {
		sum += n
		return sum
	}
}

func demoStatefulGenerator() {
	fmt.Println("--- 3. a stateful generator ---")

	acc := accumulator(100)
	fmt.Println(acc(10))  // 110
	fmt.Println(acc(5))   // 115
	fmt.Println(acc(-15)) // 100
}

// === 4. Closures as callbacks (higher-order functions) ===
//
// Passing a function into another function is the everyday use of closures.
// Here filter takes a predicate closure and applies it to each element. The
// predicate can capture context from where it was defined.

func filter(in []int, keep func(int) bool) []int {
	var out []int
	for _, n := range in {
		if keep(n) {
			out = append(out, n)
		}
	}
	return out
}

func demoCallbacks() {
	fmt.Println("--- 4. closures as callbacks ---")

	nums := []int{1, 2, 3, 4, 5, 6}

	evens := filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println("evens:", evens)

	// The predicate captures `threshold` from the enclosing scope.
	threshold := 4
	big := filter(nums, func(n int) bool { return n > threshold })
	fmt.Println("greater than", threshold, ":", big)
}

// === 5. The classic loop-variable gotcha (and how Go 1.22+ changed it) ===
//
// Historically the #1 Go closure bug. Each closure below captures the loop
// variable `i`. Because closures capture the VARIABLE, all of them used to
// share ONE `i`, and by the time they ran the loop had finished -> "3 3 3".
//
// As of Go 1.22, the loop variable is a FRESH variable each iteration, so this
// now correctly prints 0 1 2. The underlying rule ("capture the variable, not
// the value") is unchanged -- only the per-iteration freshness changed.

func demoLoopGotcha() {
	fmt.Println("--- 5. loop-variable capture (Go 1.22+ behavior) ---")

	var funcs []func()
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func() { fmt.Print(i, " ") })
	}
	for _, f := range funcs {
		f()
	}
	fmt.Println("<- 0 1 2 on Go 1.22+, was 3 3 3 before")

	// The historical fix, still valid and explicit: shadow the variable so each
	// closure captures its own copy. Needed pre-1.22, harmless now.
	fmt.Print("  explicit shadow: ")
	var safe []func()
	for i := 0; i < 3; i++ {
		i := i // new variable, captured independently
		safe = append(safe, func() { fmt.Print(i, " ") })
	}
	for _, f := range safe {
		f()
	}
	fmt.Println()
}

// === 6. defer + closures: captured variables are read at run time ===
//
// A deferred closure runs when the surrounding function returns, and it reads
// the FINAL value of any variable it captured -- not the value at the moment
// `defer` was written. Pass the value as an argument if you want it frozen.

func demoDeferClosure() {
	fmt.Println("--- 6. defer captures variables, evaluated at return ---")

	x := 1
	// Captures x by reference -> sees x's final value (2) when it runs.
	defer func() { fmt.Println("  deferred closure sees x =", x) }()
	// Argument is evaluated NOW -> frozen at 1.
	defer func(v int) { fmt.Println("  deferred arg froze x =", v) }(x)

	x = 2
	fmt.Println("  end of function, x =", x)
	// Deferred calls run LIFO: the "froze" one was scheduled last-but-one...
	// output order: end -> froze(1) -> closure(2)
}

// === 7. A practical closure: a tiny stateful string builder ===
//
// Closures shine for small encapsulated helpers. Here we build a "tagger" that
// remembers a prefix and a running count, with no exported struct in sight.

func newTagger(prefix string) func(string) string {
	n := 0
	return func(label string) string {
		n++
		return fmt.Sprintf("%s-%03d:%s", strings.ToUpper(prefix), n, label)
	}
}

func demoPracticalClosure() {
	fmt.Println("--- 7. a practical stateful helper ---")

	tag := newTagger("ticket")
	fmt.Println(tag("login bug"))
	fmt.Println(tag("payment fails"))
	fmt.Println(tag("typo in footer"))
}

func main() {
	demoBasicClosure()
	fmt.Println()
	demoCaptureByReference()
	fmt.Println()
	demoStatefulGenerator()
	fmt.Println()
	demoCallbacks()
	fmt.Println()
	demoLoopGotcha()
	fmt.Println()
	demoDeferClosure()
	fmt.Println()
	demoPracticalClosure()
	fmt.Println()
	demoUnderTheHood()
}

// === 8. Under the hood: names and allocations ===
//
// A closure is compiled to an ordinary function with a generated name
// (outer.funcN) plus a small heap or stack record holding its code pointer and
// captured variables. Whether that record -- and each captured variable --
// costs a heap allocation depends on escape analysis: a closure that outlives
// its creator must live on the heap; one that's only used locally doesn't.
// Inspect the compiler's decisions with:
//
//	go build -gcflags=-m=2 main.go 2>&1 | grep capturing

var keep func() int // a package-level sink: storing here forces escape

// funcName looks up the compiled name of a func value. reflect's Pointer()
// returns the code address held in the first word of the func's record.
func funcName(f any) string {
	return runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
}

func demoUnderTheHood() {
	fmt.Println("=== 8. Under the hood ===")

	counter := makeCounter()
	fmt.Println("makeCounter() returned:", funcName(counter))
	fmt.Println("a literal inside demoUnderTheHood is:", funcName(func() {}))

	// Escapes (stored in a package variable): the captured `count` and the
	// closure record are both heap-allocated.
	escaping := testing.AllocsPerRun(1000, func() { keep = makeCounter() })
	fmt.Println("allocs when the closure escapes:  ", escaping)

	// Used and dropped right away: after inlining, nothing escapes.
	local := testing.AllocsPerRun(1000, func() { _ = makeCounter()() })
	fmt.Println("allocs when it's only used locally:", local)
}
