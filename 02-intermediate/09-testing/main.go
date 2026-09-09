package main

import (
	"fmt"

	"testingdemo/calculator"
)

// The `testing` package can't be demonstrated by *running* main.go the way
// earlier chapters are -- tests live in *_test.go files and are executed by
// the `go test` command, not `go run`. So this chapter is split in two:
//
//   - main.go (this file)        -- a normal program that USES the
//     calculator package, so you can see the code under test behave.
//   - calculator/calculator.go   -- the package being tested: a few exported
//     functions plus one unexported helper (`double`), so we have something
//     to write both white-box and black-box tests against.
//   - calculator/calculator_test.go          -- WHITE-BOX tests
//     (`package calculator`, same package, can see unexported code).
//   - calculator/calculator_external_test.go -- BLACK-BOX tests
//     (`package calculator_test`, imports calculator, sees only its
//     exported API).
//
// Read main.go for a quick tour of the concepts, then open the two test
// files -- that's where the actual `testing` package usage lives. Try these
// from this directory:
//
//   go run .                                  # runs this file
//   go test ./...                             # run every test, both files
//   go test -v ./...                          # verbose: one line per test/subtest
//   go test -run TestAdd ./...                # run only tests matching a name
//   go test -run TestAdd/negative ./...       # run one specific subtest
//   go test -bench=. -benchmem ./...          # run benchmarks
//   go test -cover ./...                      # print % statement coverage
//   go test -coverprofile=cover.out ./... && go tool cover -html=cover.out
//   go doc ./calculator                       # Example funcs show up as usage docs

func main() {
	fmt.Println("--- calculator package, exercised from main() ---")

	fmt.Println("Add(2, 3) =", calculator.Add(2, 3))
	fmt.Println("Subtract(10, 4) =", calculator.Subtract(10, 4))
	fmt.Println("Multiply(3, 4) =", calculator.Multiply(3, 4))

	if result, err := calculator.Divide(20, 4); err != nil {
		fmt.Println("Divide(20, 4) error:", err)
	} else {
		fmt.Println("Divide(20, 4) =", result)
	}

	if _, err := calculator.Divide(1, 0); err != nil {
		fmt.Println("Divide(1, 0) error:", err)
	}

	fmt.Println("IsPrime(17) =", calculator.IsPrime(17))
	fmt.Println("IsPrime(18) =", calculator.IsPrime(18))

	fmt.Println()
	fmt.Println("Now run `go test -v ./...` in this directory to see the")
	fmt.Println("white-box tests (calculator_test.go) and black-box tests")
	fmt.Println("(calculator_external_test.go) that cover this exact code.")
}
