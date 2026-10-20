package main

/*
// Files with //export may hold only DECLARATIONS here (the preamble is copied
// into two generated C files). static inline helpers are the one exception.
extern void ACFunction(void);
*/
import "C"

import "fmt"

//export AGoFunction
func AGoFunction() {
	fmt.Println("AGoFunction() running in Go")
}

func demoExport() {
	fmt.Println("--- export: Go -> C -> Go ---")
	C.ACFunction() // Go calls C (exports.c), which calls AGoFunction
}
