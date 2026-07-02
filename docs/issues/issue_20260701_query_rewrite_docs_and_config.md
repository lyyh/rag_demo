# 更新二期检索查询改写的开发者文档和运行配置示例

Labels: `ready-for-agent`

## Parent

`docs/specs/query-rewrite.md`

## What to build

补充开发者和部署者需要的配置、排障和验证说明。文档说明二期 Query 改写的开关、默认参数、降级语义、trace 用途、评测 harness 运行方式，以及它与 MVP 基础 RAG 的阶段关系。

## Acceptance criteria

- [ ] `.env.example` 或等价配置示例包含 Query 改写相关配置项。
- [ ] README 或用户指南中的开发/部署说明解释如何启用、关闭和排障 Query 改写。
- [ ] 文档明确 Query 改写不对运营人员展示，不改变公共知识库写入规则。
- [ ] 文档链接到 `docs/specs/query-rewrite.md`，并说明 BM25、reranker、Agentic RAG 不在二期第一版范围内。
- [ ] 文档说明如何运行离线检索评测 harness。

## Blocked by

- `docs/issues/issue_20260701_query_rewrite_contract_and_fallback.md`
- `docs/issues/issue_20260701_query_rewrite_multi_query_rrf.md`
- `docs/issues/issue_20260701_query_rewrite_retrieval_trace.md`
