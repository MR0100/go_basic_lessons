package main

import "fmt"


type Animal interface {
	makeSound() string
}

type Cat struct {}

type Dog struct {}

func (c Cat) makeSound() string {
	return "Meow"
}

func (d Dog) makeSound() string {
	return "Woof"
}

func interfaceDemos(){
		animals := []Animal{Cat{}, Dog{}}
	for _, animal := range animals {
		fmt.Println("Animal says: ", animal.makeSound())
	}
}