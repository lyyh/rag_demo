# 建立离线检索评测 harness

Labels: `ready-for-agent`

## Parent

`docs/specs/query-rewrite.md`

## What to build

建立固定 fixture 的服务级评测 harness，对比 baseline 原始单查询检索和 rewrite 多查询检索。Harness 不依赖真实数据库、真实 embedding 或真实 LLM，使用 fake RewriteQuery、fake store 和固定候选 rank 来验证召回、排序、降级和脱敏行为。

## Acceptance criteria

- [ ] Fixture 覆盖口语化问题、指代问题、多意图问题、错误码/配置项问题、单意图清晰问题、无知识命中问题、非法 JSON 降级和凭据脱敏。
- [ ] 每条 fixture 记录 `original_question`、`recent_messages`、`expected_source_ids`、`expected_answer_points`。
- [ ] Harness 能分别运行 baseline 和 rewrite 两条路径，并断言 expected source 是否进入最终上下文。
- [ ] Harness 覆盖单意图问题不强行生成 `sub_questions` 的行为。
- [ ] Harness 覆盖无知识命中时仍返回无法从当前公共知识库确认的语义。
- [ ] 真实数据库只保留少量 smoke test，用于验证配置开关、数据库查询和接口链路能跑通。

## Blocked by

- `docs/issues/issue_20260701_query_rewrite_multi_query_rrf.md`
