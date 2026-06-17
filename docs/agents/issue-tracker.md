# Issue tracker：本地 Markdown

本仓库使用 `docs/issues/` 下的 Markdown 文件管理 issue 和可执行任务。

## 约定

- 每个可执行任务使用一个独立 Markdown 文件，放在 `docs/issues/` 下。
- 文件名使用 `issue_YYYYMMDD_slug.md` 形式，slug 用英文小写和下划线。
- 文件顶部保留 `Labels:` 行，用于记录 `triage-labels.md` 中的 label 字符串。
- 任务来源通过 `## Parent` 字段引用对应 bug、spec 或 PRD。
- 任务正文应包含要做什么、验收条件和阻塞项。

## 技能发布 issue 时

在 `docs/issues/` 下创建新 Markdown 文件。草稿阶段使用 `-draft` 后缀；稳定后移除后缀。

## 技能读取相关 ticket 时

读取用户指定的路径或 issue 文件名。不要把 `docs/ideas/` 当作最新任务事实源，除非用户明确指定。
