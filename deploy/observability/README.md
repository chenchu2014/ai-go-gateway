# Observability Stack

本目录包含 AI Gateway 的可观测性栈配置。

## 组件

- **OpenTelemetry Collector**: 统一收集 metrics、traces 和 logs
- **Prometheus**: 指标存储和查询
- **Grafana**: 可视化仪表板
- **Tempo**: 分布式追踪存储
- **Loki**: 日志聚合

## 快速开始

### 启动所有服务

```bash
cd deploy/observability
docker-compose up -d
```

### 访问界面

- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090
- **Tempo**: http://localhost:3200

### 停止服务

```bash
docker-compose down
```

### 清理数据

```bash
docker-compose down -v
```

## 配置说明

### OpenTelemetry Collector

- 接收端口:
  - `4317`: OTLP gRPC
  - `4318`: OTLP HTTP
- 配置文件: `otel-collector-config.yaml`

### Prometheus

- Web UI: http://localhost:9090
- 抓取间隔: 15秒
- 配置文件: `prometheus.yaml`
- 告警规则: `prometheus-rules.yaml`

### Grafana

- 默认密码: admin/admin
- 数据源自动配置:
  - Prometheus (metrics)
  - Tempo (traces)
  - Loki (logs)
- Dashboard 目录: `grafana/dashboards/`

### 告警规则

配置了以下告警:

- **HighErrorRate**: 错误率 > 5%
- **HighRateLimitViolations**: 限流违规过多
- **ProviderUnavailable**: 提供商不可用
- **HighLatency**: P95 延迟 > 1s
- **TelemetryLoss**: 遥测数据丢失

## 网关配置

在网关中配置 OpenTelemetry 导出器：

```bash
export OBSERVABILITY_COLLECTOR_ENDPOINT=localhost:4317
```

## 开发提示

### 查看日志

```bash
# 查看所有服务日志
docker-compose logs -f

# 查看特定服务
docker-compose logs -f otel-collector
docker-compose logs -f prometheus
docker-compose logs -f grafana
```

### 重新加载配置

```bash
# Prometheus (支持热重载)
curl -X POST http://localhost:9090/-/reload

# 其他服务需要重启
docker-compose restart otel-collector
```

### 验证指标

```bash
# 检查 Prometheus targets
curl http://localhost:9090/api/v1/targets

# 查询指标
curl 'http://localhost:9090/api/v1/query?query=up'
```

## 生产部署

生产环境建议：

1. 使用持久化存储卷
2. 配置告警接收器 (AlertManager)
3. 启用 TLS
4. 配置认证和授权
5. 调整资源限制
6. 配置数据保留策略
7. 启用高可用部署

## 故障排查

### Collector 无法启动

检查配置文件语法：
```bash
docker-compose logs otel-collector
```

### Prometheus 无法抓取

1. 检查 targets 状态: http://localhost:9090/targets
2. 确认网关暴露了指标端点
3. 检查网络连通性

### Grafana 无法连接数据源

1. 检查数据源配置
2. 验证服务间网络连通性
3. 查看 Grafana 日志

## 相关文档

- [OpenTelemetry Docs](https://opentelemetry.io/docs/)
- [Prometheus Docs](https://prometheus.io/docs/)
- [Grafana Docs](https://grafana.com/docs/)
- [Tempo Docs](https://grafana.com/docs/tempo/)
