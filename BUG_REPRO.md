# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，查询单日洞察报告，并在窗口外保留一条不合格样本。

## 实际错误输出
```text
--- FAIL: TestInsightUsesRequestedWindowForSampleQuality (0.00s)
    insight_sample_window_test.go:25: window quality = {Accepted:1 Review:0 Rejected:1 MeanScore:0.45 MinScore:0 MaxScore:0.9}, want one accepted sample only
FAIL
```

## 期望行为
洞察质量汇总只统计请求日期窗口内的样本，窗口外的质量状态不影响当前报告。
