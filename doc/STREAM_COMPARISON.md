# gRPC 四种流式 RPC 对比总结

## 快速对比表

| RPC 类型 | 客户端发送 | 服务端接收 | 服务端发送 | 客户端接收 | 使用场景 |
|---------|-----------|-----------|-----------|-----------|---------|
| **一元 RPC** | 1 个请求 | 1 个请求 | 1 个响应 | 1 个响应 | 简单查询、单一操作 |
| **服务端流** | 1 个请求 | 1 个请求 | **多个响应** | **多个响应** | 分批下载、实时推送 |
| **客户端流** | **多个请求** | **多个请求** | 1 个响应 | 1 个响应 | 批量上传、数据汇总 |
| **双向流** | **多个请求** | **多个请求** | **多个响应** | **多个响应** | 实时聊天、协同编辑 |

---

## 详细对比

### 1️⃣ 一元 RPC (Unary RPC)

**数据流**
```
客户端 ──1个请求──> 服务端
       <─1个响应──
```

**特点**
- ✅ 最简单、最常用
- ✅ 类似于普通的 HTTP 请求
- ✅ 低延迟

**代码模式**
```go
// 服务端
func (s *server) Method(ctx, req) (*Reply, error) {
    return &Reply{...}, nil
}

// 客户端
resp, err := client.Method(ctx, req)
```

**适用场景**
- 查询单个用户信息
- 获取配置信息
- 简单的 CRUD 操作

---

### 2️⃣ 服务端流式 RPC (Server Streaming)

**数据流**
```
客户端 ──1个请求──> 服务端
       <─响应1──
       <─响应2──
       <─响应3──
       ...
```

**特点**
- ✅ 客户端只需发送一次请求
- ✅ 服务端可持续推送数据
- ✅ 减少客户端请求次数

**代码模式**
```go
// 服务端
func (s *server) Method(req, stream) error {
    for i := 0; i < 5; i++ {
        stream.Send(&Reply{...})  // 发送多个响应
    }
    return nil
}

// 客户端
stream, _ := client.Method(ctx, req)
for {
    resp, err := stream.Recv()  // 循环接收
    if err == io.EOF { break }
}
```

**适用场景**
- 分页获取大量数据
- 服务器推送通知
- 实时数据订阅（如股票价格）
- 文件下载

---

### 3️⃣ 客户端流式 RPC (Client Streaming)

**数据流**
```
客户端 ──请求1──> 服务端
       ──请求2──>
       ──请求3──>
       ...
       <─1个响应──
```

**特点**
- ✅ 服务端汇总处理多个请求
- ✅ 客户端可分批发送数据
- ✅ 减少服务端响应次数

**代码模式**
```go
// 服务端
func (s *server) Method(stream) error {
    for {
        req, err := stream.Recv()  // 循环接收
        if err == io.EOF { break }
        // 处理每个请求
    }
    return stream.SendAndClose(&Reply{...})  // 发送最终响应
}

// 客户端
stream, _ := client.Method(ctx)
stream.Send(&Req{...})  // 发送多个请求
stream.Send(&Req{...})
stream.Send(&Req{...})
resp, _ := stream.CloseAndRecv()  // 接收最终响应
```

**适用场景**
- 批量数据上传
- 日志或事件流上报
- 服务器端聚合分析
- 文件上传

---

### 4️⃣ 双向流式 RPC (Bidirectional Streaming)

**数据流**
```
客户端 ──请求1──> 服务端
       <─响应1──
       ──请求2──>
       <─响应2──
       ──请求3──>
       <─响应3──
       ...（同时进行）
```

**特点**
- ✅ 全双工通信，读写独立
- ✅ 最灵活的通信方式
- ⚠️ 实现复杂度最高
- ⚠️ 需要处理并发

**代码模式**
```go
// 服务端
func (s *server) Method(stream) error {
    for {
        req, err := stream.Recv()  // 接收
        if err == io.EOF { return nil }
        stream.Send(&Reply{...})   // 立即发送
    }
}

// 客户端
stream, _ := client.Method(ctx)

// 启动 goroutine 接收
go func() {
    for {
        resp, err := stream.Recv()
        if err == io.EOF { return }
        // 处理响应
    }
}()

// 主 goroutine 发送
stream.Send(&Req{...})
stream.Send(&Req{...})
stream.CloseSend()
```

**适用场景**
- 聊天应用
- 在线游戏（玩家位置同步）
- 协同编辑（Google Docs 风格）
- 实时导航

---

## API 方法对比

### 服务端方法

| RPC 类型 | 函数签名 | 接收方法 | 发送方法 |
|---------|---------|---------|---------|
| 一元 | `(ctx, req) (*Reply, error)` | 参数 `req` | `return &Reply` |
| 服务端流 | `(req, stream) error` | 参数 `req` | `stream.Send(&Reply)` |
| 客户端流 | `(stream) error` | `stream.Recv()` 循环 | `stream.SendAndClose(&Reply)` |
| 双向流 | `(stream) error` | `stream.Recv()` 循环 | `stream.Send(&Reply)` |

### 客户端方法

| RPC 类型 | 调用方式 | 发送方法 | 接收方法 |
|---------|---------|---------|---------|
| 一元 | `client.Method(ctx, req)` | 一次性调用 | 直接返回 `*Reply` |
| 服务端流 | `client.Method(ctx, req)` | 一次性调用 | `stream.Recv()` 循环 |
| 客户端流 | `client.Method(ctx)` | `stream.Send(&Req)` 循环 | `stream.CloseAndRecv()` |
| 双向流 | `client.Method(ctx)` | `stream.Send(&Req)` 循环 | `stream.Recv()` 循环（并发） |

---

## 错误处理模式

### 服务端返回错误
```go
// 一元和客户端流
return nil, status.Errorf(codes.InvalidArgument, "error message")

// 服务端流和双向流
return status.Errorf(codes.InvalidArgument, "error message")
```

### 客户端检查错误
```go
// 所有类型都需要检查 Recv() 的错误
resp, err := stream.Recv()
if err == io.EOF {
    // 正常结束
} else if err != nil {
    // 真正的错误
    log.Printf("error: %v", err)
}
```

---

## 选择建议

```
需求：发送一次请求，获取一次响应
  ↓
使用：一元 RPC (Unary)

需求：发送一次请求，获取持续更新的数据
  ↓
使用：服务端流式 (Server Streaming)

需求：持续发送数据，最后获取一个汇总结果
  ↓
使用：客户端流式 (Client Streaming)

需求：双方需要实时交互，同时发送和接收
  ↓
使用：双向流式 (Bidirectional Streaming)
```

---

## 性能对比

| 维度 | 一元 | 服务端流 | 客户端流 | 双向流 |
|-----|------|---------|---------|--------|
| **延迟** | ⭐⭐⭐⭐⭐ 最低 | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐ |
| **吞吐** | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ 最高 |
| **复杂度** | ⭐⭐⭐⭐⭐ 最简单 | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐ 最复杂 |
| **资源占用** | ⭐⭐⭐⭐⭐ 最少 | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐ 较多 |

---

## 实际应用示例

### 一元 RPC
```protobuf
// 获取用户信息
rpc GetUser(GetUserRequest) returns (UserResponse) {}
```

### 服务端流
```protobuf
// 订阅实时股票价格
rpc SubscribeStock(StockRequest) returns (stream StockPrice) {}
```

### 客户端流
```protobuf
// 批量上传日志
rpc UploadLogs(stream LogEntry) returns (UploadSummary) {}
```

### 双向流
```protobuf
// 聊天室
rpc Chat(stream ChatMessage) returns (stream ChatMessage) {}
```

---

## 总结

- **一元 RPC**: 适合简单场景，性能最好
- **服务端流**: 适合数据推送，减少客户端轮询
- **客户端流**: 适合批量数据上传和服务器端聚合
- **双向流**: 适合实时交互场景，最灵活但也最复杂

**选择原则**: 从简单开始，只在真正需要时才使用流式 RPC。
