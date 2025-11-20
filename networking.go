package main

import (
	"fmt"
	"log"

	"github.com/pion/webrtc/v3"
)

func exampleGRPCBasics() {
	fmt.Println("=== gRPC Basics ===")
	fmt.Println("\ngRPC is a high-performance RPC framework that uses HTTP/2 and Protocol Buffers")
	fmt.Println("\nKey Features:")
	fmt.Println("- Strongly typed service contracts (using .proto files)")
	fmt.Println("- Support for 4 types of RPC: Unary, Server Streaming, Client Streaming, Bidirectional Streaming")
	fmt.Println("- Built-in authentication, load balancing, and more")
	fmt.Println("- Efficient binary serialization with Protocol Buffers")
	
	fmt.Println("\n=== Example .proto file (greeter.proto) ===")
	fmt.Println(`
syntax = "proto3";

service Greeter {
  rpc SayHello(HelloRequest) returns (HelloResponse) {}
  rpc SayHelloStream(stream HelloRequest) returns (stream HelloResponse) {}
}

message HelloRequest {
  string name = 1;
}

message HelloResponse {
  string message = 1;
  google.protobuf.Timestamp timestamp = 2;
}
	`)
	
	fmt.Println("\n=== To use gRPC ===")
	fmt.Println("1. Install protoc compiler:")
	fmt.Println("   brew install protobuf  # macOS")
	fmt.Println("   apt install protobuf-compiler  # Linux")
	fmt.Println("")
	fmt.Println("2. Install Go plugins:")
	fmt.Println("   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest")
	fmt.Println("   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest")
	fmt.Println("")
	fmt.Println("3. Generate Go code from .proto:")
	fmt.Println("   protoc --go_out=. --go-grpc_out=. greeter.proto")
	fmt.Println("")
	fmt.Println("4. Implement the service and create server/client")
	
	fmt.Println("\n=== gRPC Server Setup ===")
	fmt.Println(`
import (
    "google.golang.org/grpc"
    "net"
)

// Create server
lis, _ := net.Listen("tcp", ":50051")
grpcServer := grpc.NewServer()

// Register your service
RegisterGreeterServer(grpcServer, &myGreeterService{})

// Start serving
grpcServer.Serve(lis)
	`)
	
	fmt.Println("\n=== gRPC Client Setup ===")
	fmt.Println(`
import (
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

// Connect to server
conn, _ := grpc.Dial("localhost:50051", 
    grpc.WithTransportCredentials(insecure.NewCredentials()))
defer conn.Close()

// Create client
client := NewGreeterClient(conn)

// Make RPC call
response, _ := client.SayHello(ctx, &HelloRequest{Name: "World"})
	`)
}

func exampleWebRTCPeerConnection() {
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	peerConnection, err := webrtc.NewPeerConnection(config)
	if err != nil {
		log.Fatal(err)
	}
	defer peerConnection.Close()

	peerConnection.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		fmt.Printf("ICE Connection State has changed: %s\n", state.String())
	})

	peerConnection.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate != nil {
			fmt.Printf("New ICE Candidate: %s\n", candidate.String())
		}
	})

	fmt.Println("WebRTC Peer Connection created successfully")
}

func exampleWebRTCDataChannel() {
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	peerConnection, err := webrtc.NewPeerConnection(config)
	if err != nil {
		log.Fatal(err)
	}
	defer peerConnection.Close()

	dataChannel, err := peerConnection.CreateDataChannel("data", nil)
	if err != nil {
		log.Fatal(err)
	}

	dataChannel.OnOpen(func() {
		fmt.Println("Data channel opened")
		if err := dataChannel.SendText("Hello from WebRTC!"); err != nil {
			log.Println("Error sending message:", err)
		}
	})

	dataChannel.OnMessage(func(msg webrtc.DataChannelMessage) {
		fmt.Printf("Received message: %s\n", string(msg.Data))
	})

	dataChannel.OnClose(func() {
		fmt.Println("Data channel closed")
	})

	offer, err := peerConnection.CreateOffer(nil)
	if err != nil {
		log.Fatal(err)
	}

	if err = peerConnection.SetLocalDescription(offer); err != nil {
		log.Fatal(err)
	}

	fmt.Println("WebRTC Data Channel created, offer generated")
	fmt.Printf("SDP Offer:\n%s\n", offer.SDP)
}

func exampleWebRTCMediaTrack() {
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	peerConnection, err := webrtc.NewPeerConnection(config)
	if err != nil {
		log.Fatal(err)
	}
	defer peerConnection.Close()

	videoTrack, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
		"video",
		"pion",
	)
	if err != nil {
		log.Fatal(err)
	}

	_, err = peerConnection.AddTrack(videoTrack)
	if err != nil {
		log.Fatal(err)
	}

	peerConnection.OnTrack(func(track *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		fmt.Printf("New track received: %s, type: %s\n", track.ID(), track.Kind().String())

		go func() {
			for {
				_, _, readErr := track.ReadRTP()
				if readErr != nil {
					return
				}
			}
		}()
	})

	fmt.Println("WebRTC Media Track setup complete")
}

func exampleGRPCAdvanced() {
	fmt.Println("\n=== Advanced gRPC Features ===")
	
	fmt.Println("\n1. Metadata (Headers):")
	fmt.Println(`
import "google.golang.org/grpc/metadata"

// Client sends metadata
md := metadata.New(map[string]string{
    "authorization": "Bearer token123",
})
ctx := metadata.NewOutgoingContext(context.Background(), md)
client.SayHello(ctx, &HelloRequest{Name: "User"})
	`)
	
	fmt.Println("\n2. Interceptors (Middleware):")
	fmt.Println(`
// Unary interceptor for logging
unaryInterceptor := func(ctx context.Context, method string, 
    req, reply interface{}, cc *grpc.ClientConn, 
    invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
    
    log.Printf("Before calling: %s", method)
    err := invoker(ctx, method, req, reply, cc, opts...)
    log.Printf("After calling: %s", method)
    return err
}

conn, _ := grpc.Dial("localhost:50051",
    grpc.WithUnaryInterceptor(unaryInterceptor))
	`)
	
	fmt.Println("\n3. Streaming:")
	fmt.Println("- Server Streaming: Server sends multiple messages")
	fmt.Println("- Client Streaming: Client sends multiple messages")
	fmt.Println("- Bidirectional: Both send multiple messages")
	fmt.Println(`
// Server streaming example
stream, _ := client.ListFeatures(ctx, &Rectangle{})
for {
    feature, err := stream.Recv()
    if err == io.EOF {
        break
    }
    fmt.Println(feature)
}
	`)
}

func DemoNetworking() {
	fmt.Println("\n============================================================")
	fmt.Println("            NETWORKING & REAL-TIME COMMUNICATION")
	fmt.Println("============================================================")
	
	exampleGRPCBasics()
	exampleGRPCAdvanced()
	
	fmt.Println("\n\n=== WebRTC Examples ===")
	fmt.Println("\nWebRTC enables real-time communication in browsers and mobile apps")
	fmt.Println("Use cases: video calls, screen sharing, file transfer, gaming, IoT")
	
	fmt.Println("\n1. Basic Peer Connection:")
	exampleWebRTCPeerConnection()

	fmt.Println("\n2. Data Channel:")
	exampleWebRTCDataChannel()

	fmt.Println("\n3. Media Track:")
	exampleWebRTCMediaTrack()
	
	fmt.Println("\n============================================================")
	fmt.Println("Key Takeaways:")
	fmt.Println("- gRPC: Best for service-to-service communication, microservices")
	fmt.Println("- WebRTC: Best for peer-to-peer real-time audio/video/data")
	fmt.Println("- Both are production-ready with great Go support")
	fmt.Println("============================================================")
}

