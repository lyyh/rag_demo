# 企业级 RAG 问答系统 MVP

首期实现项目隔离的基础 RAG 闭环：管理员维护项目、账号和 Markdown 文档；运营人员在项目内对话问答，并把有效对话沉淀成 Q&A；管理员审核通过后进入公共知识库。

## 文档入口

- Agent 协作规则：`AGENTS.md`
- 产品需求：`docs/prd.md`
- 领域术语：`CONTEXT.md`
- 架构决策：`docs/adr/`
- MVP 规格：`docs/specs/mvp_spec.md`
- 使用说明：`docs/user-guide.md`

## 目录

- `backend/`：Go + Gin + GORM API 服务
- `frontend/`：Vue 3 + Vite + Element Plus 工作台
- `shared/`：OpenAPI 契约和 TypeScript 类型
- `docs/`：产品、架构、任务和使用文档

## 后端

```bash
cd backend
go mod tidy
go run ./cmd/server/
```

默认会确保一个管理员账号存在：

- 账号：`admin`
- 密码：`admin123456`

环境变量见 `.env.example`。PostgreSQL 需要启用 `pgvector` 扩展；服务启动时会执行 `CREATE EXTENSION IF NOT EXISTS vector`。

### Query 改写配置

二期检索 Query 改写用于提升口语化、指代、多意图问题的召回质量。详细边界见 `docs/specs/query-rewrite.md`。

默认配置：

```bash
QUERY_REWRITE_ENABLED=true
QUERY_REWRITE_MODEL=deepseek-chat
QUERY_REWRITE_TIMEOUT_SECONDS=5
```

- `QUERY_REWRITE_ENABLED=false` 时回退到原始问题单查询检索。
- `QUERY_REWRITE_MODEL` 未配置时沿用 `DEEPSEEK_MODEL`。
- Query 改写失败、超时或返回非法 JSON 时，问答流程不中断，自动降级到原始问题检索。
- Query 改写结果和 `retrieval_trace` 会对凭据类敏感信息脱敏。
- Query 改写不对运营人员展示，不改变公共知识库写入规则；公共知识库仍只由管理员上传文档和审核通过的知识条目组成。
- 二期第一版不引入 BM25、reranker、Agentic RAG、GraphRAG 或 Multi-Agent。

管理员排障入口：

```text
GET /api/admin/retrieval-traces/{assistantMessageID}
```

该接口仅管理员可访问，用于查看一次助手回答对应的改写状态、最终来源和分数。

离线检索评测 harness：

```bash
cd backend
go test ./internal/rag -run OfflineQueryRewriteEvaluationHarness
```

Harness 使用固定 fixture、fake RewriteQuery、fake store 和 fake embedding，对比 baseline 原始单查询检索与 rewrite 多查询检索，不依赖真实数据库或外部模型服务。

## 前端

```bash
cd frontend
npm install
npm run dev
```

Vite 开发服务器会把 `/api` 代理到 `http://localhost:8080`。

## 共享契约

```bash
cd shared
npm install
npm run generate
```

`shared/types.ts` 从 `shared/openapi.yaml` 生成。当前仓库已放入一份可用版本，依赖恢复后可重新生成覆盖。
