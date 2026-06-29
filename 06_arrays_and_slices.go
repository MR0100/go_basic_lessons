package main

import "fmt"


func arraysAndSlices(){
	// ---[ Arrays ]---
	// Arrays are fixed-size collections of elements of the same type.

	// for the arrays the memory stores the pointer to the first element of the array and the length of the array. 
	// while accessing the elements from array, the compiler adds the offset to the pointer to the first element of the array.
	// hence the time complexity of accessing the elements from the array is O(1).
	// while inserting or deleting the elements from the array, the compiler has to shift the elements to the right or left.
	// hence the time complexity of inserting or deleting the elements from the array is O(n) where n is the length of the array.

	var arr [5]int32
	arr[0] = 'M'
	arr[1] = 'i'
	arr[2] = 't'
	arr[3] = 'u'
	arr[4] = 'l'

	arr = [5]int32{'M', 'i', 't', 'u', 'l'}
	arr = [5]int32{1, 2, 3, 4, 5}

	fmt.Println(arr)
	fmt.Println(len(arr))

	arr2 := [5]string{"Dart", "Go", "Java", "Python", "Rust"}
	fmt.Println(arr2)
	fmt.Println(len(arr2))

	// For Loop with all the elements of the array
	for i, value := range arr2 {
		fmt.Println(i, value)
	}

	// 2D Arrays
	twoDarr := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	for i, v1 := range twoDarr{ 
		for j, v2 := range v1{
			fmt.Println(i, j, v2)
		}
	}

	// 3D Arrays
	threeDarr := [3][3][3]int{{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, {{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, {{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}}
	for i, v1 := range threeDarr{ 
		for j, v2 := range v1{
			for k, v3 := range v2{
				fmt.Println(i, j, k, v3)
			}
		}
	}

	// ---[ Slices ]---
	sarr := [5]int32{1,2,3,4,5}
	var s []int32 = sarr[:]
	fmt.Println(s)

		var a []int32 = []int32{1,2,3,4,5}
	fmt.Println(a)
	fmt.Println("len", len(a))
	fmt.Println("cap",cap(a))
	a = append(a, 6)
	fmt.Println(a)
	fmt.Println("len", len(a))
	fmt.Println("cap", cap(a))
	a = append(a, 7)
	fmt.Println(a)
	fmt.Println("len", len(a))
	fmt.Println("cap", cap(a))


	b := make([]int32, 5)
	fmt.Println(b)

	sl := []string{"dart", "go", "java", "python", "rust"}
	
	// Range: is a keyword in Go that is used to iterate over a slice, array or map.
	for i, v := range sl {
		fmt.Println(i+ 1, v)
	}

	// Iterate over the slice using the index and the regular for loop.
	for i := 0; i < len(sl); i++ {
		fmt.Println(i+ 1, sl[i])
	}


	k := []int8{1,3,4,56,7,12,4,6}

	for i, v := range k {
		for _, v2 := range k[i+1:]{
			if v == v2 {
				fmt.Println(v)
			}
		}
	}

	// ---[ Maps ]---
		var mp map[string]int = map[string]int {
		"go": 2,
		"rust": 5,
		"java": 3,
		"dart": 1, 
		"python": 4,
	}

	fmt.Println(mp)
	mp1 := make(map[int]string)
	mp1[1] = "go"

	key, ok := mp1[2]
	fmt.Println(key, ok)

	fmt.Println(mp1)
}
