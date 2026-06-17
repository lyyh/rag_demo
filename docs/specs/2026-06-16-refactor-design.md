# MVP 阶段重构设计

日期：2026-06-16

## 背景

MVP 开发完成后，在进入长期稳定迭代之前，需要治理 MVP 阶段产生的碎片化文档和快速开发中留下的低质量代码。本次重构聚焦三件事：**文档重整**、**架构审查**、**代码治理**。

## 因果链

MVP 阶段为了快速验证功能，项目存在以下问题：

- 部分文件过大、职责混杂。
- 包之间缺少接口抽象，直接依赖具体类型。
- 根入口文档、PRD、领域术语和 ADR 的职责边界不清晰。
- ADR 格式不统一。
- 缺少统一的文档语言规范。

如果不在此刻治理，后续迭代会持续累积文档冲突和代码耦合，导致改动成本递增。

## Phase 1：文档重整

Phase 1 先治理文档结构、事实源分层和语言规范。Phase 1 内部分批执行，但不要求每批完成后用户确认；Phase 1 整体完成后再交由用户确认。

### 1.1 根目录 Markdown 文档收敛

根目录 Markdown 文档只保留：

```text
AGENTS.md
CLAUDE.md
CONTEXT.md
README.md
```

长期规格说明统一放入 `docs/specs/`；产品需求事实源统一为 `docs/prd.md`；ADR 统一使用 `ADR-xxx-english-slug.md` 文件名。

当前设计文档的稳定位置是：

```text
docs/specs/2026-06-16-refactor-design.md
```

文档迁移后不保留重复副本。相对链接规则如下：

- `docs/prd.md` 指向 ADR 时使用 `adr/ADR-001-...md`。
- `docs/specs/*.md` 指向 PRD 时使用 `../prd.md`。
- 根目录文档指向 PRD 时使用 `docs/prd.md`。

当前重构设计文档保持为设计文档，不改写成执行日志或完成记录。

### 1.2 核心文档职责定界

本次文档重整采用分层维护模型，避免 `AGENTS.md`、`CLAUDE.md`、`CONTEXT.md`、`README.md`、PRD 长期双写、过期、互相冲突。

| 文档 | 定位 | 维护原则 |
|---|---|---|
| `AGENTS.md` | Agent 总入口、文档索引、工程规则 | 管“去哪看、怎么做”，不承载完整产品需求或长期架构论证 |
| `CLAUDE.md` | Claude Code 兼容入口 | 通过 `@AGENTS.md` 引用主入口，仅保留 Claude Code 专属补充 |
| `CONTEXT.md` | 领域术语事实源 | 只记录稳定领域术语、定义和避免使用的替代词 |
| `README.md` | 人类开发者和部署者入口 | 提供项目说明、快速启动、必要背景；不承载 Agent 行为规范 |
| `docs/prd.md` | 产品需求事实源 | 管“产品是什么”，持续更新产品目标、用户流程、功能边界、验收标准和 Change Log |
| `docs/adr/` | 架构决策记录 | 管“为什么这样设计”和长期 Out Of Scope |

一句话规则：

> `AGENTS.md` 管“Agent 去哪看、怎么做”，`README.md` 管“人类如何理解和启动项目”，`docs/prd.md` 管“产品是什么”，`CONTEXT.md` 管“领域词是什么意思”，ADR 管“为什么这样设计”，`CLAUDE.md` 只管 Claude Code 能顺利读到 `AGENTS.md`。

### 1.3 AGENTS.md 升级为唯一主入口

`AGENTS.md` 承载：

- 文档索引：列出 `docs/` 下每个子目录的路径、用途、生命周期。
- 技术栈摘要。
- 主请求链路简图。
- 关键设计规则摘要，并链接到 PRD 或 ADR。
- 核心文档职责。
- 按任务类型划分的修改前阅读规则。
- 既有项目结构、构建命令、编码规范、测试指南、提交规则。
- 既有「Agent 行为约定」，保留原意，只做结构归位、标题中文化和措辞统一。

`AGENTS.md` 不承载：

- 完整产品需求。
- 原始追问记录。
- 长期架构决策论证全文。
- ADR 的完整取舍过程。

### 1.4 CLAUDE.md 退化为兼容入口

目标结构：

```md
@AGENTS.md

# Claude Code 专属补充

通用项目规则见 `AGENTS.md`。本文件只保留 Claude Code 专属配置。
```

只保留 Claude Code 专属内容，例如 Agent skills、issue tracker、triage labels、domain docs 配置说明。技术栈表、架构图、Key Design Rules 等通用内容迁入 `AGENTS.md`。

### 1.5 README.md 轻量对齐

`README.md` 面向人类开发者和部署者，只保留项目说明、快速启动和关键文档入口。不把 PRD、ADR、AGENTS 内容搬进 README。

### 1.6 docs/ 目录结构

```text
docs/
├── adr/              # 架构决策记录（长期决策 + Out Of Scope）
│   ├── ADR-001-pgvector-for-vector-storage.md
│   ├── ADR-002-go-gin-eino-backend.md
│   ├── ADR-003-simple-rag-v1-agentic-v2.md
│   └── ADR-004-documentation-structure-and-language.md
├── agents/           # Agent 技能或流程需要引用的细分配置
├── ai_coding/        # 开发者经验总结 / 复盘材料（保持，本次不治理）
├── bugs/             # 原始问题描述 + 复现路径
├── ideas/            # 早期讨论材料归档区，不作为事实源
├── issues/           # 可执行任务文档
├── prd.md            # 产品需求事实源
├── specs/            # 统一规格说明目录
│   ├── mvp_spec.md
│   ├── mvp_template.md
│   └── 2026-06-16-refactor-design.md
├── superpowers/      # Superpowers 运行辅助目录；不承载长期 spec
├── sys_analysis/     # 开发者自用目录（保持，本次不治理）
└── user-guide.md     # 用户指南
```

目录边界：

- `docs/agents/` 保存 agent 技能或流程需要引用的细分配置；`AGENTS.md` 可以索引，但不复制全文。
- `docs/specs/` 记录较大功能、重构、系统性变更的设计、因果链、边界和禁止事项。
- `docs/issues/` 记录 agent 可接单的可执行任务，必须足够小，并包含明确验收条件。
- `docs/bugs/` 只记录原始问题观察、影响范围、复现路径、截图或日志等证据。
- `docs/ideas/` 保存早期想法、草稿、未定稿讨论和历史材料；被提炼进正式事实源后只作为历史参考。
- `docs/user-guide.md` 面向运营人员和管理员，不承载产品需求事实，不替代 PRD。
- `docs/ai_coding/` 和 `docs/sys_analysis/` 保留，但不作为产品、架构、任务事实源。

### 1.7 文档更新工作流

需求澄清：

```text
grill-me 追问
   ↓
如产生新的稳定领域术语，更新 CONTEXT.md
   ↓
提炼稳定需求
   ↓
更新 docs/prd.md（产品需求事实）
   ↓
如产生长期架构取舍，新增或更新 docs/adr/
```

产品需求变化：

```text
修改 docs/prd.md
   ↓
更新 Change Log
   ↓
如果影响代码架构，新增或更新 ADR
   ↓
必要时更新 AGENTS.md 的索引或工作规则
```

架构规则变化：

```text
新增或更新 docs/adr/ADR-xxx-xxx.md
   ↓
如果影响 Agent 开发方式，更新 AGENTS.md
   ↓
不直接改 CLAUDE.md，除非是 Claude Code 专属规则
```

禁止规则：

- 禁止把同一产品需求同时完整写入 `AGENTS.md` 和 `docs/prd.md`。
- 禁止把需求澄清的所有问答原样搬入 PRD；PRD 只保留稳定结论。
- 禁止把问答过程、阶段性假设、实施计划或架构决策写入 `CONTEXT.md`。
- 禁止只在代码里隐式改变长期架构规则；长期架构取舍必须进入 ADR。
- 禁止为保持“同步”而频繁改 `CLAUDE.md`；它只保留兼容入口和 Claude Code 专属补充。

### 1.8 ADR 格式与内容补全

ADR 文件名统一采用：

```text
ADR-xxx-english-slug.md
```

ADR 正文要求：

- 标题统一为中文，例如 `# ADR-001：使用 pgvector 作为向量存储`。
- 章节标题中文化。
- 技术名词如 `pgvector`、`Go`、`Gin`、`Eino` 保留原文。
- 每个 ADR 补充 `Out Of Scope` 章节。
- 正文使用简体中文。
- 不保留重复编号或重复文件。

### 1.9 新增 ADR-004：文档结构与语言规范

新增 `docs/adr/ADR-004-documentation-structure-and-language.md`，记录以下长期决策：

- 项目说明文档统一使用简体中文。
- `AGENTS.md` 是 Agent 总入口、文档索引和工程规则入口。
- `CLAUDE.md` 是 Claude Code 兼容入口。
- `CONTEXT.md` 是领域术语事实源。
- `docs/prd.md` 是产品需求事实源。
- `docs/specs/` 是统一规格说明目录。
- `docs/issues/` 是可执行任务目录。
- `docs/ideas/` 是早期讨论材料归档区，不作为事实源。

语言细则：

- 面向人阅读的说明性内容一律转为简体中文。
- 保留英文原文：技术名词、命令、路径、代码标识符、label、包名、外部工具名。
- `ready-for-agent`、`needs-triage` 等 label 名称保持原文。
- 错误消息、日志、堆栈不翻译，可在其后补充中文解释。
- 代码注释允许英文，遵循各语言社区惯例。

Out Of Scope：

- 不强制代码变量或函数命名为中文。
- 不要求外部依赖文档翻译。

### 1.10 Phase 1 完成标准

Phase 1 完成前需要做一次文档引用完整性检查，但不引入新的 lint、CI 或 harness。

手工验证：

- 检查旧 PRD 路径、旧 spec 路径、旧 ADR 文件名前缀引用是否清零。
- 抽查 `docs/prd.md`、`docs/specs/`、`ADR-001`、`ADR-002`、`ADR-003`、`ADR-004` 等新路径和新文件名引用是否存在。
- 查看 `docs/` 二级目录结构是否符合规划。

### 1.11 不做的事

- 不删除 `docs/ai_coding/` 目录。
- 不治理 `docs/ai_coding/` 目录；该目录作为开发者经验总结和复盘材料保持现状。
- 不治理 `docs/sys_analysis/` 目录；该目录作为开发者自用目录保持现状。
- 不新增文档 lint 或 CI 检查规则。
- 不重写 `CONTEXT.md` 的现有领域术语内容。
- 不把 `AGENTS.md` 做成产品需求全文或架构决策全文的汇总文档。

## Phase 2：架构审查

Phase 2 在用户确认 Phase 1 后执行。

### 2.1 审查范围

仅审查 `backend/internal/` 下的 Go 源码。不审查：

- 前端 Vue 代码。
- `shared/` OpenAPI 规范。
- 测试文件（测试质量问题归入代码治理阶段）。
- `cmd/server/main.go`（入口文件，逻辑简单）。

Phase 2 不审查测试代码设计，但需要运行或尝试运行 `go test ./...`，记录当前测试状态。

### 2.2 审查维度

| 维度 | 关注点 |
|---|---|
| 耦合度 | 包之间是否依赖具体类型而非接口；依赖方向是否合理 |
| 内聚度 | 单个文件或包职责是否单一；是否存在“上帝文件” |
| 代码质量 | 重复代码、过长函数、魔法数字、错误处理一致性 |
| 分层合理性 | `cmd/` → `httpapi/` → `service/` → `store/` 调用链是否单向 |

问题准入门槛：

- 只有会影响可维护性、修改风险、测试稳定性、领域边界或分层依赖的问题才进入报告。
- 纯风格偏好、无明确风险的微小问题不进入报告。
- “低”严重程度也必须说明实际风险。
- 可以记录“观察但不建议修复”的条目，但这类条目不进入 Phase 3 候选 issue。

### 2.3 产出格式

产出审查报告：`docs/specs/2026-06-16-backend-governance-review.md`。

报告是本次重构 spec 的 Phase 2 阶段产物，不是可执行 issue。

报告中的每个问题包含：

```text
- 位置：internal/httpapi/router.go:xxx
- 严重程度：高 / 中 / 低
- 问题描述：具体说明哪里有问题
- 改进建议：如何修复（不包含具体代码）
```

按严重程度降序排列。用户审阅报告后，再将确定要修复的问题拆成 `docs/issues/issue_*.md`。不直接把所有发现都转成 issue，避免低价值问题进入任务队列。

如果 `go test ./...` 失败，额外记录：

```text
- 测试状态：失败
- 失败包：./internal/xxx
- 失败测试：TestXxx
- 错误摘要：简要说明阻塞原因
```

### 2.4 不做的事

- 不修改任何代码。
- 不引入 lint 工具。
- 不产出与审查报告无关的长篇架构文档。
- 不审查 Phase 1 已标记为不动的目录。

## Phase 3：代码治理

Phase 3 在用户确认 Phase 2 审查报告并拆出 issue 后执行。

### 3.1 治理原则

- 基于用户确认后的 `docs/issues/issue_*.md` 逐项修复，不扩大范围。
- Phase 2 审查报告只是发现清单，不等于授权修复。
- Phase 3 不直接从审查报告中挑问题修改；只有被拆成 issue 且用户确认的任务才进入修复。
- 用户确认同一批 issue 后，可以批量实施，不要求一个 issue 一次改动。
- 批量实施时，最终说明必须逐项映射 issue、改动内容和验证结果。
- 允许为本批已确认 issue 做共享重构，但必须由这些 issue 直接牵引。
- 不做“顺手优化”或仅面向未来可能需求的抽象。
- 只解决明确识别的问题，不做预防性重构。
- 改动后 `go test ./...` 全部通过即可。
- 不引入新的测试框架、CI 门槛或依赖包。
- 如果修复 `backend/internal/` 的接口抽象、构造函数或依赖注入需要调整入口 wiring，允许极小范围修改 `cmd/server/main.go`。

### 3.2 预期治理类型

| 类型 | 做什么 | 不做 |
|---|---|---|
| 文件拆分 | 过大文件按职责拆分为多个文件 | 不改变路由注册方式 |
| 接口抽象 | 在 consumer 侧定义 interface，隐藏具体实现 | 不引入 DI 框架 |
| 消除重复 | 合并重复的错误处理、解析逻辑 | 不引入公共 util 包 |
| 修复测试 | 修复阻塞 `go test ./...` 的已知编译或运行失败 | 不审查测试架构，不强制补齐覆盖率 |

### 3.3 硬性边界

- 不引入新的第三方依赖。
- 不改变 API 行为或数据库 schema。
- 不修改前端代码。
- 不把业务逻辑搬进 `cmd/server/main.go`，该文件只允许 wiring 级别改动。
- 不添加 pre-commit hook、lint 规则、CI 配置。
- 不引入任何 harness 或自动化工程设施。

如果某个问题必须改变 API 行为或数据库 schema 才能彻底解决，本次 Phase 3 不修该项；将其标记为超出本次范围，后续另起 spec，并按需要更新 `docs/prd.md` 或新增 ADR。

### harness 边界

- 允许一次性手工验证命令和现有测试命令，例如 `go test ./...`。
- 禁止新增脚本、CI、pre-commit、文档 lint、测试框架或长期自动化检查设施。
- harness 特指会被长期保留并反复运行的自动化工程设施，不包括本次执行过程中的手工检查命令。

## 整体执行顺序

```text
Phase 1（文档重整）
  → 用户确认
Phase 2（架构审查，产出审查报告）
  → 用户确认
Phase 3（代码治理，基于用户确认的 issues）
```

每个 Phase 完成后由用户确认，再进入下一 Phase。

## Out Of Scope（本次不做）

- 前端 UI 重构（历史想法中的“功能重构”部分）。
- 与本次治理无关的长篇架构文档产出；必要 ADR 和 Phase 2 审查报告除外。
- CI/CD、lint、pre-commit hook 等工程化设施。
- 测试覆盖率达标。
- `docs/ai_coding/` 目录清理。
- `docs/sys_analysis/` 目录治理。
