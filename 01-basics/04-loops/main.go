package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

func main() {
	fmt.Println("loops in golang")
	/*
		starting with for loops basically like C or any other language except there is no ()  for conditions
	*/
	sum := 0
	for i := 0; i < 10; i++ {
		sum = sum * i
	}
	fmt.Println(sum)
	// in  new  verisions of go  it's done like this :
	for i := range 10 {
		fmt.Println(i)
	}
	// we can also get rid of init if wanted :
	sum = 1
	for sum < 100 {
		sum++
		fmt.Println(sum)
	}
	fmt.Println(sum)
	// for while loops we don't have explicit key word for while we can  just use for for it well that's the only option XD
	for sum < 0 {
		sum--
		fmt.Println(sum)
	}
	// for infinite loop just omit the conditon as well lol

	fmt.Println("\n--- 5. labeled break / continue ---")
	labeledLoops()

	fmt.Println("\n--- 6. range evaluates its expression once ---")
	rangeEvaluatesOnce()

	fmt.Println("\n--- 7. range over a string decodes UTF-8 ---")
	rangeOverString()

	fmt.Println("\n--- 8. one loop variable per iteration (Go 1.22+) ---")
	perIterationVariables()

	fmt.Println("\n--- 9. range over a function: iterators (Go 1.23+) ---")
	rangeOverFunc()
}

// ─── 5. LABELED BREAK / CONTINUE ─────────────────────────────────────────────
// A bare break only leaves the innermost loop. A label names an outer loop so
// break/continue can target it directly -- no flag variables, no goto.
func labeledLoops() {
outer:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if j == 2 {
				continue outer // skip the rest of this row, go to the next i
			}
			if i*j == 3 {
				break outer // leave BOTH loops
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
	fmt.Println()
}

// ─── 6. RANGE EVALUATES ITS EXPRESSION ONCE ──────────────────────────────────
// The range expression is evaluated a single time, before the first
// iteration. For an array that means `range arr` walks a COPY of it; for a
// slice it means the length is fixed at the start.
func rangeEvaluatesOnce() {
	arr := [3]int{1, 2, 3}
	for i, v := range arr { // ranges over a copy of arr
		arr[2] = 100
		if i == 2 {
			fmt.Println("range arr  sees arr[2] =", v) // 3: the copy wasn't touched
		}
	}

	arr = [3]int{1, 2, 3}
	for i, v := range &arr { // ranges over the array itself, through the pointer
		arr[2] = 100
		if i == 2 {
			fmt.Println("range &arr sees arr[2] =", v) // 100
		}
	}

	s := []int{1, 2, 3}
	n := 0
	for range s { // len(s) was read once: appending can't extend the loop
		s = append(s, 0)
		n++
	}
	fmt.Println("iterations:", n, "| len(s) afterwards:", len(s)) // 3 | 6
}

// ─── 7. RANGE OVER A STRING DECODES UTF-8 ────────────────────────────────────
// The index is a BYTE offset and the value is a RUNE. An invalid byte decodes
// as U+FFFD (the replacement character) and advances by one byte.
func rangeOverString() {
	s := "a\xffé" // 'a', one invalid byte, 'é' (2 bytes in UTF-8)
	for i, r := range s {
		fmt.Printf("byte %d: %q  ", i, r)
	}
	fmt.Println("\nlen(s) =", len(s), "bytes") // 4
}

// ─── 8. ONE LOOP VARIABLE PER ITERATION ──────────────────────────────────────
// Since Go 1.22 every iteration gets a fresh copy of the loop variable, so
// closures capture different variables. In a module whose go.mod says
// `go 1.21` or lower, this same code prints "3 3 3".
func perIterationVariables() {
	var prints []func()
	for i := 0; i < 3; i++ {
		prints = append(prints, func() { fmt.Print(i, " ") })
	}
	for _, p := range prints {
		p()
	}
	fmt.Println()
}

// ─── 9. RANGE OVER A FUNCTION: ITERATORS ─────────────────────────────────────
// An iter.Seq[V] is just func(yield func(V) bool). `for v := range seq` makes
// the compiler turn the loop body into that yield function. yield returns
// false when the body breaks -- the iterator must stop and clean up then.
func countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			fmt.Println("  iterator: yielding", i)
			if !yield(i) {
				fmt.Println("  iterator: consumer broke out, cleaning up")
				return
			}
		}
	}
}

func rangeOverFunc() {
	for v := range countdown(5) {
		fmt.Println("  loop body got", v)
		if v == 3 {
			break // makes yield return false
		}
	}

	// The standard library speaks iterators too. Map order is random, so
	// sort the keys to get a deterministic order.
	ages := map[string]int{"carol": 41, "alice": 30, "bob": 25}
	for _, name := range slices.Sorted(maps.Keys(ages)) {
		fmt.Printf("  %s=%d", name, ages[name])
	}
	fmt.Println()
}
