# sky-observation-vault-4566 Docker 交付说明

## 项目概览
- A small, modular Go service for coordinating remote-observatory observation plans and captured frames. It is designed for local demonstrations and uses an in-memory repository.
- Go module: `example.com/skyobservationvault`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/atlasd
```

## Docker 构建

```bash
./build_benzhi_docker.sh sky-observation-vault-4566-benzhi linux/amd64
docker run --rm -it sky-observation-vault-4566-benzhi bash
```

## 环境

- 基础镜像: `golang:1.22`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `800`, `18080`
