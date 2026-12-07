package main

import "fmt"

type Point struct {
	X int
	Y int
}

// value receiver-style function: receives a COPY of the Point.
// mutating pt here never touches the caller's original.
func modifyByValue(pt Point) {
	pt.X = 999
}

// pointer version: receives the ADDRESS of the caller's Point.
// *pt = ... reaches through the pointer and writes to the original memory.
func modifyByPointer(pt *Point) {
	pt.X = 999 // shorthand for (*pt).X = 999 -- Go dereferences automatically for struct field access
}

// mutation through a function -- the whole reason pointers exist (case 1).
func double(n *int) {
	*n = *n * 2
}

// simulates "avoiding an expensive copy" (case 2).
// process only ever copies the 8-byte pointer, never the array inside BigStruct.
type BigStruct struct {
	Data [1000]int
}

func process(b *BigStruct) {
	b.Data[0] = 1 // mutating through the pointer, not a copy
}

func main() {
	// --- & and * : the two operators, opposite directions ---
	x := 42
	p := &x // &x = "give me the address where x lives" -> p is of type *int

	fmt.Println("x  =", x)  // 42               -- the value itself
	fmt.Println("p  =", p)  // 0xc0000...       -- a memory address
	fmt.Println("*p =", *p) // 42               -- dereference: "what's stored at address p?"

	// *p and x are two names for the same memory -- writing through *p changes x.
	*p = 100
	fmt.Println("after *p = 100, x =", x) // 100

	// --- zero value: nil ---
	var np *int
	fmt.Println("zero value pointer:", np, "| np == nil:", np == nil)

	// --- the most common pointer bug: dereferencing nil ---
	// wrapped in a func + recover so the program can keep running and
	// print the exact panic message instead of crashing outright.
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("recovered from nil dereference panic:", r)
			}
		}()
		fmt.Println(*np) // PANIC: invalid memory address or nil pointer dereference
	}()

	// --- use case 1: mutation through function calls ---
	n := 5
	double(&n)
	fmt.Println("double(&n) ->", n) // 10

	// --- exercise: value receiver vs pointer receiver, side by side ---
	pt := Point{X: 1, Y: 2}
	modifyByValue(pt)
	fmt.Println("after modifyByValue:", pt) // {1 2} -- unchanged, function got a copy

	modifyByPointer(&pt)
	fmt.Println("after modifyByPointer:", pt) // {999 2} -- changed, function reached the original

	// --- use case 2: avoiding expensive copies ---
	big := BigStruct{}
	process(&big) // only an 8-byte address is copied here, not the 1000-int array
	fmt.Println("big.Data[0] after process:", big.Data[0])

	// no pointer arithmetic in Go -- uncommenting the next line is a compile error:
	// p = p + 1

	// --- new(): allocates a zeroed value, returns a pointer to it ---
	np2 := new(int) // same idea as: x := 0; p := &x
	fmt.Println("new(int) ->", *np2)
	*np2 = 5
	fmt.Println("after *np2 = 5 ->", *np2)

	// new(Point) is equivalent to &Point{}, but &Point{} is far more idiomatic.
	pp := new(Point)
	fmt.Println("new(Point) ->", *pp)

	// --- pointer to pointer: rare, but exists ---
	y := 5
	py := &y
	ppy := &py                     // **int
	fmt.Println("**ppy ->", **ppy) // dereference twice to get back to y

	// --- comparing pointers: compares addresses, not pointed-to values ---
	a, b := 5, 5
	pa1, pa2, pb := &a, &a, &b
	fmt.Println("pa1 == pa2:", pa1 == pa2)   // true  -- same address (both point to a)
	fmt.Println("pa1 == pb:", pa1 == pb)     // false -- different variables, different addresses
	fmt.Println("*pa1 == *pb:", *pa1 == *pb) // true -- values happen to be equal
}
