package calculator

// This file is a WHITE-BOX test file: it declares `package calculator`, the
// SAME package as calculator.go. That gives it access to every identifier in
// the package, exported or not -- see TestDoubleUnexported below, which
// calls the unexported `double` helper directly. White-box tests can verify
// internal details a caller of the package could never observe.

import (
	"errors"
	"fmt"
	"testing"
)

// --- 1. The basic shape: func TestXxx(t *testing.T) ---
//
// `go test` finds every func whose name starts with Test and takes a single
// *testing.T. The test PASSES unless it calls t.Fail/t.Error/t.Fatal (or a
// helper that does). No assertion library is built in -- you compare values
// yourself and report failures explicitly.

func TestAddSingleCase(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Errorf("Add(2, 3) = %d, want %d", got, want)
	}
}

// --- 2. Table-driven tests + subtests (t.Run) ---
//
// The idiomatic Go way to cover many cases without copy-pasting a test body:
// a slice of input/expected-output structs, looped with t.Run so each case
// shows up as its own named result (and can be run individually with
// `go test -run TestAdd/negative_numbers`).

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed signs", -2, 3, 1},
		{"zero", 0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Add(tt.a, tt.b)
			if got != tt.expected {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.expected)
			}
		})
	}
}

// --- 3. t.Error vs t.Fatal ---
//
// t.Error(f) marks the test failed but keeps running the rest of the test
// function. t.Fatal(f) marks it failed AND stops the function immediately --
// use Fatal when a later line would panic or be meaningless after a failure
// (e.g. dereferencing a nil result, or a division that would still run).

func TestDivide(t *testing.T) {
	result, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("Divide(10, 2) returned unexpected error: %v", err)
	}
	if result != 5 {
		t.Errorf("Divide(10, 2) = %d, want 5", result)
	}

	_, err = Divide(10, 0)
	if err == nil {
		t.Fatal("Divide(10, 0) should return an error, got nil")
	}
	if !errors.Is(err, ErrDivideByZero) {
		t.Errorf("Divide(10, 0) error = %v, want ErrDivideByZero", err)
	}
}

// --- 4. White-box only: testing an unexported function ---
//
// `double` has no exported entry point of its own -- Multiply happens to use
// `scale`, not `double`, in this package. Only a test in `package calculator`
// (this file) can call `double` to verify it in isolation.

func TestDoubleUnexported(t *testing.T) {
	if got := double(21); got != 42 {
		t.Errorf("double(21) = %d, want 42", got)
	}
}

// --- 5. A test helper: t.Helper() ---
//
// t.Helper() marks this function as a helper, so when it fails, `go test`
// reports the CALLER's line number, not the line inside assertEqual --
// otherwise every failure would (unhelpfully) point here.

func assertEqual(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestSubtractWithHelper(t *testing.T) {
	assertEqual(t, Subtract(10, 4), 6)
	assertEqual(t, Subtract(0, 5), -5)
}

// --- 6. t.Parallel(): run independent tests concurrently ---
//
// Calling t.Parallel() at the top of a test tells `go test` it may run this
// test concurrently with other parallel tests (they still all wait for every
// non-parallel test in the file to finish first). Only mark tests parallel
// when they share no mutable state.

func TestIsPrimeParallel(t *testing.T) {
	cases := map[int]bool{2: true, 4: false, 17: true, 1: false, 9: false}

	for n, want := range cases {
		n, want := n, want // capture per-iteration values for the closure below
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			t.Parallel()
			if got := IsPrime(n); got != want {
				t.Errorf("IsPrime(%d) = %v, want %v", n, got, want)
			}
		})
	}
}

// --- 7. Benchmarks: func BenchmarkXxx(b *testing.B) ---
//
// Run with `go test -bench=. -benchmem`. The testing framework calls the
// loop body b.N times, increasing N until the timing is statistically
// stable, then reports ns/op (and, with -benchmem, allocations/op).

func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(2, 3)
	}
}

func BenchmarkIsPrime(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsPrime(97)
	}
}

// --- 8. Example tests: documentation AND a real, verified test ---
//
// A func named ExampleXxx is compiled, run by `go test`, and its stdout is
// compared against the "// Output:" comment below it -- a mismatch fails the
// test. `go doc` and pkg.go.dev also render this as usage documentation, so
// examples do double duty: living docs + regression tests.

func ExampleAdd() {
	fmt.Println(Add(2, 3))
	// Output: 5
}

func ExampleDivide() {
	result, err := Divide(20, 4)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(result)
	// Output: 5
}

// --- 9. TestMain: package-level setup/teardown ---
//
// An OPTIONAL func TestMain(m *testing.M) becomes the entry point for the
// whole test binary in this package -- useful for one-time setup (spinning
// up a test DB, seeding fixtures) and teardown, wrapped around m.Run(). If
// you don't need it, `go test` supplies a default TestMain for you -- most
// packages, including the rest of this chapter, never write one.
//
// func TestMain(m *testing.M) {
//     fmt.Println("setup: nothing to do for this simple package")
//     code := m.Run()
//     fmt.Println("teardown: nothing to do for this simple package")
//     os.Exit(code)
// }
