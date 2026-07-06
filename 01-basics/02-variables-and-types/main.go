package main;

import  "fmt";

func main() {
	fmt.Println("==============================================================");
	fmt.Println("                   Variables in Golang                        ");
	fmt.Println("==============================================================");
	/*
	  okay just quick note before starting to talk about variables and data types just wanted to talk about scope
	  basically each set of currly braces create  a scope where variables declared inside it won't be accisble outside it 
	  understanding how to orgnize your scopes can help  optmize you're dev experience and  avoid some slient bugs 
	*/

	// I  variables :  basic declaration  var  <variable_name> <type>
	// we can declare variables both at package level and functional level  captilized can be shared 
	// we can declare vairiables with explicit types or not  plus with  initial values or not 
	var t string  
	t="test variable"
	fmt.Println(t);
	t2:= 1;
	fmt.Println(t2)

	var t3 bool =false
	fmt.Println(t3)
	// variables like T2 that their type isn't explicitly declared  the type is infered on initialization  can't be changed later you can play around here

}
