# Wenyi v1.5.5 隔离升级验证

日期：2026-11-14，Asia/Singapore；执行者：Codex `/root`。

**结论：升级候选已完成迁移与隔离验证，真实 Q4 的独立区间标注为 0/3，Task 8 仍未通过。正式运行时保持原版本。**

## 版本与保存位置

| 项目 | 正式环境 | 隔离候选 |
| --- | --- | --- |
| 接入源码 | `codex/wenyi-p0-core@5757852` | 独立仓库提交 `329ec0a46ca503a830a2050927df54052ef2275c` |
| adapter | `0.2.0` | `0.3.0` |
| Core / CLI | `1.2.7+indexvt.p0.2` | `1.5.5+indexvt.p0.3` |
| 上游 revision | `4c27cb8cbf0f0427bbe888c687870dd634935643` | `7217eaaef1bd401cd37fe06c849051e082e9a502` |

上游版本依据为 [v1.5.5 发布页](https://github.com/BigDawnGhost/wenyi/releases/tag/v1.5.5)。候选在主工作区的 `.tmp-wenyi-upgrade-20261114/integration-root`，拥有独立上游检出、venv 和缓存，未覆盖正式 worktree。`adapter.patch` 是相对 `5757852` 的完整候选差异；上游五文件补丁及锁文件包含在其中。

本机恢复包 `.tmp-wenyi-upgrade-20261114/candidate.bundle` 已通过 `git bundle verify`，包含完整历史及候选 HEAD。它只备份接入源码，不含上游仓库、venv、模型、数据库或旧项目；同一磁盘不等于异地备份。文件哈希见 `manifest.json`。

迁移保留本地翻译限制及格式注解补丁，适配新版 pipeline 路径、配置和 usage API，关闭标点归一化以保护冻结译文。Go/Python 冻结身份同步；历史项目按上游 revision 与 adapter 版本成对兼容。诊断工具改为捕获新版真实 `AnnotationAligner` 的请求和响应，并新增两项工具接线测试。

## 实际验证

| 检查 | 本轮结果 |
| --- | --- |
| 接入测试 | 132 passed |
| Ruff | All checks passed |
| 上游注解专项 | 55 passed |
| 上游完整测试 | 2790 passed、8 failed、24 skipped、63 subtests passed |
| 上述 8 项发布脚本测试单独复验 | 8 passed、47 deselected |
| Go/worker 兼容专项 | 通过：真实 view/execute 握手、两类版本漂移拒绝、常量契约、三个旧项目副本打开/导出 |
| 依赖一致性 | 69 packages compatible |
| 真实 Q4 独立 gold | **0/3，gold_failed** |

完整上游测试的 8 项错误均来自 Git Bash/MSYS 在受限运行环境启动失败（`NtCreateDirectoryObject ... 0xC0000022`）。相同 8 项在允许启动 Bash 的环境中复验通过；没有改断言，也没有把两次运行描述成一次全量绿灯。早期两次未完成的完整测试不计作通过。

Go 专项使用隔离根内的 TEMP/TMP；系统 `D:/Temp` 最初导致 worker 状态锁权限错误。真实旧项目为原现场的隔离副本：0.1.1 TXT（14/14）、0.1.1 EPUB（11/11）、0.2.0 EPUB（10/10）。没有运行新版 Go 全包、前端全套、生产构建或 race detector；旧版本的历史全包结果不算本轮结果。

## 真实 Q4 为什么仍失败

冻结模型：Index-Translate-2B Q4_K_M，SHA-256 `044b313d29342bd3b2c77cbb64023ca0d209bd9b3247763f9d162767ef2d746a`。同一份 gold，temperature=0、thinking=false；本次模型调用前连续两次 GPU 占用为 4% / 5%，无已知冲突进程。

新版上游已从插入 marker 改为返回 `target_quote` 和唯一 `context`，再由程序计算范围。但语义选择仍依赖模型：

| 样例 | 实际响应与结果 |
| --- | --- |
| 林舟 → Lin Zhou | 引文包含中文 `林舟 opened the door.`，context 也不是目标原文中的精确片段；校验失败，段末 fallback |
| 前往山路 → headed toward the mountain path | 返回整个 `They headed toward the mountain path.`；上游能机械定位为 `[0,37)`，独立 gold 因范围过宽判失败 |
| 红色路标 → red sign | target_quote 返回整句中文源文；校验失败，段末 fallback |

三次均 HTTP 200、finish_reason=stop，不是本轮超时或输出乱码。UTF-8 JSON 中保留了完整真实请求、响应、范围和模型身份，见 `validation-03/results.json`。

程序在首轮 gold 失败后按预算停止，没有第二轮 gold、新书 EPUB 两次闭环或阅读器走查；没有放宽 fallback=0、改写译文、调整 gold 迁就模型或重跑到偶然通过。新版只能证明协议形式改变，当前冻结模型的正确对齐未改善。

## 保护、恢复与接续

正式 worktree 的接入目录和 Go 身份/兼容测试与 `5757852` 无差异；正式 venv 仍是 0.2.0 / 1.2.7。正式 exe、go.mod 和三份历史证据均匹配原哈希，详见 `formal-protection.json`；无生产切换、推送或合并。

恢复源码时，先在**新目录**执行 `git init`，再执行 `git fetch <candidate.bundle绝对路径> HEAD`、`git checkout --detach FETCH_HEAD`。已在 `.tmp-wenyi-upgrade-20261114/restore-check` 实际演练，得到干净工作区和同一候选提交 `329ec0a`；也可在 `5757852` 的新隔离副本应用 `adapter.patch`。按候选锁文件取得上游固定 revision，应用内置 `local-only.patch`，再安装到新 venv。不要将新 adapter 单独装入旧正式环境，也不要把旧 exe 与新版 worker/Core 混用。

下一步应选一种有界模型适配方案后再测，例如比较能做片段抽取的对齐模型。沿用现有三份独立 gold，先要求范围准确；通过后才运行两轮新书 EPUB 验证，再做阅读器走查。若考虑整体采用新版，还需补新版 Go 全包、前端门禁及受保护生产构建。目前没有证据支持仅升级版本即可关闭 Task 8。

主工作区 `scripts/verify-wenyi-a8.py` 同时改进了资源检查：在至多八次采样内要求两次连续空闲，阈值保持不变；已知冲突进程仍立即阻止执行。原始执行代码副本在 `validation-03/runner.py`，运行时记录包含包版本、源码差异哈希与上游锁文件。由于真实验证发生在候选提交之前，原始结果中的 source_commit 是基线 `5757852`；最终候选提交及补丁哈希由本报告和 manifest 补充，不篡改原始结果。
