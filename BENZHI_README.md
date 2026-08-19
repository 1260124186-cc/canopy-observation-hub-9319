# canopy-observation-hub-9319 Docker 交付说明

## 项目概览
- Canopy Observation Hub 是一个面向生态调查团队的本地 HTTP 服务，用于登记观测站、记录物种观察、审核观察结果、提交样本质检信息并查看研究汇总。它不依赖外部服务，默认将数据保存在进程内存中，适合离线采样整理和自动化测试。
- Go module: `example.com/canopy-observation-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/observatory
```

## Docker 构建

```bash
./build_benzhi_docker.sh canopy-observation-hub-9319-benzhi linux/amd64
docker run --rm -it canopy-observation-hub-9319-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `12`, `35`, `80`, `120`, `139`
