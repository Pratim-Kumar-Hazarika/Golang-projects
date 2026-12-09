package main

import (
	"io"
	"log"

	pb "github.com/pratim-kumar-hazarika/grpc/protobuf"
)

func (s *helloServer) SayHelloClientStreaming(stream pb.GreetService_SayHelloClientStreamingServer) error {
	var messags []string

	for {
		req, err := stream.Recv()

		if err == io.EOF {
			return stream.SendAndClose(&pb.MessageList{Name: messags})
		}

		if err != nil {
			return err
		}

		log.Printf("Got request with name : %v", req.Name)
		messags = append(messags, "Hello "+req.Name)
	}
}
