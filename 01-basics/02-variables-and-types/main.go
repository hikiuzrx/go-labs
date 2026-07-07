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
        //  the :=  key word can be used only inside functions and the variables declared using this key word can't be accessed elsewhere

	//  II  types 
	// starting with numeric types where  can be kinda too much if first time interacting with them 
	// int, int8, int16, int32, int64 and uint, uint8, uint16, uint32, uint64  
	/*
	-basically the int types are all integer the number refers to the variable size  it also defines the  variable limit before
	  hitting overflow  it's calculated using 2^n-1  so for example n=8  2^7  =128 so we can go from -127-->-127
	- for uint same but it's unsigned int so  we have no negative values allowed 
	- we have byte alias to uint8  it's wildly used when working with raw binary data (files, network data, images)
	- float32 — less memory, less precision (~6-9 significant decimal digits)
        - float64 — more memory, more precision (~15-17 significant decimal digits)
	*/
	var n int8;
	n=10;
	fmt.Println(n);
	// for  strings unlike c we don't have char for one character we have only strings but we can use byte to store single charcter since it contains space for 8bits  or rune for symboles that need more than 8bits  which is int16  or 32
	var  s string="some random string";
	fmt.Println(s);
	/*
	  speaking default values for uninitilized  variables :
	  0: for numeric types
	  "": for strings
	  false:for bool
	  nil:for structs 
	  now for type conversion and type inference  we can convert types  that are compatible ofc  using T(v)
	*/
	var i int;
	var f float64 =float64(i);
	fmt.Println(f);
	// for type inference if we init a variable using  another typed variable in short declaration using := the initilized variable will take the type of the one already declared
	j:=i;
	fmt.Println(j);
	// constants well  not something new  const key word can't be used with := syntax
	const  c string= "this is a string";
	

}
