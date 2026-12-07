package main

import (
	"fmt"
	"learn/teste1/conceitos"
)
func main() {
	fmt.Println("Hello, World!")
	// variaveis
	var name string = "John"
	age := 30
	const isStudent bool = true
	salario := 2.34

	fmt.Printf("Name: %s e %T \n", name, name)
	fmt.Printf("Age: %d e %T\n", age, age)
	fmt.Printf("Is Student: %t e %T \n", isStudent, isStudent)
	fmt.Printf("Salary: %.2f e %T\n", salario, salario)
	conceitos.Point()
	conceitos.Structs()
	conceitos.Goroutines()
	conceitos.Arrays()
}