package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		displayMenu()
		
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		choice, err := strconv.Atoi(input)
		
		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			continue
		}

		if choice == 0 {
			fmt.Println("Goodbye! Happy learning!")
			break
		}

		executeExample(choice)
		
		fmt.Println("\nPress Enter to continue...")
		reader.ReadString('\n')
	}
}

func displayMenu() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("            🚀 GO LEARNING CLI 🚀")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("1.  Functions & Return Values")
	fmt.Println("2.  Structs & Methods (OOP in Go)")
	fmt.Println("3.  Interfaces")
	fmt.Println("4.  Maps")
	fmt.Println("5.  Sets (using Maps)")
	fmt.Println("6.  Stacks")
	fmt.Println("7.  Queues")
	fmt.Println("8.  Slices & Arrays")
	fmt.Println("9.  Pointers")
	fmt.Println("10. Goroutines")
	fmt.Println("11. Channels (Buffered)")
	fmt.Println("12. Channels (Unbuffered)")
	fmt.Println("13. Channel Select Statement")
	fmt.Println("14. Mutex (Race Condition Prevention)")
	fmt.Println("15. WaitGroups")
	fmt.Println("16. Defer, Panic & Recover")
	fmt.Println("17. Error Handling")
	fmt.Println("18. Generics (Go 1.18+)")
	fmt.Println("19. Context Package")
	fmt.Println("20. Worker Pool Pattern")
	fmt.Println("21. Networking (WebRTC & gRPC)")
	fmt.Println("0.  Exit")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Print("Enter your choice: ")
}

func executeExample(choice int) {
	fmt.Println()
	
	switch choice {
	case 1:
		exampleFunctions()
	case 2:
		exampleStructs()
	case 3:
		exampleInterfaces()
	case 4:
		exampleMaps()
	case 5:
		exampleSets()
	case 6:
		exampleStacks()
	case 7:
		exampleQueues()
	case 8:
		exampleSlices()
	case 9:
		examplePointers()
	case 10:
		exampleGoroutines()
	case 11:
		exampleBufferedChannels()
	case 12:
		exampleUnbufferedChannels()
	case 13:
		exampleChannelSelect()
	case 14:
		exampleMutex()
	case 15:
		exampleWaitGroups()
	case 16:
		exampleDeferPanicRecover()
	case 17:
		exampleErrorHandling()
	case 18:
		exampleGenerics()
	case 19:
		exampleContext()
	case 20:
		exampleWorkerPool()
	case 21:
		DemoNetworking()
	default:
		fmt.Println("Invalid choice. Please try again.")
	}
}

