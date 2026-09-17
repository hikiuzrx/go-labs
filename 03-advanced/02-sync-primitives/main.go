package main

import (
	"fmt"
	"time"
)

func main() {
	waitChan := make(chan bool)
	a := make(chan bool)
	b := make(chan bool)
	c := make(chan bool)

	go func() {
		var i int = 1

		for true {
			<-a
			fmt.Printf("%d\n", i)
			i += 3
			b <- true
			time.Sleep(time.Duration(1) * time.Second)
		}
	}()

	go func() {
		var i int = 2

		for true {
			<-b
			fmt.Printf("%d\n", i)
			i += 3
			c <- true
			time.Sleep(time.Duration(1) * time.Second)
		}
	}()

	go func() {
		var i int = 3

		for true {
			<-c
			fmt.Printf("%d\n", i)
			i += 3
			a <- true
			time.Sleep(time.Duration(1) * time.Second)
		}
	}()
	a <- true // Kick things off
	<-waitChan
}
