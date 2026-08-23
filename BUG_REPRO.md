# 修复前故障复现（Docker）

## 项目与标准命令

项目为 sky-observation-vault-4566，标准验证环境使用 Go 服务项目。

## 环境构建与编译

在当前平台执行 `./build_benzhi_docker.sh sky-observation-vault-4566-benzhi linux/amd64` 构建镜像；镜像内执行 `go build ./...` 已通过。

## 故障触发步骤

在镜像内进入项目目录，执行帧冲突 HTTP 状态回归命令：

`go test -count=1 -run TestFrameConflictKeepsHTTPConflictStatus ./internal/httpapi`

## 实际错误输出

```text
2026/08/23 16:06:13 POST /v1/observations 260.042µs
2026/08/23 16:06:13 POST /v1/observations/obs-000001/frames 25.042µs
2026/08/23 16:06:13 POST /v1/observations/obs-000001/frames 7.583µs
--- FAIL: TestFrameConflictKeepsHTTPConflictStatus
    handler_test.go:65: conflict=400 body={"error":"frame write failed: observation state conflict"}
FAIL
FAIL	example.com/skyobservationvault/internal/httpapi	0.733s
FAIL
```

## 期望行为

当观测计划已达到所需帧数后再次提交帧，接口应返回冲突语义对应的 HTTP 状态，而不是将业务状态冲突误报为普通请求错误。
