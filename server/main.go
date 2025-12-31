package main

import (
	"context"
	"fmt"
	pb "go-gRPC-demo/proto"
	"io"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
)

type greeterServer struct {
	pb.UnimplementedGreeterServer
}

func (s *greeterServer) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Hello " + req.GetName()}, nil
}

// 服务端流式 RPC - 服务端可以发送多个响应
func (s *greeterServer) SayHelloServerStream(req *pb.HelloRequest, stream pb.Greeter_SayHelloServerStreamServer) error {
	log.Printf("Server stream received: %v", req.GetName())

	// 连续发送多个响应
	for i := 0; i < 5; i++ {
		response := &pb.HelloReply{
			Message: fmt.Sprintf("Hello %s (message %d)", req.GetName(), i+1),
		}

		if err := stream.Send(response); err != nil {
			return err
		}

		time.Sleep(500 * time.Millisecond) // 模拟延迟
	}

	return nil
}

// 客户端流式 RPC - 服务端接收多个请求，返回一个响应
func (s *greeterServer) SayHelloClientStream(stream pb.Greeter_SayHelloClientStreamServer) error {
	var names []string

	// 持续接收客户端发送的请求
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// 客户端结束发送
			break
		}
		if err != nil {
			return err
		}

		names = append(names, req.GetName())
		log.Printf("Received from client stream: %v", req.GetName())
	}

	// 返回一个汇总的响应
	response := &pb.HelloReply{
		Message: fmt.Sprintf("Hello to all: %v", names),
	}

	return stream.SendAndClose(response)
}

// 双向流式 RPC - 客户端和服务端可以同时发送和接收
func (s *greeterServer) SayHelloBidiStream(stream pb.Greeter_SayHelloBidiStreamServer) error {
	for {
		// 接收客户端的请求
		req, err := stream.Recv()
		if err == io.EOF {
			// 客户端关闭连接
			return nil
		}
		if err != nil {
			return err
		}

		log.Printf("Bidi stream received: %v", req.GetName())

		// 立即返回响应
		response := &pb.HelloReply{
			Message: fmt.Sprintf("Echo: Hello %s!", req.GetName()),
		}

		if err := stream.Send(response); err != nil {
			return err
		}
	}
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf(" listen: %v", err)

	}

	grpcServer := grpc.NewServer()
	pb.RegisterGreeterServer(grpcServer, &greeterServer{})
	log.Println("gRPC server listening on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
