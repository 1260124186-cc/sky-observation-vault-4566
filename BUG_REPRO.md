# 修复前故障复现（Docker）

## 项目与标准命令

服务是一个观测计划与帧采集服务。标准构建命令为 `go build ./...`，故障通过修改查询返回的计划快照后再次读取触发。

## 环境构建与编译

在当前 ARM64 Docker 平台构建 bug 环境镜像成功，容器内 `go version` 输出 `go version go1.22.12 linux/arm64`，`go build ./...` 成功。

## 故障触发步骤

1. 创建一个观测计划并成功采集一帧。
2. 查询该计划并修改返回对象中的帧字段。
3. 再次查询该计划，观察原始帧是否被修改。
4. 创建或查询计划列表，修改返回对象中的事件详情。
5. 再次查询该计划，观察原始事件是否被修改。

## 实际错误输出

```text
--- FAIL: TestInspectionSnapshotDoesNotAliasFrames
    application_test.go:68: stored frame mutated: domain.Frame{ID:"obs-000001-frame-001", Filter:"tampered", ...}
FAIL

--- FAIL: TestListSnapshotDoesNotAliasEvents
    application_test.go:85: stored event mutated through list snapshot
FAIL
```

## 期望行为

查询和列表接口返回的帧、事件快照应与存储隔离；调用方修改返回对象后，后续读取不应发生变化。
