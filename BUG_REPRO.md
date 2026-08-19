# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，运行两个审核员同时处理同一条待审核观测的场景。

## 实际错误输出
```text
--- FAIL: TestConcurrentReviewOnlyOneTransition (0.00s)
    observation_concurrency_test.go:43: expected one successful review, got 2
FAIL
```

## 期望行为
并发审核同一条观测时只能有一个审核成功，另一个请求应明确失败，且先完成的审核结果不被覆盖。
