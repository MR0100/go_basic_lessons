package main

import "fmt"

func controlFlow(){
	// IF ELSE 

	// variable initialization; condition; increment/decrement
	for x:= 1;x <= 5;x++{
		fmt.Println(x)
	}
	fmt.Println("--------------------------------")

	// condition
	y := 1
	for y <= 5{
		fmt.Println(y)
		y++
	}
	fmt.Println("--------------------------------")
	
	// break statement
	k := 1
	for k <= 10{
		if k == 5 {break}
		fmt.Println(k)
		k++
	}
	fmt.Println("--------------------------------")
	
	// continue statement
	l := 0
	for l <= 10{
		l++
		if l == 5 {continue}
		fmt.Println(l)
	}


	// Switch Statements
	ans := 10

	// Regular Switch Statement
	switch ans {
		case 10:
			fmt.Println("Answer is 10")
		case 20:
			fmt.Println("Answer is 20")
		default:
			fmt.Println("Answer is not 10 or 20")
	}

	// Switch Statement with Multiple Cases
	switch ans {
		case 10, 20, 30:
			fmt.Println("Answer is 10, 20 or 30")
		default:
			fmt.Println("Answer is not 10, 20 or 30")
	}

	// Switch Statement with Expression
	switch {
		case ans > 10:
			fmt.Println("Answer is greater than 10")
		case ans < 10:
			fmt.Println("Answer is less than 10")
		default:
			fmt.Println("Answer is 10")
	}
}
