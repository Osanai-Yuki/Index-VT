# Wenyi EPUB 阶段 A：下一步执行指示

日期：2026-11-09（Asia/Singapore）。这是针对已报告的阶段 A 复验和版本修复所整理的后续指示。开始前以当前 Git 状态、文件和用户指示为准。

**后续进展：** 阶段 A 实现、兼容回归和构建已有五笔本地提交，Wenyi HEAD 为 `46cff6f`；真实 Q4 仍未通过。下一轮执行以 [Task 8 对齐修复任务](TASK-EPUB-A8-ALIGNMENT-2026-11-09.zh-CN.md)为准，下文的未提交断点保留原快照语义。

## 决策：保留运行时版本 0.2.0

认可 `app/internal/books/protocol.go` 中 `ContentAdapterVersion = "0.2.0"` 的未提交修复。阶段 A 规格要求 `ADAPTER_VERSION` 升至 `0.2.0`，Python worker 的 `hello.contentAdapterVersion` 返回该常量，Go supervisor 对握手版本做精确匹配。保持两端一致，当前不将 hello 改报 `0.1.1`，也不放宽不匹配时的拒绝。

**区分两种身份：** hello 表示当前 worker 的运行时适配版本；书籍项目返回的 `contentAdapterVersion` 来自项目自身冻结的 metadata。项目 `Project.verify` 对历史 `0.1.1` 有兼容分支。规格要求老项目继续打开/导出、原有 metadata 不自动迁移、保真结果为 `not_applicable`；该要求需要通过 Go/worker 实际链路验证，不能仅凭握手成功或 Python metadata 单测认定完成。

已有 P1 exe 的 Go 侧期望 `0.1.1`；如果它使用已升级至 `0.2.0` 的 worker，将在握手时因身份不匹配而拒绝。保留旧 exe 不等于保留完整旧运行环境，评估回退时还需记录对应的 worker/Core 环境。

## 接手时先保护现场

1. 工作目录 `E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0`，保持分支 `codex/wenyi-p0-core`。先运行 `git status --short --branch`、`git log -5 --oneline`、`git worktree list`，再查看 `git -C .tmp-wenyi-p0/upstream status --short --branch` 和当前未提交差异；按仓库交接表登记任务及范围。
2. 阅读本文件、[原恢复指南](NEXT-HANDOFF-2026-11-09.zh-CN.md)、Wenyi 工作区 `AGENTS.md`、`docs/HANDOFF.md`、`docs/WENYI_PROGRESS.md`、`docs/WENYI_COLLABORATION_HANDOFF_2026-11-01.md` §7，以及阶段 A [规格](../../Index-VT_GUI-wenyi-p0/docs/superpowers/specs/2026-11-01-wenyi-epub-inline-fidelity-phase-a-design.md)和[计划](../../Index-VT_GUI-wenyi-p0/docs/superpowers/plans/2026-11-01-wenyi-epub-inline-fidelity-phase-a.md)。原恢复指南中 bootstrap 后尚未复验是当时快照，后续复验结果以本文件和原执行记录为准。
3. 不回退 `protocol.go`、已有阶段 A Python 代码、上游五个未提交文件或三个未跟踪测试；保留两份 Ruff 导入排序修复和 `config.yaml`。当前改动及历史文档归档均未提交，不能混同为任务全新开始。
4. 本机更新快照位于 `E:/Code_Projects/Go/Index-VT_GUI/.tmp-recovery-snapshot-20261109-v2/`；前一份 `.tmp-recovery-snapshot-20261109/` 早于本次 Go 版本修复、测试文件调整和本轮证据变化。两份都在同一磁盘，均不含模型、数据库、运行依赖、venv 和大部分临时验收现场；不得直接把旧快照覆盖到现有工作区。
5. 最近复验后，Wenyi 工作区中的 `docs/review-2026-10-17/idle-warning-dark.png`、`idle-warning-light.png` 和 `workflow-results.json` 原始字节与之前保存的历史哈希不同。先核对其来源及是否还有其他用户修改，将新输出和验证的命令/日期/基准/退出码另存到新证据目录，再使用已验证的原件恢复历史证据，逐项核对原始 SHA-256；证据无法确认时保留现状并报告。两个 PNG 的历史哈希分别为 `88aecd8fbfe250180ceaab9fea6c2c18d21823588843c304fb1af35081b53014`、`13bfe9303c9774bf8321b81c56d275937519f5ba1e07f66a841dc1c128351f1d`。workflow 历史文件哈希为 `2418083afe734882e95818c597cb2e503e0069d4e078ae3407b7876e907f19f2`；当前 LF 字节与该分支 Git blob 相同，但历史记录使用 CRLF，恢复时必须验证原始字节哈希，不能只看 Git 内容是否相同。light 哈希此前在本文件被误截短，现已按真实文件与历史记录更正为完整 64 位；后续检查也确认三份历史原件已恢复。

## 先补版本与旧项目兼容回归

- 用真实 worker 验证 Go `0.2.0` 与 worker `0.2.0` 的 view/execute 模式握手成功；构造 worker/adapter 版本不匹配的反例，仍明确返回 `runtime_incompatible`。为 Go 常量与 worker hello 的同步增加有意义的契约回归，避免以后再次出现两端漂移。
- 在隔离目录使用真实的 P1 `0.1.1` 项目副本，验证 0.2.0 运行时能打开和导出，源文件、已完成译文、项目身份及 `translation_revision` 不被静默改写；完成报告链路后核对 `not_applicable`。如果真实旧项目夹具不可用，应报告缺口，不能只把 0.2.0 新项目的 metadata 改成 `0.1.1` 后就宣称完整旧项目兼容。
- 验证新建 EPUB 项目写入 `0.2.0` 和 `inline_fidelity: 1`；老项目不被自动迁移或触发新增对齐流程。

## 然后完成阶段 A Task 4–8

按现有规格和计划继续完成 `inline_fidelity` 报告及 worker 字段、Go `ExportRecord`/`ExportedValue`、前端导出提示、离线结构矩阵及真实 Q4 EPUB 闭环。每个任务依据实际代码先补必要的行为测试，再实现并验证。阶段 A 仅覆盖单层格式、普通链接和脚注；嵌套、图片内链、`sub/sup`、目标 ruby 留给阶段 B。

对齐不得改写目标文字；每单元有限重试后按规格 fallback 并报告，format fallback 不能追加 `↩`。真实 Q4 对齐失败须如实报告，不将 fallback 冒充成功，也不降低 `fallback=0` 验收断言。保留既有历史证据，使用隔离数据根、新结果路径，避免占用用户正在使用的模型进程。

涉及生产构建时，先计算并记录现有 exe 的 SHA-256、大小及 worker/Core 版本，将需保留的 exe 复制到新的不覆盖路径；确认构建依赖和生成物保护后，从该 worktree 根目录执行 `node scripts/build.mjs`，记录新产物哈希和嵌入的前端身份。旧 exe 依赖外部 worker，单独复制 exe 不能保证完整回退。

## 验证、记录与交付

按实际变更执行适配器 pytest/Ruff、Go、前端相关门禁及必要的真实 Q4 测试。`verify:all` 不包含 `verify:workflows`；两者需要分别记录。本机默认 `CGO_ENABLED=0`，不能把普通 Go 测试写成 race 通过。`local-only.patch` 的既有差异包含补丁上下文空白；不要为了通过空白检查擅自改补丁字节或 lock。

用户转述的最新复验结果为：上游 `1521 passed / 10 skipped`、适配器 `98 passed`、Ruff 通过、Go 全包通过、`verify:all/pages/books` 通过、`verify:workflows` 20/20；这些是转述的上一轮结果，本次指示整理未重新执行。后续记录应标明实际命令、时间、基准、退出码、结果文件和测试范围，不伪造不存在的日志。

完成后更新 Wenyi 的任务表、`docs/HANDOFF.md`、`docs/WENYI_PROGRESS.md` 和适用的规格/计划，记下版本修复、原计划漏项、旧项目兼容证据、真实 Q4 结果、构建身份与未解决问题。按任务审阅并选择文件，避免将 main 文档归档、设计 worktree 修订和 Wenyi 功能实现混为一组；保持分支，不推送、不合并。
