package main

import (
	"errors"
	"fmt"
	"math/rand"
	"runtime"
)

func main() {
	// basic if else  flow
	var i int = rand.Intn(10)
	if i > 5 {
		fmt.Println("above the average")
	} else {
		fmt.Println("under the average")
	}
	/*
	 here we have something kinda special which is we can run short statements before  the condition and variables declared there  exist only the scope of the if else block
	*/
	if j := i * 2; j > 10 {
		fmt.Println("j is great than 10 it's value :", j)
	} else {
		fmt.Println("j is less than 10 it's value :", j)
	}
	//switch statement:
	fmt.Print("Go runs on ")
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS.")
	case "linux":
		fmt.Println("Linux.")
	default:
		// freebsd, openbsd,
		// plan9, windows...
		fmt.Printf("%s.\n", os)
	}

	fmt.Println("\n--- 5. cases are evaluated lazily, top to bottom ---")
	lazyCases()

	fmt.Println("\n--- 6. type switches ---")
	for _, v := range []any{42, "gopher", errors.New("boom"), 3.14, nil} {
		fmt.Println(" ", describe(v))
	}

	fmt.Println("\n--- 7. labels and goto ---")
	retry()

	fmt.Println("\n--- 8. what a switch compiles to (see theory.md) ---")
	fmt.Println("  dense constants -> lookup table:", httpClass(3))
	fmt.Println("  dense with work -> jump table:  ", opcode(5))
	fmt.Println("  sparse values   -> binary search:", port(5432))
	fmt.Println("  strings         -> length, then bytes:", command("list"))
}

// ─── 5. LAZY CASE EVALUATION ─────────────────────────────────────────────────
// Cases are tried in source order and evaluation STOPS at the first match:
// later case expressions are never evaluated, so side effects in them never
// happen. An expression-less switch is literally a tidier if/else-if chain.
func check(name string, ok bool) bool {
	fmt.Println("  evaluated case", name)
	return ok
}

func lazyCases() {
	switch {
	case check("A", false):
	case check("B", true):
		fmt.Println("  matched B -- C is never evaluated")
	case check("C", true):
	}
}

// ─── 6. TYPE SWITCHES ────────────────────────────────────────────────────────
// `switch v := x.(type)` branches on the DYNAMIC type stored in an interface.
// In a single-type case, v has that type; in a multi-type case (or default)
// v keeps the interface type, because the compiler can't pick one.
func describe(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil interface"
	case int:
		return fmt.Sprintf("int, doubled: %d", v*2) // v is an int here
	case string:
		return fmt.Sprintf("string of %d bytes", len(v)) // v is a string here
	case error:
		return "an error: " + v.Error() // interface case: any type with Error()
	case float32, float64:
		return fmt.Sprintf("a float (v is still %T)", v) // multi-type: v is `any`
	default:
		return fmt.Sprintf("something else: %T", v)
	}
}

// ─── 7. LABELS AND GOTO ──────────────────────────────────────────────────────
// goto exists, with guard rails: it can't jump over a variable declaration or
// into a block, and an unused label is a compile error. Its legitimate use is
// small retry/cleanup state machines like this one.
func retry() {
	attempts := 0
again:
	attempts++
	if attempts < 3 {
		fmt.Println("  attempt", attempts, "failed, retrying")
		goto again
	}
	fmt.Println("  succeeded on attempt", attempts)
}

// ─── 8. WHAT A SWITCH COMPILES TO ────────────────────────────────────────────
// The compiler picks a strategy per switch. Inspect any of these with:
//   GOARCH=amd64 go build -gcflags=-S main.go 2>&1 | less

// Dense integer cases that only return constants: a lookup table in rodata.
func httpClass(digit int) string {
	switch digit {
	case 0:
		return "?"
	case 1:
		return "informational"
	case 2:
		return "success"
	case 3:
		return "redirect"
	case 4:
		return "client error"
	case 5:
		return "server error"
	case 6:
		return "?"
	case 7:
		return "?"
	}
	return "invalid"
}

// Dense integer cases that do different work: a jump table, JMP (CX)(AX*8).
func opcode(op int) string {
	r := ""
	switch op {
	case 0:
		r = "nop"
	case 1:
		r = fmt.Sprint("push ", op)
	case 2:
		r = fmt.Sprint("pop ", op)
	case 3:
		r = fmt.Sprintf("add %d", op)
	case 4:
		r = fmt.Sprintf("sub %d", op)
	case 5:
		r = fmt.Sprintf("mul %d", op*op)
	case 6:
		r = fmt.Sprintf("div %d", op/2)
	case 7:
		r = fmt.Sprintf("jmp %x", op)
	}
	return r
}

// Sparse integer cases: a binary search over the sorted case values.
func port(p int) string {
	switch p {
	case 22:
		return "ssh"
	case 80:
		return "http"
	case 443:
		return "https"
	case 5432:
		return "postgres"
	case 6379:
		return "redis"
	}
	return "unknown"
}

// String cases: compare lengths first, then compare the bytes as integers.
func command(s string) int {
	switch s {
	case "get":
		return 1
	case "put":
		return 2
	case "delete":
		return 3
	case "list":
		return 4
	case "head":
		return 5
	}
	return 0
}
