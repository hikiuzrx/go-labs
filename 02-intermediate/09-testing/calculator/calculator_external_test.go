// This file is a BLACK-BOX test file: it declares `package calculator_test`,
// a DIFFERENT package from calculator.go, and imports calculator like any
// other consumer would. It can only see EXPORTED identifiers -- Add,
// Subtract, Multiply, Divide, IsPrime, ErrDivideByZero -- exactly what a real
// user of this package could call. There is no way to reach `double` or
// `scale` from here, which is the point: black-box tests verify the public
// CONTRACT, not the implementation behind it.
package calculator_test

import (
	"testing"

	"testingdemo/calculator"
)

func TestMultiply_BlackBox(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive", 3, 4, 12},
		{"by zero", 5, 0, 0},
		{"negative", -3, 4, -12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculator.Multiply(tt.a, tt.b)
			if got != tt.expected {
				t.Errorf("Multiply(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.expected)
			}
		})
	}
	// Note: Multiply is implemented with an unexported `scale` helper, but
	// this test has no idea that helper exists -- and it shouldn't. If the
	// implementation later switches to plain `a * b`, this test still passes
	// unchanged, because it only asserts on the public behavior.
}

func TestIsPrime_BlackBox(t *testing.T) {
	if !calculator.IsPrime(13) {
		t.Error("IsPrime(13) = false, want true")
	}
	if calculator.IsPrime(15) {
		t.Error("IsPrime(15) = true, want false")
	}
}
