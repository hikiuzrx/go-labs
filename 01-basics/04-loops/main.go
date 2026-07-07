package main

import "fmt";

func main() {
	fmt.Println("loops in golang");
	/*
		starting with for loops basically like C or any other language except there is no ()  for conditions
	*/
	sum:=0;
	for i:=0;i<10;i++ {
		sum=sum*i;
	}
	fmt.Println(sum);
	// in  new  verisions of go  it's done like this :
	for i:=range 10 {
		fmt.Println(i);
	}
}
