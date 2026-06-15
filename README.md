# 企业级 RAG 问答系统 MVP

首期实现项目隔离的基础 RAG 闭环：管理员维护项目、账号和 Markdown 文档；运营人员在项目内对话问答，并把有效对话沉淀成 Q&A；管理员审核通过后进入公共知识库。

## 目录

- `backend/`：Go + Gin + GORM API 服务
- `frontend/`：Vue 3 + Vite + Element Plus 工作台
- `shared/`：OpenAPI 契约和 TypeScript 类型
- `mvp_spec.md`：MVP 边界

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

`shared/types.ts` 是从 `shared/openapi.yaml` 生成的前端类型文件。当前仓库已放入一份可用版本，依赖恢复后可重新生成覆盖。
