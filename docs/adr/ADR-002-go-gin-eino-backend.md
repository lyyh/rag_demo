# ADR-002：使用 Go、Gin、Eino 和 GORM 作为后端技术栈

## 状态

已采纳。

## 背景

系统首期需要一个部署简单、职责清晰的后端单体服务，负责：

- HTTP API
- 权限校验和项目隔离
- RAG 编排
- 文档上传、切块、embedding
- 知识条目、对话记录、审核队列的持久化

同时，LLM 和 embedding 都通过外部云 API 调用，不需要本地 GPU 或本地模型服务。

## 决策

后端使用 Go 作为主语言，核心组件如下：

| 组件 | 用途 |
|---|---|
| Gin | HTTP 框架 |
| Eino / Eino-ext | RAG 编排、文档处理、retriever、indexer、embedding 和 OpenAI 兼容 connector |
| GORM + pgvector 插件 | 关系型 CRUD、向量写入和向量检索 |
| OpenAPI | 前后端共享契约和类型生成 |

LLM 推理使用 DeepSeek 官方 API（OpenAI 兼容协议），embedding 使用 Alibaba Cloud DashScope API（`text-embedding-v4`）。两者都通过 Eino connector 或后端服务封装调用。

## 考虑过的选项

| 选项 | 结论 | 原因 |
|---|---|---|
| Go + Gin + Eino + GORM | 采用 | 部署简单，适合单体后端和私有化交付；Eino 支持后续 RAG 编排演进 |
| Python FastAPI 生态 | 不采用 | RAG 生态丰富，但运行时和部署依赖更重；本项目更重视单二进制部署体验 |
| Node.js 后端 | 不采用 | 前端协作方便，但长期服务端并发、类型边界和 RAG 编排生态不如当前组合贴合 |

## 后果

- 后端不需要维护 GPU 基础设施。
- 推理和向量化依赖外部网络连接。
- 成本来自 DeepSeek 和 DashScope 两套 token 或调用账单。
- Go 单体服务只负责业务逻辑和 RAG 编排。
- 首期仅支持 Markdown 文档上传，避免引入复杂文档解析链路。

## Out Of Scope

- 首期不引入本地模型、本地 embedding 服务或 GPU 推理。
- 首期不引入微服务拆分、DI 框架或独立 agent 编排层。
- 首期不支持 PDF、Word、Excel、图片等复杂文档解析。
- 首期不把 OpenAPI 之外的手写共享类型作为前后端契约事实源。
