# 图标来源与再分发

`icon.Names()` 按字典序返回全部 **331 个可用名称**。其中 **280 个独立图形**由 172 个内嵌 SVG 和 108 个用 Go 描述的原创图形组成。其余 51 个名称是显式别名，共用目标图形。使用方可单独导入 `github.com/imuxin/mygo-quietui/icon`，由 `icon.Glyph` 在传入的 MyGo 上下文中绘制。[名称注册和别名](icon.go) · [原创路径](original.go)

## 随包图形

下表中的 Quiet 路径以本地相邻仓库 `../quiet-md`（相对于模块根目录）为起点。核对的提交为 `b359a03896429bf090fc3e7f37ff188db800f3fa`。来自该提交的 162 个 SVG 均与对应文件逐字节相同。[Quiet 源码快照](https://github.com/s1dashu/quiet-md/tree/b359a03896429bf090fc3e7f37ff188db800f3fa) · [本地第三方声明](../../quiet-md/THIRD_PARTY.md#icons) · [本地逐项来源表](../../quiet-md/docs/ICONS.md)

| 本包位置 | 独立图形 | 可复核的直接来源 | 随附许可 |
| --- | ---: | --- | --- |
| `art/quiet-shell/` | 19 | `assets/icons/` 中同名的 Quiet 自绘文件。包括两种文件夹、展开指示、导入、地球、三种文档、菱形和十个 `ft-*` 字段图标，各有源文件头注。 | [Quiet MIT](licenses/Quiet-MIT.txt) |
| `art/quiet-kinds/` | 5 | `assets/illus/kinds/` 中 Quiet 自绘的新建菜单类型标记（提交 `d2158fc`），文件名加 `kind-` 前缀，字节不变。`icon.Glyph` 按原配色绘制它们。 | [Quiet MIT](licenses/Quiet-MIT.txt) |
| `art/quiet-editor/` | 67 | `assets/editor-icons/` 中同名、由 Quiet 逐项列为自绘的文件。 | [Quiet MIT](licenses/Quiet-MIT.txt) |
| `art/lucide/` 中经 Quiet 收录的文件 | 53 | `assets/editor-icons/` 中同名、列入 Lucide 对照表的文件。保留 Quiet 选用的版本与适配，例如两个倾斜的图钉。 | [Lucide ISC 和 Feather MIT](licenses/Lucide-ISC-Feather-MIT.txt) · [Quiet MIT](licenses/Quiet-MIT.txt) |
| `art/lucide/` 中下表的五个文件 | 5 | 直接取自 `lucide-static@1.70.0` 的 `package/icons/`。保留原版 SVG 字节和文件头。 | [Lucide ISC 和 Feather MIT](licenses/Lucide-ISC-Feather-MIT.txt) |
| `art/excalidraw/` | 23 | `assets/icons/excalidraw/` 同名文件。15 个 `arrowhead-*`、4 个 `fill-*`、3 个 `sloppiness-*` 以及 `stroke-width-base`。头注标出 Excalidraw `3a317b5` 中的具体组件。 | [Excalidraw MIT](licenses/Excalidraw-MIT.txt) · [Quiet MIT](licenses/Quiet-MIT.txt) |
| `original.go` | 108 | 为本包在 18 单位网格上绘制的路径，含 39 个带 `excalidraw/` 前缀的画板图形。 | [本库 MIT](../LICENSE) |

### 五个直接取自 Lucide 的文件

Quiet 的逐项表将以下旧文件列在自绘组。`image-broken` 与 Lucide `image-off` 的破图轮廓一致。两个音量图标复用了 Lucide 扬声器轮廓并调整了坐标精度。旧 `keyboard` 与 Lucide 共用边框、第一排按键与空格键的几何，`page-width` 的 SVG 带有 `lucide-page-width` 类名。这五个公开名现使用可独立核验的发行包原件。包内 `LICENSE` 与本地 Lucide/Feather 许可副本逐字节相同。[固定版本与完整性摘要](https://registry.npmjs.org/lucide-static/1.70.0) · [发行包](https://registry.npmjs.org/lucide-static/-/lucide-static-1.70.0.tgz)

| 本包文件 | 发行包文件 |
| --- | --- |
| `art/lucide/image-broken.svg` | `package/icons/image-off.svg` |
| `art/lucide/keyboard.svg` | `package/icons/keyboard.svg` |
| `art/lucide/page-width.svg` | `package/icons/arrow-left-right.svg` |
| `art/lucide/volume-2.svg` | `package/icons/volume-2.svg` |
| `art/lucide/volume-x.svg` | `package/icons/volume-x.svg` |

## 名称兼容与替代

Quiet 的 Nucleo 商业许可限于其产品，明文禁止提取素材制作图标库。上游壳层有 82 个此类文件，编辑器另列 24 个，范围也包括在 Nucleo 图上增加字样的 `doc-md.svg`。本包采用可再分发的同用途图形。例如 `copy` 取自 Quiet 编辑器的 MIT 版本，`doc-md`、`whiteboard`、`heading-1` 至 `heading-6` 在本包独立绘制，`file-text` 作为 `doc` 的别名。查来源时需要同时核对目录和文件名。[壳层许可说明](../../quiet-md/assets/icons/LICENSE-nucleo) · [编辑器许可说明](../../quiet-md/assets/editor-icons/LICENSE-nucleo) · [Nucleo 许可](https://nucleoapp.com/license)

`excalidraw/` 是画板名称前缀。97 个名称中，23 个使用上表的预览 SVG，39 个使用本包原创图形，35 个复用已有绘图。`stroke-width-base` 原先的单条水平线与壳层 Nucleo 减号在 72 像素下重合，现采用明确署名的 Excalidraw `StrokeWidthBaseIcon`。Quiet 对完整画板集还注明了 Tabler Icons（MIT，Paweł Kuna）。收录的 23 个文件逐个指向 Excalidraw 的预览组件。上游明确署名 Tabler 的 `rectangle` 在本包复用原创的 `shape-square`。[画板源文件头注](../../quiet-md/assets/icons/excalidraw/) · [Excalidraw 固定版本的组件](https://github.com/excalidraw/excalidraw/blob/3a317b5/packages/excalidraw/components/icons.tsx)

## 再分发与核对

MIT 允许复制、修改、分发及销售，要求在所有副本或实质部分中保留版权和许可声明。Lucide 的 ISC 也允许有偿或无偿使用、修改和分发，要求所有副本带上其版权和许可声明。源自 Feather 的图形另有 Cole Bemis 的 MIT 声明。发布源码、图标子集或应用时，请随附对应的完整许可文本（含免责声明）。`licenses/` 提供可随发行物附带的文本，`icon` 也将这三份许可与 SVG 一起嵌入二进制。[许可原文](licenses/) · [本库许可](../LICENSE)

核对该 Quiet 快照时，壳层实有 101 个 SVG、编辑器 170 个、画板 97 个。壳层和编辑器有 61 个同名文件，共得到 210 个无前缀名称。加上画板，307 个上游名称全部可用，另有 19 个库内名称。Quiet 的第三方汇总写有 96 个画板文件和 59 个 Lucide 编辑器文件，其逐项表实际列出 57 个 Lucide 编辑器文件。其中 `globe` 和 `import` 采用壳层 MIT 绘图，`fit-page` 复用 `maximize`，`restore` 由本包绘制，因此本包从这张表取用 53 个 SVG。

在模块根目录运行 `go test -count=1 -v -run '^(TestGlyphCatalog|TestIconShelvesCoverCatalog)$' ./icon ./examples/gallery` 可复核图标和浏览器目录。图标测试以 36 像素逐名渲染，检查着色及独立图形的像素差异。画廊按 13 个分类展示全部 331 个名称，每个名称恰好出现一次，按每页 18 项共 19 页。[图标渲染测试](icon_test.go) · [浏览器配置](../examples/gallery/story_icons.go) · [名称覆盖测试](../examples/gallery/icon_catalog_test.go)
