# MVP 阶段重构设计

日期：2026-06-16

## 背景

MVP 开发完成后，在进入长期稳定迭代之前，需要对 MVP 阶段产生的碎片化文档和快速开发中产生的低质量代码进行治理。本次重构聚焦三件事：**文档重整**、**架构审查**、**代码治理**。

## 因果链

MVP 阶段为了快速验证功能，代码组织存在以下问题：
- 部分文件过大、职责混杂
- 包之间缺少接口抽象，直接依赖具体类型
- 文档目录结构虽有第一轮整治，但 AGENTS.md/CLAUDE.md 定位仍不清晰，ADR 格式不统一
- 缺少统一的文档语言规范

这些问题如果不在此刻治理，后续迭代中会持续累积，导致改动成本递增。

## Phase 1：文档重整

### 1.1 根目录文件收敛

**现状：**

```
根目录: AGENTS.md, CLAUDE.md, CONTEXT.md, README.md, mvp_spec.md, mvp_template.md
```

**目标：**

```
根目录: AGENTS.md, CLAUDE.md, CONTEXT.md, README.md （四个文件，不再增加）
```

**迁移动作：**

- `mvp_spec.md` → `docs/specs/mvp_spec.md`
- `mvp_template.md` → `docs/specs/mvp_template.md`

### 1.2 AGENTS.md 升级为主要文档

**AGENTS.md 新增内容：**
- 「文档索引」章节：列出 `docs/` 下每个子目录的路径、用途、生命周期
- 从 CLAUDE.md 迁入：技术栈表、架构图（Request Flow）、关键设计规则（Key Design Rules）

**AGENTS.md 保留内容：**
- 现有全部内容（项目结构、构建命令、编码规范、测试指南、Agent 行为约定）

### 1.3 CLAUDE.md 退化为兼容入口

- 顶部引用：`@AGENTS.md`
- 仅保留 Claude Code 专属内容：Agent skills 章节、工具配置说明
- 删除技术栈表、架构图、Key Design Rules（已迁至 AGENTS.md）

### 1.4 docs/ 目录重组

```
docs/
├── adr/              # 架构决策记录（长期决策 + Out Of Scope）
│   ├── ADR-001-pgvector-for-vector-storage.md
│   ├── ADR-002-go-gin-eino-backend.md
│   ├── ADR-003-simple-rag-v1-agentic-v2.md
│   └── ADR-004-documentation-language.md          # 新增
├── agents/           # Agent 行为约定（保持）
│   ├── domain.md
│   ├── issue-tracker.md
│   └── triage-labels.md
├── ai_coding/        # 开发者经验总结（保留，不清理）
├── bugs/             # 原始问题描述 + 复现路径（保持）
├── ideas/            # 早期需求讨论记录（保持，重构相关文档完成后归档）
├── issues/           # 任务文档（保持）
├── prds/             # PRD 文档（保持）
├── specs/            # 新建：功能规格说明
│   ├── mvp_spec.md
│   └── mvp_template.md
├── superpowers/      # Superpowers 技能产出（保持）
├── sys_analysis/     # 系统分析文档（保持）
└── user-guide.md     # 用户指南（保持）
```

### 1.5 ADR 重命名与内容补全

**重命名：**
- `0001-pgvector-for-vector-storage.md` → `ADR-001-pgvector-for-vector-storage.md`
- `0002-go-gin-eino-backend.md` → `ADR-002-go-gin-eino-backend.md`
- `0003-simple-rag-v1-agentic-v2.md` → `ADR-003-simple-rag-v1-agentic-v2.md`

**内容补全：**
- 每个 ADR 补充「Out Of Scope」章节（参考 mvp_spec.md 的 Out Of Scope 风格）
- 全部内容翻译为简体中文

### 1.6 新增 ADR-004：文档语言规范

**决策：** 项目全部文档使用简体中文。

**细则：**
- 涉及的技术术语（Go、Vue、PostgreSQL、pgvector 等）保留英文原名
- 代码注释允许英文（遵循各语言社区惯例），但文档说明部分用中文
- 新文档编写一律使用中文

**Out Of Scope：**
- 不强制代码变量/函数命名为中文
- 不要求外部依赖文档翻译

### 1.7 不做的事

- ❌ 不删除 `docs/ai_coding/` 目录
- ❌ 不新增文档 lint 或 CI 检查规则
- ❌ 不修改 CONTEXT.md（领域术语表保持现状）

---

## Phase 2：架构审查

### 2.1 审查范围

仅审查 `backend/internal/` 下的 Go 源码。**不审查：**
- 前端 Vue 代码
- `shared/` OpenAPI 规范
- 测试文件（测试质量问题归入代码治理阶段）
- `cmd/server/main.go`（入口文件，逻辑简单）

### 2.2 审查维度

| 维度 | 关注点 |
|---|---|
| 耦合度 | 包之间是否依赖具体类型而非接口？依赖方向是否合理（store → domain 是否反向？httpapi 是否绕过了 service 直接访问 store？）|
| 内聚度 | 单个文件/包职责是否单一？是否存在「上帝文件」？ |
| 代码质量 | 重复代码、过长函数、魔法数字、错误处理一致性 |
| 分层合理性 | `cmd/` → `httpapi/` → `service/` → `store/` 调用链是否单向？|

### 2.3 产出格式

一份问题清单，每个问题包含：

```
- 位置：internal/httpapi/router.go:xxx
- 严重程度：高 / 中 / 低
- 问题描述：具体说明哪里有问题
- 改进建议：如何修复（不包含具体代码）
```

按严重程度降序排列。

### 2.4 不做的事

- ❌ 不修改任何代码
- ❌ 不引入 lint 工具（golangci-lint 等）
- ❌ 不产出长篇架构文档——仅问题清单
- ❌ 不审查 Phase 1 已标记为不动的目录

---

## Phase 3：代码治理

### 3.1 治理原则

- 基于 Phase 2 审查清单**逐项修复**，不扩大范围
- 只解决明确识别的问题，不做预防性重构
- 改动后 `go test ./...` 全部通过即可
- 不引入新的测试框架、CI 门槛或依赖包

### 3.2 预期治理类型

| 类型 | 做什么 | 不做 |
|---|---|---|
| 文件拆分 | 过大文件按职责拆分为多个文件 | 不改变路由注册方式 |
| 接口抽象 | 在 consumer 侧定义 interface，隐藏具体实现 | 不引入 DI 框架 |
| 消除重复 | 合并重复的错误处理、解析逻辑 | 不引入公共 util 包 |
| 修复测试 | 修复已知编译/运行失败的测试 | 不强制补齐覆盖率 |

### 3.3 硬性边界

- ❌ 不引入新的第三方依赖
- ❌ 不改变 API 行为或数据库 schema
- ❌ 不修改前端代码
- ❌ 不添加 pre-commit hook、lint 规则、CI 配置
- ❌ 不引入任何 harness / 自动化工程设施

---

## 整体执行顺序

```
Phase 1（文档重整）→ Phase 2（架构审查，产出清单）→ Phase 3（代码治理，基于清单）
```

每个 Phase 完成后用户确认，再进入下一 Phase。Phase 2 的审查清单用户审阅后决定哪些进入 Phase 3 修复。

## Out Of Scope（本次不做）

- 前端 UI 重构（`docs/ideas/refactor_idea.md` 中的「功能重构」部分）
- 长篇架构文档产出
- CI/CD、lint、pre-commit hook 等工程化设施
- 测试覆盖率达标
- `docs/ai_coding/` 目录清理
