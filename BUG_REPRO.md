# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，取消报表请求后检查服务是否返回取消错误。

## 实际错误输出
```text
--- FAIL: TestSummaryHonorsCanceledContext (0.00s)
    summary_context_test.go:16: expected cancellation error
FAIL
```

## 期望行为
请求上下文取消后，报表查询应尽快停止并返回取消错误，不继续完成无意义的查询。
