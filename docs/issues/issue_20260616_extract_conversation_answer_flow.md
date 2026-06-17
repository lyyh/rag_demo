# 提取对话问答应用流程

Labels: `ready-for-agent`

## Parent

`docs/specs/2026-06-16-backend-governance-review.md`

## What to build

将运营人员发送问题后的完整问答流程收敛到后端应用模块。HTTP 层只负责鉴权、请求解析、调用应用模块并返回响应；应用模块统一管理对话加载、运营人员消息写入、默认标题更新、RAG 生成、助手消息写入和失败语义。

RAG 模块继续负责 embedding、知识条目优先检索、文档块回退和 LLM 生成，但不直接写入对话消息。

本 issue 不改变 API 路由、响应结构、数据库 schema、检索策略、标题生成规则或 RAG 失败时保留运营人员消息的现有语义。

## Acceptance criteria

- [ ] HTTP Handler 不再直接编排运营人员消息写入、标题更新和 RAG 调用顺序。
- [ ] RAG 模块不再直接持久化助手消息，只返回生成文本和来源。
- [ ] 对话问答应用流程有独立测试覆盖：成功问答、默认标题更新、非默认标题保留、RAG 失败时不写助手消息。
- [ ] 现有 `askQuestion` 响应仍包含 `question`、`answer` 和 `sources`。
- [ ] 后端测试通过：`go test ./...`。

## Blocked by

None - can start immediately.
