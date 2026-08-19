# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，读取包含三个不同编号站点的列表。

## 实际错误输出
```text
--- FAIL: TestListStationsUsesAscendingStationCode (0.00s)
    station_order_test.go:17: station order = ridge-10, marsh-10, alpine-10, want alpine-10, marsh-10, ridge-10
FAIL
```

## 期望行为
站点列表保持编码升序，分页首项和后续页面的顺序稳定一致。
