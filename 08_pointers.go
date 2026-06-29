package main

import "fmt"

func pointers(){
	// while we create the new variable from the existing variables, 
	// it do create the new variable with the copy of the value of existing variable. 
	// so, while updating the value of the new variable the existing do not change. 
	var x int = 5
	y := x
	y = 7
	fmt.Println(x, y)


	// for the slice and maps when we do create the new slice or map from the existing slice or maps
	// it do create the reference instead of creating the new variable. 
	// so, while we update the values of the new variable the existing also changes.
	// it uses pointer to the existing variable. 
	var sl1 []int32 = []int32{1,2,3,4,5}
	sl2 := sl1
	sl2[0] = 10
	sl1[0] = 20
	fmt.Println(sl1, sl2)


	// for the arrays when we do create the new array from the existing array, 
	// it do create the new array with the copy of the values of the existing array. 
	// so, while updating the values of the new array the existing does not change. 
	// it uses the value of the existing array. 
	arr1 := [2]int32{1,2}
	// if we create the slice from the array, the slice use pointer so when updated values of the array, slice also changes. 
	sl3 := arr1[:]
	arr2 := arr1
	arr2[0] = 10
	arr1[0] = 20
	fmt.Println(arr1, arr2, sl3)

	// ---[ Pointers ]---
	// & - address operator (address of the variable)
	// * - dereference operator (value of the variable at the address)
	
	k := 10
	l := &k
	m := l
	for i := 0; i < k; i++{
		if(i == 5) { *m = 5}
		fmt.Println(i, k, *l, *m)
	}

	// passing the pointer/reference to the function
	name := "Mitul"
	fmt.Println(name)
	changeValue(&name)
	fmt.Println(name)

	var pointer *string = &name
	fmt.Println(pointer, *pointer)
	
	// pointer to the pointer
	pp := &pointer
	fmt.Println(pp, *pp, **pp)

	// using the pointer with array
	arr := [3]string{"a", "b", "c"}
	c := &arr
	p := &arr[1]
	c[0] = "k"
	*p = "d"
	fmt.Println(*p, arr, c)


	
}

func changeValue(str *string) {
	*str = "Hello, World!"
}
