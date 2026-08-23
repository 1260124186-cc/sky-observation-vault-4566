# 修复前故障复现（Docker）

## 项目与标准命令

项目为 sky-observation-vault-4566，标准验证环境使用 Go 服务项目。

## 环境构建与编译

在当前平台执行 `./build_benzhi_docker.sh sky-observation-vault-4566-benzhi linux/amd64` 构建镜像；镜像内执行 `go build ./...` 已通过。

## 故障触发步骤

在镜像内进入项目目录，执行复核状态持久化回归命令：

`go test -count=1 -run TestReviewDecisionPersistsAcrossLayers ./internal/service`

## 实际错误输出

```text
--- FAIL: TestReviewDecisionPersistsAcrossLayers (0.00s)
    application_test.go:81: stored review=&domain.Review{Reviewer:"lin", Decision:"reject", Note:"clear", ReviewedAt:time.Date(2026, time.August, 23, 8, 21, 47, 197789000, time.UTC)} revision=1 reviewed_events=1
FAIL
FAIL	example.com/skyobservationvault/internal/service	0.524s
FAIL
```

## 期望行为

并发复核请求被接受时，最终状态应对应完整的复核决定，且每次复核的审计事件都应保留，不得出现状态或复核历史丢失。
