# Canopy Observation Hub

Canopy Observation Hub 是一个面向生态调查团队的本地 HTTP 服务，用于登记观测站、记录物种观察、审核观察结果、提交样本质检信息并查看研究汇总。它不依赖外部服务，默认将数据保存在进程内存中，适合离线采样整理和自动化测试。

## 用户与业务对象
调查员负责站点、观察和样本录入；复核员审核观察并关注质量告警；研究协调员读取日期范围内的统计和生态洞察；调查员也可以补充带标签的田野笔记。核心对象包括 `Station`、`Observation`、`Sample`、`Alert`、`FieldNote` 和 `Region`。

## 目录结构
- `cmd/observatory`：HTTP 服务入口。
- `internal/domain`：领域对象、状态和业务不变量。
- `internal/validate`：请求和实体校验。
- `internal/store`：线程安全的内存仓储。
- `internal/service`：站点、观察、样本、田野笔记、区域和汇总业务编排。
- `internal/httpapi`：路由、请求解析、响应和中间件。
- `internal/metrics`：摘要、物种、质量和时间趋势指标计算。
- `internal/codec`：JSON 编解码辅助。

## 运行
```bash
go run ./cmd/observatory
```
服务默认监听 `127.0.0.1:18080`，可通过 `OBSERVATORY_ADDR` 修改。健康检查为 `GET /healthz`。

## API 示例
```bash
curl -X POST http://127.0.0.1:18080/v1/stations \
  -H 'Content-Type: application/json' \
  -d '{"code":"forest-01","name":"North Canopy","region":"north","latitude":35.1,"longitude":139.2,"elevation_m":120,"capacity":12}'

curl http://127.0.0.1:18080/v1/summary?station_code=forest-01

# 获取研究洞察（包含质量、覆盖度、趋势和区域路径）
curl "http://127.0.0.1:18080/v1/insights?station_code=forest-01"
```

## 构建与测试
```bash
go build ./...
go test ./...
```
