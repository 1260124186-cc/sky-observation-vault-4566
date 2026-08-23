# 修复前故障复现（Docker）

## 项目与标准命令

服务是一个观测计划与帧采集服务。标准构建命令为 `go build ./...`，故障通过对已采集计划发起重新采集复核请求并查看事件时间线触发。

## 环境构建与编译

在当前 ARM64 Docker 平台构建 bug 环境镜像成功，容器内 `go version` 输出 `go version go1.22.12 linux/arm64`，`go build ./...` 成功。

## 故障触发步骤

1. 创建一个请求 1 帧的观测计划。
2. 成功提交一帧采集结果。
3. 以 `request_capture` 决策提交复核请求。
4. 查看返回的事件时间线，并检查事件类型注册结果。

## 实际错误输出

```text
--- FAIL: TestRequestCaptureKeepsResetEventKind
    application_test.go:71: events=[{created target=M42 ...} {frame_added ...} {reviewed decision=request_capture ...} {reviewed capture requested ...}]
FAIL

--- FAIL: TestResetEventIsRegistered
    application_test.go:78: reset event kind must be registered
FAIL
```

## 期望行为

重新采集应产生可识别的 `reset` 事件；事件类型注册表及审计输出应认可并保留该类型。
