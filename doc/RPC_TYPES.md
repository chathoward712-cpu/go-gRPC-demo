# gRPC 四种 RPC 类型详解

本项目实现了 gRPC 的四种 RPC 类型，每种类型适用于不同的场景。

## 1. 一元 RPC (Unary RPC)

**定义**: 最简单的 RPC 类型，客户端发送一个请求，服务端返回一个响应。

### Proto 定义
```protobuf
rpc SayHello(HelloRequest) returns (HelloReply) {}
```

### 服务端实现
```go
func (s *greeterServer) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
    return &pb.HelloReply{Message: "Hello " + req.GetName()}, nil
}
```

### 客户端调用
```go
resp, err := c.SayHello(ctx, &pb.HelloRequest{Name: "World"})
```

### 适用场景
- 简单的请求-响应模式
- 查询操作
- 获取单个资源

---

## 2. 服务端流式 RPC (Server Streaming RPC)

**定义**: 客户端发送一个请求，服务端返回**多个响应**（流式）。

### Proto 定义
```protobuf
rpc SayHelloServerStream(HelloRequest) returns (stream HelloReply) {}
```

### 服务端实现
```go
func (s *greeterServer) SayHelloServerStream(req *pb.HelloRequest, stream pb.Greeter_SayHelloServerStreamServer) error {
    // 连续发送多个响应
    for i := 0; i < 5; i++ {
        response := &pb.HelloReply{
            Message: fmt.Sprintf("Hello %s (message %d)", req.GetName(), i+1),
        }
        if err := stream.Send(response); err != nil {
            return err
        }
        time.Sleep(500 * time.Millisecond)
    }
    return nil
}
```

### 客户端调用
```go
stream, err := c.SayHelloServerStream(ctx, &pb.HelloRequest{Name: "World"})
for {
    resp, err := stream.Recv()
    if err == io.EOF {
        break  // 服务端结束发送
    }
    log.Printf("Received: %s", resp.GetMessage())
}
```

### 适用场景
- 分批发送大量数据
- 实时数据推送
- 服务端需要持续产生数据的场景

---

## 3. 客户端流式 RPC (Client Streaming RPC)

**定义**: 客户端发送**多个请求**（流式），服务端返回一个响应。

### Proto 定义
```protobuf
rpc SayHelloClientStream(stream HelloRequest) returns (HelloReply) {}
```

### 服务端实现
```go
func (s *greeterServer) SayHelloClientStream(stream pb.Greeter_SayHelloClientStreamServer) error {
    var names []string

    // 持续接收客户端发送的请求
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            break  // 客户端结束发送
        }
        names = append(names, req.GetName())
    }

    // 返回一个汇总的响应
    return stream.SendAndClose(&pb.HelloReply{
        Message: fmt.Sprintf("Hello to all: %v", names),
    })
}
```

### 客户端调用
```go
stream, err := c.SayHelloClientStream(ctx)

// 发送多个请求
for _, name := range names {
    stream.Send(&pb.HelloRequest{Name: name})
}

// 接收最终响应
resp, err := stream.CloseAndRecv()
```

### 适用场景
- 批量数据上传
- 逐条发送数据，服务端汇总处理
- 客户端需要分段发送大数据的场景

---

## 4. 双向流式 RPC (Bidirectional Streaming RPC)

**定义**: 客户端和服务端可以**同时**发送和接收消息（双工通信）。

### Proto 定义
```protobuf
rpc SayHelloBidiStream(stream HelloRequest) returns (stream HelloReply) {}
```

### 服务端实现
```go
func (s *greeterServer) SayHelloBidiStream(stream pb.Greeter_SayHelloBidiStreamServer) error {
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            return nil
        }

        // 立即返回响应（实时交互）
        response := &pb.HelloReply{
            Message: fmt.Sprintf("Echo: Hello %s!", req.GetName()),
        }
        if err := stream.Send(response); err != nil {
            return err
        }
    }
}
```

### 客户端调用
```go
stream, err := c.SayHelloBidiStream(ctx)

// 启动 goroutine 接收响应
go func() {
    for {
        resp, err := stream.Recv()
        if err == io.EOF {
            return
        }
        log.Printf("Received: %s", resp.GetMessage())
    }
}()

// 发送多个请求
for _, name := range names {
    stream.Send(&pb.HelloRequest{Name: name})
}

stream.CloseSend()
```

### 适用场景
- 聊天应用
- 实时游戏
- 协同编辑
- 任何需要双向实时通信的场景

---

## 关键 API 总结

### 服务端 API
| RPC 类型 | 接收方法 | 发送方法 |
|---------|---------|---------|
| 一元 RPC | `req *pb.HelloRequest` | `return &pb.HelloReply, nil` |
| 服务端流 | `req *pb.HelloRequest` | `stream.Send(&pb.HelloReply)` |
| 客户端流 | `stream.Recv()` | `stream.SendAndClose(&pb.HelloReply)` |
| 双向流 | `stream.Recv()` | `stream.Send(&pb.HelloReply)` |

### 客户端 API
| RPC 类型 | 发送方法 | 接收方法 |
|---------|---------|---------|
| 一元 RPC | `c.SayHello(ctx, req)` | 直接返回 `*pb.HelloReply` |
| 服务端流 | `c.SayHelloServerStream(ctx, req)` | `stream.Recv()` 循环接收 |
| 客户端流 | `stream.Send(req)` 循环发送 | `stream.CloseAndRecv()` |
| 双向流 | `stream.Send(req)` | goroutine 中 `stream.Recv()` |

---

## 错误处理

### 服务端返回错误
```go
if invalidInput {
    return nil, status.Errorf(codes.InvalidArgument, "name is required")
}
```

### 客户端检查错误
```go
resp, err := c.SayHello(ctx, req)
if err != nil {
    st, ok := status.FromError(err)
    if ok && st.Code() == codes.InvalidArgument {
        log.Printf("Invalid argument: %v", st.Message())
    }
}
```

---

## 运行示例

1. 启动服务端：
```bash
go run server/main.go
```

2. 启动客户端：
```bash
go run client/main.go
```

客户端会依次测试四种 RPC 类型，并在控制台输出相应的日志。
