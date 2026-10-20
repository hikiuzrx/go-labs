package main

/*
#include <stdint.h>

extern void go_callback_int(uintptr_t h, int p1);

static inline void CallMyFunction(uintptr_t h) {
    go_callback_int(h, 5);
}
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
)

//export go_callback_int
func go_callback_int(h C.uintptr_t, p1 C.int) {
	fn := cgo.Handle(h).Value().(func(C.int))
	fn(p1)
}

func demoHandle() {
	fmt.Println("--- callback: closure via cgo.Handle ---")
	total := 100
	h := cgo.NewHandle(func(x C.int) { // closures work: C only sees an integer
		total += int(x)
		fmt.Println("callback with", x, "total =", total)
	})
	defer h.Delete() // otherwise the closure is leaked
	C.CallMyFunction(C.uintptr_t(h))
}
