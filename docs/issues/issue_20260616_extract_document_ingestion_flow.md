# 提取文档入库应用流程

Labels: `ready-for-agent`

## Parent

`docs/specs/2026-06-16-backend-governance-review.md`

## What to build

将管理员上传 Markdown 文档后的入库流程从 HTTP Handler 中收敛到后端应用模块。HTTP 层只负责鉴权、读取上传文件、调用应用模块并返回响应；Markdown 校验、切块、逐块 embedding、文档块构造和持久化由应用模块统一表达。

本 issue 不改变 API 路由、响应结构、数据库 schema、embedding 服务、文档块语义或 Markdown 支持范围。

## Acceptance criteria

- [ ] HTTP Handler 不再直接编排 Markdown 切块、逐块 embedding 和文档块持久化。
- [ ] 文档入库流程有独立测试覆盖成功入库、embedding 失败和空文档/非法格式失败。
- [ ] 文档块的 `project_id`、`ordinal`、`content`、`embedding`、`content_hash`、`created_by_id` 行为保持不变。
- [ ] 失败时 HTTP 状态码和错误语义保持与现有行为一致。
- [ ] 后端测试通过：`go test ./...`。

## Blocked by

None - can start immediately.
