@AGENTS.md

# Claude Code 专属补充

通用项目规则见 `AGENTS.md`。本文件只保留 Claude Code 专属配置，避免与主入口双写。

## Agent skills

### Issue tracker

Issue 使用本地 Markdown 文件管理，位置为 `docs/issues/`。配置说明见 `docs/agents/issue-tracker.md`。

### Triage labels

`triage` 技能使用五个规范角色：`needs-triage`、`needs-info`、`ready-for-agent`、`ready-for-human`、`wontfix`。实际 label 映射见 `docs/agents/triage-labels.md`。

### Domain docs

本仓库是单上下文仓库：根目录 `CONTEXT.md` + `docs/adr/`。配置说明见 `docs/agents/domain.md`。
