# 修复前故障复现（Docker）

## 项目与标准命令

项目为 sky-observation-vault-4566，标准验证环境使用 Go 服务项目。

## 环境构建与编译

在当前平台执行 `./build_benzhi_docker.sh sky-observation-vault-4566-benzhi linux/amd64` 构建镜像；镜像内执行 `go build ./...` 已通过。

## 故障触发步骤

在镜像内进入项目目录，执行并发帧采集回归命令：

`go test -race -count=1 -run TestConcurrentCaptureDoesNotLoseFrames ./internal/service`

## 实际错误输出

```text
--- FAIL: TestConcurrentCaptureDoesNotLoseFrames (0.00s)
    application_test.go:87: captured=1 status=capturing
FAIL
FAIL	example.com/skyobservationvault/internal/service	0.486s
FAIL
```

## 期望行为

两个并发请求均返回成功时，两个帧都应保存在同一观测计划中，采集数量应完整并进入待复核状态。
