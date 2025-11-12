#!/bin/bash

# AI Go Gateway - 开发环境启动脚本

set -e

echo "🚀 Starting AI Go Gateway in development mode..."
echo ""

# 检查必要的环境变量
check_env() {
    local var_name=$1
    local var_value=${!var_name}
    
    if [ -z "$var_value" ]; then
        echo "⚠️  Warning: $var_name not set, using default or will fail"
        return 1
    else
        echo "✅ $var_name is set"
        return 0
    fi
}

echo "📋 Checking environment variables..."
echo ""

# 可选环境变量（有默认值）
export ENVIRONMENT=${ENVIRONMENT:-development}
export GATEWAY_PORT=${GATEWAY_PORT:-8443}

# 必需环境变量
REQUIRED_VARS=(
    "REDIS_URL"
    "ETCD_ENDPOINTS"
    "VAULT_ADDR"
    "VAULT_ROLE_ID"
    "VAULT_SECRET_ID"
    "LANGCHAIN4J_GRPC"
)

MISSING_COUNT=0
for var in "${REQUIRED_VARS[@]}"; do
    if ! check_env "$var"; then
        MISSING_COUNT=$((MISSING_COUNT + 1))
    fi
done

echo ""

if [ $MISSING_COUNT -gt 0 ]; then
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "⚠️  $MISSING_COUNT required environment variable(s) missing"
    echo ""
    echo "💡 Quick setup for local development:"
    echo ""
    echo "   export REDIS_URL=redis://localhost:6379"
    echo "   export ETCD_ENDPOINTS=localhost:2379"
    echo "   export VAULT_ADDR=http://localhost:8200"
    echo "   export VAULT_ROLE_ID=your-role-id"
    echo "   export VAULT_SECRET_ID=your-secret-id"
    echo "   export LANGCHAIN4J_GRPC=localhost:50051"
    echo ""
    echo "Or use Docker Compose for dependencies:"
    echo "   cd deploy && docker-compose up -d"
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo ""
    read -p "Continue anyway? (y/N): " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "❌ Startup cancelled"
        exit 1
    fi
fi

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🎯 Starting gateway with configuration:"
echo "   Environment: $ENVIRONMENT"
echo "   Port:        $GATEWAY_PORT"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 启动网关
go run cmd/gateway/main.go

