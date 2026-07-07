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

}
