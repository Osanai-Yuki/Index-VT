# 项目分支进度与文件整理建议

核对日期：**2026-11-01（Asia/Singapore）**。本文是跨分支盘点快照；后续开发状态仍应在对应分支的进度、交接文档维护。

**随后执行：** 用户已要求归档历史文档和处理重复文件，实际结果见[执行记录](ARCHIVE-CLEANUP-2026-11-01.zh-CN.md)。下文的原路径和“候选/未删除”保留前一轮盘点语义，当前位置见[归档索引](archive/README.md)。

本次读取了分支提交、三个 worktree 的实际状态、源码入口和历史验收记录，并在线执行了 `git ls-remote --heads origin`。没有重新运行模型、应用测试或构建，也没有删除、移动、提交、推送文件。

下文路径前缀：

| 前缀 | 工作目录 / 分支 |
| --- | --- |
| M | `E:/Code_Projects/Go/Index-VT_GUI` / `main` |
| W | `E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0` / `codex/wenyi-p0-core` |
| D | `E:/Code_Projects/Go/Index-VT_GUI-wenyi-design` / `codex/wenyi-integration-design` |

## 1. 按分支看进度

| 分支 / HEAD | 已完成 | 当前未提交内容 | 下一步 |
| --- | --- | --- | --- |
| `main` / `51aaac8` | Windows 开发预览：文本翻译、三模型管理、术语/历史、字幕编辑、TXT/MD 长文档；10-25 Wenyi 调研和 10-28 公开截图/文案已进入主线 | 开始盘点时只有 `docs/HANDOFF.md` 的 10-30 配置接续行；本次另整理四份进度入口文档 | 保持预览版口径；准备接收 Wenyi 时先评审开发分支及其未提交改动 |
| `codex/wenyi-local-integration` / `ee412bc` | 原 Wenyi 调研、模型探针、公开截图和交接文档，提交均已包含在 `main` 中 | 没有绑定 worktree，因此无该分支独立工作目录可检查 | 可作为已完成分支收口；本地远端跟踪引用已过时，见下方说明 |
| `codex/wenyi-integration-design` / `6eb07c4` | 提交层面仍是 10-25 调研基线；工作目录保留方案修订 3 | `exa-results/wenyi-local-integration-2026-10-25.md` 一份修改，约 +602/-75 行 | 将仍有用的设计差异与 P1 合同核对并归档，再考虑收口；不能直接视为重复副本 |
| `codex/wenyi-p0-core` / `60bfe1b` | 已提交 P0 核心、P1 产品接线与验收资料、P2 长书质量门禁/报告/UI；EPUB 阶段 A spec/plan 已提交 | **12 个已跟踪文件修改、5 个未跟踪文件**；包含 EPUB 阶段 A 代码/测试及进度文档，不是只有 `config.yaml` | 完成 EPUB 阶段 A 的协议、报告、GUI 与真实验证；补发行包、干净 Windows、专业质量评审 |

分支提交关系由 `git rev-list --left-right --count main...<branch>` 核对：

| 对比 main | 仅 main 有的提交 | 仅该分支有的提交 | 含义 |
| --- | ---: | ---: | --- |
| `codex/wenyi-local-integration` | 1 | 0 | 已合入；main 多一笔同步记录 |
| `codex/wenyi-integration-design` | 3 | 0 | 已提交历史是 main 的祖先；未提交设计修订不在此计数内 |
| `codex/wenyi-p0-core` | 3 | 14 | 已分叉；main 独有 `e3d7b5f`、`ee412bc`、`51aaac8`，Wenyi 有 14 笔后续提交 |

**远端实测只返回 `refs/heads/main@51aaac8`，与本地 main 相同。** 本地还存在的 `origin/codex/wenyi-local-integration@ee412bc` 是缓存引用，远端已不返回该分支。设计分支、Wenyi 开发分支均未出现在此次远端列表；本次未 fetch/prune、未改变任何分支引用。

### main 的产品边界

- `app/`、`frontend/` 相对 `7fea3c2` 没有已提交源码变化；后续主线更新集中在说明、截图和研究材料。
- 字幕/长文档仍只有同一次应用会话内恢复；它们不是 Wenyi 持久书籍项目。
- 翻译质量 Harness 仍只有可行性与诊断输入，未实现独立评测流水线；不能用 Wenyi 两本书的结果替代。
- 当前 M 的 exe SHA-256 为 `fb2d5bf473dd8205f2fe1de36d84e4dc8dd5f9fb499e9ccfd99035a3865f3ba3`，与交接中公开截图基线一致；本次没有启动它。

### Wenyi 分支的阶段边界

| 阶段 | 实际状态 | 对应文件 / 历史证据 |
| --- | --- | --- |
| P0 Core | 已实现，含固定上游、local-only 补丁、精确模型/预算、只读 DTO、TXT/EPUB 跨进程恢复 | W `integrations/wenyi/`；`docs/research/wenyi-p0-verification-2026-10-28.md` |
| P1 产品接线 | **2026-10-31 最终独立验收报告结论为通过**；不是仍在等接 GUI | W `app/books.go`、`app/admission.go`、`app/internal/books/`、`app/internal/taskadmission/`、`frontend/src/pages/BookWorkspace.tsx`、`frontend/src/components/BooksSettings.tsx`；`docs/WENYI_P1_CONTRACTS.md`、`docs/WENYI_P1_ACCEPTANCE_MATRIX_2026-10-30.md`、`docs/research/wenyi-p1-final-acceptance-2026-10-31.md` |
| P2 质量增量 | 串段/汉字泄漏门禁、修复重试、术语提示、运行质量报告与书籍页质量面板已提交 | W `integrations/wenyi/src/indexvt_wenyi/{quality,translator,project,worker}.py`、Go RunRecord、`BookWorkspace.tsx`；`docs/research/wenyi-p2-quality-tuning-2026-10-31.md` |
| P2 EPUB 阶段 A | spec/plan 已提交，**工作区已开始实现，但未提交、未完成验收** | W `docs/superpowers/specs/2026-11-01-wenyi-epub-inline-fidelity-phase-a-design.md`、`docs/superpowers/plans/2026-11-01-wenyi-epub-inline-fidelity-phase-a.md`；未提交清单见 §2 |
| P2/P3 余项 | 复杂/嵌套 EPUB 完整保真、独立 Python 发行包、干净 Windows、专业盲评、人工编辑/迁移和分析审校仍待后续工作 | 不能据 P1 或质量增量通过，宣称整个 P2 已完成 |

P1 报告记录 Python 67 + Ruff、Go 17 包、pages 28/28、workflows 20/20、上游 1521 passed / 10 skipped，以及真实 Q4 强杀续跑 14/14。P2 报告记录 Python 88 + Ruff、新生成 held-out 66/66、原书 104/104，最终严格错误为 0，术语分别 25/25、96/96；仍有 35/23 条非阻断提示。**这些是归档结果，不是本次重跑，也不能覆盖现在未提交的 EPUB 改动。** 生成式 held-out 不等于专业独立测试集。

W 当前 exe 的 SHA-256 仍为 P1 的 `7f183794361aa87766d53312ca2720c318d9ef9146587ba738a9d60f0d5e8eac`。P2 质量面板/Go/React 改动后未重建，不能据这份二进制宣称 P2 已打包。历史曾有五包隔离 race 记录，不能扩大为完整 race 通过；最新验收未跑 race。上游历史顺序断言后来未复现，仍属持续观察。

## 2. 未提交工作必须保留

| 位置 | 文件 |
| --- | --- |
| M 原有内容 | `docs/HANDOFF.md` 中 C：Codex 子代理模型设置一行；本次保留 |
| D 设计修订 | `exa-results/wenyi-local-integration-2026-10-25.md`；工作文件 blob `5d9203d…` 与 W 已提交方案 `3913818…` 不同，不能认定完全重复 |
| W 已修改的四份入口 | `AGENTS.md`、`docs/HANDOFF.md`、`docs/README.md`、`docs/WENYI_PROGRESS.md` |
| W 已修改的八份实现/版本文件 | `integrations/wenyi/patches/local-only.patch`、`integrations/wenyi/pyproject.toml`、`integrations/wenyi/upstream.lock.json`、`integrations/wenyi/src/indexvt_wenyi/{__init__,client,configuration,epub_rendering,project}.py` |
| W 三份新测试 | `integrations/wenyi/tests/test_epub_inline_upstream.py`、`test_epub_inline_project.py`、`test_epub_inline_alignment.py` |
| W 其余未跟踪文件 | `docs/WENYI_COLLABORATION_HANDOFF_2026-11-01.md`、`config.yaml`；后者为本机上游示例配置，现有交接要求保留且不提交 |

W 工作文件已经把 adapter 写为 `0.2.0`、patched Core 写为 `1.2.7+indexvt.p0.2`，并添加 inline metadata、对齐配置/调用等代码；这只证明实现已开始，不证明安装环境已升级或阶段 A 已通过。当前进度文档仍有“只有 spec/plan”“仅 config.yaml 未跟踪”，应以实际 Git 状态为准。

## 3. 建议先整理的文档

优先做入口、状态和引用整理。带日期的原始结论保留历史语义；暂不移动被脚本引用的目录。

| 优先级 / 处理 | 文档 | 对应文件与原因 |
| --- | --- | --- |
| 高：校正主线入口（本次已做） | M `AGENTS.md`、`docs/HANDOFF.md`、`docs/README.md` | 明确 main 仅有研究、W 分支已有 P1/P2；保留原始交接快照，链接到本报告，避免继续按“P1 未开始”估工 |
| 高：统一 Wenyi 当前状态（留在 W 处理） | W `docs/WENYI_PROGRESS.md`、`docs/HANDOFF.md`、`docs/README.md`、`AGENTS.md`、`docs/WENYI_COLLABORATION_HANDOFF_2026-11-01.md` | 当前摘要与底部多次追记、旧 HEAD、未提交状态互相冲突；把最上方状态表改为最新事实，历史章节保留日期；不能再写阶段 A 尚无代码 |
| 高：退出活动入口、标作历史 | W `docs/WENYI_P1_MODEL_HANDOFF.md`、`docs/WENYI_P1_DEVELOPMENT_PLAN.md`、`docs/WENYI_COLLABORATION_HANDOFF_2026-10-30.md` | 前两份还把“用户暂停 / P1 未收口”作为最新提示；改为指向最新进度，P1 历史实施指令不再供直接执行。`WENYI_P1_CONTRACTS.md` 仍是实现合同，继续保留为有效入口 |
| 中：归入历史状态区 | M/W `docs/项目状态报告-2026-10-08.md`、`docs/已知限制清单-2026-10-09.md` | 旧 master、旧 HEAD、M4/M5 未提交清单已过时；与 `docs/review-2026-10-17/剩余问题修复记录.md` 配套保留，索引只标“历史”，不据旧缺陷重复排期 |
| 中：作为历史执行记录保留 | M/W `docs/CLEANUP-2026-10-18.md` | “两份 exe”“构建目录已删除”是当时快照；M 现只有 `Index-VT.exe`，`frontend/dist/` 和 `app/frontenddist/` 已再生。当前候选用新盘点说明，不把旧记录当删除指令 |
| 中：合并设计导航、保留原件 | M/W `docs/01-设计方案文档.md`、`02-执行细节说明.md`、`04-交付与验收方案.md`，以及 `docs/superpowers/specs/`、`plans/` 中 10-04 至 10-07 的文件 | 已冻结设计及实施决策有用，主要问题是入口重复。先在索引归为“历史设计”；`docs/03-GUI设计图/DESIGN.md` 的视觉规范仍有用途，不一并废弃。旧专题文件逐项见下方清单 |
| 中：保留评估材料、标清未测 | M/W `docs/prompt-presets-evaluation.md`、`docs/research/translation-quality-harness-feasibility-2026-10-18.md` | 配套 `translation-quality-pilot-cases.json`、`translation-quality-research-raw-2026-10-18.json`；W 的两本书质量回归没有替代通用 Harness，暂不删语料/原始研究，也不标成已实现评测 |
| 中：研究文档统一导航 | M/W/D `exa-results/wenyi-local-integration-2026-10-25.md` | 同一路径存在不同修订。先对比 D 未提交版本与 W 合同，保留修订来源；若以后迁入 `docs/research/`，同步修正文档索引、交接、相对链接。`scripts/wenyi-model-probe.py` 与 `docs/research/wenyi-model-probe-2026-10-25.json` 一起保留 |

建议从活动导航转入“历史规格/计划”的十个文件（本次未移动）：

| 目录 | 文件 |
| --- | --- |
| `docs/superpowers/specs/` | `2026-10-04-gui-redesign-and-defect-fixes-design.md`；`2026-10-06-ui-polish-ctx-fonts-design.md`；`2026-10-06-m5-longdoc-feasibility.md`；`2026-10-07-dubbing-mode-ui-design.md`；`2026-10-07-m4-subtitle-editing-design.md` |
| `docs/superpowers/plans/` | `2026-10-04-sujian-track-a-backend-hardening.md`；`2026-10-04-sujian-track-b-frontend-foundation.md`；`2026-10-05-sujian-track-b-handover.md`；`2026-10-06-ui-polish-ctx-fonts.md`；`2026-10-07-m3-verification-round.md` |

W 新增的两份 **2026-11-01 EPUB 阶段 A spec/plan 正在使用，不属于上述历史归档候选**。

## 4. 文档配套证据：整理引用，不批量删除

| 文档 / 记录 | 配套文件 | 建议 |
| --- | --- | --- |
| M/W `docs/review-2026-10-17/` 四份评审/修复记录 | 同目录 JSON、PNG、`inspect-ui.mjs`、`materials/` 夹具和生成器；M 共 38 文件、约 1.47 MiB | 保留。`frontend/scripts/verify-lifecycle.mjs`、`verify-workflows.mjs`、`verify-native.ps1` 仍引用/写入这里；如归档，先把新结果写入路径参数化并同步引用 |
| W P0/P1 阶段报告 | `docs/research/wenyi-p0-verification-2026-10-28.md`；`wenyi-p1-verification-2026-10-28.md`、`wenyi-p1-acceptance-2026-10-28.md`、`wenyi-p1-fixes-2026-10-28.md`、`wenyi-p1-native-2026-10-28.md`、`wenyi-p1-matrix-2026-10-29.md`、`wenyi-p1-paused-2026-10-29.md` 及对应 `*-index-*.json`、附件目录 | 活动导航以最终验收/当前进度为主，其余归入阶段证据；失败、修复、暂停和最终验收串成证据链，不因后续通过而删除失败报告 |
| W P1 调试/矩阵附件 | `docs/research/wenyi-p1-wip-2026-10-29/`（49 文件，约 0.17 MiB）；`wenyi-p1-matrix-2026-10-29/`（57 文件，约 0.26 MiB，含 `previous-live-documents/`） | 名称虽含 wip，仍有复现脚本、race 尝试/故障诊断和旧入口快照；先补索引说明，若以后重命名，改齐报告和哈希索引路径 |
| W P2 质量调优报告 | `docs/research/wenyi-p2-quality-real-20261031/`（12 文件，约 0.25 MiB），含源文、术语、对照、`quality_verify.py`、v1/v2/v3 失败 JSON 和最终 JSON | 全部保留。旧失败结果解释了修复路径，不是重复垃圾 |
| W P1 最终验收报告指出的误标日志 | 本地 `evidence/prod-smoke/indexvt-20261030-full.log` 被报告为 gui-verify 日志副本；正确证据在 `.tmp-wenyi-p1-final-20261028T180809Z/native-session-fixed/prod-stdout.log`、`native-gui/logs/` 和项目/run JSON | 按报告更正链接和副本标签，保留更正说明；本次没有重新逐字节核对这组历史日志，不据报告批量删本地证据 |

`剩余问题修复记录.md` 中“17 项 workflows 未执行”是 10-17 的历史轮次；之后归档为 20/20。维护索引中的最新说明即可，不能改写旧轮次为当时已通过。`verify:all` 仍不包含 `verify:workflows`。

## 5. 可进一步评估的文件清理

| 候选 | 本次实际核对 | 建议及限制 |
| --- | --- | --- |
| M `.tmp-readme-capture/current-preview/subtitles.png`、`translation-light.png` | 两张 SHA-256 分别与 `docs/assets/screenshots/` 公开图相同，合计约 0.26 MiB | 可列为重复图片删除候选；同目录 `capture.json` 与公开 metadata **不同**，应先保留或对比归档 |
| M `.tmp-readme-capture/2026-10-19T13-24-58-522Z/`、`2026-10-19T13-34-11-055Z/`、`2026-10-19T13-40-53-012Z/`、`2026-10-19T13-43-18-294Z/` | 四套旧原生截图试验目录；整个 `.tmp-readme-capture/` 248 文件，逻辑体积 8,232,282,715 B（约 7.67 GiB） | 先归档 `native-dialog.ps1`、字幕/`sample.json`、失败图和必要日志，确认四个 `models/data/indexvt.db` 没有独有内容后，才处理旧试验目录；不要整目录直接清空 |
| 同上目录里的模型/运行库链接 | `fsutil hardlink list` 已确认四份 Translate GGUF 和 `cublasLt64_13.dll` 均与主运行目录共享硬链接 | **7.67 GiB 不是可释放空间估计。** 删除这些试验链接时只减少链接，主运行资产仍占空间；禁止为“去重”改写共享内容。本次未计算独占磁盘块 |
| M/W `app/frontend/wailsjs/` | 六个已跟踪生成文件；M 约 0.05 MiB。`app/wails.json` 的前端为 `../frontend`，当前 UI 使用 `frontend/wailsjs/` | 是源码树清理候选。先验证 Wails 重新生成位置和完整构建，再移除多余副本；W 新书籍绑定必须以有效生成目录为准 |
| M `frontend/dist/`、`app/frontenddist/` | 各 9 文件、约 2.14 MiB，均已重新生成 | 可再生但收益小，暂不优先；后者是 Go embed 输入。删除后须从根目录执行 `node scripts/build.mjs` 才能正常编译主包 |
| 已完成的本地 `.tmp-*` 运行目录 | 多份报告仍引用项目状态、日志、模型链接、截图或独有工具；本次没有逐个确认所有临时目录 | 以后按一次运行归档其唯一证据再清理；W `.tmp-wenyi-p0/` 约 660 MiB，包含正在使用的 venv/上游补丁环境，不在当前删除候选中 |

优先清理的是文档入口、过期状态和已确认重复的小文件；临时目录的名字和逻辑体积不足以支持删除判断。

## 6. 明确保留与建议执行顺序

保留主运行目录的 `models/`（包括 `models/data/indexvt.db`）、`thirdparty/`，各 worktree 未提交源码/测试/设计，`.archcore/`、`.superpowers/`、`.atl/`、`.mimosa/`、`.font-work/` 的用户资料，以及全部尚被引用的验收证据。当前 exe、依赖锁、字体/模型/运行时许可、`frontend/wailsjs/`、`app/build/windows/`、回归夹具和脚本也继续保留。

建议后续按以下次序执行：

1. 先在 W 统一当前进度表，登记 EPUB 阶段 A 的实际未提交范围，去掉活动入口的旧暂停/未接线结论。
2. 将旧 P1 指令、状态、规格在文档索引中标为历史；保留原路径，完成后再决定是否物理归档。
3. 对照 D 修订与 W 合同，保存设计差异；已合入的 `codex/wenyi-local-integration` 可收口，过期 `origin/*` 引用可另行 prune。本次不删除分支或 worktree。
4. 处理确认重复的截图副本；逐个归档旧截图试验的唯一材料，复核数据库和硬链接后再选定清理路径。
5. EPUB 阶段 A 完成后，按必要门禁验证并通过 `node scripts/build.mjs` 重建，记录新 exe/worker 身份；主线同步和发布另按任务执行。

本次实际改动仅为 M 的 `AGENTS.md`、`docs/HANDOFF.md`、`docs/README.md` 和本文。其他 worktree 只读，既有未提交内容保留；没有执行上述删除、移动或分支收口操作。

文档验证：`git diff --check` 退出码 0；四份文档的 44 个本地链接均存在；新报告无行尾空白。未重跑应用行为测试。
