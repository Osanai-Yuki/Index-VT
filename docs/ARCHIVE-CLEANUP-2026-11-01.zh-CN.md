# 历史文档归档与重复文件执行记录

执行日期：2026-11-01（Asia/Singapore）。用户授权归档历史文档、处理重复文件；四个旧截图试验目录留给用户亲自处理。

## 已完成

| 工作区 | 历史文档归档 | 重复/过时文件处理 |
| --- | --- | --- |
| `main@51aaac8`，`E:/Code_Projects/Go/Index-VT_GUI` | 13 份：两份旧状态/限制、一份旧清理记录、五份专题规格、五份实施计划；移入 `docs/archive/2026-10/` | 移除 `app/frontend/wailsjs/` 的六个过时生成文件；删除 `current-preview` 的两张重复临时图片 |
| `codex/wenyi-p0-core@60bfe1b`，`E:/Code_Projects/Go/Index-VT_GUI-wenyi-p0` | 同一批 13 份，加三份旧 P1 计划/交接，共 16 份 | 移除 `app/frontend/wailsjs/` 的六个过时生成文件 |

归档原文只添加历史说明、调整相对链接，原有时间、事实、失败与验收结论保留。Wenyi 三份旧 P1 入口留作简短跳转，使历史验收报告仍能访问正文；活动导航改用当前进度、冻结合同和最终验收。

- [main 归档索引](archive/README.md)、[逐文件迁移与哈希清单](archive/manifest-2026-11-01.json)。
- [Wenyi 归档索引](../../Index-VT_GUI-wenyi-p0/docs/archive/README.md)、[逐文件迁移与哈希清单](../../Index-VT_GUI-wenyi-p0/docs/archive/manifest-2026-11-01.json)（本机另一 worktree）。

## 已移除的文件

两个 worktree 各移除以下六个文件，共 12 个：

```text
app/frontend/wailsjs/go/main/App.d.ts
app/frontend/wailsjs/go/main/App.js
app/frontend/wailsjs/go/models.ts
app/frontend/wailsjs/runtime/package.json
app/frontend/wailsjs/runtime/runtime.d.ts
app/frontend/wailsjs/runtime/runtime.js
```

三份 runtime 与有效目录副本逐字节相同；另外三份声明/绑定是旧生成版本。两处配置的 `frontend:dir` 均为 `../frontend`，应用代码不引用旧目录；有效 `frontend/wailsjs/` 保留。

main 另删除两张图片，删除前 SHA-256 分别与公开截图一致：

| 删除路径 | 保留的正式文件 |
| --- | --- |
| `.tmp-readme-capture/current-preview/subtitles.png` | `docs/assets/screenshots/subtitles.png` |
| `.tmp-readme-capture/current-preview/translation-light.png` | `docs/assets/screenshots/translation-light.png` |

`current-preview/capture.json` 与公开 metadata 不同，已保留。此次共移除 14 个文件，文件长度合计 **376,615 B（约 0.36 MiB）**；文档归档不计作删除或磁盘节省。

## 验证与保留范围

- 使用 main 已提交源码的隔离副本，先移除旧桥接六文件，再从副本根目录执行 `node scripts/build.mjs`：前端 lint/TypeScript/Vite、Wails 绑定生成、Go 编译与打包全部通过，退出码 0。旧桥接文件未再生成，有效桥接目录正常生成。
- Wenyi 分支的构建脚本与 Wails 配置和 main 相同；静态核对没有应用源码引用旧桥接目录。本次没有重跑 Wenyi 功能测试或发布构建，未把 main 构建结果记成 EPUB 验收。
- 归档前后核对 **893 个受保护文件**的 SHA-256，包含原始验收材料、现有 exe、有效绑定、程序源码及未提交 EPUB 实现/测试；均保持一致。设计 worktree 未修改。
- 四个旧截图试验目录的 **245 个文件**，路径、长度、修改时间、属性清单保持一致；未移动、改写或删除其中内容。
- 29 份归档文档的代码示例与原提交一致；62 份修改/新增 Markdown 的 **374 个本地链接均无缺失**，本轮改动范围 `git diff --check` 通过。原本不存在的旧原型目录已改为明确的历史路径说明。
- Wenyi 全树差异检查另报告原有 `integrations/wenyi/patches/local-only.patch` 五处行尾空白；该未提交补丁不是本轮修改，SHA-256 保持，不计作本轮文档问题或擅自修正。

生产构建结果仅在本次隔离副本中用于验证；原 main 与 Wenyi 的生产 exe、公开截图和 provenance 没有替换。未提交、推送、合并或删除分支。
验证结束后已移除本轮自建隔离源码、依赖副本和 ZIP，保留构建日志与校验记录；没有留下额外一套构建依赖。

## 交给用户处理的旧截图试验目录

父目录：`E:/Code_Projects/Go/Index-VT_GUI/.tmp-readme-capture/`。

| 目录 | 完整路径 |
| --- | --- |
| 第一次试验 | `E:/Code_Projects/Go/Index-VT_GUI/.tmp-readme-capture/2026-10-19T13-24-58-522Z/` |
| 第二次试验 | `E:/Code_Projects/Go/Index-VT_GUI/.tmp-readme-capture/2026-10-19T13-34-11-055Z/` |
| 第三次试验 | `E:/Code_Projects/Go/Index-VT_GUI/.tmp-readme-capture/2026-10-19T13-40-53-012Z/` |
| 第四次试验 | `E:/Code_Projects/Go/Index-VT_GUI/.tmp-readme-capture/2026-10-19T13-43-18-294Z/` |

四目录内有模型/运行库硬链接、隔离数据库、日志及脚本/样例；目录逻辑体积不等于实际可释放空间。主项目的 `models/`、`thirdparty/` 继续保留。
