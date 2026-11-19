# EPUB 中英标注对齐候选

2026-11-19（Asia/Singapore）。通过 Exa 核对作者论文、推理代码、权重文件与许可。基线是 Wenyi v1.5.5 隔离候选在冻结 Q4 上的 0/3，目标是在已有译文中定位加粗和链接的字符范围。以下是调研结果，本轮没有下载权重或运行推理。[Wenyi 升级验证](../docs/research/wenyi-v155-upgrade-2026-11-14/README.md)

## 候选和优先级

| 候选 | 与任务的关系 | 落地条件 |
| --- | --- | --- |
| **OmniAlign，优先实测** | 约 3.05 亿参数的多语言编码器。在给定原文和译文上计算词对齐。作者发布了中英示例、推理源码和权重，均标为 Apache 2.0。 | 权重为约 611 MB 的 BF16 safetensors。官方示例建议 Python 3.12，默认 `cuda:0` 并暴露 `--device`。CPU/BF16 在本机的兼容性、耗时和内存待测。默认示例会通过 `trust_remote_code=True` 加载自定义模型代码。先固定并审阅代码与权重，使用独立环境。示例内部计算词的索引对，但返回给调用方的是词字符串，接入需保留索引和原文字符偏移。[推理代码](https://github.com/MilkDargon/OmniAlign/blob/main/example/example.py) · [权重文件](https://huggingface.co/WPS-Qingqiu/OmniAlign/tree/main) |
| **Awesome-Align，复验对照** | 官方多语言 mBERT 微调权重可用于分词后的中英文，输出词索引对。适合与 OmniAlign 比较，输入使用同一份冻结译文和同一套范围映射。 | 采用官方微调权重，记录实际选用的 checkpoint。项目基线对照应记录分词与 softmax 设置。[官方仓库](https://github.com/neulab/awesome-align) |
| **BinaryAlign `zhen`，离线研究对照** | 对给定源词判断每个目标词是否匹配，能表达多词和不连续匹配。仓库发布中英权重。 | 权重约 1.11 GB，Git LFS 保存。仓库许可为 CC BY-NC-ND 4.0。对有商用或改版发布需求的接入路线，优先评估其他许可更合适的候选。[作者仓库](https://github.com/ubisoft/ubisoft-laforge-binaryalign) · [权重指针](https://raw.githubusercontent.com/ubisoft/ubisoft-laforge-binaryalign/main/models/zhen/model.safetensors) · [许可](https://github.com/ubisoft/ubisoft-laforge-binaryalign/blob/main/license.txt) |
| **WSPAlign，片段抽取对照** | 将源词和上下文作为查询，从给定目标句预测连续片段。与本文任务的形态接近，默认用法仍是词级，任意源短语的范围准确性需要单独验证。 | 作者发布了支持中英的 `WSPAlign-mbert-base`，作者公开模型列表中未见单独的中英微调权重。模型卡许可为 CC BY-NC-SA 4.0。[原始论文](https://aclanthology.org/2023.acl-long.621/) · [作者权重](https://huggingface.co/qiyuw/WSPAlign-mbert-base) · [作者模型列表](https://huggingface.co/api/models?author=qiyuw&search=WSPAlign) |
| **ONNX INT8 mBERT，轻量候选** | 第三方将通用 mBERT 的前 8 层导出并量化，示例使用向量相似度与互相最佳匹配。 | 模型文件约 150 MB，可用 ONNX Runtime CPU。转换者声明未微调，示例算法也不同，因此需要单独报告准确率和延迟。模型卡强调 Apple Silicon 优化，本机 Windows CPU 效果待测。[模型卡及转换说明](https://huggingface.co/cstr/awesome-align-onnx-int8) · [文件列表](https://huggingface.co/cstr/awesome-align-onnx-int8/tree/main) |

OmniAlign 作者论文表 4 在同一中英基准上报告的词对齐错误率（AER，越低越好）为 BinaryAlign 双语版 **4.8%**、OmniAlign **8.5%**、AccAlign **11.5%**、WSPAlign 双语版 **13.1%**、Awesome-Align **13.3%**、SimAlign **21.6%**。这些数字对应各自的训练和评测设置。EPUB 的判据是指定片段字符边界完全正确，且在重复词和错位等情况下仍能定位具体出现位置，需要项目夹具实测。[OmniAlign 论文表 4](https://arxiv.org/html/2608.18474)

AccAlign 提供 LaBSE 适配器和旧版 `adapter-transformers` 路径，可留作补充对照。TransAlign 已发布推理代码及 LoRA，基模型为 NLLB-200-distilled-600M（CC BY-NC），部署评估应同时看基础模型条件。SemiAlign 论文有中英数据结果，本次未核实到作者可直接下载的对应权重。纯句级对齐方案适合不同章节或句子拆分下的配对，对已经配对的句子仍需要词级或片段级方法。[AccAlign](https://github.com/sufenlp/AccAlign) · [TransAlign](https://github.com/bebing93/transalign) · [NLLB 模型卡](https://huggingface.co/facebook/nllb-200-distilled-600M) · [SemiAlign 论文](https://aclanthology.org/2025.findings-acl.1020/)

## 复测准备

1. 隔离 CPU 试跑 **OmniAlign 和 Awesome-Align**。本轮查到的 OmniAlign 代码 revision 为 `bf2687ef7172801b2b5c84df7b1fdfd4d1642bfe`，权重 revision 为 `eaeeb279332156479b9092641a6b9e189e83a6d8`，`model.safetensors` 的公布 SHA-256 为 `e3177c8f3a75d81ad5947bd6e2dfada53f8fd0124de3186d58eb62c23794df1a`。记录 CPU 时间、实际峰值内存、依赖和模型体积。把约 150 MB 的 INT8 版本留给轻量路线对照。[代码 revision](https://github.com/MilkDargon/OmniAlign/tree/bf2687ef7172801b2b5c84df7b1fdfd4d1642bfe) · [权重定版](https://huggingface.co/WPS-Qingqiu/OmniAlign/blob/eaeeb279332156479b9092641a6b9e189e83a6d8/model.safetensors)
2. 保存原文和译文的词索引与字符偏移。把指定源范围关联的目标词投影成连续范围，再与冻结标注比对。重复词用索引分辨。同一短语存在多个候选、匹配跨越不相关内容或省译时，单独计入拒绝或错误范围，防止误涂整句。范围边界规则也应单独验证。现有 `heldout` 的标注 `[16,28)` 包含 `the`，仅对齐 `red sign` 仍会失败。[冻结 gold](../docs/research/wenyi-a8-auto-2026-11-12/gold.json)
3. 先跑冻结三例，再独立验证重复片段、语序变化、多词对应和省译。分别报告范围完全一致数、错误接受数和拒绝数。范围方案通过后，再沿用 Task 8 的两轮 EPUB 导出、DOM 内字符范围/链接检查和阅读器走查。此候选研究针对 `range` 标注，脚注等 `point` 标注的落点沿用独立的验证路径。[Task 8 接续说明](../docs/HANDOFF.md#20-2026-11-14wenyi-v155-隔离升级与真实-q4-验证)
