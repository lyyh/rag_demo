# 后端治理审查报告

日期：2026-06-16

## 审查范围

本报告是 `docs/specs/2026-06-16-refactor-design.md` 的 Phase 2 产物，只审查 `backend/internal/` 下的 Go 生产代码。

未纳入审查范围：

- 前端 Vue 代码。
- `shared/` OpenAPI 规范。
- 测试代码设计。
- `cmd/server/main.go` 的入口 wiring。

## 测试状态

- 测试状态：通过
- 测试命令：`source ~/.gvm/scripts/gvm && gvm use go1.24.0 && go test ./...`
- 测试结果：`backend` 下所有包测试通过。
- 环境说明：默认 `go version go1.18.1` 执行 `go test ./...` 时无法解析 `go.mod` 中的 `go 1.23.2`，报错 `invalid go version '1.23.2': must match format 1.23`。切换到 `go1.24.0` 后测试通过。

## 问题清单

### 1. HTTP Handler 聚合过多业务流程

- 位置：`internal/httpapi/router.go:25`
- 位置：`internal/httpapi/router.go:201`
- 位置：`internal/httpapi/router.go:317`
- 位置：`internal/httpapi/router.go:374`
- 严重程度：高
- 问题描述：`Handler` 同时持有 `store`、`embedding`、`rag`、`review` 等多个模块，并在同一个 `router.go` 中承担路由注册、鉴权、请求解析、文件读取、Markdown 切块、逐块 embedding、对话写入、标题更新、RAG 调用、审核提交和错误映射。`uploadDocument` 和 `askQuestion` 尤其明显：HTTP 层已经知道文档入库和问答链路的具体执行顺序。后续修改文档入库、对话沉淀或问答流程时，很容易把 HTTP 表达层变成业务流程的修改热点，测试也会被迫穿过 Gin、具体 store 和外部服务替身。
- 改进建议：把文档入库、对话问答、审核提交分别收敛为更深的应用模块。HTTP 层只负责鉴权、绑定请求、调用应用模块、返回响应。保持现有路由和 API 行为不变，优先移动流程编排，而不是引入新框架或改路由注册方式。

### 2. `store.Store` 同时承载所有领域持久化和部分业务规则

- 位置：`internal/store/store.go:13`
- 位置：`internal/store/store.go:54`
- 位置：`internal/store/store.go:87`
- 位置：`internal/store/store.go:105`
- 位置：`internal/store/store.go:134`
- 位置：`internal/store/store.go:153`
- 位置：`internal/store/store.go:232`
- 位置：`internal/store/store.go:283`
- 严重程度：中
- 问题描述：`Store` 是单个 347 行模块，覆盖账号、项目、文档块、知识条目、对话、审核队列和向量检索。它还导入 `auth` 并负责管理员初始化、密码 hash、按 `auth.Claims` 过滤项目。这样一来，持久化模块不仅是数据库 adapter，还知道鉴权声明和账号创建规则。`rag.Service`、`review.Service`、`httpapi.Handler` 都直接依赖具体 `*store.Store`，导致任何 store 方法变化都可能影响多个业务链路。
- 改进建议：按 consumer 侧需要定义更小的接口，例如问答模块只需要消息写入和检索接口，审核模块只需要审核项和知识条目写入接口，账号模块只需要用户相关接口。密码 hash 和 claims 判断应上移到 auth 或应用模块，store 只接收已经明确的查询条件和待持久化模型。

### 3. 对话列表查询接口只能表达运营人员视角

- 位置：`internal/httpapi/router.go:295`
- 位置：`internal/store/store.go:163`
- 严重程度：中
- 问题描述：`authorizeProject` 允许管理员访问任意项目，但 `listConversations` 始终把 `mustClaims(c).UserID` 传给 `ListConversations`。store 的接口也固定为 `(projectID, operatorID)`，SQL 条件固定为 `project_id = ? AND operator_id = ?`。这让接口无法表达“管理员查看项目内全部对话”的领域语义，和 PRD / 用户指南中管理员可查看项目内全部对话的描述不一致。风险不只是一个条件写错，而是当前接口已经把运营人员视角编码进持久化层，后续补管理员视图时容易在 HTTP 层绕开 store 或复制查询。
- 改进建议：把对话列表查询改成能显式表达调用方意图的接口，例如按项目列出全部对话、按项目和运营人员列出对话分别建模，或由应用模块根据角色选择查询。不要让 store 接收 `auth.Claims`，也不要让 HTTP 层拼出不清晰的权限语义。

### 4. 问答流程写入顺序分散在 HTTP 层和 RAG 模块

- 位置：`internal/httpapi/router.go:334`
- 位置：`internal/httpapi/router.go:340`
- 位置：`internal/httpapi/router.go:351`
- 位置：`internal/httpapi/router.go:365`
- 位置：`internal/rag/service.go:44`
- 位置：`internal/rag/service.go:63`
- 严重程度：中
- 问题描述：一次运营人员提问的流程被拆在两个模块里：HTTP 层先查对话、写入运营人员消息、更新标题，再调用 `rag.AnswerQuestion`；RAG 模块再做 embedding、检索、LLM 生成并写入助手消息。这个顺序是业务不变量，但没有被一个模块完整表达。后续如果要加入近期对话历史、失败补偿、消息状态、重试或来源持久化，需要同时理解并修改 HTTP 层和 RAG 模块。当前代码还会在 RAG 失败时保留运营人员消息但不写助手消息，这可能是可接受行为，但它没有在接口中显式表达。
- 改进建议：把“提交问题并生成回答”收敛为一个应用模块接口，由该模块统一管理消息写入、标题更新、检索、LLM 调用和失败语义。HTTP 层只传入项目、对话、运营人员和问题内容；RAG 模块可以继续专注检索和生成，不直接承担对话消息写入。

### 5. 审核通过会先调用外部 embedding，再进入待审状态事务

- 位置：`internal/review/service.go:57`
- 位置：`internal/review/service.go:63`
- 位置：`internal/store/store.go:283`
- 位置：`internal/store/store.go:288`
- 严重程度：低
- 问题描述：`review.Approve` 先读取审核项，再对 `item.Question` 调用 DashScope embedding，最后由 `ApproveReviewItem` 在事务中校验 `status = pending` 并写入知识条目。如果审核项已被其他请求处理，或者在 embedding 调用期间状态发生变化，本次请求仍会先消耗一次外部 embedding 调用，最后才在事务里失败。这会放大审核队列并发时的外部成本和排障噪音。
- 改进建议：在审核应用模块中先明确待审项状态，再执行外部 embedding；或把“锁定待审项 / 生成 embedding / 写入知识条目”的语义拆清楚，确保外部调用不会发生在明显无效的审核项上。保持数据库 schema 和 API 行为不变即可。

### 6. 文档切块大小在 HTTP 层和 knowledge 模块中重复表达

- 位置：`internal/httpapi/router.go:230`
- 位置：`internal/knowledge/markdown.go:34`
- 位置：`internal/knowledge/markdown.go:39`
- 严重程度：低
- 问题描述：`uploadDocument` 显式传入 `1600`，`knowledge.SplitMarkdown` 内部又把 `maxChars <= 0` 的默认值设为 `1600`。文档块大小会影响 embedding 成本、召回质量和上下文长度，是 RAG 链路的重要参数。当前重复表达不算功能 bug，但后续调整切块策略时容易只改其中一处，造成测试和线上行为不一致。
- 改进建议：把文档切块策略集中到一个配置或常量来源。HTTP 层不应直接知道默认 chunk size；如果需要可配置，应从配置进入文档入库应用模块，再传给 `knowledge`。

## 观察但不建议作为 Phase 3 候选 issue

### domain 模型同时带有 GORM 和 JSON 标记

- 位置：`internal/domain/models.go:32`
- 严重程度：低
- 观察：`domain` 模型同时承担数据库映射和 HTTP JSON 输出结构。长期看，这会让数据库 schema、领域模型和响应结构互相牵制；但在当前 MVP 单体后端中，它降低了样板代码，也没有直接制造跨模块调用风险。拆分 DTO / entity 可能带来大量机械改动，并可能触碰 API 行为。
- 建议：本轮不作为 Phase 3 候选 issue。只有当后续需要隐藏字段、改变响应结构、引入独立读模型或数据库 schema 演进时，再单独设计。

## 建议优先级

1. 优先处理 `httpapi/router.go` 的流程聚合问题。它是最大修改热点，后续文档入库、问答、对话沉淀、审核队列都会持续经过这里。
2. 第二优先处理 `store.Store` 的具体依赖和职责混杂问题。它会影响 `rag`、`review`、`httpapi` 的测试和后续重构成本。
3. 对话列表查询接口建议与 store 拆分一起处理，因为它体现了当前接口无法表达管理员和运营人员不同查询语义。

本报告只是发现清单，不等于授权修复。进入 Phase 3 前，应由用户确认哪些问题需要拆成 `docs/issues/issue_*.md`。
