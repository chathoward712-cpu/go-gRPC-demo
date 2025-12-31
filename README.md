# Go gRPC Demo

一个最小的 gRPC 学习用仓库，适合快速熟悉在 Go 中定义 proto、生成代码、编写客户端/服务端并跑通调用流程。

## 环境要求

- Go 1.25（请在本地安装匹配版本）
- `protoc` 编译器
- Go 版插件：`protoc-gen-go`、`protoc-gen-go-grpc`

安装示例（macOS）：

```bash
brew install protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## 推荐目录结构

```
.
├── proto/              # .proto 定义
│   └── service.proto   # Greeter 示例
├── server/             # 服务端
│   └── main.go
├── client/             # 客户端
│   └── main.go
├── go.mod
└── README.md
```

尚未生成的文件请按下方步骤创建。

## 快速开始

1) 定义服务：在 `proto/service.proto` 写入 Greeter 示例

```protobuf
syntax = "proto3";
package service;
option go_package = "./proto";

service Greeter {
  rpc SayHello(HelloRequest) returns (HelloReply) {}
}

message HelloRequest { string name = 1; }
message HelloReply { string message = 1; }
```

2) 生成代码

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/service.proto
```

3) 编写并运行服务端

```bash
go run server/main.go
```

4) 运行客户端验证

```bash
go run client/main.go
```

## 涵盖知识点

- 一元 RPC 与服务/客户端流式 RPC
- 双向流式 RPC
- 拦截器、错误处理
- TLS/SSL、Deadline/超时

## 常用命令

```bash
go mod tidy
go test ./...
go fmt ./...
go vet ./...
```

## 参考资料

- [gRPC-Go 文档](https://grpc.io/docs/languages/go/)
- [Protocol Buffers 文档](https://developers.google.com/protocol-buffers)
- [grpc-go 示例](https://github.com/grpc/grpc-go/tree/master/examples)

## 贡献 & 许可

欢迎提交 Issue/PR。本项目仅供学习，可自由修改。
