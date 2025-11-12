# 客户端调用指南

本文档展示如何使用各种客户端调用 AI Go Gateway。

## 📋 目录

- [Go 客户端](#go-客户端)
- [cURL 命令](#curl-命令)
- [Python 客户端](#python-客户端)
- [JavaScript/TypeScript 客户端](#javascripttypescript-客户端)
- [Postman 配置](#postman-配置)

---

## Go 客户端

### 基础客户端实现

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

type GatewayClient struct {
    BaseURL    string
    TenantID   string
    HTTPClient *http.Client
}

func NewGatewayClient(baseURL, tenantID string) *GatewayClient {
    return &GatewayClient{
        BaseURL:  baseURL,
        TenantID: tenantID,
        HTTPClient: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

// ChatCompletionRequest 聊天完成请求
type ChatCompletionRequest struct {
    Model       string                 `json:"model"`
    Messages    []ChatMessage          `json:"messages"`
    Temperature *float32               `json:"temperature,omitempty"`
    MaxTokens   *int32                 `json:"max_tokens,omitempty"`
    ProviderID  string                 `json:"provider_id,omitempty"`
}

type ChatMessage struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

// ChatCompletionResponse 聊天完成响应
type ChatCompletionResponse struct {
    ID      string        `json:"id"`
    Object  string        `json:"object"`
    Model   string        `json:"model"`
    Choices []ChatChoice  `json:"choices"`
    Usage   *UsageInfo    `json:"usage,omitempty"`
    Meta    ResponseMeta  `json:"meta"`
}

type ChatChoice struct {
    Index        int         `json:"index"`
    Message      ChatMessage `json:"message"`
    FinishReason string      `json:"finish_reason"`
}

type UsageInfo struct {
    PromptTokens     int `json:"prompt_tokens"`
    CompletionTokens int `json:"completion_tokens"`
    TotalTokens      int `json:"total_tokens"`
}

type ResponseMeta struct {
    RequestID  string `json:"request_id"`
    ProviderID string `json:"provider_id,omitempty"`
    LatencyMs  int64  `json:"latency_ms,omitempty"`
}

// ChatCompletion 发送聊天完成请求
func (c *GatewayClient) ChatCompletion(req ChatCompletionRequest) (*ChatCompletionResponse, error) {
    url := c.BaseURL + "/v1/chat/completions"
    
    body, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("marshal request: %w", err)
    }

    httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
    if err != nil {
        return nil, fmt.Errorf("create request: %w", err)
    }

    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("X-Tenant-ID", c.TenantID)
    httpReq.Header.Set("Accept-Language", "zh-CN") // 或 "en-US"

    resp, err := c.HTTPClient.Do(httpReq)
    if err != nil {
        return nil, fmt.Errorf("send request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        bodyBytes, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("API error [%d]: %s", resp.StatusCode, string(bodyBytes))
    }

    var result ChatCompletionResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("decode response: %w", err)
    }

    return &result, nil
}

// EmbeddingRequest 嵌入请求
type EmbeddingRequest struct {
    Model      string   `json:"model"`
    Input      []string `json:"input"`
    ProviderID string   `json:"provider_id,omitempty"`
}

// EmbeddingResponse 嵌入响应
type EmbeddingResponse struct {
    Object string          `json:"object"`
    Data   []EmbeddingData `json:"data"`
    Model  string          `json:"model"`
    Usage  *UsageInfo      `json:"usage,omitempty"`
    Meta   ResponseMeta    `json:"meta"`
}

type EmbeddingData struct {
    Object    string    `json:"object"`
    Index     int       `json:"index"`
    Embedding []float32 `json:"embedding"`
}

// Embedding 生成嵌入向量
func (c *GatewayClient) Embedding(req EmbeddingRequest) (*EmbeddingResponse, error) {
    url := c.BaseURL + "/v1/embeddings"
    
    body, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("marshal request: %w", err)
    }

    httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
    if err != nil {
        return nil, fmt.Errorf("create request: %w", err)
    }

    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("X-Tenant-ID", c.TenantID)

    resp, err := c.HTTPClient.Do(httpReq)
    if err != nil {
        return nil, fmt.Errorf("send request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        bodyBytes, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("API error [%d]: %s", resp.StatusCode, string(bodyBytes))
    }

    var result EmbeddingResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("decode response: %w", err)
    }

    return &result, nil
}

// ListProviders 列出所有提供商
func (c *GatewayClient) ListProviders() (map[string]interface{}, error) {
    url := c.BaseURL + "/v1/providers"
    
    httpReq, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("create request: %w", err)
    }

    httpReq.Header.Set("X-Tenant-ID", c.TenantID)

    resp, err := c.HTTPClient.Do(httpReq)
    if err != nil {
        return nil, fmt.Errorf("send request: %w", err)
    }
    defer resp.Body.Close()

    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("decode response: %w", err)
    }

    return result, nil
}

// 使用示例
func main() {
    client := NewGatewayClient("http://localhost:8443", "demo-tenant")

    // 1. 聊天完成
    chatReq := ChatCompletionRequest{
        Model: "gpt-4",
        Messages: []ChatMessage{
            {Role: "user", Content: "你好，介绍一下Go语言"},
        },
        Temperature: floatPtr(0.7),
        MaxTokens:   int32Ptr(500),
    }

    chatResp, err := client.ChatCompletion(chatReq)
    if err != nil {
        fmt.Printf("❌ Chat completion failed: %v\n", err)
        return
    }

    fmt.Printf("✅ Response: %s\n", chatResp.Choices[0].Message.Content)
    fmt.Printf("📊 Tokens used: %d\n", chatResp.Usage.TotalTokens)
    fmt.Printf("⚡ Latency: %dms\n", chatResp.Meta.LatencyMs)

    // 2. 生成嵌入
    embReq := EmbeddingRequest{
        Model: "text-embedding-ada-002",
        Input: []string{"Go语言", "Python语言"},
    }

    embResp, err := client.Embedding(embReq)
    if err != nil {
        fmt.Printf("❌ Embedding failed: %v\n", err)
        return
    }

    fmt.Printf("✅ Generated %d embeddings\n", len(embResp.Data))
    fmt.Printf("📊 Vector dimension: %d\n", len(embResp.Data[0].Embedding))

    // 3. 列出提供商
    providers, err := client.ListProviders()
    if err != nil {
        fmt.Printf("❌ List providers failed: %v\n", err)
        return
    }

    fmt.Printf("✅ Available providers: %v\n", providers)
}

func floatPtr(f float32) *float32 { return &f }
func int32Ptr(i int32) *int32     { return &i }
```

---

## cURL 命令

### 基础配置

```bash
# 设置变量
GATEWAY_URL="http://localhost:8443"
TENANT_ID="demo-tenant"
```

### 1. 健康检查

```bash
curl -X GET "$GATEWAY_URL/health"
```

### 2. 聊天完成

```bash
# 基础请求
curl -X POST "$GATEWAY_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -H "Accept-Language: zh-CN" \
  -d '{
    "model": "gpt-4",
    "messages": [
      {"role": "user", "content": "你好，介绍一下Go语言"}
    ],
    "temperature": 0.7,
    "max_tokens": 500
  }'

# 指定提供商
curl -X POST "$GATEWAY_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "gpt-4",
    "messages": [
      {"role": "user", "content": "Hello, world"}
    ],
    "provider_id": "openai"
  }'

# 多轮对话
curl -X POST "$GATEWAY_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "gpt-4",
    "messages": [
      {"role": "system", "content": "你是一个专业的Go语言专家"},
      {"role": "user", "content": "Go语言的并发模型是什么？"},
      {"role": "assistant", "content": "Go语言使用goroutines和channels实现并发..."},
      {"role": "user", "content": "能详细解释一下channel吗？"}
    ],
    "temperature": 0.8
  }'
```

### 3. 生成嵌入

```bash
# 单个文本
curl -X POST "$GATEWAY_URL/v1/embeddings" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "text-embedding-ada-002",
    "input": ["Go语言是一种编程语言"]
  }'

# 批量文本
curl -X POST "$GATEWAY_URL/v1/embeddings" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "text-embedding-ada-002",
    "input": [
      "Go语言",
      "Python语言",
      "Java语言"
    ],
    "provider_id": "openai"
  }'
```

### 4. 查看提供商

```bash
curl -X GET "$GATEWAY_URL/v1/providers" \
  -H "X-Tenant-ID: $TENANT_ID"
```

### 5. 查询租户策略

```bash
curl -X GET "$GATEWAY_URL/v1/governance/policies/$TENANT_ID" \
  -H "X-Tenant-ID: $TENANT_ID"
```

### 6. 错误处理示例

```bash
# 测试限流（快速发送多个请求）
for i in {1..150}; do
  curl -X POST "$GATEWAY_URL/v1/chat/completions" \
    -H "Content-Type: application/json" \
    -H "X-Tenant-ID: $TENANT_ID" \
    -d '{
      "model": "gpt-4",
      "messages": [{"role": "user", "content": "test"}]
    }' &
done
wait

# 查看限流响应（应该返回 429）
curl -X POST "$GATEWAY_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "gpt-4",
    "messages": [{"role": "user", "content": "test"}]
  }'
```

---

## Python 客户端

### 完整客户端实现

```python
import requests
import json
from typing import Optional, List, Dict, Any
from dataclasses import dataclass

@dataclass
class ChatMessage:
    role: str
    content: str

@dataclass
class ChatCompletionRequest:
    model: str
    messages: List[ChatMessage]
    temperature: Optional[float] = None
    max_tokens: Optional[int] = None
    provider_id: Optional[str] = None

class GatewayClient:
    def __init__(self, base_url: str, tenant_id: str, timeout: int = 30):
        self.base_url = base_url.rstrip('/')
        self.tenant_id = tenant_id
        self.timeout = timeout
        self.session = requests.Session()
        self.session.headers.update({
            'X-Tenant-ID': tenant_id,
            'Accept-Language': 'zh-CN'
        })

    def chat_completion(
        self,
        model: str,
        messages: List[Dict[str, str]],
        temperature: Optional[float] = None,
        max_tokens: Optional[int] = None,
        provider_id: Optional[str] = None
    ) -> Dict[str, Any]:
        """发送聊天完成请求"""
        url = f"{self.base_url}/v1/chat/completions"
        
        payload = {
            "model": model,
            "messages": messages
        }
        
        if temperature is not None:
            payload["temperature"] = temperature
        if max_tokens is not None:
            payload["max_tokens"] = max_tokens
        if provider_id:
            payload["provider_id"] = provider_id

        response = self.session.post(
            url,
            json=payload,
            timeout=self.timeout
        )
        response.raise_for_status()
        return response.json()

    def embedding(
        self,
        model: str,
        input_texts: List[str],
        provider_id: Optional[str] = None
    ) -> Dict[str, Any]:
        """生成嵌入向量"""
        url = f"{self.base_url}/v1/embeddings"
        
        payload = {
            "model": model,
            "input": input_texts
        }
        
        if provider_id:
            payload["provider_id"] = provider_id

        response = self.session.post(
            url,
            json=payload,
            timeout=self.timeout
        )
        response.raise_for_status()
        return response.json()

    def list_providers(self) -> Dict[str, Any]:
        """列出所有提供商"""
        url = f"{self.base_url}/v1/providers"
        response = self.session.get(url, timeout=self.timeout)
        response.raise_for_status()
        return response.json()

    def get_policy(self, tenant_id: Optional[str] = None) -> Dict[str, Any]:
        """查询租户策略"""
        tenant = tenant_id or self.tenant_id
        url = f"{self.base_url}/v1/governance/policies/{tenant}"
        response = self.session.get(url, timeout=self.timeout)
        response.raise_for_status()
        return response.json()

# 使用示例
if __name__ == "__main__":
    # 创建客户端
    client = GatewayClient(
        base_url="http://localhost:8443",
        tenant_id="demo-tenant"
    )

    # 1. 聊天完成
    try:
        response = client.chat_completion(
            model="gpt-4",
            messages=[
                {"role": "user", "content": "你好，介绍一下Go语言"}
            ],
            temperature=0.7,
            max_tokens=500
        )
        
        print("✅ Chat Completion Response:")
        print(f"   Content: {response['choices'][0]['message']['content']}")
        print(f"   Tokens: {response['usage']['total_tokens']}")
        print(f"   Latency: {response['meta']['latency_ms']}ms")
        print(f"   Provider: {response['meta']['provider_id']}")
        
    except requests.exceptions.HTTPError as e:
        print(f"❌ Error: {e}")
        if e.response.status_code == 429:
            print("   Rate limit exceeded!")
            retry_after = e.response.headers.get('Retry-After')
            print(f"   Retry after: {retry_after} seconds")

    # 2. 生成嵌入
    try:
        response = client.embedding(
            model="text-embedding-ada-002",
            input_texts=["Go语言", "Python语言"]
        )
        
        print("\n✅ Embedding Response:")
        print(f"   Generated {len(response['data'])} embeddings")
        print(f"   Vector dimension: {len(response['data'][0]['embedding'])}")
        
    except requests.exceptions.RequestException as e:
        print(f"❌ Error: {e}")

    # 3. 列出提供商
    try:
        providers = client.list_providers()
        print("\n✅ Available Providers:")
        for provider in providers.get('data', {}).get('providers', []):
            print(f"   - {provider['id']}: {provider['name']} ({provider['status']})")
            
    except requests.exceptions.RequestException as e:
        print(f"❌ Error: {e}")
```

### 安装依赖

```bash
pip install requests
```

---

## JavaScript/TypeScript 客户端

### TypeScript 客户端实现

```typescript
// gateway-client.ts

interface ChatMessage {
  role: 'system' | 'user' | 'assistant';
  content: string;
}

interface ChatCompletionRequest {
  model: string;
  messages: ChatMessage[];
  temperature?: number;
  max_tokens?: number;
  provider_id?: string;
}

interface ChatCompletionResponse {
  id: string;
  object: string;
  model: string;
  choices: Array<{
    index: number;
    message: ChatMessage;
    finish_reason: string;
  }>;
  usage?: {
    prompt_tokens: number;
    completion_tokens: number;
    total_tokens: number;
  };
  meta: {
    request_id: string;
    provider_id?: string;
    latency_ms?: number;
  };
}

interface EmbeddingRequest {
  model: string;
  input: string[];
  provider_id?: string;
}

interface EmbeddingResponse {
  object: string;
  data: Array<{
    object: string;
    index: number;
    embedding: number[];
  }>;
  model: string;
  usage?: {
    prompt_tokens: number;
    total_tokens: number;
  };
  meta: {
    request_id: string;
    provider_id?: string;
    latency_ms?: number;
  };
}

class GatewayClient {
  private baseURL: string;
  private tenantID: string;
  private timeout: number;

  constructor(baseURL: string, tenantID: string, timeout: number = 30000) {
    this.baseURL = baseURL.replace(/\/$/, '');
    this.tenantID = tenantID;
    this.timeout = timeout;
  }

  private async request<T>(
    method: string,
    path: string,
    body?: any
  ): Promise<T> {
    const url = `${this.baseURL}${path}`;
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      'X-Tenant-ID': this.tenantID,
      'Accept-Language': 'zh-CN',
    };

    const options: RequestInit = {
      method,
      headers,
      signal: AbortSignal.timeout(this.timeout),
    };

    if (body) {
      options.body = JSON.stringify(body);
    }

    const response = await fetch(url, options);

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(`API Error [${response.status}]: ${JSON.stringify(error)}`);
    }

    return response.json();
  }

  async chatCompletion(
    request: ChatCompletionRequest
  ): Promise<ChatCompletionResponse> {
    return this.request<ChatCompletionResponse>(
      'POST',
      '/v1/chat/completions',
      request
    );
  }

  async embedding(request: EmbeddingRequest): Promise<EmbeddingResponse> {
    return this.request<EmbeddingResponse>(
      'POST',
      '/v1/embeddings',
      request
    );
  }

  async listProviders(): Promise<any> {
    return this.request('GET', '/v1/providers');
  }

  async getPolicy(tenantID?: string): Promise<any> {
    const tenant = tenantID || this.tenantID;
    return this.request('GET', `/v1/governance/policies/${tenant}`);
  }
}

// 使用示例
async function main() {
  const client = new GatewayClient(
    'http://localhost:8443',
    'demo-tenant'
  );

  try {
    // 1. 聊天完成
    const chatResponse = await client.chatCompletion({
      model: 'gpt-4',
      messages: [
        { role: 'user', content: '你好，介绍一下Go语言' }
      ],
      temperature: 0.7,
      max_tokens: 500,
    });

    console.log('✅ Chat Completion:');
    console.log(`   Content: ${chatResponse.choices[0].message.content}`);
    console.log(`   Tokens: ${chatResponse.usage?.total_tokens}`);
    console.log(`   Latency: ${chatResponse.meta.latency_ms}ms`);

    // 2. 生成嵌入
    const embResponse = await client.embedding({
      model: 'text-embedding-ada-002',
      input: ['Go语言', 'Python语言'],
    });

    console.log('\n✅ Embedding:');
    console.log(`   Generated ${embResponse.data.length} embeddings`);
    console.log(`   Dimension: ${embResponse.data[0].embedding.length}`);

    // 3. 列出提供商
    const providers = await client.listProviders();
    console.log('\n✅ Providers:', providers);

  } catch (error) {
    console.error('❌ Error:', error);
  }
}

// Node.js 使用
if (require.main === module) {
  main();
}

export { GatewayClient };
```

### 浏览器使用示例

```html
<!DOCTYPE html>
<html>
<head>
  <title>AI Gateway Client</title>
</head>
<body>
  <h1>AI Gateway 客户端示例</h1>
  <button onclick="testChat()">测试聊天</button>
  <button onclick="testEmbedding()">测试嵌入</button>
  <pre id="output"></pre>

  <script>
    const GATEWAY_URL = 'http://localhost:8443';
    const TENANT_ID = 'demo-tenant';

    async function chatCompletion(messages) {
      const response = await fetch(`${GATEWAY_URL}/v1/chat/completions`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Tenant-ID': TENANT_ID,
          'Accept-Language': 'zh-CN',
        },
        body: JSON.stringify({
          model: 'gpt-4',
          messages: messages,
          temperature: 0.7,
        }),
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${await response.text()}`);
      }

      return response.json();
    }

    async function testChat() {
      try {
        const result = await chatCompletion([
          { role: 'user', content: '你好，介绍一下Go语言' }
        ]);
        
        document.getElementById('output').textContent = 
          JSON.stringify(result, null, 2);
      } catch (error) {
        document.getElementById('output').textContent = 
          `Error: ${error.message}`;
      }
    }

    async function testEmbedding() {
      try {
        const response = await fetch(`${GATEWAY_URL}/v1/embeddings`, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'X-Tenant-ID': TENANT_ID,
          },
          body: JSON.stringify({
            model: 'text-embedding-ada-002',
            input: ['Go语言', 'Python语言'],
          }),
        });

        const result = await response.json();
        document.getElementById('output').textContent = 
          JSON.stringify(result, null, 2);
      } catch (error) {
        document.getElementById('output').textContent = 
          `Error: ${error.message}`;
      }
    }
  </script>
</body>
</html>
```

---

## Postman 配置

### 环境变量

创建 Postman Environment，设置：

```
gateway_url: http://localhost:8443
tenant_id: demo-tenant
```

### 请求集合

#### 1. Health Check
- **Method**: GET
- **URL**: `{{gateway_url}}/health`
- **Headers**: 无

#### 2. Chat Completion
- **Method**: POST
- **URL**: `{{gateway_url}}/v1/chat/completions`
- **Headers**:
  - `Content-Type: application/json`
  - `X-Tenant-ID: {{tenant_id}}`
  - `Accept-Language: zh-CN`
- **Body** (JSON):
```json
{
  "model": "gpt-4",
  "messages": [
    {"role": "user", "content": "你好，介绍一下Go语言"}
  ],
  "temperature": 0.7,
  "max_tokens": 500
}
```

#### 3. Embedding
- **Method**: POST
- **URL**: `{{gateway_url}}/v1/embeddings`
- **Headers**: 同上
- **Body** (JSON):
```json
{
  "model": "text-embedding-ada-002",
  "input": ["Go语言", "Python语言"]
}
```

#### 4. List Providers
- **Method**: GET
- **URL**: `{{gateway_url}}/v1/providers`
- **Headers**: `X-Tenant-ID: {{tenant_id}}`

---

## 错误处理

### 常见错误码

| 状态码 | 错误码 | 说明 | 处理方式 |
|--------|--------|------|----------|
| 400 | `BAD_REQUEST` | 请求格式错误 | 检查请求参数 |
| 401 | `UNAUTHORIZED` | 未授权 | 检查 X-Tenant-ID |
| 429 | `RATE_LIMIT_EXCEEDED` | 限流超限 | 等待 Retry-After 后重试 |
| 503 | `PROVIDER_UNAVAILABLE` | 提供商不可用 | 重试或使用其他提供商 |
| 500 | `INTERNAL_SERVER_ERROR` | 服务器错误 | 联系支持 |

### 错误响应格式

```json
{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Rate limit exceeded",
    "description": "You have exceeded the allowed request rate",
    "details": {
      "retry_after": "30"
    }
  },
  "meta": {
    "request_id": "abc-123",
    "timestamp": 1699876543,
    "retry_after": 30
  }
}
```

### 重试策略示例

```python
import time
from typing import Callable, Any

def retry_with_backoff(
    func: Callable,
    max_retries: int = 3,
    initial_delay: float = 1.0,
    backoff_factor: float = 2.0
) -> Any:
    """带指数退避的重试"""
    delay = initial_delay
    
    for attempt in range(max_retries):
        try:
            return func()
        except requests.exceptions.HTTPError as e:
            if e.response.status_code == 429:
                retry_after = int(e.response.headers.get('Retry-After', delay))
                if attempt < max_retries - 1:
                    print(f"Rate limited, retrying after {retry_after}s...")
                    time.sleep(retry_after)
                    delay *= backoff_factor
                    continue
            raise
        except Exception as e:
            if attempt < max_retries - 1:
                print(f"Error: {e}, retrying in {delay}s...")
                time.sleep(delay)
                delay *= backoff_factor
                continue
            raise
    
    raise Exception("Max retries exceeded")
```

---

## 性能优化建议

### 1. 连接池

```go
// Go 客户端使用连接池
client := &http.Client{
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
    Timeout: 30 * time.Second,
}
```

### 2. 请求去重

对于相同的请求，可以使用缓存避免重复调用。

### 3. 批量处理

```python
# 批量生成嵌入（一次请求多个文本）
embeddings = client.embedding(
    model="text-embedding-ada-002",
    input_texts=["文本1", "文本2", "文本3", ...]  # 批量处理
)
```

### 4. 异步调用

```python
import asyncio
import aiohttp

async def async_chat_completion(client, messages):
    async with aiohttp.ClientSession() as session:
        async with session.post(
            f"{client.base_url}/v1/chat/completions",
            json={"model": "gpt-4", "messages": messages},
            headers={"X-Tenant-ID": client.tenant_id}
        ) as resp:
            return await resp.json()

# 并发调用
async def main():
    tasks = [
        async_chat_completion(client, [{"role": "user", "content": f"问题{i}"}])
        for i in range(10)
    ]
    results = await asyncio.gather(*tasks)
```

---

## 完整示例代码

所有示例代码位于 `examples/` 目录：

- `examples/go/client.go` - Go 客户端完整实现
- `examples/python/client.py` - Python 客户端
- `examples/javascript/client.ts` - TypeScript 客户端
- `examples/curl/examples.sh` - cURL 脚本集合

---

## 快速测试

### 使用 cURL 快速验证

```bash
# 1. 健康检查
curl http://localhost:8443/health

# 2. 简单聊天
curl -X POST http://localhost:8443/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: demo-tenant" \
  -d '{"model":"gpt-4","messages":[{"role":"user","content":"Hello"}]}'

# 3. 生成嵌入
curl -X POST http://localhost:8443/v1/embeddings \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: demo-tenant" \
  -d '{"model":"text-embedding-ada-002","input":["test"]}'
```

---

**更多示例**: 查看 `examples/` 目录下的完整代码！

