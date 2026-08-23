# 修复前故障复现（Docker）

## 项目与标准命令

服务是一个观测计划与帧采集服务。标准构建命令为 `go build ./...`，故障通过创建计划并提交一帧后查看计划时间线触发。

## 环境构建与编译

在当前 ARM64 Docker 平台构建 bug 环境镜像成功，容器内 `go version` 输出 `go version go1.22.12 linux/arm64`，`go build ./...` 成功。

## 故障触发步骤

1. 创建一个请求 2 帧的观测计划。
2. 成功提交第一帧采集结果。
3. 查看计划事件时间线及采集事件的进度详情。

## 实际错误输出

```text
--- FAIL: TestCaptureEventReportsActualProgress
    application_test.go:61: events=[{created target=M42 ...} {frame_added frame=obs-000001-frame-001 count=2 ...}]
FAIL

--- FAIL: TestEventOrderingMatchesCaptureTimeline
    application_test.go:80: ordered=[{frame_added frame=obs-000001-frame-001 count=2 ...} {created target=M42 ...}]
FAIL
```

## 期望行为

采集事件应报告计划实际已拥有的帧数，即第一帧完成后为 `count=1`；按时间整理的历史应先显示创建事件，再显示采集事件。
