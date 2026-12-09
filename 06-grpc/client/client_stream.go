package main

import (
	"context"
	"log"
	"time"

	pb "github.com/pratim-kumar-hazarika/grpc/protobuf"
)

func CallSayHelloClientStream(client pb.GreetServiceClient, x *pb.NamesList) {

	log.Printf("Client Streaming started")
	stream, err := client.SayHelloClientStreaming(context.Background())
	if err != nil {
		log.Fatal("Could not send messages %v", err)
	}
	for _, name := range x.Name {
		req := &pb.HelloRequest{
			Name: name,
		}
		if err := stream.Send(req); err != nil {
			log.Fatalf("Error while sending %v", err)
		}
		log.Printf("send request with name %s", name)
		time.Sleep(2 * time.Second)
	}
	res, err := stream.CloseAndRecv()
	log.Printf("Client Streaming finished")
	if err != nil {
		log.Fatalf("Error while receiving %v", err)
	}
	log.Printf("%v", res.Name)

}
