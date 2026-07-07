package main

import "fmt";

// basic function
func add  (a,b int)int{
	return  a+b;
}
//what's special here we can have multiple returns 
func div(a,b int)(q int,r int) {
	q= a/b;
	r=a % b;
	return  q,r;
}
func main() {
	fmt.Println("functions in go")	
	fmt.Println(
		add(2,2),
		add(3,6),
	);
	q,r:= div(20,5);
	fmt.Println("q value :",q);
	fmt.Println("r value :",r);

	// we can do anonymos functions and assign functions to variables  :
	a:= func () {
		fmt.Println("void functions")
	}
	a();
	func() {
		fmt.Println("another void function");
	}();
}

