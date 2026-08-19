# 修复前故障复现（Docker）

## 项目与标准命令
镜像基于 `golang:1.26.2`，容器内执行 `go build ./...` 与 `go test ./...`。

## 环境构建与编译
当前平台为 `linux/arm64`。Docker 镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤
在质量评估模块为空的部署配置下运行 `go test ./...`，请求监测站洞察报告。

## 实际错误输出
```text
panic: runtime error: invalid memory address or nil pointer dereference
example.com/canopy-observation-hub/internal/service.(*QualityService).AlertCount
FAIL
```

## 期望行为
质量评估模块不可用时仍返回观测统计、时间线等基础洞察，质量告警按空结果处理，不产生 500 或进程崩溃。
