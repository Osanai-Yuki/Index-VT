# 项目进度与 Agent 交接

最近接续核对 **2026-11-19（Asia/Singapore）**。当前开发分支为 `main`，两个 Wenyi 分支已结束并留有本地归档。真实 Q4 的 Task 8 验收仍未通过，见 §20–21。§24 记录分支归档和本轮 `main` 的同步范围。早期章节保留各自的历史快照。

**2026-10-28 GitHub 更新归档见 §9。** §3 的公开截图与文案已形成独立提交；本文件早期章节中的“未提交”保留原快照语义。

**早期 main 同步见 §10。** §8–9 保留各自执行时的分支与推送范围。

**2026-10-28 主线快照：已有 Windows 翻译应用处于开发预览阶段；Wenyi P0 核心已在隔离分支实现并完成小样本链路验证，当时产品 GUI / Go 接线仍待 P1。** 当时上游全量回归有一项并发顺序断言未通过，边界见 §8。公开截图与说明已形成独立提交，main 同步见 §10；后续分支变化见 §11。

## 1. Git 与协作位置

| 项 | 本次观察 |
| --- | --- |
| 当前目录 | `E:\Code_Projects\Go\Index-VT_GUI` |
| 当前分支 | `codex/wenyi-local-integration` |
| HEAD | `6eb07c41e6143d58c7fefdfeb7cc0ad0dc5678cb`，2026-10-25 13:55 +08:00 |
| 最新提交 | `docs: plan Wenyi local-model integration and record benchmarks`，只新增方案、探针和原始结果三份文件 |
| 应用基线 | `7fea3c2`，2026-10-18，`Prepare project for public preview release`；当前 `main` 与本地 `origin/main` 均指向此处，未联网核对远端 |
| 源码差异 | HEAD 相对 `7fea3c2` 没有 `app/`、`frontend/` 源码变化；本轮开始时这两处也没有工作区改动 |
| 暂存与 stash | 本轮开始时没有暂存改动，`git stash list` 为空 |
| 另一 worktree | `E:\Code_Projects\Go\Index-VT_GUI-wenyi-design`，登记分支 `codex/wenyi-integration-design`，登记 HEAD 同为 `6eb07c4` |

另一 worktree 的 `.git` 指针和目录可读取，但本沙箱中的 Git 查询出现 `Permission denied` / `must be run in a work tree`。**尚不能确认其工作区是否干净，也不能据此认定 worktree 损坏。** 接手者在允许访问该目录的环境先运行 `git -C E:/Code_Projects/Go/Index-VT_GUI-wenyi-design status --short --branch`，再决定同步；本轮没有修改其文件、ACL 或 Git 登记。

本轮可见的协作 agent 只有当前 agent，没有向其他运行中的 agent 派发任务。交接通过根目录 [AGENTS.md](../AGENTS.md)、本文和[文档索引](README.md)供后续 agent 接续；不要把准备好交接材料记成“对方已经接收”。本轮未提交、推送、创建标签或发布；其他 worktree 不会自动获得这些未提交文档，应先从当前目录读取。

## 2. 已完成与尚未完成

| 方向 | 已有实现或证据 | 当前边界 / 下一步 |
| --- | --- | --- |
| 文本翻译与模型管理 | Wails v2 + Go + React/TypeScript；本机 llama-server；Translate / Nailong / Homura；流式翻译、历史、术语与设置 | 仍是开发预览；真实硬件适配与语义质量不是全部验收通过 |
| 字幕工作台 | SRT/ASS/VTT/LRC、队列、编辑、撤销/重做、样式、双语导出；文档代次和 revision 隔离 | 只支持会话内保留；真实 IME、复杂 ASS、外部播放器与原生对话框仍需验收 |
| 长文档 | TXT/MD、Nailong 分块、继续与全量重翻、术语诊断、部分导出；2 MiB / 50,000 Unicode 字符限制 | 内存任务，不具备跨重启恢复；没有 EPUB 书籍工作区 |
| 10-17 后续修复 | 取消终态、迟到事件隔离、导出保护、术语维护、下载停止语义、模型占用保护、h1 等已进入 `7fea3c2` 基线 | [剩余问题修复记录](review-2026-10-17/剩余问题修复记录.md)描述实现与当时验收边界；不能沿用更早缺陷清单重复估工 |
| 公开说明与发布准备 | 中英文 README、开发/发布/许可说明、Release 模板与第三方声明已存在 | 未核实任何线上 Release；10-19 截图和文字更新仍未提交 |
| 翻译质量 Harness | [可行性报告](research/translation-quality-harness-feasibility-2026-10-18.md)、[24 条诊断输入](research/translation-quality-pilot-cases.json) | 尚未实现并测量报告中的新流水线；诊断集不能当独立测试集 |
| Wenyi 接入 | [方案](../exa-results/wenyi-local-integration-2026-10-25.md)、[探针](../scripts/wenyi-model-probe.py)、[原始结果](research/wenyi-model-probe-2026-10-25.json)已提交 | 尚未运行真实 Wenyi Core 流水线；worker、网关、持久项目、书籍 UI 与 EPUB 往返均未实现 |

历史 M2–M5 的功能实现不能直接等同于 M6 发布验收完成。[10-08 状态报告](archive/2026-10/status/项目状态报告-2026-10-08.md)、[10-09 限制台账](archive/2026-10/status/已知限制清单-2026-10-09.md)、忽略目录中的旧计划保留为历史依据；当前判断需要结合 10-17 后续修复、10-18 提交和实际源码。

## 3. 本轮开始时的未提交断点：公开截图与文案

以下是**原有九个文件**，不包含本轮交接新增文件；没有回退或代为提交。

| Git 状态 | 文件 | 当前内容 / 接续动作 |
| --- | --- | --- |
| M | `README.md`、`README.zh-CN.md` | 文案整理、术语导入/导出口径澄清、截图日期更新；合入前核对两种语言一致性和 Release 可用性措辞 |
| M | `docs/DEVELOPMENT.md` | 增加公开截图脚本入口；保留原改动 |
| M | `docs/RELEASING.zh-CN.md` | 仓库名称与主分支说明更新；保留原改动 |
| M | `docs/assets/screenshots/README.md` | 说明生产前端渲染、公开夹具、非真实推理的来源边界 |
| M | `docs/assets/screenshots/translation-light.png`、`subtitles.png` | 两张 1440×900 图片已生成 |
| ?? | `docs/assets/screenshots/capture.json` | 记录生成时间、来源提交、exe/资源/图片哈希与公开示例；与两张图片一起交接 |
| ?? | `scripts/capture-readme.mjs` | Playwright + 系统 Chrome；读取当前 exe 和匹配 embed 目录，默认覆盖上述两图及 metadata |

**恢复点：文件已经在磁盘，无需重新拍图才能继续。** 本轮 `node --check scripts/capture-readme.mjs` 通过；exe、两图、五份前端资源共 **8 项 SHA-256 全部匹配** `capture.json`。未重跑浏览器渲染或真实模型。

当前 exe：`app/build/bin/Index-VT.exe`，20,832,768 字节，SHA-256：

```text
fb2d5bf473dd8205f2fe1de36d84e4dc8dd5f9fb499e9ccfd99035a3865f3ba3
```

截图 metadata 的 `sourceCommit` 是 `7fea3c2`，截图时间为 2026-10-19；当前 HEAD 后续仅增加 Wenyi 研究文件，两者并不冲突。`review-2026-10-17/latest-build.json` 记录的是另一份旧 exe（哈希 `2616215d…`），不能用它指认当前产物。当前磁盘未发现清理历史中提到的 `Index-VT-exit-fix.exe`，本轮没有删除该文件。

若确需重新生成，先阅读[截图说明](assets/screenshots/README.md)。脚本占用回环端口 **5193**；可用 `node scripts/capture-readme.mjs --output=.tmp-readme-capture/<新目录>` 保留公开版本。`frontend/dist/` 与 `app/frontenddist/` 当前均存在，早期清理报告里的“已删除”是当时状态。

下一步是复核后按截图任务范围选择文件提交，不把它们混入 Wenyi 功能提交。跨 worktree 同步前先确认目标目录状态；同机可先读取当前目录，Git 同步需等对应文件形成提交。

## 4. 重点断点：功能恢复语义

| 场景 | 已实现的恢复方式 | 丢失边界与注意点 |
| --- | --- | --- |
| 页面切换 | 主翻译、字幕、文档保留挂载；隐藏页面不抢快捷键/弹层；后台事件继续接收 | 页面保留不是磁盘持久化 |
| 文档取消 / 失败 | `DocResume` 复用原文档、方向与术语，只补 pending/failed；done 保留；取消中的块回 pending | 状态在 `docpipeline.Engine.docs` 内存 map；应用退出后无法恢复原任务 |
| 文档重新翻译 | `DocRestart` 经界面确认后清空旧块结果并全量重新生成 | 不能用 Restart 代替 Resume，避免覆盖已完成译文 |
| 字幕暂停 / 继续 | 完成当前条后停；`SubResumeQueue` 恢复仍存在的队列及原参数 | 只对活动/暂停队列有效；取消后不是同一个暂停队列 |
| 字幕取消 / 重试 | 等队列终态，保留完成条；取消行回可重试状态；按失败/指定行重新排队 | 文档、队列与撤销栈均在内存；取消后的再次翻译先核对目标范围和参数；全量重翻会覆盖人工结果并清历史 |
| 模型下载停止 | 保留 `<模型>.part` 与 `.part.json`；再次下载按同源 URL 和内容信息决定续传 | 切源、ETag 变化、服务端不支持 Range 等会重新下载；最终 SHA-256 校验不可省略；真实断网/跨重启续传仍待验收 |
| 主翻译取消 | 保留界面部分译文并等待后端终态；历史单独持久化 | 未完成请求的草稿不是可跨重启续跑的任务 |
| Wenyi 项目 | 方案要求独立项目状态、稳定段落 ID 与跨进程恢复 | **目前没有实现，也没有可恢复的 Wenyi 产品任务** |

定位实现时先读：`app/internal/docpipeline/pipeline.go`、`app/internal/subtitle/engine.go` / `queue.go`、`app/internal/modelmanager/download.go`、`app/app.go` 的 Doc/Sub/退出绑定，以及 `frontend/src/pages/DocTranslate.tsx`、`SubtitleWorkbench.tsx`。

**退出前先导出字幕/文档。** 关闭时的确认提示是保护措施，不会创建持久断点。`models/data/indexvt.db` 保存设置、历史、术语和模型登记；复制数据库不能恢复这些内存工作台任务。

## 5. Wenyi 接手点与阶段出口

**最后完成：** 2026-10-25 的接入可行性、架构建议和两个本地 2B 模型的 10 次代表性请求。Translate / Nailong 的短输入 decode 中位数约 87.20 / 86.85 token/s，仅是已记录的特定机器探针；没有整书质量或完整流程吞吐结论。

**下一条工作：P0，真实 Core 小样本验证。** 不必重做已经保存的检索和短输入测速。上游 v1.2.7 是原方案的固定参考，实际实施前固定完整 revision 与依赖；本文未重新联网验证上游变化。

| 阶段 | 下一步与完成判据 |
| --- | --- |
| P0（未完成） | 固定 Core/依赖与本地 provider；准备原创小型 TXT/EPUB；跑原版批次翻译，验证真实输出、导出和状态；至少完成一次中断、退出进程、重新启动后续跑，核对已完成段落未重译、ID/顺序/原文未漂移 |
| P1（未开始） | 版本化 JSONL worker（stdout 仅协议、stderr 诊断）、Go 回环网关、动态 llama 端口映射、应用级书籍任务占用、请求级 TaskBegin/TaskDone、取消与回收、最小书籍页面；从应用导入到导出并跨应用重启恢复 |
| P2（未开始） | EPUB 图片/样式/目录/段落往返、校对与术语、异常退出恢复、独立 worker/运行时打包、版权许可与干净 Windows 验收 |
| P3（未开始） | 通用模型分析/摘要/审校能力、操作路由与串行模型调度；有质量对照后再开启 |

P0 的持久断点证据至少包含：源文件身份/哈希、固定 Core 版本、模型与量化、语言、提示词/术语版本、已完成段落 ID、失败/取消状态、恢复命令及导出对应关系。测试状态写入隔离目录，保留上次成功检查点和失败输出。

沿用方案中的几个约束：单 slot 先串行；现有文档内存 map 不当作书籍存储；`book_understanding: false` 不能据此假定所有分析都已关闭；`finish_reason=length`、段落数量或顺序错误不得记完成；JSON 合法不证明分析正确。PDF 依赖和完整审校另排，不算首阶段离线能力。详细架构与失败处理见[接入方案](../exa-results/wenyi-local-integration-2026-10-25.md)。

复跑模型探针会启动 GPU 服务并覆盖 `--output` 指定文件。若要新增测量，使用新的结果路径，先检查已有推理实例及资源占用；原 10-25 结果保留。`.tmp-wenyi-probe/`、`.tmp-readme-capture/` 仅存在本地且被忽略，接手其他机器时不能假定可用。

## 6. 验证证据与待补项

| 证据 | 本次核对结论 |
| --- | --- |
| 10-17 修复报告 | 当时记载 Go 测试、前端门禁、页面矩阵、术语验证、生产构建和一次原生启动/退出检查通过；这些是历史执行，不是本轮重跑 |
| workflow 文字与 JSON 不一致 | 旧报告称 17 项未执行、请求曾被拒绝；后续 `7fea3c2` 收录的 `workflow-results.json` 实际为 **20 项、20 个 ok=true**，与现有脚本 20 个用例相符。应表述为“后续归档显示 20/20；本轮未重跑”，不继续写成从未执行，也不冒称本轮通过。JSON 没有执行时间/commit 元数据，后续新跑要补充来源 |
| 当前 `verify:all` | 不包含 `verify:workflows`；运行前者不能自动覆盖后者 |
| 本轮实际检查 | Git/文件/恢复代码核对；截图脚本语法通过；截图 provenance 8 项哈希匹配；未执行应用行为测试或完整构建 |

仍需真实环境覆盖：中文/日文 IME、Windows 保存/覆盖/退出对话框、磁盘满/文件占用、下载断网/换源/跨重启、200% 缩放及 125%/150% DPI、复杂 ASS 与外部播放器、CPU 样本、OOM/驱动故障、语义忠实与人工术语审校。普通双文件导出的回滚不能等同于断电时跨两个路径的原子事务。

本轮工具链观察：Node `v26.12.1`、Go `go1.27.1 windows/amd64`、`GOTOOLCHAIN=auto`、`CGO_ENABLED=0`；模块声明 Go 1.25.0，Wails 依赖 v2.16.0。工具链值是本机观察，不是最低版本承诺。不要声称 `go test -race` 已通过。

后续按任务运行适当门禁，详见[开发指南](DEVELOPMENT.md)：

```powershell
# 先确认所在目录与原有差异
git status --short --branch
git log -3 --oneline
git worktree list

# 需要完整重建时（会更新构建产物）
node scripts/build.mjs

# Go 与前端改动的相关验证
Push-Location app
go test ./...
Pop-Location
npm --prefix frontend run verify:all
npm --prefix frontend run verify:pages
npm --prefix frontend run verify:workflows
```

Go 主包需要有效 `app/frontenddist/`；缺失时先走完整构建。浏览器验证通常写回 `docs/review-2026-10-17/`，`verify-workflows.mjs` 使用 **5181** 并覆盖 `workflow-results.json`。新一轮验证需保留旧证据并记录新执行的日期、commit、命令、退出码和范围；遇到权限拒绝记录为未执行，不计通过。

## 7. 建议协作分工与同步规则

以下是可认领任务，不是已启动的 agent 或既定实现承诺。没有认领前 Owner 均为空；同一文件的并行编辑先协调。

| 任务 | Owner / 状态 | 建议修改范围 | 依赖与交付 |
| --- | --- | --- | --- |
| main 同步范围核对 | Codex `/root` 已核对（2026-11-19，Asia/Singapore） | `main` 上的既有提交、交接与对齐调研 | 本地数据、模型、配置、恢复包和清理明细留在本机 |
| 结束 Wenyi 分支开发 | Codex `/root` 已完成（2026-11-19，Asia/Singapore） | 主工作区 `main`，两个 Wenyi 工作区停留在原提交 | 两个本地分支名已删除，归档可恢复。GitHub 只有 main，本地领先 7 笔，详见 §24 |
| 临时模型去重 | Codex `/root` 已完成（2026-11-19，Asia/Singapore） | Wenyi 的历史 `.tmp` 试验模型，主工作区保存清单 | 移除 32 个重复模型硬链接，复核三个保留文件，见 §23 |
| 本地分支与文件清理 | Codex `/root` 已完成（2026-11-19，Asia/Singapore） | 主工作区 `E:\Code_Projects\Go\Index-VT_GUI` / `main`，过期本地引用和可再生临时文件 | 清除一个已合入的本地分支及其过期跟踪引用，删除测试临时文件和恢复演练副本，见 §22 |
| A8 对齐模型调研 | Codex `/root` 调研完成（2026-11-19，Asia/Singapore） | 主工作区 `E:\Code_Projects\Go\Index-VT_GUI` / `main`，调研报告和交接 | 优先 OmniAlign，Awesome-Align 作对照，发现约 150 MB 的 CPU 轻量候选；本机推理待验，见 §21 |
| U155：升级 Wenyi 并验证 | Codex `/root` 已完成隔离评估（2026-11-14，Asia/Singapore） | main 的脚本/报告；独立仓库候选 `329ec0a`；正式 Wenyi 分支仍 `5757852` | 迁移及兼容专项通过；真实 Q4 gold 0/3，未切正式运行时，Task 8 开放；详见 §20 |
| AUTO8：自动执行脚本验收 | Codex `/root` 脚本已执行，真实阶段待资源空闲（2026-11-12，Asia/Singapore） | main；自动验收脚本、独立标注夹具、本轮结果与本文；Wenyi 源码保持 | 130 pytest/Ruff 通过；eurotrucks2 占用，exit 2/resource_blocked，未执行真实模型。下一步释放资源后用新目录重跑，见 §19 |
| F8：提交验收后返修 | Codex `/root` 已完成（2026-11-12，Asia/Singapore） | main 的验收提交与接续；Wenyi `codex/wenyi-p0-core` 的两项修复、回归和文档 | main 验收 dbeb483；Wenyi 修复 4d149fa、4e5d4e8，记录 5757852。130 pytest/Ruff、原两反例及 Go 回归通过；真实 Q4 Task 8 继续开放，其他归档保留 |
| AC8：独立验收 Task 8 成果 | Codex `/root` 已完成（2026-11-12，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；验收报告、证据与本文登记；Wenyi 产品源码只读 | 117 项适配器/Ruff、真实 worker/旧项目通过；两条独立反例失败，Task 8 未通过。845 路径保护核对一致；下一步返修 A8-01/A8-02，详见 §17 |
| A8：布置真实 Q4 对齐修复 | Codex `/root` 已完成（2026-11-09，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；本交接、下一轮任务文档与旧指示纠错；Wenyi worktree 只读 | 五笔新提交、真实失败和源码已核对，Task 8 的诊断、结果型重试、验收反例及有界适配任务见 §16；本轮未执行实现或模型验证 |
| M：核对 go.mod 回退请求 | Codex `/root` 核对完成（2026-11-09，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；本文登记，Wenyi worktree 只读核对 | 当时只有 LF/CRLF 差异，用户后续报告已按原字节恢复；当前 SHA-256 与历史 b086357a… 相同，无需再回退，本轮未改 go.mod |
| V：EPUB 阶段 A 身份版本与下一步指示 | Codex `/root` 已完成（2026-11-09，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；本文、下一步执行指示、原指南更新与新版本地恢复快照；其余 worktree 只读 | 确认 `0.2.0` 运行时握手方案；旧 `0.1.1` 项目需独立回归；现有测试产物与快照边界、接续顺序见 §15。不执行产品实现或构建 |
| H：可恢复性核对与下一步交接 | Codex `/root` 已完成（2026-11-09，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；本文、接续指南、本地恢复快照；其他 worktree 只读 | 分支/工作区状态、现场与恢复边界见 §14 和接续指南；下一步按用户要求续作阶段 A；未提交或推送 |
| I：剩余工作与存储盘点 | Codex `/root` 已完成（2026-11-09，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；本文登记，三个 worktree 与资产只读检查 | 已核对分支断点、目录体积与模型硬链接；结论见 §13，未删除资产。下一步按用户选择逐项处理，先核对复现需求和链接 |
| A：历史文档归档与重复文件处理 | Codex `/root` 已完成（2026-11-01，Asia/Singapore） | main / `main` 与 Wenyi worktree / `codex/wenyi-p0-core`；历史文档、引用与旧桥接/重复临时图 | 已归档 13/16 份文档，处理 12 个旧生成文件与两张重复 PNG；隔离构建、374 个文档链接及 893 个保护哈希通过。下一步用户处理四个旧截图目录；原开发断点保留，未提交/推送 |
| P：按分支整理进度与清理建议 | Codex `/root` 已完成（2026-11-01，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；`AGENTS.md`、本文、`docs/README.md`、`docs/PROJECT-STATUS-2026-11-01.zh-CN.md`；其他 worktree 只读 | 四分支进度和逐文件清理建议已交付；44 个本地链接与 diff 空白检查通过；下一步在 W 校正 EPUB 实施状态，未解决项见 §11；原有 C 行及其他 worktree 保留，未删除、提交或推送 |
| C：Codex 子代理模型设置 | Codex `/root` 已完成（2026-10-30，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；本文及用户级 `C:\Users\Hanari\.codex\config.toml` | 已设置子代理默认模型 `gpt-6.1-terra`、推理强度 `high`，解析核对通过且保留其他配置；下一步在新会话按需使用。显式模型覆盖优先；主代理及独立执行任务不会据此自动切换。未运行应用测试，无产品代码改动 |
| S：公开截图收口 | Codex `/root` 已完成（2026-10-28）；提交 `e3d7b5f` | 本文 §3 的九个文件；`E:\Code_Projects\Go\Index-VT_GUI` / `codex/wenyi-local-integration` | 中英文核对、脚本语法、8 项 SHA-256 与图片目视检查完成；下一步按需复用截图 |
| G-main：仅同步 main | Codex `/root` 验证与归档完成（2026-10-28，Asia/Singapore）；同步状态以 Git ref 为准 | `E:\Code_Projects\Go\Index-VT_GUI` / `main`；快进同步已提交的三笔更新，仅新增本文接续记录 | 最后完成、下一条操作与验证见 §10；其他分支及 P0 未提交实现保持原状 |
| G：GitHub 更新 | Codex `/root` 检查与归档完成（2026-10-28）；同步范围见 §9 | 当前工作区 / `codex/wenyi-local-integration`；S 的九个文件及 `AGENTS.md`、本文、`docs/README.md`，按任务分开提交 | 用户已授权提交并推送；已获取远端与检查差异，保留其他 worktree 的未提交工作；远端最终状态以 Git ref 为准 |
| D：main 项目简介 | Codex `/root` 已完成（2026-10-28，Asia/Singapore） | `E:\Code_Projects\Go\Index-VT_GUI` / `codex/wenyi-local-integration`；仅本文登记，简介在聊天交付；未提交 | 最后完成：核对 Git 状态、日志、worktree 与 `main`（`7fea3c2`）中英文 README，完成简介；下一步：按需使用简介。只做文案核对，未运行构建或应用测试；无阻塞 |
| W0：Wenyi P0 | Codex `/root` 核心完成，见 §8 验证边界（2026-10-28）；未提交 | `E:\Code_Projects\Go\Index-VT_GUI-wenyi-p0` / `codex/wenyi-p0-core`；仅 P0 的 `integrations/wenyi/`、隔离夹具/新结果与必要文档；主工作区仅更新本交接记录 | 真实 Core、只读 DTO、配置/模型/预算、TXT/EPUB 跨进程续跑已出证据；上游并发顺序断言未通过；未派发子 agent |
| W1：Go/worker 集成 | 未认领；W0 核心合同已可读取 | 新 worker/网关/任务管理；必要的 `app/` 绑定 | 先从 §8 与 P0 report 确认边界，再与前端约定 JSONL/RPC/事件、任务 ID、错误和取消语义；接口冻结后接线 |
| W2：书籍 UI | 未认领；等待最小接口 | 新书籍页面、导航、桥接与生成类型 | 先用独立夹具验证，再接真实 worker；避免与 W1 同时手改同一绑定文件 |
| Q：验证与发布缺口 | 未认领；有历史归档 | 新验证记录、原生场景与 Release 核对 | 区分历史结果、本轮结果和待测；禁止把假数据截图计入真实推理验收 |

根目录 `AGENTS.md` 和本文由当前协调任务建立。接手时填写 Owner、目录/分支、最后完成步骤、下一条操作；需要共享接口或更换文件范围时先更新这里。不同 worktree 共享 Git 历史，**不共享未提交文件、node_modules、模型、数据库或临时夹具**。同步以明确的文件或提交为单位，读取目标状态后执行，避免整包覆盖工作区。

2026-10-26 的交接工作只新增 `AGENTS.md`、本文，并在 `docs/README.md` 增加入口；开始时九个已有改动保留。该历史轮次未修改业务代码、数据库、运行资产及另一 worktree。2026-10-28 的实际实施另见 §8。

接续记录可用下列格式追加，不需要复制整份报告：

```text
时间 / 时区：
Agent / 任务编号：
工作目录 / 分支 / 基准 commit：
已完成 / 最后有效检查点：
本轮修改文件 / 对应 commit（未提交则注明）：
验证命令 / 退出码 / 结果路径 / 未执行原因：
下一条可执行操作：
阻塞 / 所需输入 / 与其他任务的接口变更：
```

## 8. 2026-10-28：Wenyi P0 核心实施接续

Agent：Codex `/root`，W0；没有启动子 agent。新增 worktree：
`E:\Code_Projects\Go\Index-VT_GUI-wenyi-p0`，分支 `codex/wenyi-p0-core`，基准 `6eb07c4`。
设计 worktree 的修订 3 已复制到 P0 目录；未修改原设计 worktree。P0 改动当前未提交、未推送或合并。
`main` 仍为 `7fea3c28edfd937f4bf88e98c827b240e136c13b`；根工作区保留 §3 的原有改动，
本任务只更新根目录这份交接文档。不要将本任务源码与截图任务混在一次提交里。

**最后完成：** 固定 Wenyi `4c27cb8cbf0f0427bbe888c687870dd634935643`、三文件 local-only 补丁与
Python 依赖；真实 Core 解析/初始化、Translate/Nailong 本地翻译、分页只读 DTO、模型 SHA/量化校验、
完整模板 token 预算和有限回退、原生持久状态与 EPUB/TXT 导出均已实现。
TXT / EPUB 各强制结束 worker 后用新进程续跑，已完成段落不重译，段 ID / 顺序 / 原文保持。

实际证据位于 P0 worktree：

- [实施与验证报告](../../Index-VT_GUI-wenyi-p0/docs/research/wenyi-p0-verification-2026-10-28.md)。
- [源码与复跑说明](../../Index-VT_GUI-wenyi-p0/integrations/wenyi/README.zh-CN.md)。
- `wenyi-p0-live-2026-10-28-v2.json`：两个格式、20 次 completion、44.79 秒；
  Translate decode 中位数约 86.89 token/s。首轮 `wenyi-p0-live-2026-10-28.json` 存在占位符和串段，
  仅保留作失败诊断，不能把首轮结构断言当质量通过。
- `wenyi-p0-models-2026-10-28.json`：两模型共 12 个 tokenizer 对账探针，
  Nailong 另有两个正文段及一个标题请求；真实 Q4_K_M，未跑 Q8。
- `wenyi-p0-distribution-2026-10-28-v2.json`：三个 wheel / 三个 sdist、新 venv 非 editable 安装、
  59 个 Core 资源 / 四个 Nailong 模板、读取正式项目与 pip check 通过。

**本轮实际验证：** 适配器离线测试 `35 passed`；Ruff 通过。上游 Core 全量首次
`1516 passed / 5 failed / 10 skipped`，UTF-8 目标复核 `159 passed`，UTF-8 全量
`1520 passed / 1 failed / 10 skipped`（另有 73 个 subtests passed）。剩余为
`test_profile_probes_cover_unrouted_profiles_in_registry_order` 的并发请求发起顺序断言；
未算全绿、未改动无关上游模块。未打补丁完整克隆对照 `1521 passed / 10 skipped`，
未复现该失败；并发顺序解释来自代码分析，不能说原版同样失败。所有自建推理服务已回收。没有修改 Go/React，因此没有运行产品构建、
Go/前端全套或 race detector；不得在后续说明中补写为已通过。

**下一条可执行操作：** 在 P0 worktree 先运行 `git status --short --branch`，阅读实施报告 §6，
认领 W1 / W2；将 P0 `Project.summary/query`、冻结模型身份与 local-only 能力映射为版本化 worker
协议和 Go 服务，再同时实现书籍 GUI / 设置兼容。先完成应用任务准入与项目/运行身份合同。

**未解决与接口边界：** P0 是 Python 核心/参考网关，桌面程序里还不能使用 Wenyi。
当前原有字幕/文档仍只有应用会话内恢复；P0 worker 进程恢复不能改写为产品已支持跨重启。
强杀可留下 `running` 的运行记录，P1 supervisor 须核对原生正式状态并负责取消/回收。
人工修改、适配版本迁移、复杂 EPUB、整书质量/吞吐、无 Python 干净 Windows 打包留后续阶段。
模型 / 原应用数据库 / thirdparty 资产和历史结果均须继续保留。

## 9. 2026-10-28：公开更新与 GitHub 归档

Agent：Codex `/root`；工作目录 `E:\Code_Projects\Go\Index-VT_GUI`，分支
`codex/wenyi-local-integration`。本节为提交时的记录，远端同步结果以 Git ref 为准。
用户已明确授权将最新更新提交到 GitHub。本轮 `git fetch origin` 成功；核对时
`origin/main` 仍为 `7fea3c2`，远端尚无本地 Wenyi 分支。

**最后完成与提交范围：**

- `e3d7b5f`：公开截图、截图脚本与 metadata、中英文 README、开发与发布说明，严格为 §3 的九个文件。
- `AGENTS.md`、本文与 `docs/README.md` 单独归档交接信息；更新接续日期和 Wenyi P0 状态，明确 P0 实现仍在独立 worktree。
- 原有 `6eb07c4` 的 Wenyi 方案、探针和结果随当前分支同步；没有合并 P0 实现，也没有修改应用源码。

**本轮实际验证：** `node --check scripts/capture-readme.mjs` 退出码 0；
metadata 所记录的 exe、五份前端资源、两张图片共 8 项 SHA-256 全部匹配；
两张公开图片目视检查完成；中英文功能和截图说明一致；`git diff --check` 与
公开更新提交前的 `git diff --cached --check` 退出码均为 0。
未重新拍图、执行真实推理、运行产品构建或 Go/前端全套测试；没有声称这些检查通过。

**交付与下一步：** 将上述提交推送到 `origin/codex/wenyi-local-integration`，
再核对本地 HEAD 与远端分支 SHA；本次不更新 `main`、创建标签或发布程序包。
后续产品接入继续按 §8 认领 W1/W2。

**保留与未解决：** 其他 worktree 的未提交文件、模型、数据库、运行依赖和历史证据保留原状；
Wenyi P0 的上游回归边界与产品未接入状态仍见 §8。本轮没有检查或提交其他 worktree 的改动。

## 10. 2026-10-28：仅向 main 同步最新已提交更新

Agent：Codex `/root`；工作目录 `E:\Code_Projects\Go\Index-VT_GUI`，目标分支 `main`。
用户明确授权有更新则提交到 GitHub，且仅限 main；本节取代 §9 对本次推送目标的约定。

**最后完成：** 重新读取交接，核对状态、最近提交、worktree 与 remote；
`git fetch origin main` 成功，远端 main 为 `7fea3c2`，原工作区干净。
切换到 main 后，使用 `git merge --ff-only ee412bc` 保留历史并同步三笔提交：

- `6eb07c4`：Wenyi 方案、独立探针及历史结果，不是产品内接入。
- `e3d7b5f`：§3 的九个公开截图、脚本与使用说明文件。
- `ee412bc`：Agent 入口、交接文档及文档索引。

本轮只新修改本文，登记 main 同步范围与实际验证。未更改其他分支 ref，
未检查或修改其他 worktree 的未提交文件。`app/`、`frontend/`、`models/`、
`thirdparty/` 相对远端 main 没有受版本管理的差异。

**本轮实际验证：**

- `node --check scripts/capture-readme.mjs` 退出码 0。
- Python AST 语法检查与两份新增 JSON 解析退出码 0；没有执行探针或覆盖历史结果。
- 截图 metadata 对应 exe、五份前端资源与两张图片共 8 项 SHA-256 全部匹配；两图目视检查完成。
- `git diff --check origin/main` 退出码 0。
- 没有应用源码改动，未运行产品构建、Go/前端全套、真实模型或 race detector。

**交付与下一条操作：** 本文归档提交后，仅通过 `git push origin main:main` 推送，
再用 `git ls-remote origin refs/heads/main` 对照本地 HEAD；本节不预写远端执行结果，
最终状态以 Git ref 为准。完成同步后，产品后续任务仍按 §8 认领。

**未解决与保留范围：** Wenyi P0 实现仍只在独立 worktree；产品未接入和已有字幕/文档
不能跨重启恢复的边界不变。模型、数据库、运行依赖和历史验收证据均保留。
本次不创建标签、Release 或程序包，不推送其他分支。

## 11. 2026-11-01：按分支盘点与文件整理建议

Agent：Codex `/root`；工作目录 `E:\Code_Projects\Go\Index-VT_GUI` / `main@51aaac8`。
本次其他 worktree 只读，没有派发子 agent。

**最后完成：** 核对四个本地分支、三个 worktree 的真实状态与提交差异，读取 P1 最终验收、P2 质量
报告及最新 EPUB 未提交改动；交付 [项目分支进度与文件整理建议](PROJECT-STATUS-2026-11-01.zh-CN.md)。

- `main@51aaac8`：应用源码仍是公开预览基线；开始时只有本文 C 行原有修改，已保留。
- `codex/wenyi-local-integration@ee412bc`：已提交内容全在 main；没有独立绑定的 worktree。
- `codex/wenyi-integration-design@6eb07c4`：有一份未提交方案修订，不能当重复文档直接删除。
- `codex/wenyi-p0-core@60bfe1b`：相对 main 为 14 笔独有提交 / 缺 main 3 笔；P0/P1 和 P2 质量增量
  已提交，P1 最终验收报告结论为通过。当前另有 12 个修改、5 个未跟踪文件，包含 EPUB 阶段 A
  的实现/测试；部分入口仍误写“尚未实现 / 仅 config.yaml”，需要在该分支继续校正。
- 在线 `git ls-remote --heads origin` 只返回 `main@51aaac8`；本地
  `origin/codex/wenyi-local-integration` 已是过期跟踪引用，本次未 prune 或改变 ref。

**本次修改范围：** `AGENTS.md`、本文、`docs/README.md`、新盘点报告；未提交、未推送，未删除或搬移文件。
W 当前生产 exe 仍匹配 P1 `7f183794…`，P2 Go/React 质量面板后尚未重建；不能把该 exe 当 P2 成品。

**实际验证与边界：** Git/文件/引用核对；M/W 两份 exe SHA-256 核对；两张临时截图与公开图哈希相同，
但 metadata 不同；`fsutil hardlink list` 确认旧截图试验的模型及一项大运行库与主目录共享硬链接，
逻辑目录体积不能当可释放空间。四份文档 44 个本地链接存在，`git diff --check` 退出码 0，
新报告无行尾空白。未重新运行应用测试、模型或构建，旧验收结果保持历史语义。

**下一条可执行操作：** 在 Wenyi worktree 更新当前进度表和阶段 A 实施状态；旧计划、暂停记录和验收
资料先在索引中归为历史，保持引用路径。清理候选按盘点报告逐项处理，不把建议当已执行清理。

**未解决：** EPUB 阶段 A/B、独立发行包、专业盲评、完整 race/干净 Windows 验收；历史上游并发顺序
断言仍持续观察。原字幕/长文档仅会话内恢复；用户资产、运行依赖与历史证据继续保留。

## 12. 2026-11-01：历史文档归档与重复文件处理

Agent：Codex `/root`；main 与 Wenyi worktree，分支未切换。用户明确要求归档历史文档、处理重复文件，
四个旧截图试验目录由用户亲自处理；本节为 §11 盘点后的新一轮实际执行。

**最后完成：** main 13 份、Wenyi 16 份历史状态/规格/计划/交接移入各自 `docs/archive/2026-10/`，
修正相对链接、活动导航和旧进度提示；Wenyi 的三份 P1 旧入口保留短跳转，不改写验收附件。
main/Wenyi 各移除六个旧桥接生成文件；main 删除两张哈希与公开图相同的临时 PNG，metadata 保留。
实际文件清单、归档映射、删除前哈希和旧截图完整路径见[执行记录](ARCHIVE-CLEANUP-2026-11-01.zh-CN.md)
及[归档索引](archive/README.md)。

**实际验证：** main 已提交源码隔离副本中移除旧桥接后，根目录 `node scripts/build.mjs` 完整构建退出 0；
Wails 只生成有效 `frontend/wailsjs/`，旧目录六文件未再生成。两分支构建脚本/配置相同，源码无旧目录引用。
本轮未重新验收 Wenyi 功能或重建原生产 exe。893 个受保护文件 SHA-256 一致；四个旧截图试验目录
245 个文件的路径、大小、修改时间和属性清单一致。原先 C 行、未提交 EPUB 源码/测试、历史验收原件保留。
29 份归档文档的代码示例与原提交一致；62 份修改/新增 Markdown 的 374 个本地链接无缺失，
本轮范围 `git diff --check` 通过。Wenyi 全树另有既存上游补丁的五处行尾空白，本轮未修改该补丁。

**下一条操作：** 用户按执行记录中的四条路径自行处理旧截图试验目录；Wenyi 接手者核对 Git 后继续阶段 A。
**未解决：** EPUB 阶段 A/B、独立发行、完整 race/干净 Windows、专业盲评。未提交、推送、合并或删分支。

## 13. 2026-11-09：剩余工作与存储盘点

Agent：Codex `/root`；主工作区 `main@51aaac8`，Wenyi `codex/wenyi-p0-core@60bfe1b`；分支与未提交断点
仍在。**最后完成：** 只读核对三 worktree 的 Git 状态、Wenyi 进度、目录逻辑大小与关键硬链接；未运行
应用测试、真实模型或构建，未删除或移动任何文件。本轮仅在本文登记。

- 待完成：Wenyi EPUB 阶段 A 未提交实现的继续开发、Go/前端报告联动与真实验证；阶段 B 复杂结构、
  独立运行时发行包及干净 Windows 验收、质量专业盲评、完整 race/原生场景；P3 与原字幕/文档跨重启恢复
  是后续需求，不能写成已完成。两处工作区的归档与重复文件改动也尚未提交。
- main `models/` 约 3.63 GiB（三个 Q4 模型），`thirdparty/llama-server/` 约 0.69 GiB 是运行资源；
  `thirdparty/_staging/` 约 1.72 GiB，含旧 CUDA 下载压缩包和解压文件，内部 `.mimosa/` 保留。
  两个 zip 共 655,253,217 B，逐个 `fsutil hardlink list` 均只有自身路径，可在确认无需旧版本与重现后
  单独考虑删除。`frontend/node_modules/` 约 137 MiB，可重装但会影响构建。
- Wenyi 的多个 `.tmp-wenyi-p1*` 目录报告十余 GiB 逻辑大小，包含模型硬链接，不可按求和估算可释放空间。
  Q8 的三个路径共享一个约 1.93 GiB 文件，全部链接都删除才可能释放该文件的空间，且会失去现有 Q8 样本；
  Q4 Translate 和 Nailong 分别有 22、10 个硬链接，删除主工作区单一链接并不释放相应容量。Q8 及历史日志
  在决定清理前须确认质量复验与证据保留；`.tmp-wenyi-p0/` 含当前开发运行时和上游源码，保留。
- 前述四个旧截图试验目录本轮检查均不存在；`.tmp-readme-capture/current-preview/` 仍有独特 metadata。
  未对该父目录及用户资产执行清理。

**下一条操作：** 用户选择具体清理目标后，再核对硬链接、活动任务、证据与绝对路径；继续开发则先核对
Wenyi 未提交实现并按阶段 A 计划接续。**未解决：** 完整物理占用和实际可释放字节没有逐文件核算；
已列大小为文件长度或目录逻辑总和，硬链接与文件系统分配会影响实际释放空间。

## 14. 2026-11-09：可恢复性核对与下一步交接

Agent：Codex `/root`；当前 `main@51aaac8`；Wenyi `codex/wenyi-p0-core@60bfe1b`；设计分支 `6eb07c4`。
**最后完成：** 线上只读查询 GitHub 返回 main `51aaac8`；三处 worktree 均有未提交工作，另有 Wenyi
上游检出五个未提交文件。详细基线、历史测试边界、任务 1–8 断点及恢复步骤见
[下一步交接与恢复指南](NEXT-HANDOFF-2026-11-09.zh-CN.md)。

**恢复快照：** `.tmp-recovery-snapshot-20261109/` 包含四分支 Git bundle、固定上游 bundle、未提交和
未跟踪文件 ZIP、清单与恢复脚本；已在新隔离目录演练并逐项核对文件哈希。此快照仅在本机同一磁盘，
不包含模型、数据库、运行依赖、venv 和大部分历史临时证据；不能当独立异地备份。用户配置在本地包内。

**实际验证：** 两个 Git bundle 验证；上游 diff、工作区补丁及 lock 的 SHA-256 一致；现有 venv
adapter `0.2.0` / Core、CLI `1.2.7+indexvt.p0.2`。恢复演练只在新目录执行；本轮未运行应用测试、
真实模型或构建。历史上游 1521/10 发生在 bootstrap 前，不能当成本轮结果。

**下一条操作：** 用户如要求继续 EPUB 开发，先读新指南并检查真实 Git 状态，保留已有 Task 1–3 代码，
复验后继续 Task 4–8；保存和同步改动时按任务范围处理。**未解决：** 当前更改与指南尚未提交，
独立备份、阶段 A 验收、阶段 B、发行包、专业盲评和完整 race/干净 Windows 仍待处理。

## 15. 2026-11-09：EPUB 身份版本修复后的指示

Agent：Codex `/root`；`E:\Code_Projects\Go\Index-VT_GUI` / `main@51aaac8`；Wenyi worktree 只读。
**最后完成：** 核对 `protocol.go` 中未提交的 `ContentAdapterVersion = "0.2.0"`、worker hello 与
`Project.verify` 旧版本兼容逻辑，给出[阶段 A 下一步执行指示](NEXT-INSTRUCTIONS-2026-11-09.zh-CN.md)。
版本修复符合当前规格与严格握手契约；旧 `0.1.1` 项目打开/导出及 `not_applicable` 仍需端到端证据。

**复验来源：** 用户转述上游 `1521 passed / 10 skipped`、适配器 98 passed、Ruff、Go 全量、前端各项及
workflows 20/20 通过；本轮仅检查源码、工作区、历史哈希与备份状态，没有重跑这些测试或构建。
最近的 Go 版本修复、两个测试的导入顺序变化及三份历史验收文件的字节变化不在 §14 旧快照内。
旧快照保留，新增 `.tmp-recovery-snapshot-20261109-v2/` 保存本轮文件状态，隔离恢复演练与哈希核对通过；
仍在同一磁盘，不含模型/数据库/venv/绝大多数历史临时结果。

**下一条操作：** 将本指示交给后续执行者，先保全复验输出并恢复已核实的历史证据，补握手/旧项目回归，
再完成 Task 4–8 和有保护的生产构建。此前生成的 exe 如使用升级后的 worker 会发生身份不匹配，须同时
考虑旧 worker/Core 环境。**未解决：** 真正的旧项目端到端兼容、EPUB 阶段 A、发行包及独立异地备份；
本任务未改产品代码、未提交、推送或合并。

## 16. 2026-11-09：五笔阶段 A 提交后的 Task 8 安排

Agent：Codex `/root`；main / `51aaac8`，Wenyi worktree 只读。最后完成：核对 Wenyi HEAD `46cff6f` 和
五笔提交、失败报告、门禁/旧项目证据、当前对齐与验证器代码，交付 [Task 8 修复任务](TASK-EPUB-A8-ALIGNMENT-2026-11-09.zh-CN.md)。
阶段 A Task 1–7 已提交；真实 Q4 仍为 degraded、受支持格式/内链均 fallback，Task 8 未通过。

本轮发现两个应先处理的边界：上游校验失败返回 fallback 对象，当前适配器只对异常重试；验证器在包含
链接自身的 DOM 段落里寻找标签，不能证明标签来自冻结 target。任务要求先补诊断与假阳性反例，再做最多
两类有界本地适配实验，原 fixture、目标不可改写、fallback=0 判据不变；无法通过则保留失败并继续开放 Task 8。

实际只读核对：历史三附件 SHA-256 均已恢复；light 完整哈希为
`13bfe9303c9774bf8321b81c56d275937519f5ba1e07f66a841dc1c128351f1d`，前文误截短的值已更正。
Wenyi exe 为 `de90d83ad39e33599603f063de51bc54f3e3d7e2fe26c5d760de71a17bb9d01a`、22,104,064 B；
go.mod 与历史原始 CRLF 哈希 `b086357a1be50c393901a7241c27933ee8bc2a596aaa6503dd58949583c9764e` 一致，无暂存改动。
门禁、旧项目验证结论引用已提交记录，本轮没有重跑应用测试、真实 Q4 或构建。

下一条操作：在 Wenyi 分支更新现场保护快照、认领 A8 并按新任务先做最小诊断。保留已披露的混合文档提交，
不重写历史，其他 worktree 的未提交归档/配置继续保留。本轮只改 main 的交接/任务文档，未提交、推送或合并。

## 17. 2026-11-12：Task 8 成果独立验收

Agent：Codex `/root`；主工作区 `main@51aaac8`；验收源为 Wenyi `codex/wenyi-p0-core@45d3e1d`。
最后完成：核对四笔新增提交、源码和已归档的模型失败证据，出具[独立验收报告](ACCEPTANCE-EPUB-A8-2026-11-12.zh-CN.md)。
**结论：Task 8 未通过，阶段 A 仍不能收口。**

本次实际执行：适配器 pytest 117 passed、Ruff 通过；Go 的真实 view/execute 握手、版本漂移拒绝、
源码常量契约与两份真实旧项目隔离副本打开/导出均通过。新增独立反例两个均失败：部分成功的 unit 在
重试耗尽后被整体 fallback；重复短语上的标签落错位置仍通过验收。两个反例、最终输出和元数据已存入
`docs/research/wenyi-a8-acceptance-2026-11-12/`，不修改产品实现。

离线重放四份归档的完整模型响应，得到 1 aligned / 3 validation_failed；新真实 Q4 未运行，已归档完整
验收为超时失败，没有两次独立成功和独立小夹具，也无阅读器走查/新生产构建。不能用单测绿灯替代。
845 个受保护路径比对无变化，含源文件、旧项目、历史附件及生产 exe；patch、上游 diff、lock 一致。
现有 exe 仍为 `de90d83a…`；未执行 race、前端全套或上游全量，不冒称本轮通过。

下一条操作：优先返修报告 A8-01/A8-02，并澄清预算重置、unit 尝试与真实请求计数；新模型方案须保持
有界验收，不降低 fallback=0 和目标不改写条件。本文早期进度继续保留历史语义，本轮未提交、推送或合并。

## 18. 2026-11-12：提交验收后继续返修

Agent：Codex `/root`；用户明确要求提交后继续修复。先在 main 提交验收材料 `dbeb483`，仅包含报告、
原始证据、独立反例和对应交接段落，其他历史归档改动未混入。

Wenyi 分支 `codex/wenyi-p0-core` 的返修已提交：`4d149fa` 保留部分成功、只重试失败项、共享预算并
澄清请求统计；`4e5d4e8` 核验导出标签实际 DOM 字符区间；`5757852` 归档本轮结果与回归证据。
详见[返修记录](../../Index-VT_GUI-wenyi-p0/docs/research/wenyi-a8-fix-2026-11-12.md)。

实际验证：最终 Python 130 passed、Ruff 通过，原始两条独立反例 2 passed；Go 全包、真实 worker
双模式/版本漂移/常量契约和真实 0.1.1 项目副本打开导出通过。依赖、历史附件、原始项目、模型夹具、
上游补丁及当前 exe 未改写；本轮只修改认领源码/测试和任务文档，其他未提交内容保留。

没有新真实 Q4、生产构建或 race 执行。**Task 8 仍开放**；下一步对真实 Q4 新适配方案做有界实验，
不能将本轮两个缺陷关闭写成模型对齐通过。未推送、未合并，现有 exe 仍是 `de90d83a…`。

## 19. 2026-11-12：自动脚本执行，真实阶段资源受限

Agent：Codex `/root`。用户要求自动执行建议的脚本验收，新增 `scripts/verify-wenyi-a8.py` 及三份独立
源文/译文 gold 标注；保存运行代码副本、原始日志和哈希。最新源为 Wenyi `5757852`。
本轮最终执行离线适配器 130 passed / Ruff 通过、受保护文件不变。检测到用户 `eurotrucks2.exe`，GPU
28% / 615 MiB，脚本退出 2，状态 resource_blocked；未运行 gold 的真实模型调用或两次新书验证。

证据和精确重跑命令见[自动执行记录](research/wenyi-a8-auto-2026-11-12/README.md)。下一条操作：
等待用户主动释放资源，使用新结果目录重跑脚本。该脚本不自动修改对齐协议；无法通过时保留失败，
阅读器走查保持 not_run。Task 8 仍开放。本轮没有修改产品代码、提交、推送或合并。

## 20. 2026-11-14：Wenyi v1.5.5 隔离升级与真实 Q4 验证

Agent：Codex `/root`；main `1ad4bcc`，正式 Wenyi `5757852`。用户授权升级并验证；隔离目录
`.tmp-wenyi-upgrade-20261114/integration-root` 已迁移至 adapter 0.3.0 / Core、CLI
`1.5.5+indexvt.p0.3`，上游固定 `7217eaaef1bd401cd37fe06c849051e082e9a502`。

最后完成：接入测试 132 passed / Ruff 通过、上游注解专项 55 passed、Go/worker 身份契约及真实
0.1.1 TXT/EPUB、0.2.0 EPUB 副本打开导出通过。上游完整测试为 2790 passed / 8 failed / 24 skipped；
8 项 Bash/MSYS 启动环境错误在允许启动 Bash 的环境中逐项复验通过，未改断言，不计为单次完整绿灯。

真实 Q4 在空闲资源下使用冻结模型/gold运行：**0/3，gold_failed**。两项返回错误引文而 fallback，
一项整句范围机械对齐但不符合独立短语范围。按预算终止；新书两次闭环与阅读器走查未运行。
正式源码/venv/exe/历史三附件未改写，Task 8 仍开放；本轮无新版生产构建、前端全套、Go 全包或 race。

候选独立提交 `329ec0a46ca503a830a2050927df54052ef2275c` 与完整源码 bundle 已验证；主工作区报告/
脚本/接续记录尚未提交，保留此前无关归档改动。详见[升级验证与恢复说明](research/wenyi-v155-upgrade-2026-11-14/README.md)
和[压缩接续摘要](UPGRADE-CHECKPOINT-2026-11-14.zh-CN.md)。无推送或合并。

下一条操作：以报告中的候选和失败响应为基线，选择一种有界对齐模型适配方案；先过独立 gold，
再做两轮新书验证与阅读器走查。整体采用新版前补全新版应用门禁，不能据本轮单测结果关闭 Task 8。

## 21. 2026-11-19：EPUB 对齐模型候选

Agent `Codex /root`，主工作区 `main@7fc2148`，Wenyi worktree `codex/wenyi-p0-core@f5efc80`。
通过 Exa 核对候选论文、模型卡、文件和推理源码，见[中英对齐候选](../exa-results/epub-word-alignment-2026-11-19.md)。
首选 OmniAlign（Apache 2.0，约 611 MB，权重及源码版本已记录），以 Awesome-Align 官方微调版作为对照。
BinaryAlign 和 WSPAlign 可用于研究对照，许可条件应纳入选型。约 150 MB 的 ONNX INT8 mBERT 可用于轻量部署评估。

下一条操作是隔离环境 CPU 复测。保留词索引和原始字符偏移，用同一套范围规则跑冻结三例，再独立测重复片段、语序变化与省译。
本轮验证了公开发布信息与现有 gold 范围，CPU 性能、EPUB 闭环和应用接入仍待验证，Task 8 仍开放。

## 22. 2026-11-19：本地分支与文件清理

Agent `Codex /root`，主工作区 `main@7fc2148`。`codex/wenyi-local-integration@ee412bc` 已合入 main，
GitHub 查询只返回 `main`。使用 Git 的普通分支删除移除了该本地分支和失效的 `origin/codex/wenyi-local-integration`
跟踪引用。旧提交仍是 main 的祖先，如需恢复分支名可运行 `git branch codex/wenyi-local-integration ee412bc`。

删除 20 个可再生目录，合计 26,740 个文件，文件长度 118,549,260 B（约 113.1 MiB）。范围为 pytest 临时输出、
Ruff/Python 缓存、三个空 pip 临时目录和 `.tmp-wenyi-upgrade-20261114/restore-check`。恢复演练副本删除前为干净的
`329ec0a`，无额外引用，`candidate.bundle` 验证通过。各次测试的日志、原始证据、正式运行时以及截图目录保留。

设计分支提交已合入，但工作区的 `exa-results/wenyi-local-integration-2026-10-25.md` 有独有未提交编辑。
Wenyi 开发分支有 28 笔尚未进入 main 的提交，两个分支及其工作区继续保留。`tmpnymg4q6h/` 含译文状态和术语库，
来源未确认，留待明确用途后再决定。下一步如需合并工作区，先单独处理设计文档；本轮未更改远端分支。

## 23. 2026-11-19：临时模型去重

Agent `Codex /root`，`main@7fc2148` 和 `codex/wenyi-p0-core@f5efc80`。用户授权批量清除历史 `.tmp` 目录中的重复模型。
从六个 Wenyi 历史试验目录逐项移除 32 个 GGUF 硬链接，Translate Q4 有 21 个，Nailong Q4 有 9 个，Translate Q8 有 2 个。
两个 Q4 保留在主工作区 `models/`，Q8 保留在历史试验的 `q8-model/`。三组各剩一个原 NTFS 文件，文件长度与清理前一致。
移除的路径与其保留文件共享磁盘数据，因此模型数据空间释放量为 0 B。

验证了所有计划路径均已移除、三份保留文件可读且各仅剩一条链接。验收记录、数据库和两个小型测试夹具保留。
下一次运行旧试验前，从本机路径清单 `docs/research/wenyi-model-link-cleanup-2026-11-19.json` 找到需要的旧路径和对应保留文件，
使用 `New-Item -ItemType HardLink -Path <旧路径> -Target <保留文件>` 恢复该试验的模型入口。

## 24. 2026-11-19：回到 main 并核对 GitHub

Agent `Codex /root`。本地只剩 `main@7fc2148`。已删除两个 Wenyi 本地分支名，原目录分别停在 `6eb07c4` 和 `f5efc80`。
归档 `wenyi-branches.bundle` 含两条完整历史，已在独立仓库恢复验证。P0 的 28 笔独有提交可从归档恢复。
设计工作区的唯一未提交文档已逐字节备份，解除分支绑定后再次确认哈希相同。恢复说明和备份位于本机忽略目录 `.tmp-wenyi-branch-retirement-20261119/`。

归档时查询确认 GitHub 默认分支为 `main@51aaac8`，也是当时远端唯一分支。归档时本地 main 领先 7 笔，落后 0 笔，
提交差异涉及 67 个文件，包括归档和交接文档、Wenyi 验证脚本与证据、六个过时生成绑定的移除和本地配置忽略规则。
同步范围包含上述提交、更新后的交接和[对齐模型调研](../exa-results/epub-word-alignment-2026-11-19.md)。本机清理明细、
临时译文、模型和归档包继续在本机保管。后续工作从 `main` 开始，远端状态以 GitHub 的 `main` 引用为准。
