package main

import (
	"io"
	"log"

	pb "github.com/pratim-kumar-hazarika/grpc/protobuf"
)

func (s *helloServer) SayHelloBidirectinalStreaming(stream pb.GreetService_SayHelloBidirectinalStreamingServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		log.Printf("Got request with name : %v", req.Name)
		res := &pb.HelloResponse{
			Name: "Hello " + req.Name,
		}
		if err := stream.Send(res); err != nil {
			return err
		}
	}
}
