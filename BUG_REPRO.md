# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，提交名称仅有大小写或空格差异的重复测量项。

## 实际错误输出
```text
--- FAIL: TestSampleRejectsEquivalentMeasurementNames (0.00s)
    measurement_name_normalization_test.go:22: equivalent measurement names must not be accepted twice
FAIL
```

## 期望行为
同一测量项的格式差异应被识别为重复输入，单项测量使用统一名称保存。
