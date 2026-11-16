# Wenyi 升级接续摘要

- 用户目标：升级并验证固定 Wenyi v1.5.5；已授权隔离操作，保留现有运行时和原项目。
- main `1ad4bcc`，正式 Wenyi worktree `5757852`；原有归档/配置改动继续保留，不整包提交。
- 隔离根：`E:/Code_Projects/Go/Index-VT_GUI/.tmp-wenyi-upgrade-20261114/integration-root`。
- 隔离上游：该根 `.tmp-wenyi-p0/upstream`，v1.5.5 `7217eaaef1bd401cd37fe06c849051e082e9a502`；新 venv 在 `.tmp-wenyi-p0/venv`。
- 隔离包：adapter 0.3.0，Core/CLI `1.5.5+indexvt.p0.3`。旧 worktree 的 0.2.0 / 1.2.7 环境未替换。
- 已迁移：五文件 local-only/格式补丁；新版 pipeline import 路径；rolling_context_tokens；关闭导出 punctuation_normalize；新版真实对齐 probe；旧身份配对兼容与 Go 常量。
- 验证：适配器最终 132 passed（含修正后的两项 probe 接线测试）；Ruff 通过。新版对齐器上游专项 55 passed；依赖检查 69 包通过。
- Go/worker：0.1.1 TXT、0.1.1 EPUB、真实 0.2.0 EPUB 的副本打开导出，以及双模式握手/版本拒绝/常量契约通过。测试 TEMP/TMP 须设为隔离根下目录，系统 D:/Temp 曾发生锁权限错误。
- 上游完整运行：2790 passed / 8 failed / 24 skipped / 63 subtests；8 项均为 test_release_packaging 的 Bash/MSYS 0xC0000022 环境错误，未改断言。允许启动 Bash 的环境中单独复验 8 passed / 47 deselected；不能声称一次全量绿灯。
- Q4：validation-01/02 资源守卫阻止执行；validation-03 在 GPU 连续 4% / 5% 时真正调用新版对齐器，独立 gold 0/3。两项错误引文 fallback，一项错误选择整个句子；均正常 stop。按预算停止，未跑新书闭环，Task 8 仍开放。
- 自动入口：main `scripts/verify-wenyi-a8.py`，用隔离 venv 解释器和 `--source-root` 指向隔离根，gold 继续使用 main `docs/research/wenyi-a8-auto-2026-11-12/gold.json`。
- 候选已保存为隔离提交 `329ec0a46ca503a830a2050927df54052ef2275c`，源码 bundle 在 `.tmp-wenyi-upgrade-20261114/candidate.bundle`，已验证；不含上游/模型/venv/数据库，仍是同盘备份。
- 完整证据、候选补丁和哈希清单见 [升级验证报告](research/wenyi-v155-upgrade-2026-11-14/README.md)。补丁逐字节匹配最终提交差异；正式接入源码无差异，六份保护文件哈希一致，原 venv 未替换。
- 下一步：先选择有界对齐模型/协议适配实验，通过冻结 gold 后才允许两轮 EPUB 闭环和阅读器走查；新版正式采用还须补 Go 全包/前端门禁/生产构建。不因单测通过切换正式环境，不降低 gold/fallback 要求。
