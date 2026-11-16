# 下一步交接与恢复指南

核对日期：2026-11-09（Asia/Singapore）。本文件面向后续接手者；开始前重新检查 Git 和文件，不能将本快照当成实时状态。

**后续更新：** 阶段 A 已报告一轮复验，并修复了 Go/worker 的内容适配版本不匹配。最新执行指示和更新后的恢复快照见[版本修复后的下一步指示](NEXT-INSTRUCTIONS-2026-11-09.zh-CN.md)；本文中的“bootstrap 后还需复验”与旧快照位置保留为编写时的历史状态。

## 1. 当前断点与提交状态

| 工作位置 / 分支 | 已提交基线 | 仍在工作区 |
| --- | --- | --- |
| `E:/Code_Projects/Go/Index-VT_GUI` / `main` | `51aaac8`；本轮在线查询 GitHub 只返回同一 `main` | 历史文档归档、导航/交接、六个旧生成绑定的删除及新归档文件尚未提交；本指南也未提交 |
| `E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0` / `codex/wenyi-p0-core` | `60bfe1b`；包含 P0/P1 产品接线、P2 长书质量增量和 EPUB 阶段 A 计划。相对 main：Wenyi 独有 14 个提交，main 独有 3 个 | 阶段 A 的适配器、锁文件、本地补丁和三份新测试未提交；另有 Wenyi 文档归档及六个旧生成绑定的删除 |
| `E:/Code_Projects/Go/Index-VT_GUI-wenyi-design` / `codex/wenyi-integration-design` | `6eb07c4` | `exa-results/wenyi-local-integration-2026-10-25.md` 的设计修订未提交 |
| Wenyi `.tmp-wenyi-p0/upstream` | 上游 `4c27cb8cbf0f0427bbe888c687870dd634935643`，shallow、detached | `segments.py`、`html_inline.py` 和三个 pipeline 文件有未提交修改；此检出被主仓库忽略 |

三处项目 worktree 均无暂存内容；`git stash list` 为空。main 和 Wenyi 的历史文档已实际移到各自 `docs/archive/`，在提交前它们是未跟踪文件；旧路径显示 `D` 并不表示归档正文丢失。Wenyi 旧 P1 指令入口保留短跳转；历史验收资料仍在原路径。

P1 的“通过”是 2026-10-31 独立验收的历史结论；P2 长书质量增量有历史真实模型记录，不代表 EPUB 阶段 A 已通过。原字幕和长文档仍只在同一应用会话内恢复。Wenyi 现有生产 exe 是 P1 的旧产物，不能代表尚未重建的 P2 质量面板或 EPUB 改动。

## 2. 恢复快照与边界

本地快照目录：`E:/Code_Projects/Go/Index-VT_GUI/.tmp-recovery-snapshot-20261109/`，被 Git 忽略。目录中：

| 文件 | 内容 |
| --- | --- |
| `project-branches.bundle` | 项目四条本地分支的提交历史，含尚未推送的 `codex/wenyi-p0-core` 提交 |
| `wenyi-upstream.bundle` | 固定的 Wenyi 上游提交 |
| `working-state.zip` | 三处 worktree 和上游检出的未提交/未跟踪文件原始字节、删除状态、基准 commit、SHA-256 清单；另存截图 metadata、归档清理的计划与构建日志 |
| `create_snapshot.py`、`restore_snapshot.py` | 创建与在新目录演练恢复的脚本；压缩包内 `manifest.json` 是逐项清单 |

快照**没有提交或推送**，也没有复制到另一磁盘。它与工作区位于同一磁盘，不能抵御该磁盘损坏；如需独立备份，应由用户将整个快照目录复制到受控的独立存储。快照含本机 `config.yaml` 和工作文档，应按其内容的私密程度保管。

快照不包含 `models/`、`models/data/indexvt.db`、`thirdparty/`、现有 exe、`node_modules/`、Python venv、tiktoken 缓存，以及其他 `.tmp-wenyi-p1*` / `.tmp-wenyi-p2*` 历史现场。上游只额外保存当前五个已修改的源码文件；这不是用户资产或整个开发环境的完整备份。`.archcore/`、`.superpowers/`、`.mimosa/` 等被忽略资料也不在恢复包内。

在已有工作区或其他用户文件旁**不要直接覆盖恢复**。先选一个父目录已存在、目标本身不存在的新路径，执行：

```powershell
python E:/Code_Projects/Go/Index-VT_GUI/.tmp-recovery-snapshot-20261109/restore_snapshot.py E:/Code_Projects/Go/Index-VT_GUI/.tmp-restored-check
```

脚本在新目标下创建 `main/`、`design/`、`wenyi/` 和单独的 `upstream/`，从 bundle 还原基线后按清单恢复未提交文件及删除状态，并校验 SHA-256。它不会补齐上述排除项；`upstream/` 为独立检出，不会自动放进恢复出的 Wenyi `.tmp-wenyi-p0/`。先核对和比较，再决定如何迁移至实际开发目录；不允许对现有 worktree 盲目覆盖。

## 3. 开工前第一组检查

仅当用户要求继续 EPUB 实现时进入开发。11-01 的阶段 A 记录包含用户暂停的现场；本轮用户只要求核对和交接，没有执行开发或替用户解除当时的暂停。

```powershell
Set-Location E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0
git status --short --branch
git log -5 --oneline
git worktree list
git -C .tmp-wenyi-p0/upstream status --short --branch
Get-Content AGENTS.md
Get-Content docs/HANDOFF.md -Tail 100
Get-Content docs/WENYI_PROGRESS.md -Tail 75
Get-Content docs/WENYI_COLLABORATION_HANDOFF_2026-11-01.md
```

再读 [阶段 A 规格](../../Index-VT_GUI-wenyi-p0/docs/superpowers/specs/2026-11-01-wenyi-epub-inline-fidelity-phase-a-design.md) 和 [实现计划](../../Index-VT_GUI-wenyi-p0/docs/superpowers/plans/2026-11-01-wenyi-epub-inline-fidelity-phase-a.md)。阶段 A 的现场差异与三组局部测试记录在协作交接 §7；该文 §8 的“仅 config.yaml 未跟踪、从零开始”是旧快照，以实际 Git 状态及 §7 为准。任务认领时登记 agent、目录、分支和文件范围。

## 4. EPUB 阶段 A 的下一步

1. **保住已有实现。** 现场记录 Task 1–3 已写代码并完成局部测试，但尚未提交；先检查实际 diff 和三份未跟踪测试，不重做或覆盖。阶段 A 的补丁与上游五处修改是同一套未提交工作。
2. **核对环境和补丁身份。** 本轮只读核对得到 `local-only.patch`、上游 `git diff --binary` 和 `upstream.lock.json` 的 SHA-256 都是 `c57068cb09ba7cc01b7f376f9e0c5c1fa05b4dbe21140e1d40d23f7cdb61c4f9`；现有 venv 的 adapter 为 `0.2.0`、Core/CLI 为 `1.2.7+indexvt.p0.2`。改动或重建前重新核对。`bootstrap.py` 会检查已有 diff、安装依赖和修改 venv；先保护现场，不要先删上游检出或 venv。
3. **复验当前断点。** 现场记录局部测试分别为 4、5、26 passed；上游全量 `1521 passed / 10 skipped` 发生在 bootstrap 前。bootstrap 后还需干净前台重跑上游全量；后台并发失败不能计为通过。本轮未复跑这些测试。
4. **完成 Task 4–8。** 按计划完成 `inline_fidelity` 报告与 worker 字段、Go `ExportRecord`/`ExportedValue`、前端导出提示、离线结构矩阵和真实 Q4 EPUB 验证。按实际变化补适配器/Ruff、Go、前端及单独 `verify:workflows`，记录命令、退出码和新结果路径。测试使用隔离数据根；不要覆盖历史结果或抢占用户模型进程。
5. **审阅并分任务保存。** 在确认实际测试与差异后，将 EPUB 实现、历史文档归档及设计修订分开审阅、按任务选择文件记录；不要将三个 worktree 的未提交文件混为一个提交。同步 main、推送或发布均须依据届时明确任务范围执行。

本阶段只覆盖单层 `strong/em/b/i/u/s/code/span` 和普通内部/外部链接、脚注。嵌套格式、图片内链、`sub/sup`、目标 ruby 属阶段 B。对齐过程不能改写目标文字；每单元按规格有限重试后回退并报告，format fallback 不能追加 `↩`。真实 Q4 的对齐失败不能改算成功，也不能降低 `fallback=0` 验收断言。

实现现场与计划不完全相同：外链测试按所有 segment 汇总，合成 annotation 需要 `marker_text=""`；legacy metadata 改动后须重算 `translation_revision`；对齐 Fake 须继承 `LLMClient`；`annotation_alignment` 仅在存在 `annotation.align` 路由时放行。本机仓库路径下 `tempfile.mkdtemp` 曾卡住，真实验证采用固定新目录或系统临时目录。

## 5. 验证命令参考

在 Wenyi worktree，确认无其他测试/模型占用后按修改范围执行；以下为待执行命令，**不是本轮结果**：

```powershell
$wenyiPython = '.tmp-wenyi-p0/venv/Scripts/python.exe'
$env:TIKTOKEN_CACHE_DIR = Join-Path (Get-Location) '.tmp-wenyi-p0/tiktoken'
& $wenyiPython -X utf8 -m pytest -q integrations/wenyi/tests
& $wenyiPython -m ruff check integrations/wenyi/src integrations/wenyi/tools integrations/wenyi/tests
& $wenyiPython -X utf8 -m pytest -q .tmp-wenyi-p0/upstream/packages/core/tests
Push-Location app
go test ./... -count=1
Pop-Location
npm --prefix frontend run verify:all
npm --prefix frontend run verify:pages
npm --prefix frontend run verify:books
npm --prefix frontend run verify:workflows
node scripts/build.mjs
```

`verify:all` 不包含 `verify:workflows`。`node scripts/build.mjs` 会更新本 worktree 的构建产物；先保存需保留的 exe 身份并按根目录执行。本机默认 `CGO_ENABLED=0`；历史五包 race 结果不等于全项目 race 通过。Wenyi 的未提交 `local-only.patch` 有五处 `git diff --check` 行尾空白；不要为了消除提示擅自改变补丁字节和 lock 哈希。

## 6. 后续事项与保留资产

阶段 B、独立 Python/worker 发行包、干净 Windows、真实输入法/原生对话框、完整 race 和专业人工盲评均未完成。上游历史顺序断言后续未复现，但没有证明根因已关闭。主工作区的三个模型、SQLite 数据库和 `thirdparty/` 是运行/用户资产；不要当缓存清空。四个旧截图试验目录 11-09 核对时已不存在，用户之前要求自己处理；不要自动清理截图父目录。Wenyi `.tmp-wenyi-p0/` 及历史 `.tmp-wenyi-p1*` 包含运行环境、硬链接和独有验收证据，清理前必须逐项核对。
