package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

func exampleDeferPanicRecover() {
	fmt.Println("📚 DEFER, PANIC & RECOVER")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Defer Basics")
	fmt.Println("Start")
	defer fmt.Println("Deferred 1")
	defer fmt.Println("Deferred 2")
	defer fmt.Println("Deferred 3")
	fmt.Println("End")
	fmt.Println("(Deferred functions execute in LIFO order)")
	
	fmt.Println("\n2. Defer with Function Arguments")
	x := 10
	defer fmt.Println("Deferred x:", x)
	x = 20
	fmt.Println("Current x:", x)
	
	fmt.Println("\n3. Defer for Cleanup")
	fmt.Println("Opening file...")
	defer fmt.Println("Closing file...")
	fmt.Println("Processing file...")
	
	fmt.Println("\n4. Panic")
	defer func() {
		fmt.Println("This defer runs even after panic")
	}()
	
	safePanic := func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovered from panic: %v\n", r)
			}
		}()
		
		fmt.Println("About to panic...")
		panic("something went wrong!")
		fmt.Println("This will never print")
	}
	
	safePanic()
	fmt.Println("Program continues after recovery")
	
	fmt.Println("\n5. Recover Example")
	result := divideSimple(10, 0)
	fmt.Printf("Division result: %d\n", result)
	
	result = divideSimple(10, 2)
	fmt.Printf("Division result: %d\n", result)
}

func divideSimple(a, b int) (result int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered in divide: %v\n", r)
			result = 0
		}
	}()
	
	if b == 0 {
		panic("division by zero")
	}
	
	return a / b
}

func exampleErrorHandling() {
	fmt.Println("📚 ERROR HANDLING")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Basic Error Handling")
	result, err := divideWithError(10, 2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Result: %d\n", result)
	}
	
	fmt.Println("\n2. Error Case")
	result, err = divideWithError(10, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Result: %d\n", result)
	}
	
	fmt.Println("\n3. Custom Errors")
	user, err := getUser(-1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("User: %+v\n", user)
	}
	
	fmt.Println("\n4. Error Wrapping (Go 1.13+)")
	err = processData()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	
	fmt.Println("\n5. Custom Error Types")
	err = validateAge(-5)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("Field: %s, Value: %v\n", validationErr.Field, validationErr.Value)
		}
	}
	
	fmt.Println("\n6. Error Checking")
	err = saveFile("test.txt")
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fmt.Println("File not found!")
		} else {
			fmt.Printf("Other error: %v\n", err)
		}
	}
}

func divideWithError(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func getUser(id int) (string, error) {
	if id < 0 {
		return "", fmt.Errorf("invalid user id: %d", id)
	}
	return fmt.Sprintf("User_%d", id), nil
}

func processData() error {
	err := errors.New("database connection failed")
	return fmt.Errorf("failed to process data: %w", err)
}

type ValidationError struct {
	Field string
	Value interface{}
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Msg)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{
			Field: "age",
			Value: age,
			Msg:   "age cannot be negative",
		}
	}
	return nil
}

var ErrNotFound = errors.New("not found")

func saveFile(filename string) error {
	return fmt.Errorf("save failed: %w", ErrNotFound)
}

func exampleGenerics() {
	fmt.Println("📚 GENERICS (Go 1.18+)")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Generic Function")
	fmt.Printf("Min of 3 and 5: %d\n", Min(3, 5))
	fmt.Printf("Min of 3.14 and 2.71: %.2f\n", Min(3.14, 2.71))
	fmt.Printf("Min of 'b' and 'a': %c\n", Min('b', 'a'))
	
	fmt.Println("\n2. Generic Slice Function")
	intSlice := []int{1, 2, 3, 4, 5}
	fmt.Printf("Index of 3: %d\n", IndexOf(intSlice, 3))
	
	stringSlice := []string{"apple", "banana", "orange"}
	fmt.Printf("Index of 'banana': %d\n", IndexOf(stringSlice, "banana"))
	
	fmt.Println("\n3. Generic Map Function")
	doubled := Map(intSlice, func(x int) int { return x * 2 })
	fmt.Printf("Doubled: %v\n", doubled)
	
	lengths := Map(stringSlice, func(s string) int { return len(s) })
	fmt.Printf("Lengths: %v\n", lengths)
	
	fmt.Println("\n4. Generic Stack")
	intStack := NewGenericStack[int]()
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)
	
	fmt.Print("Popping: ")
	for !intStack.IsEmpty() {
		val, _ := intStack.Pop()
		fmt.Printf("%d ", val)
	}
	fmt.Println()
	
	stringStack := NewGenericStack[string]()
	stringStack.Push("hello")
	stringStack.Push("world")
	
	fmt.Print("Popping: ")
	for !stringStack.IsEmpty() {
		val, _ := stringStack.Pop()
		fmt.Printf("%s ", val)
	}
	fmt.Println()
	
	fmt.Println("\n5. Generic Constraints")
	fmt.Printf("Sum of ints: %d\n", Sum([]int{1, 2, 3, 4, 5}))
	fmt.Printf("Sum of floats: %.2f\n", Sum([]float64{1.1, 2.2, 3.3}))
}

type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

func Min[T Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func IndexOf[T comparable](slice []T, target T) int {
	for i, v := range slice {
		if v == target {
			return i
		}
	}
	return -1
}

func Map[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

type GenericStack[T any] struct {
	items []T
}

func NewGenericStack[T any]() *GenericStack[T] {
	return &GenericStack[T]{
		items: make([]T, 0),
	}
}

func (s *GenericStack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *GenericStack[T]) Pop() (T, bool) {
	if s.IsEmpty() {
		var zero T
		return zero, false
	}
	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]
	return item, true
}

func (s *GenericStack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](numbers []T) T {
	var sum T
	for _, n := range numbers {
		sum += n
	}
	return sum
}

func exampleContext() {
	fmt.Println("📚 CONTEXT PACKAGE")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Context with Timeout")
	ctx1, cancel1 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel1()
	
	go func() {
		select {
		case <-time.After(3 * time.Second):
			fmt.Println("Operation completed")
		case <-ctx1.Done():
			fmt.Println("Context cancelled:", ctx1.Err())
		}
	}()
	
	time.Sleep(2500 * time.Millisecond)
	
	fmt.Println("\n2. Context with Cancel")
	ctx2, cancel2 := context.WithCancel(context.Background())
	
	go func() {
		for {
			select {
			case <-ctx2.Done():
				fmt.Println("Worker stopped:", ctx2.Err())
				return
			default:
				fmt.Println("Working...")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()
	
	time.Sleep(600 * time.Millisecond)
	cancel2()
	time.Sleep(100 * time.Millisecond)
	
	fmt.Println("\n3. Context with Values")
	type key string
	const userKey key = "user"
	
	ctx3 := context.WithValue(context.Background(), userKey, "Alice")
	
	printUser := func(ctx context.Context) {
		if user, ok := ctx.Value(userKey).(string); ok {
			fmt.Printf("User from context: %s\n", user)
		} else {
			fmt.Println("No user in context")
		}
	}
	
	printUser(ctx3)
	printUser(context.Background())
	
	fmt.Println("\n4. Context with Deadline")
	deadline := time.Now().Add(1 * time.Second)
	ctx4, cancel4 := context.WithDeadline(context.Background(), deadline)
	defer cancel4()
	
	select {
	case <-time.After(2 * time.Second):
		fmt.Println("Operation completed")
	case <-ctx4.Done():
		fmt.Println("Deadline exceeded:", ctx4.Err())
	}
}

func exampleWorkerPool() {
	fmt.Println("📚 WORKER POOL PATTERN")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Basic Worker Pool")
	
	numWorkers := 3
	numJobs := 10
	
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)
	
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}
	
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)
	
	for a := 1; a <= numJobs; a++ {
		<-results
	}
	
	fmt.Println("\n2. Worker Pool with WaitGroup")
	jobs2 := make(chan Job, 10)
	var wg sync.WaitGroup
	
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go workerWithWaitGroup(w, jobs2, &wg)
	}
	
	for i := 1; i <= 10; i++ {
		jobs2 <- Job{ID: i, Data: fmt.Sprintf("Task %d", i)}
	}
	close(jobs2)
	
	wg.Wait()
	fmt.Println("All jobs completed")
	
	fmt.Println("\n3. Worker Pool with Context")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	
	jobs3 := make(chan int)
	
	for w := 1; w <= 2; w++ {
		go workerWithContext(ctx, w, jobs3)
	}
	
	go func() {
		for i := 1; i <= 20; i++ {
			select {
			case jobs3 <- i:
			case <-ctx.Done():
				close(jobs3)
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
		close(jobs3)
	}()
	
	time.Sleep(3 * time.Second)
	fmt.Println("Worker pool stopped")
}

func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, j)
		time.Sleep(100 * time.Millisecond)
		results <- j * 2
	}
}

type Job struct {
	ID   int
	Data string
}

func workerWithWaitGroup(id int, jobs <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d processing %s\n", id, job.Data)
		time.Sleep(100 * time.Millisecond)
	}
}

func workerWithContext(ctx context.Context, id int, jobs <-chan int) {
	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("Worker %d: channel closed\n", id)
				return
			}
			fmt.Printf("Worker %d processing job %d\n", id, job)
			time.Sleep(100 * time.Millisecond)
		case <-ctx.Done():
			fmt.Printf("Worker %d: context cancelled\n", id)
			return
		}
	}
}

