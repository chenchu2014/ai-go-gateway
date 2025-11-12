# LLM 提供商配置指南

本文档说明如何配置被代理的 LLM 提供商。

## 概述

AI Go Gateway 通过以下方式管理 LLM 提供商配置：

1. **etcd** - 存储提供商元数据配置（支持热重载）
2. **Vault** - 存储提供商认证凭据（API keys、tokens 等）
3. **LangChain4j** - 实际的 LLM 编排服务（通过 gRPC 连接）

## 配置流程

### 1. 在 Vault 中存储认证信息

首先，将提供商的认证信息存储在 HashiCorp Vault 中。

#### 使用 Vault CLI

```bash
# 设置 Vault 地址（如果未设置）
export VAULT_ADDR=https://vault.internal

# 登录 Vault（使用 AppRole 或其他方式）
vault auth -method=approle role_id=<ROLE_ID> secret_id=<SECRET_ID>

# 存储 OpenAI API Key
vault kv put secret/data/llm/openai \
  api_key="sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"

# 存储国内 LLM 的认证信息（示例）
vault kv put secret/data/llm/domestic_llm \
  api_key="your-api-key" \
  api_secret="your-api-secret"

# 存储自定义 LLM 的认证信息
vault kv put secret/data/llm/custom_provider \
  token="your-token" \
  endpoint="https://api.example.com"
```

#### Vault 路径格式

- 基础路径：`secret/data/llm/{provider_id}`
- 完整路径由配置中的 `VAULT_MOUNT_PATH` 环境变量决定（默认为 `secret/data`）
- 最终路径：`{mount_path}/llm/{provider_id}`

### 2. 在 etcd 中配置提供商元数据

提供商配置以 JSON 格式存储在 etcd 中，路径为：`/ai-gateway/providers/{provider_id}`

#### 配置格式

根据 `ProviderProfile` 数据模型，配置应包含以下字段：

```json
{
  "id": "openai",
  "name": "OpenAI GPT",
  "vendor_type": "OPENAI",
  "regions": ["us-east-1", "us-west-2"],
  "status": "ACTIVE",
  "capabilities": {
    "supports_streaming": true,
    "supports_tools": true,
    "max_tokens": 4096,
    "embedding": true
  },
  "endpoint": "https://api.openai.com/v1",
  "auth_ref": "llm/openai",
  "latency_slo_ms": 400,
  "failover_priority": 1
}
```

#### 字段说明

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | string (UUID) | ✅ | 提供商唯一标识符，必须与 LangChain4j 注册的 ID 匹配 |
| `name` | string | ✅ | 提供商显示名称 |
| `vendor_type` | enum | ✅ | 供应商类型：`OPENAI`, `DOMESTIC`, `OPEN_SOURCE`, `CUSTOM` |
| `regions` | array[string] | ✅ | 支持的区域列表（至少 1 个） |
| `status` | enum | ✅ | 状态：`ACTIVE`, `DEGRADED`, `DISABLED` |
| `capabilities` | object | ✅ | 能力配置 |
| `capabilities.supports_streaming` | boolean | ✅ | 是否支持流式响应 |
| `capabilities.supports_tools` | boolean | ✅ | 是否支持工具调用 |
| `capabilities.max_tokens` | integer | ✅ | 最大 token 数 |
| `capabilities.embedding` | boolean | ✅ | 是否支持嵌入向量 |
| `endpoint` | string (URL) | ✅ | 提供商 API 端点（必须是 HTTPS） |
| `auth_ref` | string | ✅ | Vault 密钥路径引用（相对于 `llm/` 前缀） |
| `latency_slo_ms` | integer | ❌ | 延迟 SLO（毫秒），默认 400 |
| `failover_priority` | integer | ❌ | 故障转移优先级（数字越小优先级越高） |

#### 使用 etcdctl 配置

```bash
# 设置 etcd 端点
export ETCD_ENDPOINTS=http://localhost:2379

# 创建 OpenAI 提供商配置
cat > /tmp/provider-openai.json <<EOF
{
  "id": "openai",
  "name": "OpenAI GPT",
  "vendor_type": "OPENAI",
  "regions": ["us-east-1"],
  "status": "ACTIVE",
  "capabilities": {
    "supports_streaming": true,
    "supports_tools": true,
    "max_tokens": 4096,
    "embedding": true
  },
  "endpoint": "https://api.openai.com/v1",
  "auth_ref": "llm/openai",
  "latency_slo_ms": 400,
  "failover_priority": 1
}
EOF

# 写入 etcd
etcdctl put /ai-gateway/providers/openai @/tmp/provider-openai.json

# 创建国内 LLM 提供商配置
cat > /tmp/provider-domestic.json <<EOF
{
  "id": "domestic_llm",
  "name": "国内大模型",
  "vendor_type": "DOMESTIC",
  "regions": ["cn-beijing"],
  "status": "ACTIVE",
  "capabilities": {
    "supports_streaming": true,
    "supports_tools": false,
    "max_tokens": 2048,
    "embedding": true
  },
  "endpoint": "https://api.domestic-llm.com/v1",
  "auth_ref": "llm/domestic_llm",
  "latency_slo_ms": 500,
  "failover_priority": 2
}
EOF

etcdctl put /ai-gateway/providers/domestic_llm @/tmp/provider-domestic.json
```

### 3. 验证配置

#### 检查 etcd 中的配置

```bash
# 列出所有提供商
etcdctl get /ai-gateway/providers/ --prefix

# 查看特定提供商
etcdctl get /ai-gateway/providers/openai

# 格式化输出 JSON
etcdctl get /ai-gateway/providers/openai --print-value-only | jq .
```

#### 通过 API 验证

启动 Gateway 后，可以通过 API 查看已配置的提供商：

```bash
curl -X GET http://localhost:8443/v1/providers \
  -H "X-Tenant-ID: demo-tenant"
```

响应示例：

```json
{
  "data": {
    "providers": [
      {
        "id": "openai",
        "name": "OpenAI GPT",
        "status": "ACTIVE",
        "vendor_type": "OPENAI",
        "regions": ["us-east-1"],
        "capabilities": {
          "supports_streaming": true,
          "supports_tools": true,
          "max_tokens": 4096,
          "embedding": true
        }
      }
    ]
  }
}
```

## 配置示例

### 示例 1: OpenAI

```json
{
  "id": "openai",
  "name": "OpenAI GPT-4",
  "vendor_type": "OPENAI",
  "regions": ["us-east-1"],
  "status": "ACTIVE",
  "capabilities": {
    "supports_streaming": true,
    "supports_tools": true,
    "max_tokens": 8192,
    "embedding": true
  },
  "endpoint": "https://api.openai.com/v1",
  "auth_ref": "llm/openai",
  "latency_slo_ms": 400,
  "failover_priority": 1
}
```

**Vault 配置：**
```bash
vault kv put secret/data/llm/openai api_key="sk-..."
```

### 示例 2: 国内大模型（如通义千问）

```json
{
  "id": "qwen",
  "name": "通义千问",
  "vendor_type": "DOMESTIC",
  "regions": ["cn-hangzhou"],
  "status": "ACTIVE",
  "capabilities": {
    "supports_streaming": true,
    "supports_tools": false,
    "max_tokens": 2048,
    "embedding": false
  },
  "endpoint": "https://dashscope.aliyuncs.com/api/v1",
  "auth_ref": "llm/qwen",
  "latency_slo_ms": 500,
  "failover_priority": 2
}
```

**Vault 配置：**
```bash
vault kv put secret/data/llm/qwen api_key="sk-..."
```

### 示例 3: 开源模型（如本地部署）

```json
{
  "id": "local-llama",
  "name": "Local Llama Model",
  "vendor_type": "OPEN_SOURCE",
  "regions": ["local"],
  "status": "ACTIVE",
  "capabilities": {
    "supports_streaming": true,
    "supports_tools": false,
    "max_tokens": 4096,
    "embedding": false
  },
  "endpoint": "https://llm.internal:8080/v1",
  "auth_ref": "llm/local-llama",
  "latency_slo_ms": 800,
  "failover_priority": 3
}
```

**Vault 配置：**
```bash
vault kv put secret/data/llm/local-llama token="internal-token"
```

## 热重载

Gateway 通过 etcd watcher 实现配置热重载，无需重启服务：

1. **更新配置**：直接修改 etcd 中的配置
2. **自动生效**：Gateway 会自动检测变化并重新加载
3. **验证**：通过 API 或日志确认配置已更新

```bash
# 更新提供商状态
etcdctl put /ai-gateway/providers/openai '{
  "id": "openai",
  "name": "OpenAI GPT",
  "vendor_type": "OPENAI",
  "regions": ["us-east-1"],
  "status": "DEGRADED",  # 更新状态
  ...
}'
```

## 环境变量配置

确保 Gateway 可以访问 etcd 和 Vault：

```bash
# etcd 配置
export ETCD_ENDPOINTS=http://localhost:2379
export ETCD_PREFIX=/ai-gateway  # 可选，默认为 /ai-gateway
export ETCD_DIAL_TIMEOUT=5s     # 可选，默认为 5s

# Vault 配置
export VAULT_ADDR=https://vault.internal
export VAULT_ROLE_ID=<your-role-id>
export VAULT_SECRET_ID=<your-secret-id>
export VAULT_NAMESPACE=<namespace>  # 可选
export VAULT_MOUNT_PATH=secret/data # 可选，默认为 secret/data

# LangChain4j 配置
export LANGCHAIN4J_GRPC=langchain4j-service:50051
export LANGCHAIN4J_TIMEOUT=15s  # 可选，默认为 15s
```

## 常见问题

### Q: 如何添加新的提供商？

A: 
1. 在 Vault 中存储认证信息：`vault kv put secret/data/llm/{provider_id} ...`
2. 在 etcd 中创建配置：`etcdctl put /ai-gateway/providers/{provider_id} @config.json`
3. 确保 LangChain4j 服务中已注册该提供商
4. Gateway 会自动检测并加载新配置

### Q: 如何禁用某个提供商？

A: 更新 etcd 中的 `status` 字段为 `DISABLED`：

```bash
# 获取当前配置
CONFIG=$(etcdctl get /ai-gateway/providers/openai --print-value-only)

# 更新状态（使用 jq）
echo "$CONFIG" | jq '.status = "DISABLED"' | etcdctl put /ai-gateway/providers/openai -
```

### Q: 如何查看提供商的认证信息？

A: 认证信息存储在 Vault 中，使用 Vault CLI 查看：

```bash
vault kv get secret/data/llm/openai
```

### Q: 配置更新后没有生效？

A: 
1. 检查 etcd 连接是否正常
2. 查看 Gateway 日志确认是否收到 watch 事件
3. 验证 JSON 格式是否正确
4. 确认 etcd 路径前缀是否正确（`ETCD_PREFIX`）

### Q: 如何配置多个区域？

A: 在 `regions` 字段中指定多个区域：

```json
{
  "regions": ["us-east-1", "us-west-2", "eu-west-1"]
}
```

注意：不能混合不兼容的合规区域（如 CN + EU），除非有明确豁免。

## 相关文档

- [数据模型定义](../specs/001-multi-llm-gateway/data-model.md)
- [快速开始指南](../specs/001-multi-llm-gateway/quickstart.md)
- [配置包文档](../internal/config/README.md)
- [提供商包文档](../internal/providers/README.md)

