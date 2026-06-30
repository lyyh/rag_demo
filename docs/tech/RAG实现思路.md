从零实现 RAG，不要理解成“接一个向量库 + 调 LLM”。更准确地说，它是一个**知识库工程系统**：

> 文档进入系统 → 被清洗/切块/向量化/索引 → 用户提问 → 检索相关内容 → 组装上下文 → LLM 基于上下文回答 → 返回引用 → 记录与评估效果。

RAG 最早的核心思想就是把 LLM 的“参数记忆”和外部“非参数知识库”结合起来，让模型在生成时依赖可检索的外部知识，而不是只靠模型自身记忆。原始 RAG 论文里使用的是 dense vector index 作为外部知识来源。([arXiv][1])

---

## 一、你需要具备的知识体系

### 1. LLM 基础

你至少要理解：

* Prompt 如何影响回答质量
* Token、上下文窗口、温度、流式输出
* 幻觉为什么产生
* 为什么 RAG 不能完全消除幻觉，只能降低幻觉
* function calling / tool calling 与 RAG 的关系
* 多轮对话中如何处理历史上下文

这里的重点不是会调 API，而是理解：

> LLM 本身不负责“知道你的知识库”，它只是根据你塞进去的上下文生成答案。

---

### 2. Embedding 与向量检索

Embedding 是 RAG 的地基。OpenAI 官方文档把 embeddings 描述为把文本转换成数字表示，用于搜索、聚类等任务。([OpenAI开发者][2])

你要理解：

* 文本为什么能变成向量
* 余弦相似度 / 点积 / L2 距离
* top-k 检索是什么意思
* 相似度为什么只有相对意义，没有绝对标准
* embedding 模型不同，分数分布也不同
* 中文、英文、代码、表格文档对 embedding 的影响

你之前问过“top-5 chunk 看起来不相关但分数 0.7”，这个问题本质就属于这一层。

---

### 3. 文档处理与 Chunking

这是很多 RAG 系统失败的核心原因。

你需要掌握：

* PDF、Word、Markdown、HTML、Excel 的解析
* 文档清洗：去页眉页脚、目录、乱码、重复内容
* chunk size 怎么选
* chunk overlap 是否需要
* 按段落切、按标题切、按语义切、按 Markdown 结构切的区别
* chunk metadata 如何设计

一个好的 chunk 应该是：

> 单独拿出来也能表达一个相对完整的事实。

坏的 chunk 是：

> 切得太碎，缺上下文；或者切得太大，噪声太多。

---

### 4. 检索系统

RAG 的质量很大程度由检索决定。

你要掌握：

* 向量检索
* 关键词检索：BM25
* 混合检索：BM25 + Vector
* metadata filter：按文档、部门、时间、权限过滤
* rerank：对初筛结果重新排序
* query rewrite：把用户问题改写成更适合检索的问题
* multi-query retrieval：生成多个查询增强召回
* parent-child retrieval：小 chunk 检索，大 chunk 回答
* HyDE：先生成假答案，再用假答案检索

LangChain 和 LlamaIndex 的官方 RAG 文档都把流程拆成“文档切分 → embedding → 存入 vector store → 查询时检索相关文档 → 传给 LLM”这条主链路。([LangChain 文档][3]) LlamaIndex 也强调，索引阶段通常会生成 vector embeddings 并存入 vector store，同时保存 metadata。([Developer Documentation][4])

---

### 5. 生成与引用

RAG 不是把 chunk 拼给 LLM 就完事。

你需要设计：

* prompt 模板
* 上下文排序
* 引用格式
* 答案必须基于资料，资料没有就说不知道
* 多文档冲突时如何处理
* 如何避免模型编造引用
* 如何限制模型只回答知识库范围内的问题

一个基础 prompt 可以是：

```text
你是企业知识库助手。
请只根据提供的上下文回答问题。
如果上下文中没有答案，请回答“知识库中没有找到相关信息”。
回答时必须给出引用来源。
```

---

### 6. 评估体系

这是从玩具 Demo 到企业级 RAG 的分水岭。

你需要评估两件事：

第一，**检索是否正确**：

* 应该召回的 chunk 是否召回？
* 无关 chunk 是否排在前面？
* top-k 够不够？
* rerank 是否提升效果？

第二，**生成是否正确**：

* 回答是否忠实于上下文？
* 是否幻觉？
* 是否回答了用户问题？
* 引用是否正确？

Ragas 官方文档提供了面向 RAG 和 Agentic workflow 的评估指标，例如 context precision 等；context precision 用来衡量检索器是否把相关 chunk 排在无关 chunk 前面。([Ragas][5]) ([Ragas][6]) RAGAS 论文也指出，RAG 评估需要同时看检索模块找到相关上下文的能力，以及 LLM 是否忠实使用这些上下文。([arXiv][7])

---

### 7. 工程化能力

如果你要做企业级 RAG，这部分非常重要。

需要掌握：

* API 设计
* 异步任务
* 文档上传队列
* 向量索引更新
* 增量更新
* 删除文档时如何删除 chunk 和向量
* 权限控制
* 日志追踪
* 可观测性
* 缓存
* 限流
* 失败重试
* 成本控制
* 模型切换
* 内网部署

这部分反而是你的优势，因为你有 Go 后端、ToB、内网部署、高并发、日志排查经验。

---

## 二、推荐的入手方式

不要一上来做“企业级知识库平台”。建议按 4 个阶段做。

---

## 阶段 1：实现最小 RAG Demo

目标：让系统能回答一个本地 Markdown / PDF 文档的问题。

你需要实现：

1. 读取文档
2. 切分 chunk
3. 调 embedding 模型
4. 存入向量库
5. 用户提问
6. 对问题做 embedding
7. top-k 检索
8. 拼接上下文
9. 调 LLM 生成答案
10. 返回答案和引用

最小架构：

```text
docs/
  product.md

ingest.py
  load document
  split chunks
  embed chunks
  save to vector store

query.py
  embed question
  search top-k chunks
  build prompt
  call LLM
  return answer
```

这一阶段不要纠结框架，重点是把链路跑通。

---

## 阶段 2：做成一个可用的后端服务

目标：从脚本变成系统。

需要实现这些接口：

```text
POST /documents/upload       上传文档
GET  /documents              文档列表
DELETE /documents/{id}       删除文档

POST /knowledge-bases        创建知识库
GET  /knowledge-bases        知识库列表

POST /chat                   提问
GET  /chat/sessions          会话列表
GET  /chat/sessions/{id}     会话详情

POST /eval/run               运行评估
GET  /logs/retrieval         查看检索日志
```

核心表设计可以这样：

```text
knowledge_base
- id
- name
- description
- created_at

document
- id
- kb_id
- filename
- file_type
- status
- checksum
- created_at

chunk
- id
- document_id
- kb_id
- content
- metadata
- chunk_index
- token_count

embedding
- id
- chunk_id
- vector_id
- embedding_model

chat_session
- id
- user_id
- kb_id
- created_at

chat_message
- id
- session_id
- role
- content
- sources
- created_at

retrieval_log
- id
- question
- retrieved_chunks
- scores
- answer
- latency_ms
- created_at
```

---

## 阶段 3：优化检索质量

当 Demo 能跑之后，重点不是继续堆功能，而是解决：

> 为什么问得对，检索不出来？

你需要逐步加入：

### 1. metadata filter

例如：

```text
只检索某个知识库
只检索某个产品线
只检索某个版本
只检索用户有权限的文档
```

### 2. 混合检索

单纯向量检索容易召回“语义相似但事实不相关”的内容。

建议增加：

```text
vector search + BM25 search + rerank
```

### 3. rerank

流程变成：

```text
用户问题
  ↓
召回 top-30
  ↓
reranker 重排
  ↓
取 top-5
  ↓
交给 LLM
```

### 4. 查询改写

用户原问题可能很短，比如：

```text
这个怎么配置？
```

系统需要结合历史上下文改写成：

```text
RAG 系统中文档上传失败时如何配置文件解析服务？
```

---

## 阶段 4：做企业级能力

企业级 RAG 不只是“能问答”，还要“可信、可控、可维护”。

需要实现：

### 知识库管理

* 多知识库
* 文档版本
* 文档状态：解析中、成功、失败
* 重新解析
* 增量更新
* 文档删除同步删除 chunk 和向量

### 权限系统

* 用户只能查有权限的知识库
* chunk 检索时必须带权限过滤
* 引用来源也要做权限校验

### 可观测性

每次问答都记录：

* 用户问题
* 改写后的问题
* 召回了哪些 chunk
* 相似度分数
* rerank 分数
* 最终传给模型的上下文
* 模型回答
* 耗时
* token 消耗

### 反馈闭环

* 用户点赞 / 点踩
* 标记“答案不对”
* 标记“引用不对”
* 人工补充标准答案
* 形成评估集

### 评估集

你要维护一批标准问题：

```text
问题：如何重置用户密码？
期望引用：用户管理手册 第 3.2 节
期望答案：……
```

然后每次改 chunk 策略、embedding 模型、top-k、prompt，都跑一遍评估。

---

## 三、从零实现应该做哪些功能？

我建议你按优先级分成 3 个版本。

---

## V0：学习版

目标：理解 RAG 全链路。

必须实现：

* 本地文档读取
* 文本切分
* embedding
* 向量存储
* top-k 检索
* prompt 组装
* LLM 回答
* 返回引用 chunk

不用做：

* 用户系统
* 权限
* 多知识库
* UI
* 复杂评估
* 异步任务

这个版本 1～2 天就应该能写出来。

---

## V1：项目版

目标：能作为简历项目 / 面试项目展示。

必须实现：

* 文档上传
* 知识库管理
* 异步解析任务
* chunk 入库
* 向量检索
* 多轮问答
* 引用来源
* 检索日志
* 基础评估
* 简单 Web 页面

推荐功能：

* Markdown / PDF / DOCX 支持
* top-k 可配置
* chunk size 可配置
* embedding 模型可配置
* prompt 模板可配置
* 失败重试
* 文档重新索引

这个版本可以体现你的后端工程能力。

---

## V2：企业级版

目标：接近真实 ToB 场景。

需要实现：

* 多租户
* RBAC 权限
* 文档版本管理
* 混合检索
* rerank
* query rewrite
* 历史会话压缩
* 敏感信息过滤
* 评估集管理
* 问答反馈闭环
* 检索质量分析面板
* token 成本统计
* 模型网关
* 本地模型 / 私有化部署适配
* 日志、监控、告警

如果是你面试 Agent / RAG 岗位，V2 不一定全做完，但你要能讲清楚设计。

---

## 四、技术选型建议

结合你的背景，我建议这样选。

### 学习阶段

```text
Python + FastAPI + LlamaIndex / LangChain + Chroma / FAISS
```

原因：生态成熟，调试快，RAG 示例多。

### 工程阶段

```text
Go 后端 + Python RAG 服务
```

也就是：

```text
Go：用户系统、权限、文档管理、API、任务调度、日志、业务系统集成
Python：文档解析、embedding、retrieval、rerank、LLM pipeline
Vector DB：pgvector / Milvus / Qdrant / Elasticsearch
```

Milvus 官方定位是面向 GenAI 应用的开源向量数据库，并强调可扩展到大规模向量检索场景。([Milvus][8]) 如果你只是 MVP，没必要一开始就上复杂向量库；如果你想做企业级高并发、多知识库、大规模文档，再考虑 Milvus、Qdrant、Elasticsearch 这类组件。

---

## 五、推荐目录结构

```text
rag-system/
  backend/
    cmd/
    internal/
      api/
      service/
      repository/
      model/
      task/
      auth/
      config/
    pkg/

  rag-engine/
    app/
      ingest/
        loader.py
        parser.py
        splitter.py
        embedder.py
        indexer.py
      retrieval/
        vector_retriever.py
        bm25_retriever.py
        hybrid_retriever.py
        reranker.py
      generation/
        prompt.py
        llm.py
        answer.py
      eval/
        dataset.py
        metrics.py
        runner.py
      common/
        config.py
        logger.py

  docs/
    architecture.md
    rag-design.md
    chunk-strategy.md
    retrieval-strategy.md
    eval-strategy.md

  docker-compose.yml
  README.md
```

这个结构适合你后面沉淀成简历项目，也适合用 AI Coding 继续迭代。

---

## 六、最核心的实现流程

可以按这个链路写：

```text
文档上传
  ↓
保存原始文件
  ↓
解析文本
  ↓
清洗文本
  ↓
按规则切 chunk
  ↓
生成 embedding
  ↓
保存 chunk + metadata + vector
  ↓

用户提问
  ↓
问题改写，可选
  ↓
生成 query embedding
  ↓
向量检索 / 关键词检索
  ↓
rerank，可选
  ↓
组装上下文
  ↓
LLM 生成答案
  ↓
返回答案 + 引用 + 检索日志
```

---

## 七、你应该优先学习什么？

按顺序来，不要一口气学完所有概念。

### 第一阶段：先跑通

学习：

* 什么是 embedding
* 什么是 vector search
* 什么是 chunk
* 什么是 top-k
* RAG 基本链路

产出：

* 一个能问答 Markdown 文档的 Demo

---

### 第二阶段：理解为什么效果不好

学习：

* chunk 策略
* top-k 调整
* query rewrite
* 混合检索
* rerank
* prompt 约束

产出：

* 能解释“为什么检索错了”
* 能通过日志看到召回了什么
* 能调参改善结果

---

### 第三阶段：工程化

学习：

* 文档上传任务
* 异步处理
* 状态机
* 权限过滤
* 日志追踪
* 评估集
* 监控告警

产出：

* 一个像真实系统的 RAG 后端

---

### 第四阶段：企业级增强

学习：

* 多租户
* 私有化部署
* 本地模型
* 模型网关
* 成本控制
* 数据安全
* RAG 评估体系

产出：

* 能在面试中讲清楚生产级 RAG 如何设计

---

## 八、建议你的切入项目

结合你的 ToB 背景，最适合做这个项目：

> 企业内部项目知识库 RAG 系统：用于查询产品文档、部署手册、故障排查手册、更新日志、接口文档。

功能场景可以设计成：

```text
运营问：现场服务启动失败怎么办？
系统答：根据《部署手册》第 4.2 节，先检查配置文件……
引用：部署手册.md#4.2

开发问：某个接口的鉴权规则是什么？
系统答：根据《接口文档》第 2.1 节……
引用：api-doc.md#2.1

运维问：日志中出现 connection refused 怎么排查？
系统答：根据《故障排查手册》第 3 节……
引用：troubleshooting.md#3
```

这比做一个泛泛的“PDF 问答助手”更适合你。

---

## 九、最终你要形成的能力模型

你可以把 RAG 能力分成 6 层：

```text
1. 文档层：解析、清洗、切块、metadata
2. 索引层：embedding、vector store、倒排索引
3. 检索层：vector、BM25、hybrid、rerank、filter
4. 生成层：prompt、context、LLM、引用、拒答
5. 评估层：召回率、准确率、faithfulness、人工评估集
6. 工程层：权限、任务、日志、监控、部署、成本
```

真正的 RAG 工程师，不是只会调 LangChain，而是能回答这几个问题：

```text
为什么这个问题没检索出来？
为什么检索出来了但模型答错了？
为什么相似度高但 chunk 不相关？
为什么用户问得模糊时效果差？
为什么文档更新后答案还是旧的？
为什么同一个问题有时回答不一致？
如何证明这次优化真的提升了效果？
```

你可以先做一个 **V1 项目版 RAG**：
**Go 做业务后端，Python 做 RAG Engine，支持文档上传、切块、向量化、问答、引用、检索日志、基础评估。** 这个方向既能练 RAG，又能体现你的后端工程能力。

[1]: https://arxiv.org/abs/2005.11401?utm_source=chatgpt.com "Retrieval-Augmented Generation for Knowledge-Intensive NLP Tasks"
[2]: https://developers.openai.com/api/docs/guides/embeddings?utm_source=chatgpt.com "Vector embeddings | OpenAI API"
[3]: https://docs.langchain.com/oss/python/langchain/rag?utm_source=chatgpt.com "Build a RAG agent with LangChain"
[4]: https://developers.llamaindex.ai/python/framework/understanding/rag/?utm_source=chatgpt.com "Introduction to RAG | Developer Documentation - LlamaParse"
[5]: https://docs.ragas.io/en/stable/concepts/metrics/available_metrics/?utm_source=chatgpt.com "List of available metrics"
[6]: https://docs.ragas.io/en/stable/concepts/metrics/available_metrics/context_precision/?utm_source=chatgpt.com "Context Precision"
[7]: https://arxiv.org/abs/2309.15217?utm_source=chatgpt.com "RAGAS: Automated Evaluation of Retrieval Augmented Generation"
[8]: https://milvus.io/?utm_source=chatgpt.com "Milvus | High-Performance Vector Database Built for Scale"
