# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Enterprise RAG Q&A system (企业级RAG问答系统) — a knowledge base search system for on-site operators to independently troubleshoot repetitive issues. Single-instance, multi-project deployment at company side, accessed remotely by customer sites.

**Domain language** is defined in `CONTEXT.md` — read it before writing any code. Key terms: 运营人员 (Operator), 管理员 (Admin), 项目 (Project), 知识条目 (Q&A Pair), 文档块 (Document Chunk), 对话沉淀 (Conversation Crystallization), 审核队列 (Review Queue).

**Architecture decisions** are recorded in `docs/adr/`:
- `0001` — pgvector for unified vector + relational storage
- `0002` — Go + Gin + Eino + GORM backend stack
- `0003` — Simple RAG v1, Agentic RAG deferred to v2

## Tech Stack

| Layer | Choice |
|---|---|
| Repo | Monorepo (`frontend/` + `backend/` + `shared/`) |
| Frontend | Vue 3 + Vite + Element Plus + Pinia + Vue Router |
| Backend | Go + Gin + Eino/Eino-ext + GORM |
| Database | PostgreSQL + pgvector (vector + relational in one DB) |
| LLM | DeepSeek official API (OpenAI-compatible, external network) |
| Embedding | Alibaba Cloud DashScope API (text-embedding-v4, external network) |
| Shared types | OpenAPI-generated types in `shared/` |
| Auth | Username/password (SSO reserved for later) |

## Commands

### Backend (Go)

```bash
cd backend
go mod tidy                          # Install dependencies
go run ./cmd/server/                 # Run dev server
go test ./...                        # Run all tests
go test -v -run TestX ./pkg/...      # Run single test
go build -o bin/server ./cmd/server/ # Build binary
```

### Frontend (Vue)

```bash
cd frontend
npm install          # Install dependencies
npm run dev          # Start Vite dev server
npm run build        # Production build
npm run lint         # Lint
npm test             # Run tests
```

### Shared types

```bash
# Generate TypeScript types from OpenAPI spec
cd shared && npm run generate
```

## Architecture

### Directory Layout

```
rag-demo/
├── frontend/              # Vue 3 app
│   └── src/
├── backend/               # Go API server
│   ├── cmd/server/        # Entry point
│   └── internal/          # Application packages
├── shared/                # OpenAPI spec + generated types
├── docs/
│   ├── adr/               # Architecture Decision Records
│   ├── bugs/              # Bug reports —原始问题描述与复现路径
│   └── issues/            # Issue spec —从 bug 或需求衍生的任务文档，包含背景、验收条件
├── CONTEXT.md             # Domain glossary
├── CLAUDE.md              # This file
└── AGENTS.md              # Repository guidelines
```

### Documentation Structure

| Path | Content | Responsibility |
|---|---|---|
| `docs/adr/` | Architecture Decision Records | 长期有效的架构决策记录，不可删除 |
| `docs/bugs/` | Bug reports (原始问题描述 + 复现路径) | 只记录 bug 的原始观察，不做任务拆解 |
| `docs/issues/` | Issue specs (任务文档) | 从 bug 或需求衍生的正式任务定义，包含背景、因果链、验收条件；是 agent 可接单的 ready-for-agent 文档 |
| `CONTEXT.md` | 领域术语表 | 统一定义"运营人员/管理员/项目/知识条目/对话沉淀/审核队列"等术语含义 |
| `AGENTS.md` | Agent 行为约定 | agent 在仓库中的行为边界和协作规则 |

- `docs/bugs/` 和 `docs/issues/` 的关系：一个 bug 报告可以衍生出多个 issue spec，每个 spec 对应一个可独立交付的 slice。issue spec 通过 `## Parent` 字段关联其来源 bug 报告。
- **禁止**在根目录或 `docs/` 外创建临时工作目录（如 `.scratch/`）。临时草稿应放在 `docs/issues/` 下带 `-draft` 后缀，完成后去掉后缀。
- `.scratch/` 被 `.gitignore` 忽略，仅用于本地临时试验，不提交任何代码。

### Request Flow

```
Operator → Vue Frontend → Gin API → Eino Pipeline:
                                       1. Embedding (DashScope)
                                       2. Q&A优先检索 (pgvector)
                                       3. 不足时查文档块 (pgvector)
                                       4. 拼接上下文 → DeepSeek 生成答案
                                   → 返回答案 + 来源引用
```

### Key Design Rules

- **Retrieval**: Staged — search Q&A entries first (higher signal), fallback to document chunks only when Q&A match score is low
- **Knowledge ingestion has two paths**: (1) Admin uploads Markdown → chunk → embed directly, no Q&A conversion; (2) Operator crystallizes conversation → LLM converts selected messages to Q&A → edit → submit for review
- **Review workflow**: Operators submit Q&A pairs → Admin reviews per-item (approve/reject) → approved entries enter the project's public knowledge base
- **Project isolation**: All data scoped by `project_id`. Admin is global (all projects), Operators are bound to assigned projects
- **Conversations**: Multiple concurrent conversations per project per operator, each with full history
- **No local GPU**: LLM and Embedding are both external cloud APIs — the Go backend is a pure orchestrator

## Agent skills

### Issue tracker

Issues are tracked as local markdown files under `docs/issues/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical roles used by the `triage` skill: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context repo — one `CONTEXT.md` at root + `docs/adr/`. See `docs/agents/domain.md`.

## Agent Work Style

1、用户如果需要新增功能，先与用户详细讨论，明确用户需求，了解用户为何要添加该功能，想要实现什么效果，直到你最终明确因果链后，将你的理解回馈给用户，最后再讨论落地方案；

2、用户如果需要维护某些功能或者删除某些功能，先与用户沟通清楚用户希望删除或者维护后实现什么目的，然后将你的理解反给用户，最后评估实现该目的会牵扯哪些模块、逻辑，再输出具体的落地方案；

3、用户如果明确指明具体的 bug 或者问题，先与用户明确详细的复现路径确认复现后，分析可能涉及的模块功能点以及相关文档，然后进行深层分析，如果分析期复现路径期间遇到与当前项目决策点有分歧，先反馈给用户，与用户讨论完明确因果链后，最后再输出具体的方案；

4、spec 的风格主要是明确因果链，以及明确边界，和禁止什么；

5、harness 的落地原则：不包含纯产品意图（功能意图）、探索性功能、文案、UI、一次性设计；

6、对于新功能，如果最终落地自测通过，需要反馈给用户是否需要 spec + harness；

7、对于维护或者 bug 修复，根据 spec 和 harness 落地原则，自行评估是否需要 spec 和 harness，除非用户明确任务全自动化，交给你完全自主，否则按照以上 AI Agent 风格来。
