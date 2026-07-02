# 提供管理员/开发排障查看入口

Labels: `ready-for-human`

## Parent

`docs/specs/query-rewrite.md`

## What to build

提供最小排障查看入口，让管理员或开发可以按助手消息查看对应 `retrieval_trace`。二期第一版不做完整前端排障页面；但需要明确是提供管理员 API、后端日志查询，还是在现有管理员界面增加轻量入口。

## Acceptance criteria

- [ ] 明确二期第一版的排障入口形态：管理员 API、后端日志查询或轻量管理员界面。
- [ ] 排障入口只对管理员或开发排障身份开放，不对运营人员开放。
- [ ] 可以查看 original question、standalone query、keyword queries、sub questions、rewrite status、最终 sources 和 final score。
- [ ] 返回内容继续遵守凭据类敏感信息脱敏规则。
- [ ] 如果选择 API 入口，需要同步更新 API 契约和权限测试。

## Blocked by

- `docs/issues/issue_20260701_query_rewrite_retrieval_trace.md`
