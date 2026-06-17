# 确认管理员对话列表行为

Labels: `ready-for-human`

## Parent

`docs/specs/2026-06-16-backend-governance-review.md`

## What to build

确认管理员调用项目对话列表时是否应返回项目内全部对话，还是保持当前只返回管理员自己创建的对话。Phase 2 报告发现当前 store 接口只能表达运营人员视角，而 PRD / 用户指南描述了管理员可查看项目内全部对话。

该项可能改变 API 返回数据范围，超出当前 Phase 3 “不改变 API 行为”的硬性边界，因此先作为人工确认 issue，不直接进入代码治理。

## Acceptance criteria

- [ ] 明确管理员访问项目对话列表的目标行为。
- [ ] 如果确认需要改变行为，先更新 `docs/prd.md` 和必要的用户指南说明。
- [ ] 如果确认保持现状，更新 PRD / 用户指南或新增 ADR 记录原因，避免后续审查重复提出。
- [ ] 只有在行为边界确认后，才拆出可执行实现 issue。

## Blocked by

Requires human decision before implementation.
