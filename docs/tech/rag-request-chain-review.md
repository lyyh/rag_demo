# 用户提问 → 检索 → 生成回答 全链路审查

> **审查日期**: 2026-06-17
> **审查分支**: `refactor_20260616`
> **覆盖模块**: HTTP Router → Conversation Service → RAG Service → Embedding Service → LLM Service → Store (pgvector)

---

## 整体调用链图

```
WorkspaceView.vue (ask)
  → ApiClient.askQuestion()          [POST /api/projects/:pid/conversations/:cid/messages]
    → askQuestion handler            [internal/httpapi/router.go:297]
      → authorizeConversation()      [router.go:452 - JWT鉴权 + 项目权限 + 对话归属]
        → conversation.Ask()          [internal/conversation/service.go:44]
          → 1. 保存用户消息到 DB
          → 2. 更新对话标题（首次提问自动取前40字符）
          → 3. rag.GenerateAnswer()   [internal/rag/service.go:49]   ← 核心 RAG 管线
            → a. Embedding            [internal/embedding/service.go:40 - DashScope API]
            → b. retrieveSources()    [internal/rag/service.go:71]   ← 分层检索
            → c. LLM GenerateAnswer   [internal/llm/service.go:52 - DeepSeek API]
          → 4. 保存助手消息到 DB
      → 返回 {question, answer, sources}
```

---

## 阶段一：HTTP 入口与鉴权

**文件：** `backend/internal/httpapi/router.go`

路由注册在第 56 行：

```go
secure.POST("/projects/:projectID/conversations/:conversationID/messages", handler.askQuestion)
```

### `askQuestion` handler（第 297-321 行）

做了三件事：

### 1. `authorizeConversation()`（第 452-479 行）— 三层校验

| 校验层 | 函数 | 检查内容 |
|---|---|---|
| 项目授权 | `authorizeProject()` | 解析 `projectID` UUID + `CanAccessProject()` 检查 |
| 对话存在性 | `FindConversation()` | 确认对话属于当前项目 |
| 对话归属 | `OperatorID == claims.UserID` | 运营人员只能访问自己创建的对话；Admin 可访问所有 |

### 2. 请求验证

`ShouldBindJSON` + 空字符串检查

### 3. 委托给 `conversation.Ask()`

错误通过 `upstreamStatus()`（第 511 行）映射到 HTTP 状态码

### 鉴权模型总结

```
┌─────────────────────────────────────────────────────┐
│ 授权检查要点                                          │
│                                                      │
│ 1. JWT Parse → Claims (user_id, role, project_id)    │
│ 2. Admin 可跨项目；Operator 只能访问绑定项目            │
│ 3. Operator 只能访问自己创建的对话                      │
│ 4. 所有查询都带 project_id 过滤                        │
└─────────────────────────────────────────────────────┘
```

---

## 阶段二：Conversation Service

**文件：** `backend/internal/conversation/service.go`

`Ask()` 方法（第 44-82 行）是一个编排器，按顺序执行：

```go
func (s *Service) Ask(ctx, projectID, conversationID, question) (Answer, error) {
  // 1. 加载对话（存在性校验）
  conversation, err := s.store.FindConversation(ctx, projectID, conversationID)

  // 2. 保存用户消息（role=operator）
  operatorMessage, err := s.store.AppendMessage(ctx, domain.ConversationMessage{
    Role: "operator", ...
  })

  // 3. 自动标题更新：如果标题仍是默认的"新对话"，截取问题前40个字符
  if title, ok := titleUpdate(conversation.Title, question); ok {
    s.store.UpdateConversationTitleIfCurrent(ctx, ...)
  }

  // 4. 调用 RAG 管线（核心！）
  generated, err := s.generator.GenerateAnswer(ctx, projectID, question)

  // 5. 保存助手消息（role=assistant）
  assistantMessage, err := s.store.AppendMessage(ctx, domain.ConversationMessage{
    Role: "assistant", ...
  })

  // 6. 返回 {Question, Answer, Sources}
  return Answer{Question: operatorMessage, Answer: assistantMessage, Sources: generated.Sources}
}
```

### 关键设计观察

- ✅ 用户消息在调用 LLM **之前**就入库了，保证即使 LLM 失败，用户问题也不会丢失
- ✅ 助手消息的 `Content` 直接取 `generated.Text`，与 `sources` 分开保存
- ✅ 标题更新使用了条件更新（`WHERE title = currentTitle`），无并发覆盖问题

---

## 阶段三：RAG 管线 — 核心

**文件：** `backend/internal/rag/service.go`

`GenerateAnswer()`（第 49-69 行）是三段式管线：

```
用户问题
  │
  ▼
┌──────────────────────────────────────┐
│ ① Embedding                          │
│    embedding.EmbedText(question)      │
│    → DashScope API (text-embedding-v4)│
│    → 1024维 float32 向量              │
└──────────────┬───────────────────────┘
               ▼
┌──────────────────────────────────────┐
│ ② 分层检索 retrieveSources()          │
│                                       │
│   Layer 1: Q&A 知识条目               │
│     SimilarKnowledgeEntries()         │
│     → pgvector <=> cosine distance    │
│     → 取 top-N（默认5）                │
│     │                                 │
│     判断条件：                         │
│     entries[0].Distance > 0.35?       │
│     （或结果为空）→ 触发 Layer 2       │
│     entries[0].Distance ≤ 0.35?       │
│     → 仅返回 Q&A，不走 Layer 2         │
│     │                                 │
│   Layer 2: 文档块回退                  │
│     SimilarDocumentChunks()           │
│     → pgvector <=> cosine distance    │
│     → 取 top-N 追加到 sources          │
└──────────────┬───────────────────────┘
               ▼
┌──────────────────────────────────────┐
│ ③ LLM 生成回答                        │
│    llm.GenerateAnswer(question,       │
│      sources)                         │
│    → DeepSeek API (deepseek-chat)     │
│    → System + User prompt + 上下文    │
│    → temperature=0.2 (低创造力)        │
└──────────────┬───────────────────────┘
               ▼
        return {Text, Sources}
```

### 分层检索详细逻辑

`retrieveSources()`（第 71-108 行）：

```go
func (s *Service) retrieveSources(ctx, projectID, queryEmbedding) ([]llm.Source, error) {
  // Layer 1: 查知识条目
  entries, err := s.store.SimilarKnowledgeEntries(ctx, projectID, queryEmbedding, s.retrievalLimit)

  needsDocumentFallback := len(entries) == 0 || entries[0].Distance > s.qaMaxDistance
  if !needsDocumentFallback {
    return sources, nil  // ← 仅知识条目，结果足够好
  }

  // Layer 2: 查文档块
  chunks, err := s.store.SimilarDocumentChunks(ctx, projectID, queryEmbedding, s.retrievalLimit)
  // ... 追加到 sources
  return sources, nil
}
```

### 关键参数

| 参数 | 默认值 | 环境变量 | 含义 |
|---|---|---|---|
| `qaMaxDistance` | 0.35 | `QA_MAX_DISTANCE` | Q&A 最优距离超过此值触发文档块回退 |
| `retrievalLimit` | 5 | `RETRIEVAL_LIMIT` | 知识条目和文档块各自检索的 top-N |

### 设计决策分析

| 要点 | 说明 |
|---|---|
| **QA优先策略** | 知识条目（人工审核过的 Q&A）有更高信号质量，优先使用 |
| **回退阈值 0.35** | pgvector `<=>` 算子是**余弦距离**（0=完全一致，2=完全相反）。阈值 0.35 是经验参数，可调 |
| **合并策略** | 回退时知识条目和文档块**合并**到一个 sources 列表传给 LLM |
| **Top-N 固定** | 知识条目和文档块各检索 5 条，最多 10 条 context |

---

## 阶段四：数据库向量检索

**文件：** `backend/internal/store/store.go`

### SQL 查询结构

两个查询完全对称：

```sql
-- 知识条目检索
SELECT *, embedding <=> ?::vector AS distance
FROM knowledge_entries
WHERE project_id = ? AND deleted_at IS NULL
ORDER BY embedding <=> ?::vector
LIMIT ?

-- 文档块检索（同模式）
SELECT *, embedding <=> ?::vector AS distance
FROM document_chunks
WHERE project_id = ? AND deleted_at IS NULL
ORDER BY embedding <=> ?::vector
LIMIT ?
```

### 向量类型处理

`domain/vector.go` 中的 `Vector` 类型实现：
- `Value()` → 序列化为 `[f1,f2,...]` 格式传给 pgvector
- `Scan()` → 从 pgvector 文本格式反序列化为 `[]float32`

### 数据模型关系

```
Project (项目)
  ├── User (账号, 含 role + project_id)
  ├── Document (上传文档)
  │     └── DocumentChunk (文档块, 含 1024维 embedding)
  ├── KnowledgeEntry (知识条目/Q&A, 含 1024维 embedding)
  │     └── 来源: ReviewItem (source_review_id)
  ├── Conversation (对话)
  │     └── ConversationMessage (消息, role=operator|assistant)
  └── ReviewItem (审核项, status=pending|approved|rejected)
```

### 监控要点

| 项目 | 观察 |
|---|---|
| 软删除支持 | `deleted_at IS NULL` — `DocumentChunk` 和 `KnowledgeEntry` 都支持软删除 |
| Raw SQL 选择 | 使用 Raw SQL + `Scan` 而非 GORM 链式调用 — pgvector 的 `<=>` 运算符在 GORM 中无原生支持 |
| 结果类型 | `SimilarKnowledgeEntry` / `SimilarDocumentChunk` 嵌入 domain 模型 + 额外 `Distance` 字段 |
| 检索方式 | 纯向量检索，无 BM25 或其他稀疏检索混合（见 ADR-003） |

---

## 阶段五：Embedding 服务

**文件：** `backend/internal/embedding/service.go`

### API 调用参数

| 参数 | 值 |
|---|---|
| 服务 | 阿里云 DashScope |
| 模型 | `text-embedding-v4`（可配置） |
| 维度 | 1024 |
| Region | 无（不写死 region），可通过 `DASHSCOPE_EMBEDDING_URL` 覆盖 |
| 超时 | 30 秒 |

### 请求/响应格式

请求：
```json
{
  "model": "text-embedding-v4",
  "input": "用户的原始问题文本",
  "dimensions": 1024
}
```

响应解析兼容两种格式：
- 新格式：`data[0].embedding`
- 旧格式：`output.embeddings[0].embedding`

结果转为 `[]float32`（第 81-83 行）

---

## 阶段六：LLM 生成回答

**文件：** `backend/internal/llm/service.go`

### API 调用参数

| 参数 | 值 |
|---|---|
| 模型 | `deepseek-chat`（可配置） |
| Temperature | `0.2`（低随机性，偏向事实性） |
| 超时 | 60 秒 |
| 协议 | OpenAI 兼容 `/chat/completions` |

### 上下文格式化

```
[1] knowledge_entry Q: xxx\nA: yyy

[2] document_chunk Document chunk #1
...内容...

...更多来源...
```

### Prompt 设计

**System prompt:**
> 你是企业级 RAG 问答系统的助手，面向运营人员，回答要准确、可执行、避免编造。

**User prompt:**
> 请只基于给定上下文回答运营人员的问题。若上下文不足，请明确说明无法从当前公共知识库确认。
>
> 上下文：
> [1] ...
> [2] ...
>
> 问题：[用户问题]

---

## 完整错误路径汇总

| 失败场景 | 检测位置 | HTTP 状态 | 返回消息 |
|---|---|---|---|
| JWT 缺失/无效 | `authenticate` middleware | 401 | `missing bearer token` / `invalid token` |
| 非 Admin 调 Admin API | `requireAdmin` middleware | 403 | `admin role required` |
| 无项目权限 | `authorizeProject` | 403 | `project access denied` |
| 对话不存在 | `authorizeConversation` | 404 | `conversation not found` |
| 运营人员访问他人对话 | `authorizeConversation` | 403 | `conversation access denied` |
| 空问题 | `askQuestion` handler | 400 | `question content is required` |
| DashScope API Key 为空 | `embedding.EmbedText` | 502 | `missing DashScope API key` |
| DashScope API 调用失败 | `embedding.EmbedText` | 502 | `dashscope embedding failed: status ...` |
| Embedding 向量为空 | `embedding.EmbedText` | 502 | `dashscope embedding response has no embeddings` |
| DeepSeek API Key 为空 | `llm.GenerateAnswer` | 502 | `missing DeepSeek API key` |
| DeepSeek API 调用失败 | `llm.GenerateAnswer` | 500 | `deepseek chat failed: status ...` |
| DeepSeek 返回空 choices | `llm.chat` | 500 | `deepseek response has no choices` |
| 检索无匹配来源 | `rag.GenerateAnswer` | 404 | `public knowledge base has no matching sources` |

### 错误映射函数

`upstreamStatus()`（`router.go` 第 511-524 行）使用 `errors.Is` / `errors.As` 将服务层错误统一映射为 HTTP 状态码：

| 错误类型 | HTTP 状态 |
|---|---|
| `ErrSelectedMessagesNotFound`, `ErrEmptyQAPair` | 400 |
| `ErrMissingAPIKey`（embedding/llm） | 502 |
| `ErrNoSources` | 404 |
| `gorm.ErrRecordNotFound` | 404 |
| 其他 | 500 |

---

## 审查总结：优点与潜在问题

### ✅ 架构优点

1. **分层清晰**：Router → Conversation → RAG (Embed → Retrieve → Generate)，每一层职责明确，单一入口
2. **数据完整性**：用户消息先入库再调 LLM，不丢数据
3. **项目隔离严格**：每个查询都带 `project_id` 过滤，Store 层不泄露跨项目数据
4. **分层检索决策合理**：QA 优先策略 + 阈值退避，避免文档块噪音干扰生成质量
5. **查询效率**：pgvector `<=>` 运算符利用 HNSW 索引，1000 万级别数据量下余弦距离查询性能可靠
6. **错误传递规范**：通过 `errors.Is` / `errors.As` 识别上游错误类型，映射到合适 HTTP 状态码
7. **温度参数保守**：LLM 调用 temperature=0.2 抑制幻觉，适合事实性问答场景

### ⚠️ 潜在可优化点

| 编号 | 问题 | 位置 | 严重程度 | 建议 |
|---|---|---|---|---|
| 1 | **LLM 失败时用户消息已入库但无回答** | `conversation/service.go:66-69` | 中 | 如果 `GenerateAnswer` 失败，用户消息已经写入 DB 但助手消息未写入。前端收到错误，用户可重试，但 DB 会多出一条无回答的 `operator` 消息。可考虑在对话中标记"待重试"状态 |
| 2 | **没有对话历史上下文传递** | `rag/service.go:49` | 高 | `GenerateAnswer` 只传 `question`，不传历史消息。多轮对话中无法利用前文——如果运营人员追问"那怎么解决？"而没有指明指代对象，LLM 没有上文可以推理。这是当前最大功能缺口 |
| 3 | **Q&A 阈值 0.35 是硬决策二元** | `rag/service.go:88` | 低 | 只检查 `entries[0].Distance`。如果最优 QA 0.36 被拒绝，不会触发文档块回退。但由于 SQL ORDER BY 保证第一条即最优，逻辑正确。阈值调优依赖线上数据验证 |
| 4 | **Top-N 不区分来源类型** | `rag/service.go:24` | 中 | 知识条目和文档块各自取 5 条，最多 10 条 context。如果知识条目质量很高但只命中 2 条，仍会追加 5 条文档块。可考虑按固定总额度分配（如总上限 5 条，优先知识条目），减少无关噪声 |
| 5 | **Title 更新可能静默不生效** | `store/store.go:184` | 低 | `UpdateConversationTitleIfCurrent` 使用条件更新（`WHERE title = currentTitle`），如果并发修改了标题则更新不生效但不返回错误。这是 first-wins 设计，可接受但需要下游知晓 |

---

## 依赖关系拓扑

```
cmd/server/main.go
  ├── config.Load()
  │     └── .env / 环境变量
  ├── store.Open(DATABASE_URL)
  │     └── PostgreSQL + pgvector
  ├── embedding.NewDashScopeClient()
  │     └── DashScope API (text-embedding-v4, 1024d)
  ├── llm.NewDeepSeekClient()
  │     └── DeepSeek API (deepseek-chat, OpenAI兼容)
  ├── auth.NewTokenService()
  │     └── JWT (HS256)
  ├── rag.NewService(store, embedding, llm, qaMaxDistance, retrievalLimit)
  │     └── 编排: Embed → Retrieve → Generate
  ├── review.NewService(store, embedding, llm)
  │     └── 对话沉淀 + 审核流程
  └── httpapi.NewRouter(store, auth, embedding, ragService, reviewService)
        └── knowledge.NewIngestionService(store, embedding, 1600)
        └── conversation.NewService(store, ragService)
              └── router.go:34-71 路由注册

RAG 检索依赖:
  rag/service.go
    → embedding.Service.EmbedText()
    → store.SimilarKnowledgeEntries() → knowledge_entries 表
    → store.SimilarDocumentChunks()   → document_chunks 表
    → llm.Service.GenerateAnswer()    → DeepSeek API

知识入库依赖（两条路径）:
  Path A (文档上传):
    POST /admin/projects/:pid/documents
      → knowledge.IngestionService.IngestMarkdown()
        → markdown.SplitMarkdown() (chunk size 1600)
        → embedding.Service.EmbedText()
        → store.CreateDocumentWithChunks()

  Path B (对话沉淀):
    POST /.../crystallizations/draft
      → review.Service.DraftQAPair()
        → llm.Service.Crystallize()
    POST /.../review-items
      → review.Service.Submit() → review_items (pending)
    POST /admin/review-items/:rid/approve
      → review.Service.Approve()
        → embedding.Service.EmbedText()
        → store.ApproveReviewItem() → knowledge_entries
```
