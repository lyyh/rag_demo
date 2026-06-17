# 领域文档配置

本文件说明工程类技能在探索代码库前应如何读取本仓库的领域文档。

## 探索前先阅读

- 仓库根目录的 `CONTEXT.md`
- `docs/adr/` 中与当前任务相关的 ADR
- 如任务涉及产品行为或验收标准，再阅读 `docs/prd.md`

如果某个文件不存在，直接继续执行即可，不需要专门提示缺失或建议立即创建。

## 单上下文布局

```text
/
├── CONTEXT.md
├── docs/
│   ├── prd.md
│   └── adr/
│       ├── ADR-001-pgvector-for-vector-storage.md
│       ├── ADR-002-go-gin-eino-backend.md
│       ├── ADR-003-simple-rag-v1-agentic-v2.md
│       └── ADR-004-documentation-structure-and-language.md
├── frontend/
├── backend/
└── shared/
```

## 使用术语表词汇

当输出中需要命名领域概念时，例如 issue 标题、重构建议、假设、测试名称，必须使用 `CONTEXT.md` 中定义的术语。不要漂移到术语表明确标记为避免使用的同义词。

如果需要的概念不在术语表里，先判断是不是自己发明了项目不使用的语言；如果确实是稳定领域概念缺口，应在合适的需求澄清或文档维护任务中补充。

## 标出 ADR 冲突

如果你的输出与现有 ADR 冲突，必须明确指出冲突点，而不是静默覆盖既有决策。
