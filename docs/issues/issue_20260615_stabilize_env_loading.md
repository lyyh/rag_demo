# 稳定后端模型服务环境变量加载

Labels: `ready-for-agent`, `bug`

## Parent

`docs/bugs/bug_20260615.md`

## 交付内容

让后端配置加载稳定读取模型服务凭证。无论服务从仓库根目录、`backend/` 目录还是 server 入口目录启动，只要 `backend/.env` 中存在配置，就能读取到 `DEEPSEEK_API_KEY` 和 `DASHSCOPE_API_KEY`。

完成后，运营人员问答、对话沉淀和 Markdown 文档入库不应再因为 `backend/.env` 中已存在 key 但运行时读取不到而报缺少 DeepSeek 或 DashScope API key。

修复必须保持真实环境变量优先级高于 `.env` 文件，保留现有本地开发 fallback 默认值，并且不引入新的配置框架。

## 验收条件

- [ ] 从仓库根目录启动后端时，可以从 `backend/.env` 读取 `DEEPSEEK_API_KEY` 和 `DASHSCOPE_API_KEY`。
- [ ] 从 `backend/` 目录启动后端时，可以从本地 `.env` 读取同一组 key。
- [ ] 已存在的进程环境变量不会被 `.env` 文件覆盖。
- [ ] 模型服务 key 缺失时，启动诊断或日志足够清晰，但不阻塞服务启动。
- [ ] 后端测试覆盖不同工作目录下的配置加载和环境变量优先级。
- [ ] 现有后端测试通过。

## 阻塞项

无，可以直接开始。
