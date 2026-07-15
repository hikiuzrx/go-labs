package main

import "fmt"

func main() {

	// ─── ARRAYS ───────────────────────────────────────────────────────────────
	// Fixed-length sequence of elements of the same type.
	// Size is part of the type: [3]int != [4]int.

	var a [3]int              // zero-valued: [0 0 0]
	b := [3]int{10, 20, 30}  // literal
	c := [...]int{1, 2, 3, 4} // compiler counts the elements

	a[0] = 99
	fmt.Println("array a:", a)           // [99 0 0]
	fmt.Println("array b:", b)           // [10 20 30]
	fmt.Println("array c:", c)           // [1 2 3 4]
	fmt.Println("len(b):", len(b))       // 3

	// Arrays are VALUE types — assignment copies every element.
	d := b
	d[0] = 999
	fmt.Println("b after d mutation:", b) // [10 20 30] — unchanged

	// Iterate
	for i, v := range b {
		fmt.Printf("b[%d] = %d\n", i, v)
	}

	// 2-D array
	matrix := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println("matrix:", matrix)

	// ─── SLICES ───────────────────────────────────────────────────────────────
	// A slice is a dynamic view into an underlying array.
	// Descriptor: (pointer, length, capacity).

	// Declare a nil slice — no underlying array yet.
	var s []int
	fmt.Println("nil slice:", s, "len:", len(s), "cap:", cap(s), "nil?", s == nil)

	// Literal — creates an underlying array automatically.
	s2 := []int{10, 20, 30, 40, 50}
	fmt.Println("slice s2:", s2)

	// make([]T, len, cap) — explicit allocation.
	s3 := make([]int, 3, 6)
	fmt.Println("make slice s3:", s3, "len:", len(s3), "cap:", cap(s3))

	// ─── SLICING ──────────────────────────────────────────────────────────────
	// s[low:high] — includes low, excludes high.
	// s[low:high:max] — three-index slice limits capacity too.

	slice := s2[1:4]          // [20 30 40]
	fmt.Println("s2[1:4]:", slice)
	fmt.Println("len:", len(slice), "cap:", cap(slice)) // len=3, cap=4

	fmt.Println("s2[:3]:", s2[:3])   // [10 20 30]
	fmt.Println("s2[2:]:", s2[2:])   // [30 40 50]
	fmt.Println("s2[:]:", s2[:])     // full copy-view

	// Slices share the underlying array — mutations are visible through both.
	slice[0] = 999
	fmt.Println("s2 after slice mutation:", s2) // s2[1] is now 999

	// Three-index slice prevents the sub-slice from extending into s2.
	safe := s2[1:3:3]
	fmt.Println("safe cap:", cap(safe)) // 2, not 4

	// ─── APPEND ───────────────────────────────────────────────────────────────
	// append returns a (possibly new) slice; always capture the return value.

	var nums []int
	nums = append(nums, 1)
	nums = append(nums, 2, 3, 4)
	fmt.Println("after append:", nums) // [1 2 3 4]

	// Spread another slice with ...
	extra := []int{5, 6, 7}
	nums = append(nums, extra...)
	fmt.Println("spread append:", nums) // [1 2 3 4 5 6 7]

	// When cap is exceeded Go allocates a larger array and copies — O(1) amortised.

	// ─── COPY ─────────────────────────────────────────────────────────────────
	// copy(dst, src) copies min(len(dst), len(src)) elements; returns count.

	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	n := copy(dst, src)
	fmt.Println("copied:", n, "dst:", dst)

	// dst and src now have independent backing arrays.
	dst[0] = 999
	fmt.Println("src unchanged:", src)

	// ─── DELETE AN ELEMENT (index i) ──────────────────────────────────────────
	// Order-preserving:
	sl := []int{1, 2, 3, 4, 5}
	i := 2
	sl = append(sl[:i], sl[i+1:]...)
	fmt.Println("after delete index 2:", sl) // [1 2 4 5]

	// ─── INSERT AT INDEX i ────────────────────────────────────────────────────
	sl2 := []int{1, 2, 4, 5}
	sl2 = append(sl2[:2], append([]int{3}, sl2[2:]...)...)
	fmt.Println("after insert 3 at index 2:", sl2) // [1 2 3 4 5]

	// ─── 2-D SLICE ────────────────────────────────────────────────────────────
	rows := make([][]int, 3)
	for r := range rows {
		rows[r] = make([]int, 4)
		for c := range rows[r] {
			rows[r][c] = r*4 + c
		}
	}
	fmt.Println("2-D slice:", rows)

	// ─── CAPACITY GROWTH DEMO ─────────────────────────────────────────────────
	var grow []int
	for k := 0; k < 8; k++ {
		grow = append(grow, k)
		fmt.Printf("len=%d cap=%d\n", len(grow), cap(grow))
	}

	// ─── STRINGS AS BYTE SLICES ───────────────────────────────────────────────
	// A string is immutable; convert to []byte to mutate.
	str := "hello"
	bs := []byte(str)
	bs[0] = 'H'
	fmt.Println("mutated string:", string(bs)) // Hello

	// Range over a string yields runes (Unicode code points), not bytes.
	for idx, r := range "café" {
		fmt.Printf("index %d rune %c\n", idx, r)
	}
}
