# Agent 接续入口

开始工作前先读 [docs/HANDOFF.md](docs/HANDOFF.md)，其中记录当前进度、未提交改动、断点、验证边界和建议分工。最后核对日期：2026-11-01（Asia/Singapore）；按分支盘点见 [项目分支进度与文件整理建议](docs/PROJECT-STATUS-2026-11-01.zh-CN.md)。

- 先核对 `git status --short --branch`、`git log -3 --oneline` 和 `git worktree list`；交接是快照，以当前文件及 Git 状态为准。
- 认领任务时在交接表登记 agent、工作目录、分支和修改范围；结束时补充最后完成步骤、下一条操作、验证与未解决问题。表中的建议分工不代表已经派发。
- README、开发/发布说明、截图与截图脚本九个文件已由 `e3d7b5f` 收录，内容继续保留；交接文档 §3 的“未提交”是历史快照。提交时按任务选文件。
- 文译（Wenyi）须按分支判断：`main` 仍仅包含研究与说明；独立 worktree 的 `codex/wenyi-p0-core` 已提交 P0/P1 产品接线及 P2 质量增量，P1 最终验收报告结论为通过；EPUB 阶段 A 另有未提交实现，尚未验收。最新分支快照见交接文档 §11，不再按 §8 的旧状态重复接线。
- 字幕和长文档只支持同一次应用会话内恢复；跨应用重启持久断点尚未实现。不要将模型下载的 `.part` 续传混同为工作台恢复。
- 生产构建从根目录运行 `node scripts/build.mjs`，确保前端同步到 `app/frontenddist/` 后嵌入 exe。
- 历史报告、归档 JSON、本轮实际执行分开记录；`verify:all` 不包含 `verify:workflows`。本机 `CGO_ENABLED=0`，不能声称 race detector 已通过。
- `models/` 包含数据库，`thirdparty/` 是运行依赖；`.archcore/`、`.superpowers/` 等含被忽略的本地资料。保留用户资产和历史验收证据。
- 2026-11-01 已按用户要求归档历史文档、移除旧桥接生成文件及两张重复临时图；执行记录见 [归档与重复文件处理](docs/ARCHIVE-CLEANUP-2026-11-01.zh-CN.md)。四个旧截图试验目录留给用户亲自处理，不在后续自动清理范围。
