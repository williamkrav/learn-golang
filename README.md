# Go Learning CLI

An interactive command-line application to learn Go programming concepts with hands-on examples.

## Features

This CLI covers 20 essential Go topics:

### Basic Concepts
1. **Functions & Return Values** - Simple functions, multiple returns, variadic functions, closures
2. **Structs & Methods** - OOP in Go, value vs pointer receivers, embedded structs
3. **Interfaces** - Polymorphism, type assertions, type switches
4. **Pointers** - Memory addresses, dereferencing, pointer receivers

### Data Structures
5. **Maps** - Hash tables, key-value pairs, iteration
6. **Sets** - Implementing sets using maps
7. **Stacks** - LIFO data structure
8. **Queues** - FIFO data structure
9. **Slices & Arrays** - Dynamic arrays, slicing operations

### Concurrency
10. **Goroutines** - Lightweight threads
11. **Channels (Buffered)** - Asynchronous communication with buffer
12. **Channels (Unbuffered)** - Synchronous communication
13. **Channel Select** - Multiplexing channel operations
14. **Mutex** - Preventing race conditions
15. **WaitGroups** - Coordinating goroutines

### Advanced Topics
16. **Defer, Panic & Recover** - Resource cleanup and error recovery
17. **Error Handling** - Idiomatic Go error patterns
18. **Generics** - Type parameters (Go 1.18+)
19. **Context** - Request-scoped values, cancellation, timeouts
20. **Worker Pool Pattern** - Concurrent task processing

### Networking & Real-Time Communication
21. **WebRTC** - Peer connections, data channels, media tracks
22. **gRPC** - RPC framework, streaming, interceptors

## Installation

```bash
# Clone or navigate to the project directory
cd learn-golang

# Install dependencies
go mod download

# For gRPC examples, generate proto files (optional):
# protoc --go_out=. --go-grpc_out=. greeter.proto

# Run the application
go run .
```

## Usage

When you run the application, you'll see an interactive menu:

```
============================================================
            🚀 GO LEARNING CLI 🚀
============================================================
1.  Functions & Return Values
2.  Structs & Methods (OOP in Go)
...
0.  Exit
============================================================
Enter your choice:
```

Simply enter a number (1-20) to run that example, or 0 to exit.

## Project Structure

```
learn-golang/
├── main.go              # CLI menu and main entry point
├── functions.go         # Function examples
├── structs.go          # Struct and method examples
├── interfaces.go       # Interface examples
├── datastructures.go   # Maps, sets, stacks, queues, slices
├── pointers.go         # Pointer examples
├── concurrency.go      # Goroutines, channels, mutex, waitgroups
├── advanced.go         # Generics, context, worker pools, error handling
├── networking.go       # WebRTC and gRPC examples
├── greeter.proto       # Protocol Buffer definition for gRPC
├── go.mod              # Go module file
└── README.md           # This file
```

## Requirements

- Go 1.21 or higher (for generics support)

## Learning Approach

Each example includes:
- Clear demonstrations of the concept
- Multiple use cases
- Practical examples you can modify
- Output showing how the code behaves

Feel free to modify the code and experiment with the examples!

## Contributing

This is a learning project. Feel free to add more examples or improve existing ones.

## License

Free to use for educational purposes.

