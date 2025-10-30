package main

import (
	"fmt"
	"strings"
)

func exampleMaps() {
	fmt.Println("📚 MAPS IN GO")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Creating Maps")
	ages := make(map[string]int)
	ages["Alice"] = 30
	ages["Bob"] = 25
	ages["Charlie"] = 35
	fmt.Printf("Ages: %v\n", ages)
	
	fmt.Println("\n2. Map Literal")
	scores := map[string]int{
		"Math": 95,
		"Science": 87,
		"English": 92,
	}
	fmt.Printf("Scores: %v\n", scores)
	
	fmt.Println("\n3. Accessing Values")
	fmt.Printf("Math score: %d\n", scores["Math"])
	
	fmt.Println("\n4. Checking if Key Exists")
	if score, exists := scores["History"]; exists {
		fmt.Printf("History score: %d\n", score)
	} else {
		fmt.Println("History score not found")
	}
	
	fmt.Println("\n5. Iterating Over Maps")
	for subject, score := range scores {
		fmt.Printf("%s: %d\n", subject, score)
	}
	
	fmt.Println("\n6. Deleting from Map")
	delete(scores, "English")
	fmt.Printf("After deletion: %v\n", scores)
	
	fmt.Println("\n7. Map Length")
	fmt.Printf("Number of subjects: %d\n", len(scores))
	
	fmt.Println("\n8. Nested Maps")
	students := map[string]map[string]int{
		"Alice": {"Math": 95, "Science": 87},
		"Bob": {"Math": 82, "Science": 91},
	}
	fmt.Printf("Alice's Math score: %d\n", students["Alice"]["Math"])
}

type Set struct {
	data map[string]bool
}

func NewSet() *Set {
	return &Set{
		data: make(map[string]bool),
	}
}

func (s *Set) Add(item string) {
	s.data[item] = true
}

func (s *Set) Remove(item string) {
	delete(s.data, item)
}

func (s *Set) Contains(item string) bool {
	return s.data[item]
}

func (s *Set) Size() int {
	return len(s.data)
}

func (s *Set) Items() []string {
	items := make([]string, 0, len(s.data))
	for item := range s.data {
		items = append(items, item)
	}
	return items
}

func exampleSets() {
	fmt.Println("📚 SETS (using Maps)")
	fmt.Println(strings.Repeat("-", 60))
	fmt.Println("Go doesn't have a built-in Set type, but we can use maps!")
	
	fmt.Println("\n1. Creating a Set")
	set := NewSet()
	
	fmt.Println("\n2. Adding Elements")
	set.Add("apple")
	set.Add("banana")
	set.Add("orange")
	set.Add("apple")
	fmt.Printf("Set items: %v\n", set.Items())
	fmt.Printf("Size: %d\n", set.Size())
	
	fmt.Println("\n3. Checking Membership")
	fmt.Printf("Contains 'banana': %v\n", set.Contains("banana"))
	fmt.Printf("Contains 'grape': %v\n", set.Contains("grape"))
	
	fmt.Println("\n4. Removing Elements")
	set.Remove("banana")
	fmt.Printf("After removing banana: %v\n", set.Items())
	
	fmt.Println("\n5. Simple Set Operations")
	set1 := map[string]bool{"a": true, "b": true, "c": true}
	set2 := map[string]bool{"b": true, "c": true, "d": true}
	
	fmt.Println("\nUnion:")
	union := make(map[string]bool)
	for k := range set1 {
		union[k] = true
	}
	for k := range set2 {
		union[k] = true
	}
	fmt.Printf("%v\n", getKeys(union))
	
	fmt.Println("\nIntersection:")
	intersection := make(map[string]bool)
	for k := range set1 {
		if set2[k] {
			intersection[k] = true
		}
	}
	fmt.Printf("%v\n", getKeys(intersection))
}

func getKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

type Stack struct {
	items []interface{}
}

func NewStack() *Stack {
	return &Stack{
		items: make([]interface{}, 0),
	}
}

func (s *Stack) Push(item interface{}) {
	s.items = append(s.items, item)
}

func (s *Stack) Pop() (interface{}, bool) {
	if s.IsEmpty() {
		return nil, false
	}
	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]
	return item, true
}

func (s *Stack) Peek() (interface{}, bool) {
	if s.IsEmpty() {
		return nil, false
	}
	return s.items[len(s.items)-1], true
}

func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack) Size() int {
	return len(s.items)
}

func exampleStacks() {
	fmt.Println("📚 STACKS (LIFO - Last In First Out)")
	fmt.Println(strings.Repeat("-", 60))
	
	stack := NewStack()
	
	fmt.Println("\n1. Pushing Elements")
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)
	stack.Push("hello")
	fmt.Printf("Stack size: %d\n", stack.Size())
	
	fmt.Println("\n2. Peeking (Top Element)")
	if top, ok := stack.Peek(); ok {
		fmt.Printf("Top element: %v\n", top)
	}
	
	fmt.Println("\n3. Popping Elements")
	for !stack.IsEmpty() {
		if item, ok := stack.Pop(); ok {
			fmt.Printf("Popped: %v (remaining: %d)\n", item, stack.Size())
		}
	}
	
	fmt.Println("\n4. Popping from Empty Stack")
	if _, ok := stack.Pop(); !ok {
		fmt.Println("Cannot pop from empty stack")
	}
}

type Queue struct {
	items []interface{}
}

func NewQueue() *Queue {
	return &Queue{
		items: make([]interface{}, 0),
	}
}

func (q *Queue) Enqueue(item interface{}) {
	q.items = append(q.items, item)
}

func (q *Queue) Dequeue() (interface{}, bool) {
	if q.IsEmpty() {
		return nil, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

func (q *Queue) Peek() (interface{}, bool) {
	if q.IsEmpty() {
		return nil, false
	}
	return q.items[0], true
}

func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

func (q *Queue) Size() int {
	return len(q.items)
}

func exampleQueues() {
	fmt.Println("📚 QUEUES (FIFO - First In First Out)")
	fmt.Println(strings.Repeat("-", 60))
	
	queue := NewQueue()
	
	fmt.Println("\n1. Enqueueing Elements")
	queue.Enqueue("first")
	queue.Enqueue("second")
	queue.Enqueue("third")
	queue.Enqueue(42)
	fmt.Printf("Queue size: %d\n", queue.Size())
	
	fmt.Println("\n2. Peeking (Front Element)")
	if front, ok := queue.Peek(); ok {
		fmt.Printf("Front element: %v\n", front)
	}
	
	fmt.Println("\n3. Dequeueing Elements")
	for !queue.IsEmpty() {
		if item, ok := queue.Dequeue(); ok {
			fmt.Printf("Dequeued: %v (remaining: %d)\n", item, queue.Size())
		}
	}
	
	fmt.Println("\n4. Dequeueing from Empty Queue")
	if _, ok := queue.Dequeue(); !ok {
		fmt.Println("Cannot dequeue from empty queue")
	}
}

func exampleSlices() {
	fmt.Println("📚 SLICES & ARRAYS")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Arrays (Fixed Size)")
	var arr [5]int
	arr[0] = 1
	arr[1] = 2
	fmt.Printf("Array: %v (length: %d)\n", arr, len(arr))
	
	fmt.Println("\n2. Array Literal")
	fruits := [3]string{"apple", "banana", "orange"}
	fmt.Printf("Fruits: %v\n", fruits)
	
	fmt.Println("\n3. Slices (Dynamic Size)")
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Printf("Slice: %v (length: %d, capacity: %d)\n", numbers, len(numbers), cap(numbers))
	
	fmt.Println("\n4. Making Slices")
	slice := make([]int, 3, 5)
	fmt.Printf("Made slice: %v (length: %d, capacity: %d)\n", slice, len(slice), cap(slice))
	
	fmt.Println("\n5. Appending to Slices")
	numbers = append(numbers, 6, 7, 8)
	fmt.Printf("After append: %v (length: %d, capacity: %d)\n", numbers, len(numbers), cap(numbers))
	
	fmt.Println("\n6. Slice Operations")
	fmt.Printf("First 3: %v\n", numbers[:3])
	fmt.Printf("Last 3: %v\n", numbers[len(numbers)-3:])
	fmt.Printf("Middle: %v\n", numbers[2:5])
	
	fmt.Println("\n7. Copying Slices")
	copied := make([]int, len(numbers))
	copy(copied, numbers)
	fmt.Printf("Copied: %v\n", copied)
	
	fmt.Println("\n8. Iterating Over Slices")
	for i, num := range numbers {
		fmt.Printf("Index %d: %d\n", i, num)
	}
	
	fmt.Println("\n9. Removing Element from Slice")
	indexToRemove := 2
	numbers = append(numbers[:indexToRemove], numbers[indexToRemove+1:]...)
	fmt.Printf("After removal: %v\n", numbers)
}

