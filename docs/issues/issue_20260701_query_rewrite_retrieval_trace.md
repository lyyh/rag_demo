# 持久化 retrieval_trace 并绑定助手消息

Labels: `ready-for-agent`

## Parent

`docs/specs/query-rewrite.md`

## What to build

保存一次 assistant 回答对应的轻量 `retrieval_trace`。Trace 记录原始问题、改写结果、改写状态、错误类型、各查询命中的来源、最终 sources、final_score，以及每个来源命中的 query type、query text、rank 和 distance。Trace 只作为检索过程元数据，不进入公共知识库，不对运营人员展示。

## Acceptance criteria

- [ ] 每次成功生成助手消息时，保存与该助手消息绑定的 `retrieval_trace`。
- [ ] 改写成功、关闭开关和降级路径都能记录可区分的 `rewrite_status`。
- [ ] Trace 中不明文保存凭据类敏感信息。
- [ ] 删除对话时同步删除相关 trace。
- [ ] Trace 不进入知识条目、文档块、审核队列或运营人员可见的来源引用。
- [ ] 数据库迁移、存储读写和对话删除级联行为有测试覆盖。

## Blocked by

- `docs/issues/issue_20260701_query_rewrite_contract_and_fallback.md`
- `docs/issues/issue_20260701_query_rewrite_multi_query_rrf.md`
