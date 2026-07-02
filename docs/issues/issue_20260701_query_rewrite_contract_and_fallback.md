# 接入检索查询改写契约和降级路径

Labels: `ready-for-agent`

## Parent

`docs/specs/query-rewrite.md`

## What to build

在现有对话问答链路中接入 Query 改写能力的最小闭环：支持配置开关、独立模型配置、独立超时、严格 JSON 输出解析、字段校验、凭据类脱敏和失败降级。开启时调用改写服务，关闭或失败时静默回到原始问题单查询检索。回答生成需要同时接收原始问题和 `standalone_query`，但以原始问题为回答目标。

## Acceptance criteria

- [ ] 支持 `QUERY_REWRITE_ENABLED`、`QUERY_REWRITE_MODEL`、`QUERY_REWRITE_TIMEOUT_SECONDS` 配置；未配置改写模型时沿用回答模型。
- [ ] Query 改写输出严格校验 `standalone_query`、`keyword_queries`、`sub_questions` 的必填、数量和长度规则。
- [ ] 改写失败、超时、JSON 非法、字段缺失、字段超限或结果为空时，问答流程不中断并回退到原始问题检索。
- [ ] Query 改写输入只包含当前问题和当前对话最近 6 条消息。
- [ ] 凭据类敏感信息在改写结果中替换为 `[REDACTED_CREDENTIAL]`。
- [ ] 回答 LLM 的 prompt 同时包含原始问题和 `standalone_query`，并明确以原始问题为准。
- [ ] 服务级测试覆盖成功改写、关闭开关、非法 JSON、超时/失败降级、最近 6 条消息和凭据脱敏。

## Blocked by

None - can start immediately.
