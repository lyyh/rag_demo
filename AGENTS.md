# Repository Guidelines

## Project Structure & Module Organization

This is a monorepo for the Enterprise RAG Q&A System. See `CONTEXT.md` for domain language and `docs/adr/` for architecture decisions.

- `backend/` — Go API server (Gin + Eino/Eino-ext + GORM + pgvector)
- `frontend/` — Vue 3 + Vite + Element Plus + Pinia
- `shared/` — OpenAPI spec and generated TypeScript types shared between frontend and backend
- `docs/adr/` — Architecture Decision Records
- `CONTEXT.md` — Domain glossary (authoritative for naming)
- `CLAUDE.md` — Quick-start commands and architecture overview

Backend packages should follow Go conventions: `cmd/server/` for entry point, `internal/` for application packages organized by domain (e.g., `internal/auth/`, `internal/knowledge/`, `internal/conversation/`, `internal/review/`).

## Build, Test, and Development Commands

### Backend (Go)

```bash
cd backend
go mod tidy                          # Install dependencies
go run ./cmd/server/                 # Run dev server
go test ./...                        # Run all tests
go test -v -run TestX ./internal/... # Run single test
go build -o bin/server ./cmd/server/ # Build binary
go vet ./...                         # Static analysis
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
cd shared && npm run generate   # Generate TS types from OpenAPI spec
```

## Environment & Configuration

- Secrets (API keys, DB passwords) go in `.env` files and must not be committed.
- `.env.example` documents required variables: `DEEPSEEK_API_KEY`, `DASHSCOPE_API_KEY`, `DATABASE_URL`, `JWT_SECRET`, etc.
- Runtime configuration in `backend/config/` (YAML or TOML).

## Coding Style & Naming Conventions

- **Domain terms**: Always use the canonical terms defined in `CONTEXT.md`. Never use the "Avoid" alternatives. If you need a new domain term, add it to `CONTEXT.md` first.
- **Go**: Follow standard Go conventions (`gofmt`, `go vet`). Package names should be short lowercase single words.
- **Vue**: Use Composition API with `<script setup>`. Component names in PascalCase, files in kebab-case.
- **API design**: RESTful. Use the OpenAPI spec in `shared/` as the source of truth — generate types, don't hand-write.

## Testing Guidelines

Tests should cover:
- Document chunking and embedding ingestion
- Retrieval quality (Q&A priority, document chunk fallback)
- Conversation crystallization (LLM-powered Q&A extraction)
- Review workflow (submit → approve/reject)
- Auth and project-scoped access control
- Failure cases: unavailable LLM/Embedding APIs, empty knowledge base, invalid document format

Use clear test names that describe behavior. Keep small fixtures in `tests/fixtures/` (backend) or `frontend/src/__tests__/fixtures/` (frontend).

## Commit & Pull Request Guidelines

Use concise imperative commits: `Add document chunking pipeline`, `Implement Q&A review workflow`.

For pull requests, include: purpose, key changes, test results, and any new environment variables or config changes.

## Agent-Specific Instructions

Before making changes:
1. Read `CONTEXT.md` for domain terminology
2. Read `docs/adr/` for existing architecture decisions
3. Read `CLAUDE.md` for the overall architecture picture

Prefer small, reviewable edits. Do not introduce a new framework, model provider, vector database, or agent orchestration layer without documenting the choice and tradeoffs in a new ADR under `docs/adr/`.

## AI Agent 风格

1、用户如果需要新增功能，先与用户详细讨论，明确用户需求，了解用户为何要添加该功能，想要实现什么效果，直到你最终明确因果链后，将你的理解回馈给用户，最后再讨论落地方案；

2、用户如果需要维护某些功能或者删除某些功能，先与用户沟通清楚用户希望删除或者维护后实现什么目的，然后将你的理解反给用户，最后评估实现该目的会牵扯哪些模块、逻辑，再输出具体的落地方案；

3、用户如果明确指明具体的 bug 或者问题，先与用户明确详细的复现路径确认复现后，分析可能涉及的模块功能点以及相关文档，然后进行深层分析，如果分析期复现路径期间遇到与当前项目决策点有分歧，先反馈给用户，与用户讨论完明确因果链后，最后再输出具体的方案；

4、spec 的风格主要是明确因果链，以及明确边界，和禁止什么；

5、harness 的落地原则：不包含纯产品意图（功能意图）、探索性功能、文案、UI、一次性设计；

6、对于新功能，如果最终落地自测通过，需要反馈给用户是否需要 spec + harness；

7、对于维护或者 bug 修复，根据 spec 和 harness 落地原则，自行评估是否需要 spec 和 harness，除非用户明确任务全自动化，交给你完全自主，否则按照以上 AI Agent 风格来。
