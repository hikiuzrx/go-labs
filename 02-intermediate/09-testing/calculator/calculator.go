// Package calculator is the "code under test" for this chapter. It's kept
// deliberately tiny -- the point isn't the math, it's having a mix of
// EXPORTED functions (Add, Divide, IsPrime...) and an UNEXPORTED helper
// (double) so the chapter can show both white-box and black-box tests
// against the same package.
package calculator

import "errors"

// ErrDivideByZero is returned by Divide when b == 0. Exporting sentinel
// errors like this lets callers (and tests) check for the exact failure with
// errors.Is instead of comparing error strings.
var ErrDivideByZero = errors.New("calculator: division by zero")

func Add(a, b int) int {
	return a + b
}

func Subtract(a, b int) int {
	return a - b
}

// Multiply is exported, but it delegates to the unexported `double`/`scale`
// helpers below. A black-box test can only ever call Multiply; a white-box
// test can call scale directly too.
func Multiply(a, b int) int {
	return scale(a, b)
}

func scale(a, b int) int {
	if b == 0 {
		return 0
	}
	return a + scale(a, b-1)
}

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}

func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// double is unexported -- ordinary callers (and black-box tests) can't reach
// it. Only a white-box test living in `package calculator` can call it
// directly.
func double(n int) int {
	return n * 2
}
