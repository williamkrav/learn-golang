package main

import (
	"fmt"
	"math"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Triangle struct {
	Base   float64
	Height float64
	Side1  float64
	Side2  float64
	Side3  float64
}

func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func (t Triangle) Perimeter() float64 {
	return t.Side1 + t.Side2 + t.Side3
}

func printShapeInfo(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

type Writer interface {
	Write(data string) error
}

type ConsoleWriter struct{}

func (cw ConsoleWriter) Write(data string) error {
	fmt.Println("Writing to console:", data)
	return nil
}

type FileWriter struct {
	Filename string
}

func (fw FileWriter) Write(data string) error {
	fmt.Printf("Writing to file '%s': %s\n", fw.Filename, data)
	return nil
}

func exampleInterfaces() {
	fmt.Println("📚 INTERFACES IN GO")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Interface Basics")
	fmt.Println("Interfaces define behavior (methods) without implementation")
	
	fmt.Println("\n2. Circle implements Shape")
	circle := Circle{Radius: 5}
	fmt.Printf("Circle with radius %.2f:\n", circle.Radius)
	printShapeInfo(circle)
	
	fmt.Println("\n3. Triangle implements Shape")
	triangle := Triangle{
		Base: 6,
		Height: 4,
		Side1: 3,
		Side2: 4,
		Side3: 5,
	}
	fmt.Println("Triangle:")
	printShapeInfo(triangle)
	
	fmt.Println("\n4. Interface as Function Parameter")
	shapes := []Shape{circle, triangle}
	for i, shape := range shapes {
		fmt.Printf("Shape %d: ", i+1)
		printShapeInfo(shape)
	}
	
	fmt.Println("\n5. Empty Interface (interface{})")
	var anything interface{}
	anything = 42
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)
	anything = "hello"
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)
	
	fmt.Println("\n6. Type Assertions")
	var i interface{} = "hello"
	s, ok := i.(string)
	fmt.Printf("Value: %s, OK: %v\n", s, ok)
	
	f, ok := i.(float64)
	fmt.Printf("Value: %f, OK: %v\n", f, ok)
	
	fmt.Println("\n7. Type Switch")
	describe := func(i interface{}) {
		switch v := i.(type) {
		case int:
			fmt.Printf("Integer: %d\n", v)
		case string:
			fmt.Printf("String: %s\n", v)
		case bool:
			fmt.Printf("Boolean: %v\n", v)
		default:
			fmt.Printf("Unknown type: %T\n", v)
		}
	}
	
	describe(42)
	describe("hello")
	describe(true)
	describe(3.14)
	
	fmt.Println("\n8. Multiple Implementations")
	writers := []Writer{
		ConsoleWriter{},
		FileWriter{Filename: "output.txt"},
	}
	
	for _, writer := range writers {
		writer.Write("Hello, World!")
	}
}

