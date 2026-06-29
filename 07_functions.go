package main

import "fmt"

// ---[ Functions ]---
// Functions are used to group code together and reuse it.
// Functions are declared using the 'func' keyword.
// Functions can be declared with or without parameters.
// Functions can return values.


func master(){
	sum1, diff1 := fn1(10, 20)
	fmt.Println(sum1, diff1)

	sum2, diff2 := fn2(4, 6)
	fmt.Println(sum2, diff2)


	// assign the function in the variable to call the function later using the variable. 
	fn := sum
	record(fn(10, 20))

	// Truly Anonymous Function,
	func() {
		fmt.Println("Anonymous function")
	}()

	// Anonymous function, storing into the variable and calling the function later using variable.
	test := func(){
		fmt.Println("Callback Function")
	}
	test()

	// Anonymous function, calling directly and returning the value on the declaration.
	test1 := func(a int32) int32{
		return a + 10
	}(8)
	record(test1)

	// storing the function into the variable. 
	fn3 := func(a int32) int32 {
		return a + 20
	}

	// passing the function as a parameters and storing the function that we are getting in the response as a value in the variable.
	fn4 := passFunctionInFunction(fn3)
	// calling the function that we are getting from the response of the above function call (stored in the variable).
	a := fn4(30)
	fmt.Println(a)


	// calling two functions here. 1st is the main function and the 2nd is the one we get as a response. 
	returnFunc()()
}



// function returning the function.
func returnFunc() func() {
	return func(){
		fmt.Println("Anonymous function")
	}
}


func fn1(a int32, b int32) (int32, int32) {
	defer fmt.Println("fn1 called")
	return a + b, a - b
}

func fn2(a int32, b int32) (sum, diff int32) {
	defer fmt.Println("fn2 called")
	sum = a + b
	diff = a - b
	return
}


// passing the function as a parameter and return the function from the function.
func passFunctionInFunction(fn1 func(int32) int32)  func(int32) int32{
	return fn1
}


func record(a int32){
	fmt.Println("record called", a)
}

func sum(a int32, b int32) int32 {
	return a + b
}