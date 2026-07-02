# 二期检索查询改写规格

# 目标

提升运营人员口语化、模糊表达、指代、多意图和带上下文问题的检索召回质量，让系统更稳定地命中项目公共知识库中的知识条目和文档块。

本方案解决的因果链是：运营人员按现场习惯提问，原始问题可能缺少规范术语、上下文实体或明确意图，直接 embedding 后召回不足；系统先把原始问题改写为有限数量的检索查询，再进行多查询检索和 RRF 融合，从而提高相关来源进入回答上下文的概率。

# 使用角色

运营人员：在对话中正常提问，不感知检索查询改写的内部过程，只看到答案和来源引用。

管理员/开发排障人员：通过内部排障数据查看一次回答的改写结果、检索候选、最终来源和降级状态，用于分析召回质量问题。

# 用户故事

作为运营人员
我希望可以用口语化、带上下文的问题提问
从而在不手动组织规范检索词的情况下获得更相关的答案

作为管理员/开发排障人员
我希望能查看一次回答背后的检索查询改写和来源排序过程
从而判断回答质量问题来自改写、知识缺失、排序还是回答生成

# 范围

- 在 RAG 检索前增加检索查询改写步骤。
- 检索查询改写输出三类查询：`standalone_query`、`keyword_queries`、`sub_questions`。
- 所有查询都同时检索知识条目和文档块。
- 多查询检索结果使用 RRF 融合排序。
- 知识条目继续保留软加权优先，不再使用 MVP 阶段的硬回退优先。
- 最终回答 LLM 同时接收原始问题和 `standalone_query`，但回答目标以原始问题为准。
- 保存轻量 `retrieval_trace` 作为检索过程元数据。
- 提供配置开关，允许关闭检索查询改写并回退到原始单查询检索链路。
- 配套离线检索评测 harness，用固定 fixture 验证召回和降级行为。

# 不做的事

- 不引入 Agentic RAG、Multi-Agent、GraphRAG 或 LLM 自主多步检索规划。
- 不引入 BM25、全文搜索引擎或新的检索基础设施；BM25 可作为后续增强。
- 不引入 LLM rerank 或独立 reranker 模型；RRF 仅做候选粗排。
- 不让运营人员编辑、确认或查看检索查询改写结果。
- 不把 `retrieval_trace` 写入公共知识库，不把它作为业务知识。
- 不做语义去重；二期第一版只做同一来源 ID 去重。
- 不让 Query 改写凭空补全近期对话中没有出现的错误码、模块名、配置项、接口名、结论或解决步骤。

# 查询改写输出

Query 改写必须返回严格 JSON：

```json
{
  "standalone_query": "如何排查订单同步失败的问题？",
  "keyword_queries": [
    "订单同步失败",
    "同步任务错误码",
    "订单同步排查"
  ],
  "sub_questions": [
    "订单同步失败的常见原因是什么？",
    "如何查看订单同步任务错误日志？"
  ]
}
```

字段规则：

- `standalone_query`：必填，非空字符串，最多 300 字符；用于消解指代、补全上下文，让问题脱离对话也能理解。
- `keyword_queries`：必填数组，最多 3 个；每个非空，最多 80 字符；用于补充术语、错误码、功能名、配置项、操作路径等短查询。
- `sub_questions`：必填数组，最多 3 个；每个非空，最多 200 字符；仅当原始问题明显多意图时填充，单意图问题必须返回空数组。

多意图的判定标准不是“问题很长”，而是需要查不同知识点才能回答。例如“登录失败怎么处理，密码也重置不了？”是多意图；“登录一直失败，提示 token expired，怎么处理？”是单意图。

# 对话历史

Query 改写使用当前对话最近 6 条消息；不足 6 条时使用全部已有消息。

历史消息只用于消解指代和补全上下文：

- 只使用同一对话、同一项目内的近期消息。
- 不跨对话读取历史。
- 不跨项目读取历史。
- 不把所有历史都传入改写，避免旧上下文污染当前问题。
- 可以使用最近 6 条消息中明确出现的信息。
- 禁止引入近期消息和原始问题中都没有出现的错误码、模块名、配置项、接口名、结论或解决步骤。

# 敏感信息处理

Query 改写和 `retrieval_trace` 中必须对凭据类敏感信息脱敏：

- `token`
- `password`
- `secret`
- `access_key`
- `refresh_token`
- `cookie`
- `api_key`

统一替换为：

```text
[REDACTED_CREDENTIAL]
```

错误码、配置名、模块名、环境名、IP 段等排查和检索必要信息先保留，用于保障召回质量。

# 检索链路

开启检索查询改写后，请求链路为：

```text
原始问题
  → 读取当前对话最近 6 条消息
  → LLM 生成 query_rewrite_result
      - standalone_query: 1 个
      - keyword_queries: 最多 3 个
      - sub_questions: 多意图时最多 3 个，否则空数组
  → 对每个查询生成 embedding
  → 每个查询都检索知识条目 + 文档块
  → 合并同 ID 来源
  → RRF 融合粗排
  → 叠加轻量业务权重
  → 按上下文预算选择 sources
  → LLM 基于 sources 回答原始问题
```

关闭检索查询改写后，请求链路回退为：

```text
原始问题
  → 单查询向量检索
  → 原有回答链路
```

# RRF 粗排

二期第一版直接使用 RRF 融合多查询结果。每个查询分别得到知识条目排序列表和文档块排序列表；同一来源跨查询、跨列表累加 RRF 分。

初始公式：

```text
rrf_score = Σ 1 / (k + rank)

final_score = rrf_score
            + source_type_boost
            + query_type_boost
```

默认参数：

```text
k = 60

source_type_boost:
  knowledge_entry = +0.02
  document_chunk = +0

query_type_boost:
  standalone_query = +0.015
  keyword_query = +0.01
  sub_question = +0.01
```

业务权重只做轻微倾斜，主排序交给 RRF。知识条目因为经过审核获得软加权，但高相关文档块仍可排在知识条目前面。

# 去重和上下文选择

去重规则：

```text
去重键 = source_type + source_id
```

同一来源被多个查询命中时，只保留一份候选，累加 RRF 分，并在 `retrieval_trace` 中记录命中的 query type、query text、rank 和 distance。

二期第一版不做语义去重。不同来源即使内容相似，也继续参与排序和上下文选择。

RRF 只做候选粗排，最终上下文选择由数量上限和字符预算共同决定：

```text
1. RRF + 轻量业务权重得到候选排序。
2. 按排序顺序尝试加入 sources。
3. 加入后不超过 final_source_limit。
4. 加入后不超过 max_context_chars。
5. 超预算的 source 跳过，继续看下一条。
6. 至少保留最高分 source。
```

默认配置：

```text
final_source_limit = 8
max_context_chars = 12000
```

这两个值是上下文预算参数，不是不可变业务规则。

# 回答生成

回答 LLM 同时接收原始问题和 `standalone_query`：

```text
运营人员原始问题：
{original_question}

用于检索的规范化问题：
{standalone_query}

请优先回答运营人员原始问题。规范化问题仅用于帮助理解指代和上下文，不得替代原始问题。
```

`keyword_queries` 和 `sub_questions` 默认不直接作为回答目标，只用于检索和排障记录。

# 降级策略

Query 改写失败时静默降级到原始问题单查询检索，不阻断运营人员问答。

触发降级的情况包括：

- LLM 调用失败。
- LLM 调用超时。
- 返回 JSON 非法。
- 字段缺失。
- 字段为空。
- 字段数量或长度超过限制。
- 改写结果质量明显异常。

降级时记录内部状态：

```text
rewrite_status = failed | timeout | invalid_json | invalid_output | fallback
```

运营人员不感知 Query 改写失败；最多表现为召回质量回到旧链路水平。

# LLM 和配置

Query 改写共用 DeepSeek API，但使用独立模型配置和独立超时。

建议配置项：

```text
QUERY_REWRITE_ENABLED=true
QUERY_REWRITE_MODEL=deepseek-chat
QUERY_REWRITE_TIMEOUT_SECONDS=5
```

当 `QUERY_REWRITE_MODEL` 未配置时，默认沿用回答模型。

代码能力需要分开建模：

```text
GenerateAnswer(...)
RewriteQuery(...)
Crystallize(...)
```

回答、沉淀、改写是三个不同 LLM 任务，不应混用隐式 prompt。

# retrieval_trace

系统保存轻量 `retrieval_trace`，用于管理员/开发排障和后续检索质量分析。

`retrieval_trace` 不进入公共知识库，不作为业务知识，不对运营人员展示。二期第一版可以不做完整前端排障页面，但后端需要记录 trace，预留管理员接口或日志查询能力。

建议记录：

- `original_question`
- `standalone_query`
- `keyword_queries`
- `sub_questions`
- `rewrite_status`
- `rewrite_error`
- 每个 query 命中的 source IDs
- 最终 Top sources
- 每个来源的 final_score
- 每个来源命中的 query type、query text、rank、distance
- `created_at`

生命周期：

- `retrieval_trace` 绑定 assistant message。
- 默认跟随对话记录生命周期。
- 删除对话时同步删除 trace。
- 后续可增加项目级清理策略。

# 测试和评测 harness

二期 Query 改写必须配离线检索评测 harness，不能只依赖主观体验。

评测样例覆盖：

- 口语化问题。
- 指代问题。
- 多意图问题。
- 错误码/配置项问题。
- 单意图清晰问题。
- 无知识命中问题。
- Query 改写失败或返回非法 JSON。
- 凭据类敏感信息脱敏。

每条样例记录：

```text
original_question
recent_messages
expected_source_ids
expected_answer_points
```

评测对比：

```text
baseline:
  原始问题单查询检索

rewrite:
  Query 改写 + 多查询向量检索 + RRF + 上下文预算选择
```

二期第一版 harness 以固定 fixture 的服务级测试为主，不依赖真实数据库：

- fake RewriteQuery。
- fake SimilarKnowledgeEntries / SimilarDocumentChunks。
- 固定候选 rank。
- 断言最终 sources、RRF 排序、ID 去重、上下文预算、降级路径和 trace。

真实数据库只做少量集成 smoke test，用于验证数据库查询、接口和配置开关能跑通。

# 成功标准

- 口语化、指代、多意图样例中，`expected_source_ids` 比原始单查询更稳定地进入最终上下文。
- 单意图清晰问题不会因为强行拆分 `sub_questions` 引入明显噪声。
- 无知识命中问题仍能保持“无法从当前公共知识库确认”，不能因为改写而编造答案。
- Query 改写失败、超时或输出非法时，系统自动降级到原始问题检索。
- 凭据类敏感信息不会以明文进入改写结果或 `retrieval_trace`。
- 运营人员侧交互不增加额外确认步骤，仍只展示答案和来源引用。
- 管理员/开发可以通过 trace 判断一次回答的改写、检索、排序和上下文选择过程。

# 风险

最大风险是 Query 改写看起来更规范，但实际偏离原始问题，导致检索和回答一起跑偏。缓解方式是回答 LLM 以原始问题为准，Query 改写只服务检索，并用固定 harness 验证典型样例。

次要风险包括：多查询扩大候选池导致噪声增加；RRF 粗排后缺少 reranker 导致排序仍不够精细；新增一次 LLM 调用增加延迟和成本；`retrieval_trace` 如果记录过多可能带来存储和敏感信息治理压力。
