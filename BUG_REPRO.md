# 修复前故障复现（Docker）

## 项目与标准命令

服务是一个观测计划与帧采集服务。标准构建命令为 `go build ./...`，故障通过对已收满帧的计划再次提交采集请求触发。

## 环境构建与编译

在当前 ARM64 Docker 平台构建 bug 环境镜像成功，容器内 `go version` 输出 `go version go1.22.12 linux/arm64`，`go build ./...` 成功。

## 故障触发步骤

1. 创建一个请求 1 帧的观测计划。
2. 成功提交第一帧，使计划达到收满状态。
3. 再次提交一帧，观察服务返回的错误类别及 HTTP 响应。

## 实际错误输出

```text
--- FAIL: TestFullPlanReturnsConflictForExtraFrame
    application_test.go:63: err=capture rejected: observation state conflict
FAIL
```

## 期望行为

已收满计划再次提交采集应被识别为状态冲突，应用层应保留冲突语义，HTTP 层应返回冲突状态而不是普通参数错误。
