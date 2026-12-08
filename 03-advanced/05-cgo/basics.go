package main

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -lm
#include <stdio.h>
#include <stdlib.h>
#include <math.h>
#include <errno.h>
#include "clibrary.h"

// printf is variadic, so cgo can't call it directly: wrap it.
static void myprint(char *s) { printf("%s\n", s); fflush(stdout); }

// Sets errno on failure, which cgo exposes as a second return value.
static int safe_div(int a, int b) {
    if (b == 0) { errno = EDOM; return 0; }
    return a / b;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func demoBasics() {
	fmt.Println("--- basics: C string round-trip ---")
	cs := C.CString("Hello from stdio")
	defer C.free(unsafe.Pointer(cs)) // C.CString mallocs: we must free
	C.myprint(cs)
	fmt.Println("GoString:", C.GoString(cs), "| GoStringN(5):", C.GoStringN(cs, 5))

	fmt.Println("--- basics: C types are distinct, convert explicitly ---")
	var n int = 4
	fmt.Println("sqrt(16) =", float64(C.sqrt(C.double(n*n))))
	fmt.Println("MAX_NAME =", C.MAX_NAME, "| sizeof(point_t) =", C.sizeof_point_t)

	fmt.Println("--- basics: errno as second return value ---")
	if _, err := C.safe_div(1, 0); err != nil {
		fmt.Println("safe_div(1, 0) errno:", err)
	}

	fmt.Println("--- basics: structs ---")
	var p C.point_t
	C.fill_point(&p, 7, 9.5) // &p points at Go memory with no Go pointers: legal
	fmt.Printf("point: id=%d score=%.1f\n", p.id, p.score)

	fmt.Println("--- basics: Go slice -> C (pointer valid only during call) ---")
	xs := []C.int{1, 2, 3, 4}
	fmt.Println("sum_ints:", C.sum_ints(&xs[0], C.int(len(xs))))

	fmt.Println("--- basics: C array -> Go slice without copying ---")
	cArr := C.make_ints(5)
	defer C.free(unsafe.Pointer(cArr))
	view := unsafe.Slice(cArr, 5) // Go 1.17+; backed by C memory, GC ignores it
	fmt.Println("view:", view)
	fmt.Println("copy via GoBytes (first 8 bytes):", C.GoBytes(unsafe.Pointer(cArr), 8))
}
