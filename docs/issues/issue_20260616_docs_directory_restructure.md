# PRD: 文档目录结构规范化

Labels: `ready-for-agent`

## Problem Statement

项目文档目录存在职责重叠与边界模糊的问题。`.scratch/` 和 `docs/issues/` 两个目录都承载着「从 bug 衍生出的任务拆解」功能，但没有明确的区分规则。例如 `bug_20260615` 的子任务拆分放在了 `.scratch/`，而语义类似的 `bug_20260616` 的衍生任务放在了 `docs/issues/`，导致 agent 和开发者无法确定新任务应该放在哪个目录。

同时，`.scratch/` 未被 `.gitignore` 忽略，每次执行 `git status` 都会出现 `?? .scratch/` 的噪音。该目录的名称含义为「临时草稿」，但其中的文件（`001-stabilize-backend-env-loading.md`、`002-generate-empty-conversation-title-from-first-question.md`）是结构化的、可执行的 task spec，与「临时」语义矛盾。

此外，`docs/` 下的各子目录（`adr/`、`bugs/`、`issues/`、`ai_coding/`、`ideas/`）在 CLAUDE.md 中没有职责说明，新加入的成员或 agent 无法快速理解每个目录应该放什么、禁止放什么。

## Solution

**Consolidation（合并）+ Codification（成文化）。**

- 将 `.scratch/bug_20260615/` 下的两个结构化 task spec 迁移到 `docs/issues/`，保持统一的 issue spec 存放位置。
- 删除 `.scratch/` 目录，将其加入 `.gitignore`，避免再次出现未被跟踪的临时目录噪声。
- 在 CLAUDE.md 中明确 `docs/` 下每个子目录的职责边界、文件生命周期、以及目录间的关联关系，确保 agent 和开发者有一致的存放预期。

## User Stories

1. As a **developer or agent**, I want to know exactly which directory a new task document should go into, so that I don't have to guess or create duplicate structure.
2. As a **developer or agent**, I want bug reports (`docs/bugs/`) to only contain raw problem descriptions and reproduction steps, so that I can quickly verify the problem without reading task decomposition.
3. As a **developer or agent**, I want task specs (`docs/issues/`) to contain the full context, causal chain, and acceptance criteria derived from a bug or feature request, so that I can pick up a ready-for-agent task and execute it independently.
4. As a **developer or agent**, I want the parent-child relationship between a bug report and its derived issue specs to be explicit (via a `## Parent` field), so that I can trace the origin of any task.
5. As a **developer**, I want `.scratch/` to be gitignored so that I never see untracked scratch files in `git status`.
6. As a **developer**, I want to know that scratch/temporary work belongs under `docs/` (as `xxx-draft.md`) rather than at the repo root or outside `docs/`, so that the repo root stays clean.
7. As a **project maintainer**, I want the directory layout in CLAUDE.md to reflect all active `docs/` subdirectories with their responsibilities, so that onboarding new contributors is self-service.
8. As a **developer reviewing the directory structure**, I want dormant or legacy directories (`docs/ai_coding/`, `docs/ideas/`) to be either cleaned up or have their purpose documented, so that I don't wonder whether they are still in use.

## Implementation Decisions

- **Consolidation target**: All structured task specs derived from bugs go into `docs/issues/`. No other directory in the repo should contain task-level specification documents.

- **`docs/bugs/` responsibility boundary**: Bug reports are the **source of truth for the problem observation** — reproduction steps, error messages, screenshots, environment. They do **not** contain task decomposition, acceptance criteria, or implementation plans. The line is: a bug report answers "what is wrong", an issue spec answers "what needs to be built to fix it".

- **`docs/issues/` document structure**: Every issue spec follows a consistent structure:
  - `## Parent` — link to the source bug report (if applicable)
  - `## What to build` — causal chain and scope
  - `## Acceptance criteria` — checkable conditions
  - `## Blocked by` — dependencies
  - Labels line (e.g. `Labels: ready-for-agent`)

- **Temporary work convention**: Temporary/scratch work is permitted only inside `docs/` as files with a `-draft` suffix (e.g. `docs/issues/xxx-draft.md`). Once the draft is stable, the `-draft` suffix is removed. Directories named `.scratch/`, `tmp/`, `scratch/` or similar at the repo root are **prohibited**.

- **`.gitignore` change**: Added `.scratch/` entry — any future misuse will be silent in git status.

- **CLAUDE.md documentation update**:
  - Directory layout table now includes all `docs/` subdirectories with one-line responsibilities
  - New "Documentation Structure" section enumerates each path, its content, its lifecycle, and the relationship between `docs/bugs/` and `docs/issues/`
  - Explicit prohibition of scratch directories outside `docs/`

- **`docs/ai_coding/` and `docs/ideas/`**: Kept in place but noted as legacy/dormant. Not cleaned up in this PRD — left for a future housekeeping pass if needed.

- **No code changes**: This PRD touches only documentation and `.gitignore`. No Go, Vue, or API changes.

## Testing Decisions

- **No code changes → no new testing seams.** The restructuring touches only documentation and `.gitignore`.
- **Verification**: `git status` no longer shows `.scratch/`. `docs/issues/` contains the three expected issue spec files. CLAUDE.md renders the directory layout correctly.
- **Prior art**: The existing CLAUDE.md directory layout section serves as the precedent — we are extending it, not replacing its style.

## Out of Scope

- **Cleaning up `docs/ai_coding/` and `docs/ideas/`**: These directories predate this PRD and are not part of the `.scratch/` vs `docs/issues/` conflict. A future PRD may address them.
- **Adding an issue template or lint rule**: This PRD establishes the convention but does not add CI checks or commit hooks.
- **Migrating existing code or tests**: Zero code changes.
- **Any feature development**: This is purely a documentation and repository hygiene task.

## Further Notes

- This restructure was triggered by a code review session where the agent noticed `.scratch/` appearing in `git status` and could not determine whether to put new task specs there or in `docs/issues/`.
- The parent field convention (`## Parent`) was already used in the migrated `issue_20260616_dashscope_and_crystallization.md` and retroactively applied to the two newly-created issue specs from `bug_20260615`.
- The `.scratch/` name itself was a smell — it is the kind of catch-all directory that accumulates stale content. The gitignore + prohibition combo prevents it from recurring.
