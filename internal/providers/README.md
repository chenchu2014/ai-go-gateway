# Providers Package

## 概述

本包提供与 LangChain4j 编排服务的 gRPC 集成，支持统一访问多个 LLM 提供商。

## 组件

### LangChain4j gRPC Client

`LangChain4jClient` 封装了与 LangChain4j 编排服务的 gRPC 通信。

#### 功能特性

1. **Chat Completion** - 标准聊天完成请求
2. **Streaming Chat** - 流式聊天响应
3. **Embeddings** - 文本嵌入生成
4. **Health Check** - 提供商健康检查

### 使用示例

#### 初始化客户端

```go
import "personal/ai-go-gateway/internal/providers"

cfg := providers.ClientConfig{
    Endpoint:       "localhost:50051",
    Timeout:        15 * time.Second,
    UseInsecure:    true, // 仅开发环境使用
    ConnectTimeout: 5 * time.Second,
}

client, err := providers.NewLangChain4jClient(cfg)
if err != nil {
    log.Fatal(err)
}
defer client.Close()
```

#### 发送 Chat Completion 请求

```go
import "personal/ai-go-gateway/internal/providers/langchain4jpb"

req := &langchain4jpb.ChatCompletionRequest{
    ProviderId: "openai",
    Model:      "gpt-4",
    Messages: []*langchain4jpb.ChatMessage{
        {
            Role:    "user",
            Content: "你好，请介绍一下Go语言。",
        },
    },
    Temperature: ptrFloat32(0.7),
    MaxTokens:   ptrInt32(500),
}

ctx := context.Background()
resp, err := client.ChatCompletion(ctx, req)
if err != nil {
    log.Printf("请求失败: %v", err)
    return
}

fmt.Printf("响应: %s\n", resp.Choices[0].Message.Content)
fmt.Printf("消耗令牌: %d\n", resp.Usage.TotalTokens)
```

#### 流式响应

```go
req := &langchain4jpb.ChatCompletionRequest{
    ProviderId: "openai",
    Model:      "gpt-4",
    Messages: []*langchain4jpb.ChatMessage{
        {Role: "user", Content: "讲个故事"},
    },
    Stream: true,
}

stream, err := client.StreamChatCompletion(ctx, req)
if err != nil {
    log.Fatal(err)
}

for {
    resp, err := stream.Recv()
    if err == io.EOF {
        break
    }
    if err != nil {
        log.Printf("流错误: %v", err)
        break
    }
    
    if len(resp.Choices) > 0 {
        fmt.Print(resp.Choices[0].Message.Content)
    }
}
```

#### 生成 Embeddings

```go
req := &langchain4jpb.EmbeddingRequest{
    ProviderId: "openai",
    Model:      "text-embedding-ada-002",
    Input:      []string{"文本1", "文本2"},
}

resp, err := client.Embedding(ctx, req)
if err != nil {
    log.Fatal(err)
}

for _, emb := range resp.Embeddings {
    fmt.Printf("向量维度: %d\n", len(emb.Vector))
}
```

#### 健康检查

```go
resp, err := client.HealthCheck(ctx, "openai")
if err != nil {
    log.Printf("健康检查失败: %v", err)
    return
}

fmt.Printf("状态: %s, 延迟: %dms\n", resp.Status, resp.LatencyMs)
```

## Proto 定义

gRPC 服务定义位于 `proto/langchain4j/orchestrator.proto`。

### 重新生成代码

当 proto 文件更新时，运行：

```bash
make proto-gen
# 或直接使用
buf generate
```

生成的代码位于 `internal/providers/langchain4jpb/`。

## Mock Server

用于测试的 mock server 实现在 `langchain4jpb/mock_server.go`。

### 测试示例

```go
import "personal/ai-go-gateway/internal/providers/langchain4jpb"

// 创建 mock server
mockServer := langchain4jpb.NewMockOrchestratorServer()

// 自定义响应行为
mockServer.ChatCompletionFunc = func(ctx context.Context, req *langchain4jpb.ChatCompletionRequest) (*langchain4jpb.ChatCompletionResponse, error) {
    return &langchain4jpb.ChatCompletionResponse{
        RequestId: "test-123",
        Choices: []*langchain4jpb.ChatChoice{
            {
                Message: &langchain4jpb.ChatMessage{
                    Role:    "assistant",
                    Content: "自定义响应",
                },
            },
        },
    }, nil
}

// 注册到 gRPC server
langchain4jpb.RegisterOrchestratorServiceServer(grpcServer, mockServer)
```

## 测试

运行单元测试：

```bash
go test -v ./tests/unit/providers/
```

测试覆盖：
- ✅ Chat Completion（标准和自定义响应）
- ✅ Streaming Chat Completion
- ✅ Embedding 生成
- ✅ Health Check
- ✅ Mock Server 钩子函数

## 配置

在 `config.Config` 中配置：

```go
LangChain4j: LangChain4jConfig{
    GRPCEndpoint: "langchain4j-service:50051",
    Timeout:      15 * time.Second,
}
```

环境变量：
- `LANGCHAIN4J_GRPC` - gRPC 服务地址
- `LANGCHAIN4J_TIMEOUT` - 请求超时时间

## 依赖

- `google.golang.org/grpc` - gRPC 框架
- `google.golang.org/protobuf` - Protocol Buffers
- `buf` - Proto 文件管理和代码生成

## 架构集成

```
Gateway API
    ↓
Provider Registry
    ↓
LangChain4jClient (本包)
    ↓ gRPC
LangChain4j Orchestrator Service
    ↓
实际的 LLM Providers (OpenAI, 国内厂商等)
```

## 错误处理

客户端会自动处理：
- 连接超时
- 请求超时
- gRPC 错误传播

建议实现重试逻辑在更上层（如 Provider Registry）。

## 性能考虑

- 使用连接池（gRPC 默认）
- 支持流式传输减少延迟
- 超时配置防止长时间阻塞
- Health Check 用于负载均衡和故障转移

## 后续开发

- [ ] 实现 Provider Registry - 管理多个 provider 实例
- [ ] 添加重试和故障转移逻辑
- [ ] 集成 OpenTelemetry tracing
- [ ] 实现请求/响应的 observability 埋点

