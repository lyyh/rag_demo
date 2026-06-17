# 收窄 store consumer 依赖

Labels: `ready-for-agent`

## Parent

`docs/specs/2026-06-16-backend-governance-review.md`

## What to build

让 RAG、审核、文档入库、对话问答等 consumer 只依赖自己实际需要的 store 接口，而不是直接依赖具体 `*store.Store`。接口定义放在 consumer 侧，保持 `store.Store` 作为 GORM adapter。

本 issue 不拆分数据库 schema，不引入 DI 框架，不改变业务行为。它的目标是降低 `store.Store` 方法变化对多个业务链路的波及面，并让各应用模块测试时可用轻量 fake。

## Acceptance criteria

- [ ] RAG 模块只依赖检索所需接口。
- [ ] 审核模块只依赖消息读取、审核项写入和知识条目写入所需接口。
- [ ] 文档入库和对话问答模块只依赖各自流程需要的 store 接口。
- [ ] `store.Store` 不需要知道 consumer 的业务流程。
- [ ] 后端测试通过：`go test ./...`。

## Blocked by

- `docs/issues/issue_20260616_extract_document_ingestion_flow.md`
- `docs/issues/issue_20260616_extract_conversation_answer_flow.md`
