package main

import (
	"log"
	"time"

	pb "github.com/pratim-kumar-hazarika/grpc/protobuf"
)

func (s *helloServer) SayHelloServerStreaming(req *pb.NamesList, stream pb.GreetService_SayHelloServerStreamingServer) error {
	log.Printf("Got request with name : %v", req.Name)

	for _, name := range req.Name {
		res := &pb.HelloResponse{
			Name: "Hey" + name,
		}
		if err := stream.Send(res); err != nil {
			return err
		}
		time.Sleep(2 * time.Second)
	}
	return nil

}
