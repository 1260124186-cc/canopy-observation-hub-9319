# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在容器内执行 `go test ./...`，向一个暂停维护的站点提交样本。

## 实际错误输出
```text
--- FAIL: TestPausedStationRejectsNewSamples (0.00s)
    paused_station_sample_test.go:19: paused station accepted a new sample
FAIL
```

## 期望行为
暂停站点拒绝新的样本上传，正常站点的采样流程不受影响。
