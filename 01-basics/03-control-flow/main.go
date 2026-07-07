package main

import  (
	"fmt"
	"math/rand"
)
 
func main() {
         // basic if else  flow	
	var i int =rand.Intn(10);
	if i>5 {
		fmt.Println("above the average");
	}else {
		fmt.Println("under the average");
	}
	/*
	 here we have something kinda special which is we can run short statements before  the condition and variables declared there  exist only the scope of the if else block
	*/
	if  j:=i*2 ;j>10{
		fmt.Println("j is great than 10 it's value :",j);
	}else{
		fmt.Println("j is less than 10 it's value :",j);
	}
}
