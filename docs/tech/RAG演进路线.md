# RAG 演进路线
## RAG 演进路线
Native RAG -> Advhnaced RAG -> Agentic RAG

Native RAG

- 文档上传
- 文档切块
- 向量化
- 向量检索
- prompt 组装
- 答案生成
- 引用来源


Hybrid RAG（向量检索、关键词检索、rerank）-> 

## MVP 阶段（Native RAG）
核心：提问 -> 向量化 -> 向量检索（取 top-k文档片段） -> 组装 -> 生成 -> 引用
重点：

- 文档解析
- chunk 策略
- embedding 
- 检索效果
- 引用准确性
- 回答忠实度