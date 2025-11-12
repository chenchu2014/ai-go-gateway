# API Handlers

## 概述

本目录包含网关 API 的请求处理器，实现统一的 LLM 访问接口。

## 处理器列表

### ChatHandler

处理聊天完成请求，支持多种 LLM 提供商。

**端点**: `POST /v1/chat/completions`

**功能**:
- 请求验证和参数绑定
- 提供商选择（指定或默认）
- 请求路由到 LangChain4j
- 响应规范化
- 错误处理和双语错误消息

**请求示例**:
```json
{
  "model": "gpt-4",
  "messages": [
    {"role": "user", "content": "你好"}
  ],
  "temperature": 0.7,
  "max_tokens": 500,
  "provider_id": "openai"
}
```

**响应示例**:
```json
{
  "id": "req-123",
  "object": "chat.completion",
  "created": 1699876543,
  "model": "gpt-4",
  "choices": [{
    "index": 0,
    "message": {
      "role": "assistant",
      "content": "你好！有什么我可以帮助你的吗？"
    },
    "finish_reason": "stop"
  }],
  "usage": {
    "prompt_tokens": 10,
    "completion_tokens": 20,
    "total_tokens": 30
  },
  "meta": {
    "request_id": "abc-123",
    "provider_id": "openai",
    "latency_ms": 234
  }
}
```

### EmbeddingHandler

处理文本嵌入生成请求。

**端点**: `POST /v1/embeddings`

**功能**:
- 批量文本嵌入生成
- 提供商路由
- 向量规范化

**请求示例**:
```json
{
  "model": "text-embedding-ada-002",
  "input": ["文本1", "文本2"],
  "provider_id": "openai"
}
```

### ProviderStatusHandler

管理提供商状态和租户策略查询。

**端点**:
- `GET /v1/providers` - 列出所有提供商
- `GET /v1/governance/policies/{tenantId}` - 查询租户策略

## 使用示例

### 集成 Handlers 到服务器

```go
import (
    "personal/ai-go-gateway/internal/api"
    "personal/ai-go-gateway/internal/api/handlers"
    "personal/ai-go-gateway/internal/providers"
)

// 创建依赖
registry := providers.NewProviderRegistry("openai")
formatter, _ := api.NewResponseFormatter()

// 创建 handlers
chatHandler := handlers.NewChatHandler(registry, formatter)
embeddingHandler := handlers.NewEmbeddingHandler(registry, formatter)
statusHandler := handlers.NewProviderStatusHandler(registry, formatter)

// 注册路由
router.POST("/v1/chat/completions", chatHandler.HandleChatCompletion)
router.POST("/v1/embeddings", embeddingHandler.HandleEmbedding)
router.GET("/v1/providers", statusHandler.HandleListProviders)
```

## 错误处理

所有 handlers 使用统一的错误响应格式：

```json
{
  "error": {
    "code": "PROVIDER_UNAVAILABLE",
    "message": "Provider unavailable",
    "description": "The requested provider is currently unavailable",
    "details": {
      "provider_id": "openai"
    }
  },
  "meta": {
    "request_id": "abc-123",
    "timestamp": 1699876543,
    "retry_after": 30
  }
}
```

支持的错误码：
- `BAD_REQUEST` - 请求格式错误
- `UNAUTHORIZED` - 未授权
- `PROVIDER_UNAVAILABLE` - 提供商不可用
- `PROVIDER_ERROR` - 提供商返回错误
- `RATE_LIMIT_EXCEEDED` - 速率限制超限

## 双语支持

所有错误消息支持中英文双语，通过 `Accept-Language` 或 `X-Language` 头指定：

```bash
# 中文响应
curl -H "Accept-Language: zh-CN" ...

# 英文响应
curl -H "Accept-Language: en-US" ...
```

## 测试

Handlers 有完整的测试覆盖：

```bash
# Contract tests
go test ./tests/contract/

# Integration tests
go test ./tests/integration/

# Unit tests
go test ./tests/unit/providers/
```

## 性能考虑

- 请求验证在 Handler 层完成
- 提供商选择使用缓存
- 响应流式传输（TODO）
- 错误快速失败
- 健康检查缓存

## 后续开发

- [ ] 实现流式响应支持
- [ ] 添加请求/响应缓存
- [ ] 集成 Prometheus 指标
- [ ] 添加 OpenTelemetry tracing
- [ ] 实现重试和故障转移逻辑

