package main

import "fmt"

func dataTypes(){


	// Variable Declaration

	// we should use the 'var' keyword to declare the variable. 
	// var [variable_name] [datatype] = [value]
	var obj string = "Mitul"
	fmt.Println(obj)

	// Short Declaration
	// we should use the ':' with '=' to declare the variable without using the 'var' keyword.
	// [variable_name] := [value]
	name3 := "Jane"
	fmt.Println(name3)


	// Implicit Type Declaration
	// When we don't explicitly declare the datatype of the variable, 
	// the compiler will automatically infer the datatype based on the value assigned to the variable.
	// [variable_name] = [value]
	var name = "Mitul"
	fmt.Println(name)

	// Explicit Type Declaration
	// When we explicitly declare the datatype of the variable, 
	// the compiler will not automatically infer the datatype based on the value assigned to the variable.
	// [variable_name] [datatype] = [value]
	var name2 string = "John"
	fmt.Println(name2)

	// Numbers

	// Integers 
	// by default, the value of the variable when not explicitly declared is 0.
	// Unsigned Integers (no negatives)
	// uint8 / byte (0-255)
	var number1 uint8 = 2
	fmt.Println(number1)
	// uint16 (0-65535)
	var number2 uint16 = 65500
	fmt.Println(number2)
	// uint32 (0-4294967295)
	var number3 uint32 = 429443532
	fmt.Println(number3)
	// uint64 (0-18446744073709551615)
	var number4 uint64 = 184467446569551615
	fmt.Println(number4)

	// Signed Integers (can be negative)
	// int8 (128 to 127)
	var number5 int8 = -128
	fmt.Println(number5)
	// int16 (-32768 to 32767)
	var number6 int16 = -32768
	fmt.Println(number6)
	// int32/rune (UTF-8 code point) (-2147483648 to 2147483647)
	var number7 int32 = -2147483648
	fmt.Println(number7)
	// int64 (-9223372036854775808 to 9223372036854775807)
	var number8 int64 = -9223372036854775808
	fmt.Println(number8)

	// 3 Machine Dependent Types
	// uint (32 or 64 bits)
	var number9 uint = 4294967295
	fmt.Println(number9)	
	// int (same size as uint)
	var number10 int = -2147483648
	fmt.Println(number10)
	// uintptr (an unsigned integer to store the uninterpreted bits of a pointer value)
	var number11 uintptr = 4294967295
	fmt.Println(number11)

	// Floating Point Numbers
	// by default, the value of the variable when not explicitly declared is 0.
	// Float
	// float32 (1.18x10^-38 to 3.4x10^38)
	var number12 float32 = 1.18e-38
	fmt.Println(number12)
	// float64 (2.23x10^-308 to 1.80x10^308)
	var number13 float64 = 2.23e-308
	fmt.Println(number13)

	// Complex (Imaginary Parts)
	// complex64 (1.18x10^-38 to 3.4x10^38)
	var number14 complex64 = 1.18e-38 + 1.18e-38i
	fmt.Println(number14)
	// complex128 (2.23x10^-308 to 1.80x10^308)
	var number15 complex128 = 2.23e-308 + 2.23e-308i
	fmt.Println(number15)

	// Boolean
	// by default, the value of the variable when not explicitly declared is false.
	// bool (true or false)
	// true or false
	var isStudent bool = true
	fmt.Println(isStudent)	
	// true or false
	var isStudent2 bool = false
	fmt.Println(isStudent2)

	// Runes
	// by default, the value of the variable when not explicitly declared is 0.
	// rune (UTF-8 code point)
	var character rune = 'ह'
	fmt.Println(character)

	// String
	// by default, the value of the variable when not explicitly declared is an empty string.
	// string (a sequence of characters)
	var message string = "Hello, World!"
	fmt.Println(message)
}