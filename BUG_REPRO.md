# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，提交名称带空格的物种观测并读取站点汇总。

## 实际错误输出
```text
--- FAIL: TestObservationStoresCanonicalSpeciesName (0.00s)
    species_name_normalization_test.go:23: species = " Oak ", want oak
FAIL
```

## 期望行为
等价的物种名称统一保存，并在站点汇总中只作为一个物种统计。
