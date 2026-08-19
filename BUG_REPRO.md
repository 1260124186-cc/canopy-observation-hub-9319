# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，使用 offset 为 1、limit 为 2 的分页请求。

## 实际错误输出
```text
--- FAIL: TestSlicePageIncludesRequestedLimit (0.00s)
    pagination_test.go:9: unexpected page: []string{"b"}
FAIL
```

## 期望行为
分页从 offset 开始返回 limit 条记录，数据不足一页时返回剩余记录且不越界。
