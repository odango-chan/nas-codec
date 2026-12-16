# 结绳 Jiesheng 品牌与应用规范

**状态：品牌应用候选 v0.5.0；Logo B3-2-open 尚未最终冻结。**

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/jiesheng-lockup-horizontal-reverse.svg">
  <img alt="结绳 Jiesheng — B3-2-open working logo candidate" src="assets/jiesheng-lockup-horizontal.svg" width="480">
</picture>

## 1. 品牌定位

- 中文名称：**结绳**
- 英文名称：**Jiesheng**（大小写固定，不写作 `JieSheng`）
- 定位：**Schema-driven Protocol Codec Infrastructure**
- 产品形态：独立 Go Library。项目本身不提供 Web UI、桌面 UI、CLI 或 HTTP/gRPC 服务。

“结绳”借用“结绳而治”的文化意象，表达将信息与规则组织成可传递、可验证的结构。品牌强调结构、秩序与互通，不将名称解释为某种具体协议或编码格式的专属实现。

## 2. 名称与工程标识边界

| 层次 | 当前标识 | 规则 |
|---|---|---|
| 项目品牌 | 结绳 Jiesheng | 对外介绍、文档标题和视觉资产使用 |
| GitHub 仓库 | `nas-codec` | 本轮不重命名 |
| Go module | `github.com/odango-chan/nas-codec` | 保持不变，避免破坏导入路径 |
| Go package | `nascodec` | 保持不变 |

品牌名称与工程模块名承担不同职责；本轮品牌集成不改变模块路径、包名、API、协议行为或发布状态。

## 3. 标识方向

完整主标为 **B3-2-open / B「经纬成章」**：两条开放式连续带状路径，三处交替上下穿插，四个端点外露，不形成闭环。完整主标建议从 64px 起使用。B3-1-balanced 与 B3-3-compact 保留为比较候选。

旧版单次斜向交叉微型稿在 16px / 24px 下会塌缩成普通 X。v0.5.0 改为**横向双交织微型适配标**：两条开放织带、两处交替上下穿插、四端外露。它是尺寸优化后的独立简化稿，不是完整主标的直接缩小。

- 16px：仅保留测试输出，不批准生产使用。
- 24px：仅限与品牌名称共同出现的内嵌小图标，不单独承担品牌识别。
- 32px 及以上：推荐独立微型尺寸。
- 64px 及以上：优先使用完整 B3-2-open 主标。

### 资产

- 彩色主标：[`assets/jiesheng-mark-primary.svg`](assets/jiesheng-mark-primary.svg)
- 单色标：[`assets/jiesheng-mark-mono.svg`](assets/jiesheng-mark-mono.svg)
- 反白标：[`assets/jiesheng-mark-reverse.svg`](assets/jiesheng-mark-reverse.svg)
- 微型标：[`assets/jiesheng-mark-micro.svg`](assets/jiesheng-mark-micro.svg)（彩色），另有单色与反白版本。
- 横向组合字标：[`assets/jiesheng-lockup-horizontal.svg`](assets/jiesheng-lockup-horizontal.svg)，另有反白版本。
- 上下组合字标：[`assets/jiesheng-lockup-stacked.svg`](assets/jiesheng-lockup-stacked.svg)。
- 色彩令牌：[`assets/palette.json`](assets/palette.json)、[`assets/theme-tokens.css`](assets/theme-tokens.css)

分发用横向与上下组合字标已将中英文文字转为 SVG path，不依赖用户设备是否安装字体。生成时使用 Noto Sans CJK SC Bold 与 Inter Regular；可编辑的 live-text 源文件和字体来源说明保留在品牌资产包的 source/ 目录，字体文件不随资产包分发。

## 4. 色彩系统

| 角色 | 名称 | HEX | 使用规则 |
|---|---|---|---|
| 主品牌色 | 苍黛 | `#344F4A` | 主标、标题、关键识别 |
| 辅助品牌色 | 竹青 | `#789581` | 图形辅助、较大面积点缀；不用于月白底小字号正文 |
| 强调色 | 赭石 | `#B47A55` | 少量强调；不用于月白底小字号正文 |
| 页面底色 | 月白 | `#F3F1E8` | 文档与浅色展示底色 |
| 正文深色 | 墨色 | `#292E2B` | 正文与深色代码区域 |

在月白背景上的对比度：苍黛约 7.85:1，竹青约 2.89:1，赭石约 3.17:1，墨色约 12.21:1。品牌色不替代成功、警告、失败、未知等语义状态色；状态色应独立定义。

## 5. 字体

- 中文：Noto Sans SC / 思源黑体优先。
- 英文：Inter。
- 代码：JetBrains Mono 或 Fira Code。
- 文档与 README 优先使用清晰、克制的排版；不使用仿古书法字体或装饰性标题字体。

## 6. 应用范围

由于结绳是 Go Library，品牌应用以信息与开发者入口为中心：

1. GitHub repository description、README 与仓库头像 / 社交预览（在标识定稿后设置）。
2. Go package documentation 与 API 文档。
3. 架构、Schema contract、开发与使用指南。
4. 示例目录说明、发布说明与后续版本资料。
5. Google Docs 设计文档模板及项目资料目录。

**不在当前产品范围内：**自有 Web 控制台、桌面应用、IDE 主题、CLI、HTTP/gRPC 服务。不得为了应用品牌而新增这些产品形态。

## 7. 当前验收状态

| 项目 | 状态 |
|---|---|
| 品牌名称与英文拼写 | 已确定为工作基线 |
| 核心色谱 | 已建立，正文对比度规则明确 |
| B3-2-open 主标候选 | 已进入仓库资产试验，未最终批准 |
| 单色与反白 SVG | 已提供 |
| 中英文字标组合 | 分发 SVG 已转曲；live-text 源保留 |
| 横向双交织微型标 | 32px 推荐独立使用；24px 仅限伴随品牌名；16px 不批准 |
| README / package docs 集成 | Draft PR #4 中；Go CI 已通过，线上呈现仍待 PR 可见后复核 |
| 商标与同名品牌复核 | 未完成 |
| 品牌资产许可边界 | 待项目负责人确认；0BSD 代码许可不自动覆盖品牌标识 |

本文件只规定品牌与呈现，不改变 codec 的协议语义、API、Schema contract、测试范围或发布状态。
