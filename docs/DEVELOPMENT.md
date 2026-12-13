# Development

[Project overview](../README.md) · [文档索引](README.md)

This guide describes the current Windows repository layout. Run commands from the repository root unless a block explicitly changes directory. Examples use PowerShell.

## Prerequisites

- Windows x64 and WebView2 Runtime.
- Go: the module declares `go 1.25.0`; selected dependencies can require a newer toolchain. Allow Go's normal toolchain selection or install a recent compatible release. Check `go version` and `go env GOTOOLCHAIN` if dependency resolution fails.
- Node.js 22+ and npm; install the versions resolved by `frontend/package-lock.json` using `npm ci`.
- Wails CLI v2.16.0 and its Windows build prerequisites.
- `llama-server.exe`, its matching DLLs, and a supported model for real inference. Compilation works without these assets.

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
wails doctor
npm --prefix frontend ci
```

## Repository layout

| Path | Purpose |
| --- | --- |
| `app/` | Go module, Wails entry point, platform integration, application bindings. |
| `app/internal/` | Inference orchestration, model downloads, subtitles, document pipeline, and data storage. |
| `app/build/windows/` | Windows resource templates, manifest, and icon. Keep these source assets. |
| `frontend/src/` | React UI, state, themes, and the Wails adapter. |
| `frontend/wailsjs/` | Generated bridge declarations/runtime. The UI imports types from this copy. |
| `scripts/` | Repository-level production build. |
| `frontend/scripts/` | Design token lint used during builds. |
| `docs/` | User and maintainer guides, and release assets. |
| `models/`, `thirdparty/`, `logs/` | Local runtime assets and data; excluded from Git. |

The redundant `app/frontend/wailsjs/` copy was removed on 2026-11-01 after a full production build in an isolated source copy confirmed that Wails regenerates the active `frontend/wailsjs/` directory. Keep the active declarations/runtime; the configured frontend path is `../frontend`.

## Production build

```powershell
node scripts/build.mjs
```

The script performs three steps:

1. `npm run build` in `frontend/` (design lint, TypeScript checking, Vite).
2. Replace `app/frontenddist/` with `frontend/dist/`.
3. Build `app/build/bin/Index-VT.exe` using Wails for `windows/amd64`.

The copy is required by Go's `//go:embed all:frontenddist`. Calling `wails build` directly does not synchronize that directory. If `app/frontenddist/` was removed, restore it through a full build before testing/compiling the main package.

```powershell
# Only after a previous frontend build, and only when its sources have not changed:
node scripts/build.mjs --skip-frontend

# Print the application's embedded version without starting its UI:
& ./app/build/bin/Index-VT.exe -version
```

An embedded version string and a file timestamp do not prove what source was built. For a release, record the commit, toolchain/runtime versions, and the SHA-256 of the final archive as described in the [release guide](RELEASING.zh-CN.md).

## Development sessions

For the desktop app with frontend/backend development tooling:

```powershell
Push-Location app
wails dev
Pop-Location
```

The UI needs the Wails desktop bridge for translation. Use a separate runtime directory when developing against private material.

To refresh the public README images, run `node scripts/capture-readme.mjs` with a built exe and matching `app/frontenddist/`. This renders the exact embedded production frontend with an isolated public sample fixture. It does not use the development mock page or run model inference. See the [capture notes](assets/screenshots/README.md) for provenance and requirements.

## Check a clean checkout

Run the production build first. Then check the embedded version and compile the Go packages.

```powershell
& ./app/build/bin/Index-VT.exe -version
Push-Location app
go build ./...
Pop-Location
```

For a functional check, translate a short sentence with a real model, export a subtitle sample, and reopen a saved document after restarting. Record the Windows version, runtime and model used. Automated tests and browser fixtures stay in the maintainer's local workspace.

## Runtime data and diagnostics

The base folder is resolved in this order:

1. `INDEXVT_ROOT`, if explicitly set for this process.
2. The executable's directory, then up to four parents, looking for an assembled runtime (`llama-server.exe` or a complete GGUF model).
3. The executable's directory as a fallback.

This lets an executable under `app/build/bin/` reuse the repository's local `thirdparty/` and `models/`. An empty `models/` folder or an incomplete `.part` file alone does not identify an assembled root. `models/data/indexvt.db` includes the text draft. `models/data/projects/` contains project SQLite databases with original sources and committed results. Close the application before copying the data directory for a backup.

Use an isolated `INDEXVT_ROOT` only with a dedicated test data folder and matching runtime/model assets. Do not point an experimental build at valuable user data unintentionally.

Logging is off by default. After enabling it in Settings, restart the app. The log cleanup action may skip files that are in use. Review local paths and document information before sharing diagnostics; never add the database, private input files, or model weights to a release archive.

## Source and release boundaries

Keep lockfiles, Windows build resources, font licenses, and active bridge types in source control. Keep dependency folders, generated bundles, executables, model files, user data, and runtime DLLs outside source commits. `.gitignore` prevents accidental additions but does not untrack files already committed.

Before publishing, synchronize version values in `app/main.go`, `app/wails.json`, `frontend/package.json`, and the root package entry in `frontend/package-lock.json`. See [licensing](LICENSING.zh-CN.md) and the [release guide](RELEASING.zh-CN.md).
