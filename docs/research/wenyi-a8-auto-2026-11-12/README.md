# A8 自动验收执行记录

日期：2026-11-12（Asia/Singapore）。验证源：Wenyi `5757852`。

自动脚本已实际执行，最新执行证据在 [run-03/results.json](run-03/results.json)：

- 适配器 pytest：**130 passed**，6.29 s，exit 0。
- 适配器 Ruff：通过，exit 0。
- 资源检查：`eurotrucks2.exe` PID 22172 正在运行；GPU 28%、615/4096 MiB、52 °C。
- 真实 Q4：**not_run**，脚本状态 `resource_blocked`、退出码 **2**。没有抢占或终止用户进程。
- 受保护的 go.mod/go.sum、exe 和三份历史附件哈希均未变化。
- gold 探针、两次新书闭环及阅读器检查没有执行，不能据此宣称 Task 8 通过。

[脚本](../../../scripts/verify-wenyi-a8.py)依次执行离线门禁、资源检查、两次真实 gold 对齐与两次原 EPUB 端到端验证。gold 对齐不通过时不继续重翻整本夹具。三份独立固定源文/译文区间标注在 [gold.json](gold.json)，包含一份未用于提示调整的小夹具；期望值由独立参考短语确定，不读取被测模型结果生成答案。模型 SHA-256 冻结，拒绝静默换权重。它验证现有协议，不自动修改对齐实现。

资源门槛为无已知用户游戏/Index-VT/llama-server 进程、GPU 利用率不超过 20%、空闲显存至少 2300 MiB。门槛只保护本轮运行；不能证明所有资源争用都已排除。完整阅读器走查仍明确为 `not_run`；即便工程脚本退出 0，Task 8 也不会自动标为完成。

重跑命令（先等待用户主动释放资源；每次使用新的输出目录）：

```powershell
& E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0/.tmp-wenyi-p0/venv/Scripts/python.exe -X utf8 scripts/verify-wenyi-a8.py `
  --source-root E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0 `
  --resources E:/Code_Projects/Go/Index-VT_GUI `
  --gold docs/research/wenyi-a8-auto-2026-11-12/gold.json `
  --output-root docs/research/wenyi-a8-auto-2026-11-12/run-04
```

退出码：0 表示工程条件通过、阅读器待检；1 表示测试/执行/保护失败；2 表示资源占用、真实部分未完成。脚本保存机器可读结果、原始日志、运行时 gold/脚本副本及哈希。测试临时文件在忽略目录 `.tmp-a8-auto-tests/`，不混入证据目录。

run-01/run-02 是脚本整理阶段的独立执行记录，未覆盖。run-03 保存了实际运行代码；随后仅将 UTC 写法和最外层异常边界的 Ruff 标记作格式/检查修正，最终脚本 Ruff 与命令行帮助检查通过，没有另占 GPU 复跑。未提交、推送或合并，本轮未修改 Wenyi 产品代码。
