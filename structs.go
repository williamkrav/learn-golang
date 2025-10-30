package main

import (
	"fmt"
	"strings"
)

type Person struct {
	Name string
	Age  int
	Email string
}

func (p Person) Introduce() {
	fmt.Printf("Hi, I'm %s, %d years old. Email: %s\n", p.Name, p.Age, p.Email)
}

func (p *Person) HaveBirthday() {
	p.Age++
	fmt.Printf("%s is now %d years old!\n", p.Name, p.Age)
}

type Employee struct {
	Person
	EmployeeID int
	Department string
}

func (e Employee) Work() {
	fmt.Printf("%s is working in %s department\n", e.Name, e.Department)
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func NewPerson(name string, age int, email string) *Person {
	return &Person{
		Name: name,
		Age: age,
		Email: email,
	}
}

func exampleStructs() {
	fmt.Println("📚 STRUCTS & METHODS (OOP in Go)")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Creating a Struct")
	person1 := Person{
		Name: "Alice",
		Age: 30,
		Email: "alice@example.com",
	}
	fmt.Printf("%+v\n", person1)
	
	fmt.Println("\n2. Method with Value Receiver")
	person1.Introduce()
	
	fmt.Println("\n3. Method with Pointer Receiver (Modifies Original)")
	person1.HaveBirthday()
	person1.HaveBirthday()
	
	fmt.Println("\n4. Constructor Function")
	person2 := NewPerson("Bob", 25, "bob@example.com")
	person2.Introduce()
	
	fmt.Println("\n5. Embedded Structs (Composition)")
	emp := Employee{
		Person: Person{
			Name: "Charlie",
			Age: 28,
			Email: "charlie@company.com",
		},
		EmployeeID: 12345,
		Department: "Engineering",
	}
	emp.Introduce()
	emp.Work()
	
	fmt.Println("\n6. Struct with Methods (Rectangle Example)")
	rect := Rectangle{Width: 10, Height: 5}
	fmt.Printf("Rectangle: %+v\n", rect)
	fmt.Printf("Area: %.2f\n", rect.Area())
	fmt.Printf("Perimeter: %.2f\n", rect.Perimeter())
	
	fmt.Println("\n7. Anonymous Structs")
	config := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("Config: %+v\n", config)
}

