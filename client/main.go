package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "go-gRPC-demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	client, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	defer func(client *grpc.ClientConn) {
		err := client.Close()
		if err != nil {
			log.Fatalf("failed to close client: %v", err)
		}
	}(client)

	//client, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	//if err != nil {
	//	log.Fatalf("dial: %v", err)
	//}
	//defer client.Close()

	c := pb.NewGreeterClient(client)

	// 测试一元 RPC
	callUnary(c)

	// 测试服务端流式 RPC
	callServerStream(c)

	// 测试客户端流式 RPC
	callClientStream(c)

	// 测试双向流式 RPC
	callBidiStream(c)
}

// 一元 RPC 调用
func callUnary(c pb.GreeterClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := c.SayHello(ctx, &pb.HelloRequest{Name: "gopher"})
	if err != nil {
		log.Printf("SayHello failed: %v", err)
		return
	}
	log.Printf("Unary RPC - Server replied: %s", resp.GetMessage())
}

// 服务端流式 RPC 调用
func callServerStream(c pb.GreeterClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := c.SayHelloServerStream(ctx, &pb.HelloRequest{Name: "Server Stream"})
	if err != nil {
		log.Printf("SayHelloServerStream failed: %v", err)
		return
	}

	log.Println("Server Stream RPC - Receiving messages:")
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break // 服务端结束发送
		}
		if err != nil {
			log.Printf("Recv failed: %v", err)
			return
		}
		log.Printf("  Received: %s", resp.GetMessage())
	}
}

// 客户端流式 RPC 调用
func callClientStream(c pb.GreeterClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := c.SayHelloClientStream(ctx)
	if err != nil {
		log.Printf("SayHelloClientStream failed: %v", err)
		return
	}

	// 发送多个请求
	names := []string{"Alice", "Bob", "Charlie"}
	log.Println("Client Stream RPC - Sending messages:")
	for _, name := range names {
		if err := stream.Send(&pb.HelloRequest{Name: name}); err != nil {
			log.Printf("Send failed: %v", err)
			return
		}
		log.Printf("  Sent: %s", name)
	}

	// 接收最终响应并关闭流
	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Printf("CloseAndRecv failed: %v", err)
		return
	}
	log.Printf("Client Stream RPC - Server replied: %s", resp.GetMessage())
}

// 双向流式 RPC 调用
func callBidiStream(c pb.GreeterClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := c.SayHelloBidiStream(ctx)
	if err != nil {
		log.Printf("SayHelloBidiStream failed: %v", err)
		return
	}

	// 启动 goroutine 接收响应
	done := make(chan bool)
	go func() {
		log.Println("Bidi Stream RPC - Receiving messages:")
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				done <- true
				return
			}
			if err != nil {
				log.Printf("Recv failed: %v", err)
				done <- true
				return
			}
			log.Printf("  Received: %s", resp.GetMessage())
		}
	}()

	// 发送多个请求
	names := []string{"Dave", "Eve", "Frank"}
	log.Println("Bidi Stream RPC - Sending messages:")
	for _, name := range names {
		if err := stream.Send(&pb.HelloRequest{Name: name}); err != nil {
			log.Printf("Send failed: %v", err)
			break
		}
		log.Printf("  Sent: %s", name)
		time.Sleep(500 * time.Millisecond)
	}

	// 关闭发送方
	err = stream.CloseSend()
	if err != nil {
		return
	}
	<-done // 等待接收完成
}
