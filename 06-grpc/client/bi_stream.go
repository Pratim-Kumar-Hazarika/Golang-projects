package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "github.com/pratim-kumar-hazarika/grpc/protobuf"
)

func CallSayHelloBidirectionalStream(
	client pb.GreetServiceClient,
	x *pb.NamesList,
) {
	log.Println("Bidirectional streaming started")

	stream, err := client.SayHelloBidirectinalStreaming(context.Background())
	if err != nil {
		log.Fatalf("Could not create stream: %v", err)
		return
	}

	waitc := make(chan struct{})

	// Receiving goroutine
	go func() {
		defer close(waitc)

		for {
			messages, err := stream.Recv()

			if err == io.EOF {
				log.Println("Server finished sending responses")
				return
			}

			if err != nil {
				log.Printf("Error while receiving: %v", err)
				return
			}

			log.Println("Received:", messages)
		}
	}()

	// Sending from main goroutine
	for _, name := range x.Name {
		req := &pb.HelloRequest{
			Name: name,
		}

		if err := stream.Send(req); err != nil {
			log.Printf("Error while sending: %v", err)
			break
		}

		time.Sleep(2 * time.Second)
	}

	// Tell server that client has finished sending
	if err := stream.CloseSend(); err != nil {
		log.Printf("Error closing send: %v", err)
	}

	// Wait for receiving goroutine
	<-waitc

	log.Println("Bidirectional streaming finished")
}
