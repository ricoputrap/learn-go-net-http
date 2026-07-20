package main

import "fmt"

func pointerExploration() {
	var age int
	age = 42
	fmt.Printf("age: %d \n", age)

	// declaring a variable as a pointer
	var pointer *int
	fmt.Printf("age's pointer: %d \n", &age)
	pointer = &age

	// dereferencing: accessing a value of a variable through its pointer
	fmt.Printf("value of age's pointer: %d \n", *pointer)

	// assiging/updating the value of a variable through its pointer
	*pointer = 21
	fmt.Printf("updated value of age's pointer: %d \n", *pointer)
	fmt.Printf("updated value of age: %d \n", age)
}
