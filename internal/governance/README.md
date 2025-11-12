# Governance Package

## 概述

本包提供服务治理功能，包括速率限制、突发控制和配额管理。所有操作通过 Redis + Lua 脚本实现原子性保证。

## RedisStore

`RedisStore` 是核心组件，封装了 Redis 连接池和治理相关的 Lua 脚本。

### 功能特性

1. **速率限制 (Rate Limiting)**
   - 滑动窗口计数器算法
   - 支持按租户的每分钟请求限制
   - 原子性增量操作，确保并发安全

2. **突发控制 (Burst Control)**
   - 基于时间戳的有序集合
   - 防止短时间内的流量激增
   - 自动清理过期的时间戳记录

3. **配额跟踪 (Quota Tracking)**
   - 令牌消耗机制
   - 支持长周期配额（如月度配额）
   - 原子性检查和扣减操作

### 使用示例

#### 初始化

```go
import "personal/ai-go-gateway/internal/governance"

store, err := governance.NewRedisStore(
    "redis://localhost:6379",
    "gateway:gov",
)
if err != nil {
    log.Fatal(err)
}
defer store.Close()
```

#### 速率限制检查

```go
ctx := context.Background()
tenantID := "tenant-123"

// 每分钟 100 个请求的限制
result, err := store.CheckRateLimit(ctx, tenantID, 60, 100)
if err != nil {
    log.Printf("rate limit check failed: %v", err)
    return
}

if !result.Allowed {
    log.Printf("rate limit exceeded, retry after %d seconds", result.RetryAfterSec)
    return
}

log.Printf("request allowed, current count: %d/%d", result.CurrentCount, result.Limit)
```

#### 突发控制检查

```go
// 每秒最多 10 个请求的突发限制
result, err := store.CheckBurst(ctx, tenantID, 1000, 10)
if err != nil {
    log.Printf("burst check failed: %v", err)
    return
}

if !result.Allowed {
    log.Printf("burst limit exceeded, retry after %d ms", result.RetryAfterMs)
    return
}

log.Printf("burst check passed, current burst: %d/%d", result.CurrentBurst, result.BurstLimit)
```

#### 配额检查和消耗

```go
// 检查并消耗 500 个令牌，月度配额 100000
tokensToConsume := int64(500)
quotaLimit := int64(100000)
quotaPeriod := int64(2592000) // 30 天

result, err := store.CheckAndConsumeQuota(ctx, tenantID, tokensToConsume, quotaLimit, quotaPeriod)
if err != nil {
    log.Printf("quota check failed: %v", err)
    return
}

if !result.Allowed {
    log.Printf("quota exceeded, resets at %v", result.ResetAt)
    return
}

log.Printf("quota consumed: %d, remaining: %d", result.Consumed, result.Remaining)
```

### Lua 脚本

所有治理操作都通过 Lua 脚本在 Redis 服务端执行，确保原子性：

- `scripts/rate_limit.lua` - 速率限制脚本
- `scripts/burst_check.lua` - 突发控制脚本
- `scripts/quota_check.lua` - 配额管理脚本

### Redis 键结构

```
{prefix}:rate:{tenantID}    - 速率限制计数器（String）
{prefix}:burst:{tenantID}   - 突发控制时间戳集合（Sorted Set）
{prefix}:quota:{tenantID}   - 配额使用量（String）
```

### 测试

单元测试使用 `miniredis` 进行内存模拟，无需真实 Redis 实例：

```bash
go test -v ./tests/unit/governance/
```

测试覆盖：
- ✅ Redis 连接和 Ping
- ✅ 速率限制的允许/拒绝逻辑
- ✅ 突发控制的时间窗口管理
- ✅ 配额的原子性消耗
- ✅ 并发场景下的原子性保证
- ✅ 计数器重置操作

### 性能考虑

1. **Lua 脚本优化**：所有逻辑在 Redis 服务端执行，减少网络往返
2. **连接池**：使用 `redis.UniversalClient` 支持连接池和集群模式
3. **键过期**：自动设置 TTL，避免键累积

### 配置要求

在 `config.Config` 中需要配置：

```go
Redis: RedisConfig{
    URL: "redis://localhost:6379",  // 支持 redis://, rediss://, redis-sentinel://
}

Governance: GovernanceConfig{
    RedisKeyPrefix: "gateway:gov",  // Redis 键前缀
}
```

### 错误处理

- Redis 连接失败：返回连接错误，应用应实施重试或降级策略
- Lua 脚本执行失败：返回脚本错误，检查 Redis 版本兼容性（需要 Redis 2.6+）
- 键不存在：被视为初始状态（计数为 0）

### 监控指标

建议监控以下指标：

- Redis 连接池状态
- 速率限制拒绝率
- 突发控制触发次数
- 配额消耗趋势
- Lua 脚本执行延迟

### 依赖

- `github.com/redis/go-redis/v9` - Redis 客户端
- `github.com/alicebob/miniredis/v2` - 测试用 Redis 模拟器

### 扩展性

支持以下 Redis 部署模式：
- ✅ 单实例
- ✅ 主从复制
- ✅ Sentinel 高可用
- ✅ Cluster 集群模式

通过配置不同的 Redis URL 即可切换：

```go
// 单实例
"redis://localhost:6379"

// Sentinel
"redis-sentinel://sentinel1:26379,sentinel2:26379?master=mymaster"

// TLS
"rediss://localhost:6380"
```

## 后续开发

- [ ] 实现 `engine.go` - 治理引擎，整合 Redis Store 和租户策略
- [ ] 添加治理中间件 - Gin 中间件集成
- [ ] 实现策略管理 - 从 etcd 读取租户策略
- [ ] 添加监控指标 - Prometheus 指标导出

