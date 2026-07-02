# 实现多查询检索、ID 去重、RRF 粗排和上下文预算选择

Labels: `ready-for-agent`

## Parent

`docs/specs/query-rewrite.md`

## What to build

把 Query 改写结果真正用于检索：`standalone_query`、`keyword_queries`、`sub_questions` 中的每个查询都生成 embedding，并同时检索知识条目和文档块。候选结果按 `source_type + source_id` 去重，使用 RRF 融合粗排，叠加轻量业务权重，再按来源数量上限和字符预算选择最终 sources。

## Acceptance criteria

- [ ] 每个检索查询都同时检索知识条目和文档块。
- [ ] 同一来源被多个查询命中时按 `source_type + source_id` 合并，并累加 RRF 分。
- [ ] RRF 默认 `k = 60`，知识条目和查询类型只做轻量加权。
- [ ] 最终上下文选择同时遵守 `final_source_limit = 8` 和 `max_context_chars = 12000` 的默认预算。
- [ ] 超过字符预算的来源会被跳过并继续尝试后续候选；至少保留最高分来源。
- [ ] 不做语义去重，不引入 BM25、LLM rerank 或独立 reranker。
- [ ] 服务级测试覆盖 RRF 排序、跨查询合并、知识条目软加权、上下文预算和无来源结果。

## Blocked by

- `docs/issues/issue_20260701_query_rewrite_contract_and_fallback.md`
