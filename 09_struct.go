package main

import "fmt"

type Point struct {
	x int16
	y int16

}

type Circle struct {
	radius float32
	*Point
}


type Student struct {
	name string
	grades []int32
	age int32
}


func (s Student) getAge() int32 {
	return s.age
}

func (s *Student) setAge(age int32){
	s.age = age
}

func (s Student) avgGrades() float32 {
	sum := int32(0)
	for _, grade := range s.grades {
		sum += grade
	}
	return float32(sum) / float32(len(s.grades))
}

func demo(){ 
	p1 := Point{-5, 7}
	p2 := Point{y: 1, x: 2}

	fmt.Println(p1.x, p1.y, p2.x, p2.y)


	p3 := Point{0, 0}
	fmt.Println(p3)
	changePoint(&p3)
	fmt.Println(p3)


	center := &Point{50, 100}
	circle := Circle{ 10, center}
	fmt.Println(circle, circle.Point)

		s1 := Student{name: "John", grades: []int32{90, 80, 70}, age: 20}
		fmt.Println(s1.getAge())
		s1.setAge(21)
		fmt.Println(s1.getAge())

		fmt.Println(s1.avgGrades())
		// s2 := Student{name: "Jane", grades: []int32{95, 85, 75}, age: 21}
		// s3 := Student{name: "Jim", grades: []int32{92, 82, 72}, age: 22}
		// s4 := Student{name: "Jill", grades: []int32{93, 83, 73}, age: 23}
		// s5 := Student{name: "Jack", grades: []int32{94, 84, 74}, age: 24}



}


func changePoint(pt *Point){
	// for the struct we don't need to do the dereference to change the value of the struct ref.
	pt.x = 10
	pt.y = 20
}
