# EPUB Task 8 成果独立验收

日期：2026-11-12（Asia/Singapore）。验收者：Codex `/root`。
源 worktree：`E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0`；分支：`codex/wenyi-p0-core`；固定提交：
`45d3e1dac9d882ed00193d63747dcf84d5001c96`。

## 结论

**Task 8 未通过，阶段 A 不能收口。** 新增诊断、基础结果型重试、部分验收反例和旧项目兼容有有效交付，但两条独立反例复现了剩余缺陷；真实 Q4 也没有成功的端到端验收证据。该结论与交付方报告的“未通过”一致。

本次独立复跑：现有适配器测试 **117 passed**、Ruff 通过；真实 Go/worker 的 view/execute 握手、版本漂移拒绝、常量契约及两份真实旧项目副本打开/导出均通过。新增的两条独立反例均失败，说明现有绿灯尚未覆盖全部任务要求。

本轮没有修改产品源码、运行新模型实验、重新生产构建、提交或推送。现场 845 个受保护路径的哈希/存在状态核对一致，含历史验收附件、产物和旧项目原件/夹具。

## 1. 阻塞发现

### A8-01：重试耗尽会丢弃同一 unit 已成功的 annotation

位置：[project.py:106](../../Index-VT_GUI-wenyi-p0/integrations/wenyi/src/indexvt_wenyi/project.py#L106) 的结果判断及 115–118 行整体 fallback。

`bounded_alignment()` 只有在整个结果 `used_fallback=False` 时才保留 placements。如果一个 unit 有两条 annotation，其中一条已经正确 aligned、另一条 fallback，重试两次后仍为部分成功，函数会重新生成**整个 unit 的 fallback**，已成功的 annotation 随之丢失。重试变成了对已有有效信息的降级，与任务书“保留已成功 placements”的要求不符。

独立反例使用合法源区间、冻结 target 和真实 `AnnotationAlignment`：两次返回相同的“姓名格式 aligned，另一条链接 fallback”。最终姓名应保留 `[0,8)` 的 `Lin Zhou` 区间，实际得到段尾 `[46,46)` 的 `paragraph_end`，统计也变为 `placements_aligned=0 / placements_fallback=2`。

修复出口：保留并验证成功项，只重试失败项或在复验通过后合并同一 target digest 下的有效 placements；不能引入交叉/冲突区间或误把 fallback 改为 aligned。覆盖“两次均部分成功”“第二次异常”“互补成功”等行为，再核对报告计数。

### A8-02：重复短语的错误 DOM 位置仍可通过验收

位置：[epub_inline_checks.py:125](../../Index-VT_GUI-wenyi-p0/integrations/wenyi/tools/epub_inline_checks.py#L125)，格式分支也只有标签文本比较。

验收器要求整段文本等于冻结 target，并比较标签文字与 `target[start:end]`，但没有计算实际 DOM 标签覆盖的字符偏移。因此相同短语出现两次时，即使标签包住了错误的一次，文本仍相同、整段也未变，检查会返回成功。

独立反例：冻结 target 为 `Go east. Then Go east.`，placement 指定第一处 `[0,7)`，实际导出把链接放在第二处 `[14,21)`；`check_expectation()` 返回空字符串，错误位置被放行。

修复出口：在与冻结 target 相同的可见文本坐标系中核对标签真实起止位置，而不只比较文字。补重复短语、多个相同 href/同类标签及合法 noteref 的反例；不能以文本 normalize 改变坐标来强行通过。

上述两条均在最终独立反例中复现，详情见 [counterexamples.txt](research/wenyi-a8-acceptance-2026-11-12/counterexamples.txt) 和[可复跑的反例脚本](research/wenyi-a8-acceptance-2026-11-12/test_independent_a8.py)。首次编写反例时，A8-01 的夹具漏了源区间而出现 IndexError；补齐合法区间后的最终复跑仍复现产品缺陷，本报告只采用最终结果。

## 2. 验收矩阵

| 项目 | 结论 | 实际依据 |
| --- | --- | --- |
| 已提交成果与范围 | 已核对 | 新增 `ffdcbec`、`731eb34`、`ca68fba`、`45d3e1d` 四笔提交；原有工作区归档改动未处理 |
| 基础结果型重试 | 部分有效 | 既有四项测试通过；A8-01 表明仍会丢失已成功的 annotation |
| 冻结 target 验收 | 部分有效 | 既有九项验收用例通过；A8-02 表明重复短语的实际位置未验证 |
| 现有适配器测试 | 通过，本轮实测 | 117 passed，8.91 秒，退出码 0 |
| Ruff | 通过，本轮实测 | src/tools/tests，退出码 0 |
| 真实 worker 与版本契约 | 通过，本轮实测 | view/execute、worker/adapter 漂移拒绝、Go/Python 常量比对均通过 |
| 真实旧项目兼容 | 通过，本轮实测 | TXT 14/14、EPUB 11/11 的测试实际执行，没有 skip；仅在测试临时副本中打开/导出 |
| 原始模型响应记录 | 校验失败已离线复现 | 对记录中的四条完整响应重新运行严格 validator：1 aligned、3 validation_failed，与归档一致 |
| 真实 Q4 端到端 | 未通过 | 本轮未做新 GPU 试跑；已归档完整验收运行因 APITimeoutError 中止，assertions_passed=false；没有新成功产物 |
| 冻结候选两次独立复验及独立小夹具 | 缺失 | 交付报告明确未执行 |
| 阅读器走查与新生产构建 | 未执行 | 候选未达标；当前 exe 仍为上一轮 de90d83a… |
| 源码、旧项目与历史原件保护 | 通过，本轮实测 | 845 路径比对无变化，patch/upstream diff/lock 的 SHA-256 一致 |

旧项目测试会把已准备的隔离夹具再复制到 Go 的临时目录；本次没有直接操作真实历史项目的执行状态。检查前后也核对了旧项目原件、隔离夹具和受保护文件。

## 3. 真实模型证据的解释边界

[A8 报告](../../Index-VT_GUI-wenyi-p0/docs/research/wenyi-p2-epub-a8-align-2026-11-09.md)披露 GPU 与用户程序争用。本次不重复执行同一套已失败提示词，不抢占模型或用户程序，也不使用该争用环境的耗时评价模型性能。

对 [diagnose-02.json](../../Index-VT_GUI-wenyi-p0/docs/research/wenyi-phase-a-2026-11-09/a8-align/diagnose-02.json) 的离线重放得到：

| 类型 | 完整响应 | 严格校验 |
| --- | --- | --- |
| noteref，point | `finish_reason=stop` | aligned |
| format，range | `finish_reason=stop` | marker_count_mismatch |
| internal_link，range | `finish_reason=stop` | target_was_modified |
| backlink，range | `finish_reason=stop` | marker_count_mismatch |

这能证明这四条响应中的三条确实不符合冻结协议，不能扩大为“所有 point 都稳定可靠”或“Q4 对所有 range 都不可能成功”。候选 2 的目标子串探针目前在报告中有三条输出摘要，但已提交 A8 附件中没有找到对应完整请求/参数/响应记录，本次没有将其计为独立可重放的实验。

还有一项待补清楚的实现/文档边界：`bounded_alignment()` 每次尝试仍调用 `client.start_batch()`，该方法会重置请求预算和 deadline；`state.calls` 计数是 unit 尝试，并非上游按 annotation 拆分后的实际请求数。报告所写“不重置预算”和“calls counts model attempts”需要与实际约束及遥测一致。本轮未将这一观察算入两条已独立复现的阻塞反例。

## 4. 复核与证据

完整命令、退出码及哈希清单见 [results.json](research/wenyi-a8-acceptance-2026-11-12/results.json)。原始输出：

- [适配器 pytest](research/wenyi-a8-acceptance-2026-11-12/pytest.txt)、[Ruff](research/wenyi-a8-acceptance-2026-11-12/ruff.txt)。
- [真实 worker / 旧项目兼容](research/wenyi-a8-acceptance-2026-11-12/go-compat.txt)。
- [最终独立反例](research/wenyi-a8-acceptance-2026-11-12/counterexamples.txt)、[反例脚本](research/wenyi-a8-acceptance-2026-11-12/test_independent_a8.py)。
- [原始响应重放、产物和保护核对](research/wenyi-a8-acceptance-2026-11-12/evidence-audit.json)。

原始临时日志和保护基线在主工作区 `.tmp-accept-a8-20261112/`。未重跑前端全套、上游全量、生产构建或新真实 Q4；这些没有新变化或对本次失败判定不是必要条件，不复用旧结果冒称本轮通过。默认 `CGO_ENABLED=0`，本轮没有 race 结论。

产物核对：exe `de90d83ad39e33599603f063de51bc54f3e3d7e2fe26c5d760de71a17bb9d01a`，22,104,064 B；go.mod 仍为历史 CRLF 哈希；三份历史验收附件原始哈希保持；本轮未改写或替换它们。

## 5. 返修出口

优先修复 A8-01 和 A8-02，并补全预算/实际请求计数的定义及测试；保留本次反例作为回归。之后再决定是否以新任务验证第三种对齐方案或重新安排空闲环境的有界模型实验。只有真实 Q4、冻结结构条件、独立夹具和必要走查均满足，才能标记 Task 8 通过。现阶段保留所有失败证据，不推送或合并，不修改旧验收结论。
