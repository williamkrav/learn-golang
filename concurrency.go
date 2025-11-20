package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

func exampleGoroutines() {
	fmt.Println("📚 GOROUTINES")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Simple Goroutine")
	go func() {
		fmt.Println("Hello from goroutine!")
	}()
	time.Sleep(100 * time.Millisecond)
	
	fmt.Println("\n2. Multiple Goroutines")
	for i := 1; i <= 5; i++ {
		go func(id int) {
			fmt.Printf("Goroutine %d executing\n", id)
		}(i)
	}
	time.Sleep(100 * time.Millisecond)
	
	fmt.Println("\n3. Goroutine with Function")
	go printNumbers("A")
	go printNumbers("B")
	time.Sleep(500 * time.Millisecond)
	
	fmt.Println("\n4. Anonymous Goroutine with Closure")
	message := "Hello"
	go func() {
		fmt.Printf("Message: %s\n", message)
	}()
	time.Sleep(100 * time.Millisecond)
}

func printNumbers(prefix string) {
	for i := 1; i <= 3; i++ {
		fmt.Printf("%s: %d\n", prefix, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func exampleBufferedChannels() {
	fmt.Println("📚 BUFFERED CHANNELS")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Creating Buffered Channel")
	ch := make(chan int, 3)
	fmt.Printf("Channel capacity: %d\n", cap(ch))
	
	fmt.Println("\n2. Sending Without Blocking")
	ch <- 1
	ch <- 2
	ch <- 3
	fmt.Println("Sent 3 values (buffer is full now)")
	
	fmt.Println("\n3. Receiving Values")
	fmt.Printf("Received: %d\n", <-ch)
	fmt.Printf("Received: %d\n", <-ch)
	fmt.Printf("Received: %d\n", <-ch)
	
	fmt.Println("\n4. Buffered Channel with Goroutines")
	jobs := make(chan int, 5)
	results := make(chan int, 5)
	
	go func() {
		for j := 1; j <= 5; j++ {
			jobs <- j
		}
		close(jobs)
	}()
	
	go func() {
		for j := range jobs {
			results <- j * 2
		}
		close(results)
	}()
	
	for result := range results {
		fmt.Printf("Result: %d\n", result)
	}
	
	fmt.Println("\n5. Checking Channel State")
	statusCh := make(chan string, 2)
	statusCh <- "message 1"
	fmt.Printf("Channel length: %d, capacity: %d\n", len(statusCh), cap(statusCh))
	statusCh <- "message 2"
	fmt.Printf("Channel length: %d, capacity: %d\n", len(statusCh), cap(statusCh))
	<-statusCh
	fmt.Printf("Channel length: %d, capacity: %d\n", len(statusCh), cap(statusCh))
}

func exampleUnbufferedChannels() {
	fmt.Println("📚 UNBUFFERED CHANNELS")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Basic Unbuffered Channel")
	ch := make(chan string)
	
	go func() {
		ch <- "Hello from goroutine!"
	}()
	
	msg := <-ch
	fmt.Printf("Received: %s\n", msg)
	
	fmt.Println("\n2. Synchronization with Unbuffered Channel")
	done := make(chan bool)
	
	go func() {
		fmt.Println("Working...")
		time.Sleep(200 * time.Millisecond)
		fmt.Println("Done!")
		done <- true
	}()
	
	<-done
	fmt.Println("Main received done signal")
	
	fmt.Println("\n3. Bidirectional Communication")
	nums := make(chan int)
	squares := make(chan int)
	
	go func() {
		for i := 1; i <= 5; i++ {
			nums <- i
		}
		close(nums)
	}()
	
	go func() {
		for n := range nums {
			squares <- n * n
		}
		close(squares)
	}()
	
	for sq := range squares {
		fmt.Printf("Square: %d\n", sq)
	}
	
	fmt.Println("\n4. Channel Direction")
	pinger := make(chan string)
	ponger := make(chan string)
	
	go ping(pinger)
	go pong(pinger, ponger)
	
	fmt.Println(<-ponger)
}

func ping(pings chan<- string) {
	pings <- "ping"
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg + " pong"
}

func exampleChannelSelect() {
	fmt.Println("📚 CHANNEL SELECT STATEMENT")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Basic Select")
	ch1 := make(chan string)
	ch2 := make(chan string)
	
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from channel 1"
	}()
	
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "from channel 2"
	}()
	
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Printf("Received: %s\n", msg1)
		case msg2 := <-ch2:
			fmt.Printf("Received: %s\n", msg2)
		}
	}
	
	fmt.Println("\n2. Select with Default")
	messages := make(chan string)
	// signals := make(chan bool)
	
	select {
	case msg := <-messages:
		fmt.Println("Received message:", msg)
	default:
		fmt.Println("No message received (non-blocking)")
	}
	
	msg := "hi"
	select {
	case messages <- msg:
		fmt.Println("Sent message:", msg)
	default:
		fmt.Println("No message sent (non-blocking)")
	}
	
	fmt.Println("\n3. Select with Timeout")
	timeout := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		timeout <- "result"
	}()
	
	select {
	case res := <-timeout:
		fmt.Println("Received:", res)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Timeout! Operation took too long")
	}
	
	fmt.Println("\n4. Non-blocking Channel Operations")
	messages2 := make(chan string, 1)
	signals2 := make(chan bool, 1)
	
	select {
	case msg := <-messages2:
		fmt.Println("Received:", msg)
	default:
		fmt.Println("No message available")
	}
	
	msg2 := "hello"
	select {
	case messages2 <- msg2:
		fmt.Println("Sent:", msg2)
	default:
		fmt.Println("Channel full")
	}
	
	select {
	case msg := <-messages2:
		fmt.Println("Received:", msg)
	case sig := <-signals2:
		fmt.Println("Received signal:", sig)
	default:
		fmt.Println("No activity")
	}
}

func exampleMutex() {
	fmt.Println("📚 MUTEX (Race Condition Prevention)")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Without Mutex (Race Condition)")
	counter1 := 0
	var wg1 sync.WaitGroup
	
	for i := 0; i < 5; i++ {
		wg1.Add(1)
		go func() {
			defer wg1.Done()
			for j := 0; j < 1000; j++ {
				counter1++
			}
		}()
	}
	wg1.Wait()
	fmt.Printf("Counter without mutex: %d (expected 5000, may be less due to race)\n", counter1)
	
	fmt.Println("\n2. With Mutex (Thread-Safe)")
	counter2 := 0
	var mu sync.Mutex
	var wg2 sync.WaitGroup
	
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			for j := 0; j < 1000; j++ {
				mu.Lock()
				counter2++
				mu.Unlock()
			}
		}()
	}
	wg2.Wait()
	fmt.Printf("Counter with mutex: %d (always 5000)\n", counter2)
	
	fmt.Println("\n3. RWMutex (Multiple Readers, Single Writer)")
	data := make(map[string]int)
	var rwMu sync.RWMutex
	var wg3 sync.WaitGroup
	
	write := func(key string, value int) {
		rwMu.Lock()
		defer rwMu.Unlock()
		data[key] = value
		fmt.Printf("Written: %s = %d\n", key, value)
	}
	
	read := func(key string) {
		rwMu.RLock()
		defer rwMu.RUnlock()
		value := data[key]
		fmt.Printf("Read: %s = %d\n", key, value)
	}
	
	wg3.Add(6)
	
	go func() {
		defer wg3.Done()
		write("counter", 1)
	}()
	
	time.Sleep(50 * time.Millisecond)
	
	for i := 0; i < 5; i++ {
		go func() {
			defer wg3.Done()
			read("counter")
		}()
	}
	
	wg3.Wait()
	
	fmt.Println("\n4. SafeCounter Example")
	sc := NewSafeCounter()
	var wg4 sync.WaitGroup
	
	for i := 0; i < 5; i++ {
		wg4.Add(1)
		go func(id int) {
			defer wg4.Done()
			for j := 0; j < 100; j++ {
				sc.Inc()
			}
		}(i)
	}
	
	wg4.Wait()
	fmt.Printf("Final safe counter value: %d\n", sc.Value())
}

type SafeCounter struct {
	mu    sync.Mutex
	value int
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{}
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func exampleWaitGroups() {
	fmt.Println("📚 WAITGROUPS")
	fmt.Println(strings.Repeat("-", 60))
	
	fmt.Println("\n1. Basic WaitGroup")
	var wg sync.WaitGroup
	
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Worker %d starting\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("Worker %d done\n", id)
		}(i)
	}
	
	wg.Wait()
	fmt.Println("All workers completed")
	
	fmt.Println("\n2. WaitGroup with Task Processing")
	tasks := []string{"task1", "task2", "task3", "task4"}
	var wg2 sync.WaitGroup
	
	for _, task := range tasks {
		wg2.Add(1)
		go func(t string) {
			defer wg2.Done()
			processTask(t)
		}(task)
	}
	
	wg2.Wait()
	fmt.Println("All tasks processed")
	
	fmt.Println("\n3. WaitGroup with Error Collection")
	urls := []string{"http://example1.com", "http://example2.com", "http://example3.com"}
	results := make(chan string, len(urls))
	var wg3 sync.WaitGroup
	
	for _, url := range urls {
		wg3.Add(1)
		go func(u string) {
			defer wg3.Done()
			result := fmt.Sprintf("Fetched: %s", u)
			results <- result
		}(url)
	}
	
	go func() {
		wg3.Wait()
		close(results)
	}()
	
	for result := range results {
		fmt.Println(result)
	}
}

func processTask(task string) {
	fmt.Printf("Processing %s...\n", task)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("Completed %s\n", task)
}

