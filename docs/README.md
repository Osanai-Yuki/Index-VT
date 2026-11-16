# Documentation / 文档索引

[English overview](../README.md) · [中文介绍](../README.zh-CN.md)

项目入口与开发过程记录分开维护。以下指南描述当前仓库的使用和管理方式；带日期的报告保留当时的结论，不作为当前版本的完整验收证明。

**当前进度与接续入口：** [按分支进度与文件整理建议](PROJECT-STATUS-2026-11-01.zh-CN.md)（2026-11-01 核对）；[归档与重复文件执行记录](ARCHIVE-CLEANUP-2026-11-01.zh-CN.md)列出随后实际完成的操作。[项目进度与 Agent 交接](HANDOFF.md) §12 记录最新接续，其余章节保留历史轮次与恢复/验证边界。Agent 开工另见根目录 [AGENTS.md](../AGENTS.md)。

## 使用与维护

| 文档 | 内容 |
| --- | --- |
| [DEVELOPMENT.md](DEVELOPMENT.md) | 构建、热更新、浏览器演示、测试、数据路径和源码目录。 |
| [RELEASING.zh-CN.md](RELEASING.zh-CN.md) | GitHub 设置、版本、Release 说明、附件组织、校验与发布步骤。 |
| [LICENSING.zh-CN.md](LICENSING.zh-CN.md) | 已采用的 MIT 协议、许可比较和字体/模型/运行时授权边界。 |
| [11-01 归档与重复文件执行记录](ARCHIVE-CLEANUP-2026-11-01.zh-CN.md) | 已归档文档、已处理文件、验证范围，以及由用户自行处理的截图试验目录。 |
| [第三方声明索引](../THIRD_PARTY_NOTICES.md) | 已识别第三方组件和发布时需要保留的声明。 |

## 架构与设计

- [设计方案](01-设计方案文档.md)、[执行细节](02-执行细节说明.md)、[交付与验收方案](04-交付与验收方案.md)。
- [界面设计规范](03-GUI设计图/DESIGN.md)。
- 10-04 至 10-07 的专题规格与计划已移入[历史归档](archive/README.md)。
- [翻译模式评估](prompt-presets-evaluation.md)。

## 验证与研究记录

- [2026-10-17 体验与验收清单](review-2026-10-17/评审与验收清单.md)。
- [后续修复及验证范围](review-2026-10-17/剩余问题修复记录.md)。
- 旧状态、限制台账和清理记录统一见[历史归档索引](archive/README.md)，不作为当前待办入口。
- [字体来源与处理记录](research/font-license-verification-2026.md)。
- [翻译质量改进可行性](research/translation-quality-harness-feasibility-2026-10-18.md)。
- [Wenyi 本地接入方案与模型探针](../exa-results/wenyi-local-integration-2026-10-25.md)：`main` 仅含研究材料；独立 `codex/wenyi-p0-core` 已提交 P1 书籍工作台和 P2 质量增量，另有 EPUB 未提交实现。阶段边界及文档位置见[分支盘点](PROJECT-STATUS-2026-11-01.zh-CN.md)。

`review-2026-10-17/materials/` 是回归输入与生成脚本，不是用户缓存。该目录中的 JSON、截图和报告包含不同时间的证据，不能仅根据扩展名批量删除。

## 截图与发布素材

- `assets/screenshots/`：README 使用的演示截图，以及[来源说明](assets/screenshots/README.md)。
- [Release 正文模板](../.github/RELEASE_TEMPLATE.md)：英文在前、中文在后，手动填入实际验收和附件信息。
- `.github/release.yml`：生成 GitHub Release notes 时的 PR 分类规则，不是发布工作流。

2026-10-18 的 A 批次保留为历史执行记录。2026-11-01 已按用户要求归档旧文档并处理重复文件，详情见本轮执行记录；原始验收证据保持原位。
