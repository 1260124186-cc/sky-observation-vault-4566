# 修复前故障复现（Docker）

## 项目与标准命令

服务是一个观测计划与帧采集服务。标准构建命令为 `go build ./...`，故障通过完成一次创建、采集和复核工作流后读取运行指标触发。

## 环境构建与编译

在当前 ARM64 Docker 平台构建 bug 环境镜像成功，容器内 `go version` 输出 `go version go1.22.12 linux/arm64`，`go build ./...` 成功。

## 故障触发步骤

1. 创建一个请求 1 帧的观测计划。
2. 成功提交 1 帧采集结果。
3. 成功复核该计划。
4. 读取健康检查中的指标，并导出 `frames` 指标行与指标标签。

## 实际错误输出

```text
--- FAIL: TestMetricsStayAlignedAfterWorkflow
    application_test.go:64: counters=map[created:2 frames:0 reviews:1]
FAIL

--- FAIL: TestMetricExportsKeepCounterNames
    application_test.go:71: line="frames 1"
FAIL
```

## 期望行为

创建、帧采集和复核应分别只增加各自对应的成功计数；导出的指标行和标签应保留正确的指标名称并使用对应计数值。
