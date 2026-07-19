package main

import "fmt"

func main() {
	// maps in golang
	// here will be code snippets and examples
	// while the details of how it works under the hood gonna be in the md file in this directory
	// first init methods :
	var a map[string]int // this create a map header with nil value so can't access it directly
	a = map[string]int{}
	a["key1"] = 1
	a["key2"] = 2
	fmt.Printf("%v", a)
	b := map[string]int{}

	c := make(map[string]int)
}
