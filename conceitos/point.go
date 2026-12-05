package conceitos

import "fmt"

func Point() {
	fmt.Println("& -> address of variable\n * -> value of variable")
	fmt.Printf(" variable -> memory address -> value of variable\n")
	a := 10
	fmt.Printf(" a -> %p -> %d\n", &a, a)
	fmt.Println("if b <- &a, then b is a pointer to a")
	b := &a
	fmt.Printf(" b -> %p -> %d\n", b, *b)
	fmt.Println("if c <- *b, then c is a value of a")
	c := *b
	fmt.Printf(" c -> %p -> %d\n", &c, c)
	fmt.Println("if b <- &a, then b is a pointer to a, and if *b <- 20, then a is 20")
	*b = 20
	fmt.Printf(" a -> %p -> %d\n", &a, a)
}