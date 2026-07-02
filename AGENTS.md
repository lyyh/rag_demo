# 仓库协作指南

本仓库是企业级 RAG 问答系统的 monorepo。开工前先阅读本文件，再按任务类型补读 `CONTEXT.md`、`docs/prd.md` 和 `docs/adr/`。

## 文档索引

| 路径 | 用途 | 生命周期 |
|---|---|---|
| `AGENTS.md` | Agent 总入口、文档索引、工程规则 | 长期维护；只放入口规则和协作约定 |
| `CLAUDE.md` | Claude Code 兼容入口 | 仅保留 `@AGENTS.md` 和 Claude Code 专属补充 |
| `CONTEXT.md` | 领域术语事实源 | 只记录稳定领域术语、定义和避免使用的替代词 |
| `README.md` | 人类开发者和部署者入口 | 提供项目说明、快速启动和必要文档链接 |
| `docs/prd.md` | 产品需求事实源 | 持续维护产品目标、用户流程、功能边界、验收标准和 Change Log |
| `docs/adr/` | 架构决策记录 | 长期保存技术选型、架构取舍、Out Of Scope |
| `docs/specs/` | 规格说明目录 | 保存较大功能、重构、系统性变更的设计和边界 |
| `docs/issues/` | 可执行任务文档 | 保存 agent 可接单的任务，包含范围和验收条件 |
| `docs/bugs/` | 原始问题记录 | 只记录问题观察、影响范围、复现路径、日志或截图 |
| `docs/agents/` | Agent 技能配置 | 保存 issue tracker、triage labels、domain doc layout 等细分配置 |
| `docs/ideas/` | 早期讨论材料归档 | 历史参考，不作为最新事实源，除非用户明确指定 |
| `docs/ai_coding/` | 开发者经验总结和复盘材料 | 本次不治理；不作为产品、架构或任务事实源 |
| `docs/sys_analysis/` | 开发者自用分析目录 | 本次不治理；不作为正式事实源 |
| `docs/user-guide.md` | 系统使用说明 | 面向运营人员和管理员；功能变化先更新 PRD，再同步用户指南 |

## 核心文档职责

一句话规则：`AGENTS.md` 管“Agent 去哪看、怎么做”，`README.md` 管“人类如何理解和启动项目”，`docs/prd.md` 管“产品是什么”，`CONTEXT.md` 管“领域词是什么意思”，ADR 管“为什么这样设计”，`CLAUDE.md` 只管 Claude Code 能顺利读到 `AGENTS.md`。

- 不把完整产品需求写进 `AGENTS.md`；产品事实进入 `docs/prd.md`。
- 不把长期架构论证写进 `AGENTS.md`；架构取舍进入 `docs/adr/`。
- 不把需求澄清过程、阶段性假设或实施计划写进 `CONTEXT.md`。
- 不把同一规则完整复制到 `AGENTS.md` 和 `CLAUDE.md`。
- `docs/ideas/`、`docs/ai_coding/`、`docs/sys_analysis/` 可以参考，但不能替代正式事实源。

## 修改前阅读规则

开工前先确认 `docs/prd.md` 的当前文档状态。若历史 ADR 或旧版 Out of Scope 与当前阶段目标冲突，以当前 PRD、当前 spec 和较新的 ADR 为准；旧 ADR 只作为历史背景，不作为后续阶段禁止项。

| 任务类型 | 开工前必须阅读 |
|---|---|
| 产品行为、用户流程、验收标准变化 | `docs/prd.md`、`CONTEXT.md`，必要时阅读相关 ADR |
| 领域命名、业务术语变化 | `CONTEXT.md`；如需新增稳定术语，先更新 `CONTEXT.md` |
| 架构、技术选型、长期边界变化 | `docs/adr/`；如产生新取舍，新增或更新 ADR |
| 文档结构、Agent 流程、任务管理变化 | `AGENTS.md`、`docs/agents/`、相关 `docs/specs/` |
| bug 修复 | 对应 `docs/bugs/` 或 `docs/issues/`，再读相关 PRD/ADR/代码模块 |
| 代码实现 | `CONTEXT.md`、相关 ADR、对应 issue/spec，必要时读 `docs/prd.md` |

## 项目结构与模块组织

- `backend/`：Go API 服务（Gin + Eino/Eino-ext + GORM + pgvector）
- `frontend/`：Vue 3 + Vite + Element Plus + Pinia
- `shared/`：OpenAPI 规范和前后端共享生成类型
- `docs/adr/`：架构决策记录
- `docs/specs/`：MVP、重构、系统性变更规格说明
- `docs/issues/`：可执行任务文档
- `CONTEXT.md`：领域术语事实源

后端包遵循 Go 约定：`cmd/server/` 放入口，`internal/` 放应用包，并按领域或职责组织，例如 `internal/auth/`、`internal/knowledge/`、`internal/conversation/`、`internal/review/`。

## 技术栈摘要

| 层级 | 选型 |
|---|---|
| 仓库 | Monorepo（`frontend/` + `backend/` + `shared/`） |
| 前端 | Vue 3 + Vite + Element Plus + Pinia + Vue Router |
| 后端 | Go + Gin + Eino/Eino-ext + GORM |
| 数据库 | PostgreSQL + pgvector |
| LLM | DeepSeek 官方 API（OpenAI 兼容） |
| Embedding | Alibaba Cloud DashScope API（`text-embedding-v4`） |
| API 契约 | OpenAPI 3.1，前端类型从 `shared/` 生成 |
| 鉴权 | 用户名/密码 + JWT；SSO 预留后续版本 |

详细选型理由见 `docs/adr/`。

## 请求链路

```text
Operator → Vue Frontend → Gin API → Eino Pipeline
                                      1. Embedding (DashScope)
                                      2. Q&A 优先检索 (pgvector)
                                      3. 不足时查文档块 (pgvector)
                                      4. 拼接上下文 → DeepSeek 生成答案
                                  → 返回答案 + 来源引用
```

## 关键设计规则

- 检索采用分层策略：先查知识条目，匹配不足再回退文档块。来源：`docs/prd.md`、`docs/adr/ADR-003-simple-rag-v1-agentic-v2.md`。
- 知识入库有两条路径：管理员上传 Markdown 生成文档块；运营人员发起对话沉淀生成 Q&A，审核通过后成为知识条目。来源：`docs/prd.md`。
- 审核队列保证知识质量：运营人员提交，管理员逐条通过或打回。来源：`docs/prd.md`。
- 所有业务数据必须按 `project_id` 隔离。来源：`docs/prd.md`。
- 首期不引入本地 GPU、本地模型、Milvus、ChromaDB、Agentic RAG、GraphRAG 或 Multi-Agent。来源：`docs/prd.md`、`docs/adr/`。

## 构建、测试和开发命令

### 后端（Go）

```bash
cd backend
go mod tidy
go run ./cmd/server/
go test ./...
go test -v -run TestX ./internal/...
go build -o bin/server ./cmd/server/
go vet ./...
```

### 前端（Vue）

```bash
cd frontend
npm install
npm run dev
npm run build
npm run lint
npm test
```

### 共享类型

```bash
cd shared
npm run generate
```

## 环境与配置

- 密钥、数据库密码、API key 放在 `.env` 文件中，不能提交。
- `.env.example` 记录必要变量：`DEEPSEEK_API_KEY`、`DASHSCOPE_API_KEY`、`DATABASE_URL`、`JWT_SECRET` 等。
- 后端运行时配置放在 `backend/config/`（YAML 或 TOML）。

## 编码风格与命名约定

- 领域术语：始终使用 `CONTEXT.md` 中的规范术语，不使用其中标记为避免使用的替代词。需要新增稳定术语时，先更新 `CONTEXT.md`。
- Go：遵循标准 Go 约定，使用 `gofmt` 和 `go vet`；包名使用简短小写单词。
- Vue：使用 Composition API 和 `<script setup>`；组件名用 PascalCase，文件名用 kebab-case。
- API：RESTful；`shared/openapi.yaml` 是事实源，类型从 OpenAPI 生成，不手写共享类型。

## 测试指南

测试应覆盖：

- 文档切块和 embedding 入库
- 检索质量（知识条目优先，文档块回退）
- 对话沉淀（LLM 驱动的 Q&A 生成）
- 审核流程（提交、通过、打回）
- 鉴权和项目级访问控制
- 失败场景：LLM/Embedding API 不可用、公共知识库为空、文档格式非法

测试名称要描述行为。小型 fixture 放在 `backend/tests/fixtures/` 或 `frontend/src/__tests__/fixtures/`。

## Commit 与 Pull Request

提交信息使用简洁祈使句，例如：

- `Add document chunking pipeline`
- `Implement Q&A review workflow`

Pull Request 需要包含：目的、关键改动、测试结果，以及新增环境变量或配置变更。

## Agent 行为约定

1. 用户如果需要新增功能，先与用户详细讨论，明确用户需求，了解用户为何要添加该功能，想要实现什么效果，直到你最终明确因果链后，将你的理解回馈给用户，最后再讨论落地方案。
2. 用户如果需要维护某些功能或者删除某些功能，先与用户沟通清楚用户希望删除或者维护后实现什么目的，然后将你的理解反给用户，最后评估实现该目的会牵扯哪些模块、逻辑，再输出具体的落地方案。
3. 用户如果明确指明具体的 bug 或者问题，先与用户明确详细的复现路径确认复现后，分析可能涉及的模块功能点以及相关文档，然后进行深层分析；如果分析复现路径期间遇到与当前项目决策点有分歧，先反馈给用户，与用户讨论完明确因果链后，最后再输出具体方案。
4. spec 的风格主要是明确因果链、明确边界、明确禁止什么。
5. harness 的落地原则：不包含纯产品意图、探索性功能、文案、UI、一次性设计。
6. 对于新功能，如果最终落地自测通过，需要反馈给用户是否需要 spec + harness。
7. 对于维护或者 bug 修复，根据 spec 和 harness 落地原则自行评估是否需要 spec 和 harness；除非用户明确任务全自动化，交给你完全自主，否则按照以上 AI Agent 风格来。

## 架构变更规则

优先小步、可审查的编辑。未经 ADR 记录，不引入新的框架、模型供应商、向量数据库或 agent 编排层。长期架构取舍必须写入 `docs/adr/`，不能只在代码里隐式改变。
