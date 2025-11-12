# 配置示例

本目录包含 LLM 提供商配置的示例文件。

## 使用方法

### 1. 配置 Vault 认证信息

首先在 Vault 中存储提供商的认证信息：

```bash
# OpenAI
vault kv put secret/data/llm/openai api_key="sk-..."

# 国内大模型
vault kv put secret/data/llm/domestic_llm \
  api_key="your-api-key" \
  api_secret="your-api-secret"
```

### 2. 将配置写入 etcd

```bash
# 设置 etcd 端点
export ETCD_ENDPOINTS=http://localhost:2379

# 写入 OpenAI 配置
etcdctl put /ai-gateway/providers/openai @provider-openai.json

# 写入国内大模型配置
etcdctl put /ai-gateway/providers/domestic_llm @provider-domestic.json
```

### 3. 验证配置

```bash
# 查看配置
etcdctl get /ai-gateway/providers/openai --print-value-only | jq .

# 通过 API 验证
curl -X GET http://localhost:8443/v1/providers \
  -H "X-Tenant-ID: demo-tenant"
```

## 配置说明

详细配置说明请参考 [LLM 提供商配置指南](../../../docs/LLM_PROVIDER_CONFIG.md)。

## 文件说明

- `provider-openai.json` - OpenAI 提供商配置示例
- `provider-domestic.json` - 国内大模型提供商配置示例

## 自定义配置

根据实际需求修改以下字段：

- `id` - 提供商唯一标识符（必须与 LangChain4j 注册的 ID 匹配）
- `endpoint` - 提供商 API 端点
- `auth_ref` - Vault 密钥路径（相对于 `llm/` 前缀）
- `regions` - 支持的区域列表
- `capabilities` - 能力配置（流式、工具调用、最大 token 数、嵌入等）
- `failover_priority` - 故障转移优先级（数字越小优先级越高）

