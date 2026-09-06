package main

import (
	"fmt"
	"time"
)

func lazyCounter(s string) {
	for range 5 {
		fmt.Println(s)
		time.Sleep(10 * time.Millisecond)
	}
}
func main() {
	go lazyCounter("hello")
	lazyCounter("world")
}
