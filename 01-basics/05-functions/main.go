package main

import (
	"fmt"
	"unsafe"
)

// basic function
func add(a, b int) int {
	return a + b
}
func defered() {
	fmt.Println("this function is defered")
}

// what's special here we can have multiple returns
func div(a, b int) (q int, r int) {
	q = a / b
	r = a % b
	return q, r
}
func main() {
	defer defered()
	fmt.Println("functions in go")
	fmt.Println(
		add(2, 2),
		add(3, 6),
	)
	q, r := div(20, 5)
	fmt.Println("q value :", q)
	fmt.Println("r value :", r)

	// we can do anonymos functions and assign functions to variables  :
	a := func() {
		fmt.Println("void functions")
	}
	a()
	func() {
		fmt.Println("another void function")
	}()
	// and we have the defere key word which is basicly delaying a function execution after chaining defers stack them one after one check the example here https://go.dev/tour/flowcontrol/13

	fmt.Println("\n--- 5. variadic parameters are slices ---")
	variadics()

	fmt.Println("\n--- 6. function values ---")
	functionValues()

	fmt.Println("\n--- 8. goroutine stacks grow (and move) ---")
	stackGrowth()

	fmt.Println("\n--- 10. defers stack up LIFO ---")
	deferOrder()
}

// ─── 5. VARIADIC PARAMETERS ──────────────────────────────────────────────────
// Inside the function, `nums ...int` is just a []int. Calling with loose
// arguments builds a fresh hidden array; calling with `s...` passes YOUR
// slice header, so the function shares your backing array.
func zeroFirst(nums ...int) {
	if len(nums) > 0 {
		nums[0] = 0
	}
}

func sum(nums ...int) int {
	t := 0
	for _, n := range nums {
		t += n
	}
	return t
}

func variadics() {
	fmt.Println("sum() =", sum(), "| sum(1, 2, 3) =", sum(1, 2, 3))

	s := []int{1, 2, 3}
	zeroFirst(s...) // no copy: the function writes into s's backing array
	fmt.Println("after zeroFirst(s...):", s)

	zeroFirst(7, 8, 9) // fresh array, nobody else can see the change
}

// ─── 6. FUNCTION VALUES ──────────────────────────────────────────────────────
// A function value is a pointer to a small "funcval" record whose first word
// is the code address. You can pass it, store it, and compare it to nil --
// but not to another function (f == g doesn't compile).
func apply(f func(int, int) int, x, y int) int {
	return f(x, y)
}

func functionValues() {
	var op func(int, int) int // zero value: nil
	fmt.Println("op == nil:", op == nil)

	op = add
	fmt.Println("apply(add, 2, 3) =", apply(op, 2, 3))
	fmt.Printf("type of op: %T | size of a func value: %d bytes\n", op, unsafe.Sizeof(op))
}

// ─── 8. STACK GROWTH ─────────────────────────────────────────────────────────
// Every goroutine starts with a small stack. Each function's prologue checks
// for room; when it runs out, runtime.morestack allocates a bigger stack and
// COPIES the old one over, fixing up pointers into it. So a stack variable
// can change address while you're using it.
//
//go:noinline
func deep(n int) int {
	var frame [256]byte // make each call use a decent chunk of stack
	if n == 0 {
		return int(frame[0])
	}
	return deep(n-1) + int(frame[1])
}

func stackGrowth() {
	x := 42
	before := uintptr(unsafe.Pointer(&x))
	deep(10_000) // needs ~3 MB of stack: forces several grow-and-copy steps
	after := uintptr(unsafe.Pointer(&x))
	fmt.Printf("&x before: %#x\n&x after:  %#x\nmoved: %v, x is still %d\n",
		before, after, before != after, x)
}

// ─── 10. DEFER ORDER ─────────────────────────────────────────────────────────
// Defers run last-in, first-out. A fixed number of defers outside loops are
// "open-coded" (inlined at each return); a defer inside a loop needs a runtime
// record per iteration -- see theory.md for the cost difference.
func deferOrder() {
	for i := range 3 {
		defer fmt.Println("  deferred in loop, i =", i)
	}
	defer fmt.Println("  deferred last, so it runs first")
	fmt.Println("  function body done")
}
