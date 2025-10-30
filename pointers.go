package main

import (
	"fmt"
	"strings"
)

func examplePointers() {
	fmt.Println("📚 POINTERS IN GO")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Basic Pointers")
	x := 42
	fmt.Printf("Value of x: %d\n", x)
	fmt.Printf("Address of x: %p\n", &x)
	
	fmt.Println("\n2. Pointer Variable")
	ptr := &x
	fmt.Printf("Pointer stores address: %p\n", ptr)
	fmt.Printf("Dereferencing pointer: %d\n", *ptr)
	
	fmt.Println("\n3. Modifying Through Pointer")
	*ptr = 100
	fmt.Printf("x after modification: %d\n", x)
	
	fmt.Println("\n4. Zero Value of Pointer")
	var nullPtr *int
	fmt.Printf("Nil pointer: %v\n", nullPtr)
	
	fmt.Println("\n5. Creating Pointer with new()")
	numPtr := new(int)
	*numPtr = 50
	fmt.Printf("Value through new(): %d\n", *numPtr)
	
	fmt.Println("\n6. Pointers in Functions")
	value := 10
	fmt.Printf("Before: %d\n", value)
	modifyValue(value)
	fmt.Printf("After (by value): %d\n", value)
	modifyPointer(&value)
	fmt.Printf("After (by pointer): %d\n", value)
	
	fmt.Println("\n7. Pointers with Structs")
	type Point struct {
		X, Y int
	}
	
	p1 := Point{X: 1, Y: 2}
	pPtr := &p1
	pPtr.X = 10
	fmt.Printf("Point: %+v\n", p1)
	
	fmt.Println("\n8. Pointer to Slice")
	slice := []int{1, 2, 3}
	modifySlice(slice)
	fmt.Printf("Slice after modification: %v\n", slice)
	fmt.Println("Note: Slices are reference types, so they don't need pointers to be modified")
}

func modifyValue(n int) {
	n = 999
}

func modifyPointer(n *int) {
	*n = 999
}

func modifySlice(s []int) {
	s[0] = 999
}

