# Sky Observation Vault

## 项目目标
Sky Observation Vault 为远程天文台团队提供本地观测计划、采集帧和科学复核协作服务，保持每次观测的生命周期记录。

## 用户角色
- 观测员：提交目标、配置所需帧数并上传采集结果。
- 复核员：查看完整观测、给出接受、拒绝或要求重新采集的决定。

## 核心实体
观测计划、帧采集、复核意见、生命周期事件共同组成一份可追踪的观测记录。

## 业务流程
1. 提交观测计划：校验天体目标、观测员和帧数，建立 queued 计划并记录事件。
2. 记录采集帧：校验曝光、滤镜和校验值，更新捕获进度并记录帧事件。
3. 复核观测计划：记录复核人和决定，推进 accepted、rejected 或 needs_capture 状态。
4. 查看观测详情：按稳定快照返回计划、全部帧、复核意见和事件历史。

## 状态与规则
计划从 queued 进入 capturing，再进入 ready_for_review；复核可进入 accepted、rejected 或 needs_capture。终态不允许继续采集，帧数不能超过请求数，目标和参与者必须经过格式校验。

## 接口与验证
服务入口为 `GET /health`、`POST /v1/observations`、`GET /v1/observations/{id}`、`POST /v1/observations/{id}/frames` 和 `POST /v1/observations/{id}/review`。`.go-annotation-runtime.json` 为每个 workflow 配置真实 HTTP 验证。

## Module blueprint
- `internal/domain`: entities, lifecycle, and validation.
- `internal/store`: synchronized in-memory repository.
- `internal/ingest`: frame acceptance and progress calculation.
- `internal/review`: reviewer assignment and decision handling.
- `internal/events`: append-only lifecycle events.
- `internal/httpapi`: HTTP decoding, routing, and response formatting.
- `internal/service`: orchestration across packages.
- `internal/config`, `internal/ids`, `internal/clock`, `internal/errorsx`, `internal/metrics`, `internal/middleware`, `internal/transport`: infrastructure boundaries.
