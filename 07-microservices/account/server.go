package account

import (
	"context"
	"fmt"
	"net/http"

	"github.com/pratim-kumar-hazarika/microservices/account/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type grpcServer struct {
	service Service
}


func ListenGrpc(s Service, port int)error{
	lis, err := http.Listen("tcp",fmt.Sprintf(":%d",port))
	if err != nil {
		return err
	}
	serv := grpc.NewServer()
	pb.Re

	reflection.Register(serv)
	return serv.Serve(lis)

}
func (s *grpcServer) GetAccount(ctx context.Context, r *pb.GetAccountRequest)(*pb.GetAccountResponse,error){
	a , err := s.service.GetAccount(ctx,r.Id)
	if err != nil {
		return nil,err
	}
	return &pb.{}
}

func (s *grpcServer) PostAccount(ctx context.Context, r *pb.PostAccountRequest)(*pb.PostAccountResponse,error){
	a , err := s.service.PostAccount(ctx,r.Name)
	if err != nil {
		return nil,err
	}
	return &pb.{}
}

func (s *grpcServer) GetAccounts(ctx context.Context, r *pb.GetAccountsRequest)(*pb.GetAccountsRequest,error){
	a , err := s.service.GetAccounts(ctx,r.Name)
	if err != nil {
		return nil,err
	}
	return &pb.{}
}