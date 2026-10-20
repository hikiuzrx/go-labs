package main

/*
#include "clibrary.h"

int callOnMeGo_cgo(int in); // forward declaration of the gateway (cfuncs.go)
*/
import "C"

import (
	"fmt"
	"unsafe"
)

//export callOnMeGo
func callOnMeGo(in C.int) C.int {
	fmt.Printf("Go.callOnMeGo(): called with arg = %d\n", in)
	return in + 1
}

func demoGateway() {
	fmt.Println("--- callback: C function pointer via gateway ---")
	// We cannot take the address of a Go func; pass the C gateway's address.
	C.some_c_func(C.callback_fcn(unsafe.Pointer(C.callOnMeGo_cgo)))
}
