package conceitos

import "fmt"

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	Salary float64
}
func (p Person) Greet() {
	fmt.Printf("Hello, my name is %s and I am %d years old\n", p.Name, p.Age)
}

func (p *Person) HaveBirthday() {
	p.Age++
	fmt.Printf("Happy birthday %s! You are now %d years old\n", p.Name, p.Age)
}

func Structs() {
	fmt.Println("Structs are a way to group related data together")
	fmt.Println("A struct is a collection of fields")
	fmt.Println("You can define methods on structs")
	fmt.Println("You can embed structs to create more complex data structures")

	p := Person{Name: "John", Age: 30}
	fmt.Printf("Person: %+v\n", p)
	p.Greet()
	p.HaveBirthday()

	e := Employee{
		Person: Person{Name: "Jane", Age: 25},
		Salary: 50000,
	}
	fmt.Printf("Employee: %+v\n", e)
	e.Greet()
}