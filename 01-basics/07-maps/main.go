package main

import (
	"fmt"
	"reflect"
	"strings"
)

// --- Section 8: maps are reference types ---
// Passing a map to a function does NOT copy the underlying data.
// The function receives a reference to the same hash table.
func modify(m map[string]int) {
	m["x"] = 999
}

func main() {

	// ── 1. DECLARING / CREATING A MAP ───────────────────────────────────────

	var nilMap map[string]int // nil map — safe to read, panics on write
	_ = nilMap

	empty := map[string]int{}      // non-nil, safe to read AND write
	byMake := make(map[string]int) // identical to above; idiomatic for starting empty
	_ = byMake

	sized := make(map[string]int, 100) // pre-sized hint — reduces rehashing overhead
	_ = sized

	// composite literal with initial data
	scores := map[string]int{
		"alice": 95,
		"bob":   80,
	}
	fmt.Println("initial scores:", scores)

	// ── 2. INSERTING / UPDATING A VALUE ─────────────────────────────────────

	// insert and update use identical syntax; Go doesn't distinguish them
	empty["newKey"] = 42
	scores["alice"] = 100 // update — overwrites the existing value
	fmt.Println("after update:", scores)

	// ── 3. READING A VALUE ──────────────────────────────────────────────────

	v := scores["alice"]
	fmt.Println("alice's score:", v)

	// reading a missing key returns the zero value — no panic, no error
	missing := scores["carol"] // carol doesn't exist → returns 0
	fmt.Println("carol (missing):", missing)

	// ── 4. COMMA-OK IDIOM — CHECKING KEY EXISTENCE ──────────────────────────

	// Without ok, you can't tell "key exists with value 0" from "key is absent".
	v2, ok := scores["bob"]
	if ok {
		fmt.Println("bob found:", v2)
	} else {
		fmt.Println("bob not found")
	}

	// combined with a short-statement if — limits scope of v3/ok to the block
	if v3, ok := scores["carol"]; ok {
		fmt.Println("carol:", v3)
	} else {
		fmt.Println("carol not in map")
	}

	// ── 5. DELETING A KEY ───────────────────────────────────────────────────

	scores["temp"] = 50
	fmt.Println("before delete:", scores)
	delete(scores, "temp")           // built-in function, not a method
	delete(scores, "doesNotExist")   // deleting a missing key is a safe no-op
	fmt.Println("after delete:", scores)

	// ── 6. LENGTH ───────────────────────────────────────────────────────────

	fmt.Println("number of entries:", len(scores))

	// ── 7. ITERATING ────────────────────────────────────────────────────────

	// iteration order is randomized every run — never rely on a specific order
	fmt.Println("all entries:")
	for k, v := range scores {
		fmt.Printf("  %s → %d\n", k, v)
	}

	// keys only
	fmt.Println("keys:")
	for k := range scores {
		fmt.Println(" ", k)
	}

	// values only — discard the key with _
	fmt.Println("values:")
	for _, val := range scores {
		fmt.Println(" ", val)
	}

	// ── 8. MAPS ARE REFERENCE TYPES ─────────────────────────────────────────

	ref := map[string]int{"x": 1}
	modify(ref)
	fmt.Println("after modify():", ref["x"]) // 999 — original was mutated

	// ── 9. MAPS ARE NOT COMPARABLE WITH == ──────────────────────────────────

	// a == b would be a compile error; use reflect.DeepEqual for content equality
	m1 := map[string]int{"x": 1}
	m2 := map[string]int{"x": 1}
	fmt.Println("reflect.DeepEqual:", reflect.DeepEqual(m1, m2)) // true

	// nil check is the only direct comparison allowed
	var maybeNil map[string]int
	fmt.Println("is nil:", maybeNil == nil) // true

	// ── 10. NESTED MAPS ─────────────────────────────────────────────────────

	grades := map[string]map[string]int{
		"alice": {"math": 90, "science": 85},
		"bob":   {"math": 75},
	}
	fmt.Println("alice math:", grades["alice"]["math"])

	// writing to a nested map that doesn't exist yet panics — initialize first
	grades["carol"] = map[string]int{} // must allocate the inner map
	grades["carol"]["math"] = 100
	fmt.Println("carol math:", grades["carol"]["math"])

	// ── 11. STRUCT VALUES IN MAPS ────────────────────────────────────────────

	type Point struct{ X, Y int }

	// map values are not addressable, so you can't mutate a field directly:
	//   points["origin"].X = 5  →  compile error
	// Read-modify-write the whole value instead:
	points := map[string]Point{"origin": {0, 0}}
	p := points["origin"]
	p.X = 5
	points["origin"] = p
	fmt.Println("origin after update:", points["origin"])

	// Storing pointers sidesteps the problem entirely:
	ptrPoints := map[string]*Point{"origin": {0, 0}}
	ptrPoints["origin"].X = 5 // fine — we're dereferencing the pointer
	fmt.Println("origin via pointer:", *ptrPoints["origin"])

	// ── EXERCISE: WORD-FREQUENCY COUNTER ────────────────────────────────────

	sentence := "the quick brown fox jumps over the lazy dog the fox"
	counts := map[string]int{}

	for _, word := range strings.Fields(sentence) {
		// missing key returns zero value (0), so counts[word]++ works on first sight
		counts[word]++
	}

	fmt.Println("word frequencies:")
	for word, n := range counts {
		fmt.Printf("  %-8s %d\n", word, n)
	}
}
