package main

import "fmt"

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
}
