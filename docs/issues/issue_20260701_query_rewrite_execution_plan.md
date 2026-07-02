# 二期检索查询改写执行计划

Labels: `ready-for-agent`

## Parent

`docs/specs/query-rewrite.md`

## What to build

将二期检索查询改写规格拆成可独立接单的执行切片。每个切片都应能在完成后独立验证，并尽量保持 AFK 可执行；需要人工确认产品、架构或排障体验边界的切片标记为 HITL。

本计划已确认，并已按依赖顺序发布为独立 issue。后续执行以已发布的独立 issue 为准。

Published issues:

- `docs/issues/issue_20260701_query_rewrite_contract_and_fallback.md`
- `docs/issues/issue_20260701_query_rewrite_multi_query_rrf.md`
- `docs/issues/issue_20260701_query_rewrite_retrieval_trace.md`
- `docs/issues/issue_20260701_query_rewrite_trace_view.md`
- `docs/issues/issue_20260701_query_rewrite_eval_harness.md`
- `docs/issues/issue_20260701_query_rewrite_docs_and_config.md`

## Proposed slices

### 1. 接入检索查询改写契约和降级路径

Type: AFK

Blocked by: None - can start immediately.

User stories covered:

- 运营人员可以用口语化、带上下文的问题提问。

What to build:

在现有对话问答链路中接入 Query 改写能力的最小闭环：支持配置开关、独立模型配置、独立超时、严格 JSON 输出解析、字段校验、凭据类脱敏和失败降级。开启时调用改写服务，关闭或失败时静默回到原始问题单查询检索。回答生成需要同时接收原始问题和 `standalone_query`，但以原始问题为回答目标。

Acceptance criteria:

- [ ] 支持 `QUERY_REWRITE_ENABLED`、`QUERY_REWRITE_MODEL`、`QUERY_REWRITE_TIMEOUT_SECONDS` 配置；未配置改写模型时沿用回答模型。
- [ ] Query 改写输出严格校验 `standalone_query`、`keyword_queries`、`sub_questions` 的必填、数量和长度规则。
- [ ] 改写失败、超时、JSON 非法、字段缺失、字段超限或结果为空时，问答流程不中断并回退到原始问题检索。
- [ ] Query 改写输入只包含当前问题和当前对话最近 6 条消息。
- [ ] 凭据类敏感信息在改写结果中替换为 `[REDACTED_CREDENTIAL]`。
- [ ] 回答 LLM 的 prompt 同时包含原始问题和 `standalone_query`，并明确以原始问题为准。
- [ ] 服务级测试覆盖成功改写、关闭开关、非法 JSON、超时/失败降级、最近 6 条消息和凭据脱敏。

### 2. 实现多查询检索、ID 去重、RRF 粗排和上下文预算选择

Type: AFK

Blocked by:

- Slice 1

User stories covered:

- 运营人员可以用口语化、带上下文的问题提问。

What to build:

把 Query 改写结果真正用于检索：`standalone_query`、`keyword_queries`、`sub_questions` 中的每个查询都生成 embedding，并同时检索知识条目和文档块。候选结果按 `source_type + source_id` 去重，使用 RRF 融合粗排，叠加轻量业务权重，再按来源数量上限和字符预算选择最终 sources。

Acceptance criteria:

- [ ] 每个检索查询都同时检索知识条目和文档块。
- [ ] 同一来源被多个查询命中时按 `source_type + source_id` 合并，并累加 RRF 分。
- [ ] RRF 默认 `k = 60`，知识条目和查询类型只做轻量加权。
- [ ] 最终上下文选择同时遵守 `final_source_limit = 8` 和 `max_context_chars = 12000` 的默认预算。
- [ ] 超过字符预算的来源会被跳过并继续尝试后续候选；至少保留最高分来源。
- [ ] 不做语义去重，不引入 BM25、LLM rerank 或独立 reranker。
- [ ] 服务级测试覆盖 RRF 排序、跨查询合并、知识条目软加权、上下文预算和无来源结果。

### 3. 持久化 retrieval_trace 并绑定助手消息

Type: AFK

Blocked by:

- Slice 1
- Slice 2

User stories covered:

- 管理员/开发排障人员可以查看一次回答背后的检索查询改写和来源排序过程。

What to build:

保存一次 assistant 回答对应的轻量 `retrieval_trace`。Trace 记录原始问题、改写结果、改写状态、错误类型、各查询命中的来源、最终 sources、final_score，以及每个来源命中的 query type、query text、rank 和 distance。Trace 只作为检索过程元数据，不进入公共知识库，不对运营人员展示。

Acceptance criteria:

- [ ] 每次成功生成助手消息时，保存与该助手消息绑定的 `retrieval_trace`。
- [ ] 改写成功、关闭开关和降级路径都能记录可区分的 `rewrite_status`。
- [ ] Trace 中不明文保存凭据类敏感信息。
- [ ] 删除对话时同步删除相关 trace。
- [ ] Trace 不进入知识条目、文档块、审核队列或运营人员可见的来源引用。
- [ ] 数据库迁移、存储读写和对话删除级联行为有测试覆盖。

### 4. 提供管理员/开发排障查看入口

Type: HITL

Blocked by:

- Slice 3

User stories covered:

- 管理员/开发排障人员可以查看一次回答背后的检索查询改写和来源排序过程。

What to build:

提供最小排障查看入口，让管理员或开发可以按助手消息查看对应 `retrieval_trace`。二期第一版不做完整前端排障页面；但需要明确是提供管理员 API、后端日志查询，还是在现有管理员界面增加轻量入口。

Acceptance criteria:

- [ ] 明确二期第一版的排障入口形态：管理员 API、后端日志查询或轻量管理员界面。
- [ ] 排障入口只对管理员或开发排障身份开放，不对运营人员开放。
- [ ] 可以查看 original question、standalone query、keyword queries、sub questions、rewrite status、最终 sources 和 final score。
- [ ] 返回内容继续遵守凭据类敏感信息脱敏规则。
- [ ] 如果选择 API 入口，需要同步更新 API 契约和权限测试。

### 5. 建立离线检索评测 harness

Type: AFK

Blocked by:

- Slice 2

User stories covered:

- 运营人员可以用口语化、带上下文的问题提问。
- 管理员/开发排障人员可以判断召回质量变化。

What to build:

建立固定 fixture 的服务级评测 harness，对比 baseline 原始单查询检索和 rewrite 多查询检索。Harness 不依赖真实数据库、真实 embedding 或真实 LLM，使用 fake RewriteQuery、fake store 和固定候选 rank 来验证召回、排序、降级和脱敏行为。

Acceptance criteria:

- [ ] Fixture 覆盖口语化问题、指代问题、多意图问题、错误码/配置项问题、单意图清晰问题、无知识命中问题、非法 JSON 降级和凭据脱敏。
- [ ] 每条 fixture 记录 `original_question`、`recent_messages`、`expected_source_ids`、`expected_answer_points`。
- [ ] Harness 能分别运行 baseline 和 rewrite 两条路径，并断言 expected source 是否进入最终上下文。
- [ ] Harness 覆盖单意图问题不强行生成 `sub_questions` 的行为。
- [ ] Harness 覆盖无知识命中时仍返回无法从当前公共知识库确认的语义。
- [ ] 真实数据库只保留少量 smoke test，用于验证配置开关、数据库查询和接口链路能跑通。

### 6. 更新二期检索查询改写的开发者文档和运行配置示例

Type: AFK

Blocked by:

- Slice 1
- Slice 2
- Slice 3

User stories covered:

- 管理员/开发排障人员可以判断召回质量变化。

What to build:

补充开发者和部署者需要的配置、排障和验证说明。文档说明二期 Query 改写的开关、默认参数、降级语义、trace 用途、评测 harness 运行方式，以及它与 MVP 基础 RAG 的阶段关系。

Acceptance criteria:

- [ ] `.env.example` 或等价配置示例包含 Query 改写相关配置项。
- [ ] README 或用户指南中的开发/部署说明解释如何启用、关闭和排障 Query 改写。
- [ ] 文档明确 Query 改写不对运营人员展示，不改变公共知识库写入规则。
- [ ] 文档链接到 `docs/specs/query-rewrite.md`，并说明 BM25、reranker、Agentic RAG 不在二期第一版范围内。
- [ ] 文档说明如何运行离线检索评测 harness。

## Open questions for approval

- [x] 这个粒度是否合适，还是需要把 Slice 1 拆得更小？
- [x] Slice 4 标记为 HITL 是否正确，还是你希望直接默认做管理员 API，从而改成 AFK？
- [x] Slice 6 是否应该并入各实现 issue，还是保留为独立收尾 issue？
- [x] 是否还需要一个单独 issue 更新 ADR，记录二期从 MVP 硬回退检索演进到 Query 改写 + RRF？

## Blocked by

None - published as independent issues.
