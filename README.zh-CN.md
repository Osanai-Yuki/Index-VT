# Index-VT

[English](README.md) · 简体中文 · [下载与版本说明](https://github.com/Osanai-Yuki/Index-VT/releases) · [从源码构建](#从源码构建)

Index-VT 是一款 **Windows 本地翻译工具**。你可以翻译剪贴板里的几句话，逐条校对字幕，也可以把长文档分几次翻完。准备好引擎和模型后，断网也能翻译，无需云端 API 密钥。

我做这个工具，是希望从查一句话到校完一整集字幕，都能沿用同一本术语表。遇到人名、地名或作品里的专有名词，可以先在术语本里写下惯用译法，再对照原文检查模型的选择。

**[0.2.0 正式版](https://github.com/Osanai-Yuki/Index-VT/releases/tag/v0.2.0)** · 由 [Osanai-Yuki](https://github.com/Osanai-Yuki) 独立开发维护。界面以简体中文为主。

![主翻译台，左侧输入中文，右侧查看英文译文](docs/assets/screenshots/translation-light.png)

## 第一次翻译

需要 Windows 10/11 x64、WebView2 Runtime 和一个可写目录。可用 CPU 运行，NVIDIA GPU 加速需要匹配的引擎和驱动。

1. [下载安装程序](https://github.com/Osanai-Yuki/Index-VT/releases/download/v0.2.0/Index-VT-0.2.0-windows-x64-app-only-Setup.exe)并按向导安装，或将[便携版 ZIP](https://github.com/Osanai-Yuki/Index-VT/releases/download/v0.2.0/Index-VT-0.2.0-windows-x64-app-only.zip)解压到可写目录。两个包都只含客户端及配套说明。
2. 若下载的是 `app-only` 包，从 [llama.cpp](https://github.com/ggml-org/llama.cpp/releases) 下载兼容的 Windows 引擎。把 `llama-server.exe` 和同一构建的 DLL 一起放好。
3. 启动 `Index-VT.exe`，按引导下载 **Index-Translate-2B / Q4_K_M**。已有模型可在启动前按下图放置，保留官方文件名。
4. 在主翻译台选择目标语言，输入一句话，按 `Ctrl+Enter` 翻译。`Esc` 停止，`Ctrl+S` 保存草稿。

```text
Index-VT/
├── Index-VT.exe
├── thirdparty/llama-server/
│   ├── llama-server.exe
│   └── *.dll
└── models/
    └── Index-Translate-2B.Q4_K_M.gguf
```

### 选哪个模型？

| 要做的事 | 选择 | 使用提示 |
| --- | --- | --- |
| 翻译短文、制作字幕 | [Index-Translate-2B](https://huggingface.co/IndexTeam/Index-Translate-2B-GGUF) | 入门只需这一个。术语本支持导入 CSV/TSV，译文仍需校对。 |
| 翻译 TXT、Markdown | [Index-Nailong-2B](https://huggingface.co/IndexTeam/Index-Nailong-2B-GGUF) | 支持中英、中日双向翻译。每个文件最多 2 MiB 且不超过 50,000 个 Unicode 字符。导出后请检查排版。 |
| 为配音调整台词长度 | [Index-Homura-2B](https://huggingface.co/IndexTeam/Index-Homura-2B-GGUF) | 按近似音节数控制译文长度，只输出文字。 |

单个 Q4_K_M 文件约 1.3 GB，Q8_0 约 2.2 GB。运行时还要为上下文预留内存。下载可选 Hugging Face 或 ModelScope，中断后可续传。若加载时内存不足，先试 Q4_K_M 并缩短上下文。

## 校对字幕与接着翻译

导入 SRT、ASS、VTT 或 LRC 后启动队列。要修正一句台词，先停止队列，再编辑并**应用**草稿。只保存草稿时，导出仍使用已应用的译文。完成后可导出译文或双语字幕，复杂 ASS 特效请用目标播放器复查。

![字幕工作台，选中条目后可在右侧修改时间与文字](docs/assets/screenshots/subtitles.png)

两张[界面示例](docs/assets/screenshots/README.md)使用预设译文，摄于 2026 年 10 月，部分控件可能已有变化。

- **中途退出了？** 重启后从「最近项目」打开字幕或文档，手动选择继续。已成功保存的条目会保留，中断时尚未保存的条目需要重跑。
- **想换语言或术语？** 续跑沿用原项目的方向、术语、模型和推理设置。新建重译版本可以保留旧结果。
- **要换电脑或升级？** 先关闭应用，备份整个 `models/data/`。其中 `indexvt.db` 保存设置、草稿、历史和术语，`projects/` 保存原文与项目进度。迁移离线环境时再复制模型和引擎。详见[便携版说明](docs/releases/README.txt)。

推理服务在 `127.0.0.1` 运行。下载模型会联网。日志默认关闭，开启后重启生效。分享诊断包前请检查文件路径和文本内容。

## 从源码构建

在 Windows x64 上准备 Go 1.25 或兼容的更新工具链、Node.js 22+、npm、Wails CLI v2.16.0 和 WebView2。在仓库根目录用 PowerShell 执行以下命令。

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
wails doctor
npm --prefix frontend ci
node scripts/build.mjs
& ./app/build/bin/Index-VT.exe -version
```

构建脚本先编译 React / TypeScript 界面，再把 `frontend/dist/` 同步到 `app/frontenddist/`，最后由 Wails 生成 exe。直接运行 `wails build` 可能嵌入旧界面。源码不含引擎和模型。

改界面从 `frontend/src/` 开始，桌面接口在 `app/`，推理、字幕、文档和存储逻辑在 `app/internal/`。开发时可用 `INDEXVT_ROOT` 指向独立数据目录。自动化测试与样例仅留在维护者本机。参阅[开发指南](docs/DEVELOPMENT.md)和[发布指南](docs/RELEASING.zh-CN.md)。

## 反馈与许可

[提交问题](https://github.com/Osanai-Yuki/Index-VT/issues)时请附应用版本、Windows 版本、CPU/GPU、模型与量化、上下文大小和复现步骤。翻译问题可附一小段脱敏原文、实际译文和预期译法。

© 2026 Osanai-Yuki。原创代码、文档和界面资产采用 [MIT 许可](LICENSE)。模型、引擎、字体与依赖遵循各自条款，见[版权说明](COPYRIGHT)、[第三方声明](THIRD_PARTY_NOTICES.md)和[许可指南](docs/LICENSING.zh-CN.md)。
