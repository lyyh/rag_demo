# 修复 DashScope embedding 404 与对话沉淀流程缺失

## Parent

`docs/bugs/bug_20260616.md`

## What to build

修复 2026-06-16 页面反馈中的前端和管理端问题，使运营人员和管理员可以完整使用当前 RAG 首期链路：

- 运营人员在对话框输入问题并点击发送后，系统不再因为 DashScope embedding 调用返回 404 而失败，可以正常完成 embedding、检索、生成答案并展示来源。
- 运营人员在右侧【对话沉淀】里点击【选择对话】后，中间对话消息列表进入选择模式；历史对话 ID 不展示给运营人员；运营人员提问和 AI 回答都可以勾选。
- 运营人员勾选消息后点击【生成】，系统生成知识条目草稿的问题和答案，允许运营人员编辑后提交审核队列。
- 管理员在审核队列中通过待审核知识条目时，系统不再因为 DashScope embedding 调用返回 404 而失败，可以正常将知识条目写入公共知识库。
- 管理员上传 Markdown 文档时，系统不再因为文档块 embedding 返回 404 而失败，可以正常切分文档块、生成 embedding 并写入公共知识库。

本 issue 不改变既有架构决策：继续使用 DeepSeek 作为 LLM、DashScope `text-embedding-v4` 作为 embedding 服务、PostgreSQL + pgvector 存储向量与关系数据、Go/Gin/Eino/GORM 后端栈、Vue 3 前端栈。

## Acceptance criteria

- [ ] 在有效 DashScope 配置下，运营人员发送问题不再出现 `dashscope embedding failed: status 404`，页面能展示 AI 回答和来源。
- [ ] 在有效 DashScope 配置下，管理员上传 Markdown 文档不再出现 `failed to embed document chunk: dashscope embedding failed: status 404`，上传成功后生成的文档块可参与检索。
- [ ] 在有效 DashScope 配置下，管理员通过审核队列中的待审核知识条目不再出现 `dashscope embedding failed: status 404`，通过后的知识条目进入公共知识库。
- [ ] DashScope embedding endpoint、model、请求体格式与当前 DashScope embedding API 匹配，并有测试或可替代的本地 harness 覆盖非 2xx 响应、空 embedding 响应、正常 embedding 响应。
- [ ] 对话沉淀默认不在消息列表中展示勾选框；点击【选择对话】后才进入选择模式并展示勾选框。
- [ ] 选择模式下，运营人员可以勾选自己的提问消息和 AI 回答消息，且页面不向运营人员展示历史对话 ID。
- [ ] 勾选消息后点击【生成】，页面展示可编辑的问题和答案草稿。
- [ ] 编辑草稿后点击提交，知识条目进入审核队列；提交成功后页面清空当前选择和草稿。
- [ ] 对话沉淀、审核队列、公共知识库、知识条目、文档块的业务语义保持符合 `CONTEXT.md`。
- [ ] 后端测试通过：`go test ./...`。
- [ ] 前端构建或测试通过：至少执行 `npm run build` 或项目现有等价校验。

## Blocked by

None - can start immediately
