对这四个文档进行进一步维护：AGENTS.md、CLAUDE.md、CONTEXT.md、prd.md

可以这样理解这四份文档的职责：

```text
AGENTS.md  = Agent 总入口 / 文档索引 / 工程规则
CLAUDE.md  = Claude Code 兼容入口
CONTEXT.md = grill-me 产出的阶段性上下文 / 需求澄清记录
prd.md     = 产品需求事实源，持续更新
```

不要把它们当成 4 份都要长期同步维护的文档，而是要分层。

## 推荐结构

```text
your-project/
├── AGENTS.md
├── CLAUDE.md
├── CONTEXT.md
├── docs/
│   ├── prd.md
│   ├── adr/
│   │   ├── ADR-001-architecture-baseline.md
│   │   └── ADR-002-xxx-decision.md
│   ├── specs/
│   └── dev/
```

你也可以把 `CONTEXT.md` 放根目录，原因是 grill-me 后续可能默认找它。`prd.md` 更建议放 `docs/prd.md`，因为它是长期产品文档，不应该和工具入口文件混在一起。

## 四份文档怎么分工

### 1. AGENTS.md：唯一主入口

`AGENTS.md` 不要写太多细节，它应该像一个“AI 项目导航页”。

它负责告诉 Claude Code、Codex：

* 项目是什么
* 目录结构在哪里看
* 产品需求在哪里看
* grill-me 上下文在哪里看
* 架构决策在哪里看
* 开发、测试、提交规则是什么
* 修改不同类型内容时应该先读哪些文档

也就是说，**AGENTS.md 不是所有信息的汇总，而是索引 + 规则入口**。

建议内容：

```md
# AGENTS.md

## Project Overview

本项目是 xxx。详细产品需求见 `docs/prd.md`。

## Must Read Before Work

- 产品需求：`docs/prd.md`
- grill-me 阶段性上下文：`CONTEXT.md`
- 架构决策：`docs/adr/`
- 开发规范：`docs/dev/`

## Document Roles

- `docs/prd.md`: 产品需求事实源，需求变更必须更新这里。
- `CONTEXT.md`: grill-me 产出的需求澄清、问题树、阶段性上下文。
- `docs/adr/`: 长期架构决策、取舍、不做什么。
- `AGENTS.md`: Agent 入口索引和工作规则。
- `CLAUDE.md`: Claude Code 兼容入口，不维护独立内容。

## Workflow Rules

### 修改产品行为前

1. 先阅读 `docs/prd.md`
2. 再阅读 `CONTEXT.md`
3. 如果涉及架构取舍，检查 `docs/adr/`
4. 实现后同步更新相关测试和文档

### 修改架构前

1. 先检查 `docs/adr/`
2. 如有新长期决策，新增 ADR
3. 不要只在代码里隐式改变架构规则

### 使用 grill-me 后

如果 grill-me 产生新的共识：
- 短期上下文写入 `CONTEXT.md`
- 产品需求变更写入 `docs/prd.md`
- 长期架构决策写入 `docs/adr/`
```

## 2. CLAUDE.md：只做兼容入口

`CLAUDE.md` 不要和 `AGENTS.md` 写重复内容，否则必然双写、过期、冲突。

推荐只写：

```md
@AGENTS.md

## Claude Code Specific

- 大任务先使用 plan mode。
- 涉及需求、架构、目录调整时，先阅读 `docs/prd.md`、`CONTEXT.md`、`docs/adr/`。
- 不要在未更新对应文档的情况下改变核心产品行为或架构约定。
```

Claude Code 官方推荐在已有 `AGENTS.md` 的仓库里用 `CLAUDE.md` 导入 `AGENTS.md`，或者使用软链接；相比软链接，`@AGENTS.md` 对跨平台团队更稳。你这个场景就适合这种方式。

## 3. CONTEXT.md：保留 grill-me 的“需求澄清上下文”

`grill-me` 的定位是通过连续追问来 stress-test 计划或设计，并在决策树里逐步达成共识；它也要求如果问题能通过代码库探索解决，就优先探索代码库。([GitHub][1])

所以 `CONTEXT.md` 更适合保存：

* 当前阶段的背景
* grill-me 问过的问题
* 已确认的答案
* 仍未确认的问题
* MVP 阶段的临时判断
* 为什么这么做，而不是只写“要做什么”

但它不应该成为最终产品需求源。

建议结构：

```md
# CONTEXT.md

## Current Stage

当前阶段：MVP 后地基建设 / 需求澄清 / 架构收敛

## Background

这里记录 grill-me 得出的项目背景和关键约束。

## Confirmed Understandings

- xxx
- xxx

## Open Questions

- [ ] xxx
- [ ] xxx

## Assumptions

- 假设 1：xxx
- 假设 2：xxx

## Decisions To Promote

以下内容如果稳定，应迁移到正式文档：

- 产品需求 → `docs/prd.md`
- 架构决策 → `docs/adr/`
- 开发规则 → `AGENTS.md` 或 `docs/dev/`
```

重点是：**CONTEXT.md 是工作台，不是法律文本。**

## 4. docs/prd.md：产品需求事实源

`prd.md` 应该是持续更新的产品需求主文档。

它负责回答：

* 用户是谁
* 解决什么问题
* 核心流程是什么
* 功能边界是什么
* 验收标准是什么
* 哪些需求已经废弃
* 哪些需求还未确认

建议结构：

```md
# PRD

## Product Goal

## Users / Roles

## Core User Flows

## Features

### Feature 1

#### Requirement

#### Acceptance Criteria

#### Edge Cases

#### Non-goals

## Change Log

| Date | Change | Reason |
|---|---|---|
| 2026-06-16 | 初始化 PRD | MVP 后进入长期维护 |
```

`prd.md` 最重要的是加 `Change Log`，因为它会一直更新。否则 AI 很容易不知道哪个需求是最新的。

## 推荐维护原则

你可以用这套规则：

```text
需求事实，只进 prd.md
追问过程，只进 CONTEXT.md
长期架构决策，只进 docs/adr
Agent 工作规则，只进 AGENTS.md
Claude 专属入口，只进 CLAUDE.md
```

更具体一点：

| 内容类型                      | 写哪里           |
| ------------------------- | ------------- |
| 产品功能、用户流程、验收标准            | `docs/prd.md` |
| grill-me 问答、需求澄清、阶段性假设    | `CONTEXT.md`  |
| 技术选型、架构取舍、不做什么            | `docs/adr/`   |
| 开发命令、测试命令、目录索引、Agent 行为规则 | `AGENTS.md`   |
| Claude Code 专属补充          | `CLAUDE.md`   |

## 最佳实践工作流

### 场景一：用 grill-me 做需求澄清

流程：

```text
grill-me 追问
   ↓
更新 CONTEXT.md
   ↓
提炼稳定需求
   ↓
更新 docs/prd.md
   ↓
如果产生架构取舍
   ↓
新增 docs/adr/xxxx.md
```

不要把 grill-me 的所有问答都搬进 PRD。PRD 只放最终稳定结论。

## 场景二：产品需求变化

流程：

```text
修改 docs/prd.md
   ↓
更新 Change Log
   ↓
如果影响代码架构，新增/更新 ADR
   ↓
必要时更新 AGENTS.md 的索引或规则
```

`CONTEXT.md` 不一定要同步，除非这次变化来自 grill-me 的新澄清。

## 场景三：架构规则变化

流程：

```text
新增 docs/adr/000x-xxx.md
   ↓
如果影响 Agent 开发方式，更新 AGENTS.md
   ↓
不直接改 CLAUDE.md，除非是 Claude Code 专属规则
```

## 我的推荐落地版本

你的项目可以这样定：

```text
AGENTS.md：唯一主入口
CLAUDE.md：@AGENTS.md + Claude 专属少量补充
CONTEXT.md：grill-me 专用上下文，保留在根目录
docs/prd.md：产品需求主文档，持续更新
docs/adr/：长期架构决策
```

最终规则一句话：

> **AGENTS.md 管“去哪看、怎么做”，prd.md 管“产品是什么”，CONTEXT.md 管“我们怎么想清楚的”，ADR 管“为什么这样设计”，CLAUDE.md 只管 Claude Code 能顺利读到 AGENTS.md。**

[1]: https://github.com/mattpocock/skills/blob/main/skills/productivity/grill-me/SKILL.md "skills/skills/productivity/grill-me/SKILL.md at main · mattpocock/skills · GitHub"
