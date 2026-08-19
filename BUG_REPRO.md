# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，模拟查询不存在资源并检查 HTTP 错误状态。

## 实际错误输出
```text
--- FAIL: TestWriteServiceErrorMapsMissingResource (0.00s)
    error_status_test.go:13: expected not found status, got 400
FAIL
```

## 期望行为
不存在资源应返回 404，参数格式错误应返回 400，客户端可以据此采取不同处理。
