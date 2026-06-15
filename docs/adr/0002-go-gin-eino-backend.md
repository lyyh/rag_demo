# 使用 Go (Gin + Eino + GORM) 作为后端

选择 Go 作为主后端语言，核心组件：
- **Gin**：HTTP 框架
- **Eino + Eino-ext**：RAG 编排框架（document loader, markdown splitter, retriever, indexer, embedding、OpenAI 兼容 connector）
- **GORM + pgvector 插件**：ORM，处理关系型 CRUD 和向量写入/检索
- **OpenAPI**：前后端共享类型生成（shared/ 目录）

**LLM & Embedding 调用**：
- LLM 推理：DeepSeek 官方 API（外网，OpenAI 兼容协议）
- Embedding 向量化：阿里云 DashScope API（外网，text-embedding-v4）
- 均通过 Eino 的 connector 组件调用，无需本地 GPU 或模型服务

**后果**：
- 无需维护 GPU 基础设施，架构极简
- 推理和向量化均依赖外网连接
- 按 token 计费（DeepSeek + DashScope 两份账单）
- Go 单体服务只负责业务逻辑编排
- 首期仅支持 Markdown 文档上传
