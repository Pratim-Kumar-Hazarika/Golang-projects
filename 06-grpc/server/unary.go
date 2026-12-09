package main

import (
	"context"

	pb "github.com/pratim-kumar-hazarika/grpc/protobuf"
)

func (s *helloServer) SayHello(
	ctx context.Context,
	req *pb.NoParam,
) (*pb.HelloResponse, error) {

	return &pb.HelloResponse{
		Name: "Hello",
	}, nil
}
