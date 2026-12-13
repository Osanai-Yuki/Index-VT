# Index-VT

English · [简体中文](README.zh-CN.md) · [Downloads and release notes](https://github.com/Osanai-Yuki/Index-VT/releases) · [Build from source](#build-from-source)

Index-VT translates text, subtitles and documents **locally on Windows**. Translate a few lines, review subtitles cue by cue, or work through a long document over several sessions. Once the engine and model are installed, you can work offline without a cloud API key.

I built Index-VT so I could use the same glossary for a quick translation and a whole episode of subtitles. Add the names and terms you prefer, then compare the translation with the source to see where the model needs a correction.

**[Stable release 0.2.0](https://github.com/Osanai-Yuki/Index-VT/releases/tag/v0.2.0)** by [Osanai-Yuki](https://github.com/Osanai-Yuki). The interface is primarily in Simplified Chinese.

![Translation workspace with Chinese input and English output](docs/assets/screenshots/translation-light.png)

## Translate your first sentence

Use Windows 10 or 11 x64 with WebView2 Runtime and a writable folder. CPU inference works without a dedicated GPU. NVIDIA acceleration requires a compatible engine and driver.

1. Run the [Windows installer](https://github.com/Osanai-Yuki/Index-VT/releases/download/v0.2.0/Index-VT-0.2.0-windows-x64-app-only-Setup.exe) or extract the [portable ZIP](https://github.com/Osanai-Yuki/Index-VT/releases/download/v0.2.0/Index-VT-0.2.0-windows-x64-app-only.zip) to a writable folder. Both packages are app-only.
2. For an `app-only` archive, get a compatible Windows build of [llama.cpp](https://github.com/ggml-org/llama.cpp/releases). Keep `llama-server.exe` and its matching DLLs together.
3. Run `Index-VT.exe` and download **Index-Translate-2B / Q4_K_M** during setup. To install manually, put the GGUF file in `models/` before starting the app. Keep its official filename.
4. Pick a target language, enter a sentence and press `Ctrl+Enter`. Press `Esc` to stop or `Ctrl+S` to save a draft.

```text
Index-VT/
├── Index-VT.exe
├── thirdparty/llama-server/
│   ├── llama-server.exe
│   └── *.dll
└── models/
    └── Index-Translate-2B.Q4_K_M.gguf
```

### Which model do I need?

| Task | Model | What to expect |
| --- | --- | --- |
| Short text and subtitles | [Index-Translate-2B](https://huggingface.co/IndexTeam/Index-Translate-2B-GGUF) | Start here. Import a CSV or TSV glossary to suggest terms and review the results. |
| TXT and Markdown | [Index-Nailong-2B](https://huggingface.co/IndexTeam/Index-Nailong-2B-GGUF) | Chinese ↔ English and Chinese ↔ Japanese. Files must fit both limits of 2 MiB and 50,000 Unicode characters. Check formatting after export. |
| Dialogue for dubbing | [Index-Homura-2B](https://huggingface.co/IndexTeam/Index-Homura-2B-GGUF) | Aims for an approximate syllable count. Produces text only. |

Allow about 1.3 GB on disk per Q4_K_M model or 2.2 GB for Q8_0. Context also consumes memory at runtime. If memory runs short, try Q4_K_M and a smaller context. Downloads from Hugging Face or ModelScope can resume after an interruption.

## Review subtitles and resume work

Import SRT, ASS, VTT or LRC and start the queue. Stop it before editing a cue. **Apply your draft** to include the change in the exported translation. Export translated or bilingual subtitles, then check complex ASS effects in your intended player.

![Subtitle editor with timing and text controls for the selected cue](docs/assets/screenshots/subtitles.png)

Both [screenshots](docs/assets/screenshots/README.md) use sample translations from October 2026. Some controls have since changed.

- **Interrupted a job?** Reopen the subtitle or document from Recent projects (最近项目) and choose Continue manually. Saved results survive a restart. An unfinished cue or chunk may run again.
- **Changing language or glossary?** Resume uses the project's saved language direction, terms, model and inference settings. Create a new translation version to keep the previous results.
- **Upgrading or moving to another PC?** Close the app and back up all of `models/data/`. The `indexvt.db` file holds settings, drafts, history and glossaries. The `projects/` directory holds source material and progress. Copy the models and engine as well for offline use. See the [portable setup guide](docs/releases/README.txt).

Inference runs on `127.0.0.1`. Model downloads require network access. Logging is off by default and takes effect after a restart. Review paths and content before sharing diagnostics.

## Build from source

Use Windows x64, Go 1.25 or a compatible newer toolchain, Node.js 22+, npm, Wails CLI v2.16.0 and WebView2. Run these commands in PowerShell from the repository root.

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
wails doctor
npm --prefix frontend ci
node scripts/build.mjs
& ./app/build/bin/Index-VT.exe -version
```

The script builds the React and TypeScript UI, copies `frontend/dist/` to `app/frontenddist/` and invokes Wails. Running `wails build` directly can embed an older UI. Supply the engine and models separately.

Start in `frontend/src/` for UI changes, `app/` for desktop bindings and `app/internal/` for inference, subtitles, documents and storage. Set `INDEXVT_ROOT` to isolate development data. Automated tests and fixtures stay in the maintainer's local workspace. See [Development](docs/DEVELOPMENT.md) and the [release guide](docs/RELEASING.zh-CN.md).

## Feedback and licensing

When [reporting an issue](https://github.com/Osanai-Yuki/Index-VT/issues), include the app and Windows versions, CPU/GPU, model, quantization, context size and steps to reproduce. For translation issues, include a short anonymized example with the actual and expected wording.

© 2026 Osanai-Yuki. Original code, documentation and interface assets use the [MIT License](LICENSE). Models, engines, fonts and dependencies retain their own terms. See [Copyright](COPYRIGHT), [third-party notices](THIRD_PARTY_NOTICES.md) and the [licensing guide](docs/LICENSING.zh-CN.md).
