package main

import (
	"log"

	pb "github.com/pratim-kumar-hazarika/grpc/protobuf"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	port = ":8080"
)

func main() {
	conn, err := grpc.NewClient("localhost"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewGreetServiceClient(conn)

	names := &pb.NamesList{
		Name: []string{"Pratim", "Elon", "Google"},
	}

	// CallSayHello(client)
	// CallSayHelloServerStream(client, names)
	// CallSayHelloClientStream(client, names)
	CallSayHelloBidirectionalStream(client, names)
}
