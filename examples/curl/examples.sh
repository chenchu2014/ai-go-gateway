#!/bin/bash

# AI Go Gateway - cURL 示例脚本

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8443}"
TENANT_ID="${TENANT_ID:-demo-tenant}"

echo "🚀 AI Gateway cURL Examples"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Gateway URL: $GATEWAY_URL"
echo "Tenant ID: $TENANT_ID"
echo ""

# 颜色输出
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 1. 健康检查
echo -e "${BLUE}1️⃣  Health Check${NC}"
curl -s -X GET "$GATEWAY_URL/health" | jq '.' || echo "Response: $(curl -s -X GET "$GATEWAY_URL/health")"
echo ""

# 2. 聊天完成 - 基础
echo -e "${BLUE}2️⃣  Chat Completion - Basic${NC}"
curl -s -X POST "$GATEWAY_URL/v1/chat/completions" \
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
  }' | jq '.' || echo "Response received"
echo ""

# 3. 聊天完成 - 指定提供商
echo -e "${BLUE}3️⃣  Chat Completion - With Provider${NC}"
curl -s -X POST "$GATEWAY_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "gpt-4",
    "messages": [
      {"role": "user", "content": "Hello, world"}
    ],
    "provider_id": "openai"
  }' | jq '.meta.provider_id, .choices[0].message.content' || echo "Response received"
echo ""

# 4. 多轮对话
echo -e "${BLUE}4️⃣  Chat Completion - Multi-turn${NC}"
curl -s -X POST "$GATEWAY_URL/v1/chat/completions" \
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
  }' | jq '.choices[0].message.content' || echo "Response received"
echo ""

# 5. 生成嵌入 - 单个
echo -e "${BLUE}5️⃣  Embedding - Single${NC}"
curl -s -X POST "$GATEWAY_URL/v1/embeddings" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "text-embedding-ada-002",
    "input": ["Go语言是一种编程语言"]
  }' | jq '.data[0].index, .data[0].embedding | length' || echo "Response received"
echo ""

# 6. 生成嵌入 - 批量
echo -e "${BLUE}6️⃣  Embedding - Batch${NC}"
curl -s -X POST "$GATEWAY_URL/v1/embeddings" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "model": "text-embedding-ada-002",
    "input": [
      "Go语言",
      "Python语言",
      "Java语言"
    ]
  }' | jq '.data | length, .[0].embedding | length' || echo "Response received"
echo ""

# 7. 列出提供商
echo -e "${BLUE}7️⃣  List Providers${NC}"
curl -s -X GET "$GATEWAY_URL/v1/providers" \
  -H "X-Tenant-ID: $TENANT_ID" | jq '.' || echo "Response received"
echo ""

# 8. 查询租户策略
echo -e "${BLUE}8️⃣  Get Tenant Policy${NC}"
curl -s -X GET "$GATEWAY_URL/v1/governance/policies/$TENANT_ID" \
  -H "X-Tenant-ID: $TENANT_ID" | jq '.' || echo "Response received"
echo ""

# 9. 测试限流（快速发送请求）
echo -e "${BLUE}9️⃣  Test Rate Limiting${NC}"
echo "Sending 10 rapid requests..."
for i in {1..10}; do
  response=$(curl -s -w "\n%{http_code}" -X POST "$GATEWAY_URL/v1/chat/completions" \
    -H "Content-Type: application/json" \
    -H "X-Tenant-ID: $TENANT_ID" \
    -d '{
      "model": "gpt-4",
      "messages": [{"role": "user", "content": "test"}]
    }')
  
  http_code=$(echo "$response" | tail -n1)
  if [ "$http_code" = "429" ]; then
    echo -e "${GREEN}✅ Rate limit triggered (429)${NC}"
    break
  fi
  echo -n "."
done
echo ""
echo ""

# 10. 错误处理示例
echo -e "${BLUE}🔟 Error Handling - Missing Field${NC}"
curl -s -X POST "$GATEWAY_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: $TENANT_ID" \
  -d '{
    "messages": [{"role": "user", "content": "test"}]
  }' | jq '.error' || echo "Response received"
echo ""

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✅ All examples completed!"
echo ""
echo "💡 Tips:"
echo "   - Install jq for JSON formatting: brew install jq"
echo "   - Set GATEWAY_URL and TENANT_ID environment variables"
echo "   - Check gateway logs for detailed information"

