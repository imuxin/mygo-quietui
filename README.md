# Quiet UI for MyGo

Quiet.md 的原生 MyGo 组件库。Gallery 提供一个可编辑的内存文档库和 48 个示例，可直接操作，也可固定时钟逐帧查看动效。每个窗口使用独立的示例数据，关闭后结束本次编辑。

## 运行 Gallery

在本模块根目录使用 Go 1.27.3 或更高版本运行以下命令。依赖已固定在 `go.mod`，启动时即可看到「我的文档」。

```sh
go run ./examples/gallery
```

顶栏从左到右是「新建、显示、搜索、更多」。「新建」列出文档、Markdown、数据库、画板、文件夹和导入方式；文件夹页的「显示」是视图和排序，「更多」就是该文件夹侧栏行的菜单。外观和代码块样式在「设置」里切换，示例页的「显示」也有。`⌘K` 或 `⌘J` 打开搜索，可输入中文、文档卡片中的文字或示例 ID。`⌘[` 和 `⌘]` 在历史中往返，包括进入过的子文件夹。

示例资料只在内存里，所以「在访达中显示」、下载 PDF、「从其他应用导入」显示为不可用。导入 Markdown 文件、导入文件夹、从 CSV 新建数据库和下载 Markdown 会打开系统面板读写真实文件。「在新窗口中打开」新开的窗口使用自己的一份示例资料，只能打开示例自带的条目。

按 `⌘,` 打开设置，`⌘/` 打开快捷键。十个页面共享窗口内的设置状态。账号、同步、安装、更新、清理等流程使用演示数据，不会更改系统设置。侧栏底部另有 gallery 的外观快捷切换。使用「外观 → 文档大纲」切换文章页边目录的位置。用 `⌘T`、`⌘W`、`⌘⇧T` 新建、关闭和恢复标签页。

「新建 → 从模板新建」载入一份独立样本。「新建 → 导入 → 打开 Quiet 文件…」或 `⌘O` 打开本地文件。新建和导入的 Markdown 在再次打开时显示为阅读页，「更多 → 编辑 Markdown 源码」可修改内存副本。打开本地文件的入口只预览，修改不会自动写回。

本轮以 Quiet 0.2.16（`1809f7a2`）为参照。参见[文件阅读器接入指南](engine/README.md)和[桌面 UI 对照清单](PARITY.md)。

| 去哪里 | 可以试什么 |
| --- | --- |
| 文件渲染 | 在「山间行记」切换 Mermaid 图表和源码，在「溪谷观察」测试正文目录、属性和评论。在「出行物资」选择分组视图，在「路线图」打开画板菜单查找文本。 |
| 首页「我的文档」 | 悬停文件夹观察三张纸依次抬起，把旁边的文档拖入夹口。用键盘可按空格拿起、方向键选目标、回车放下、Esc 取消。 |
| 动效 → 玻璃文件夹（`folder-motion`） | 在悬停与按压、拖入、退回、离开再进入四段回放之间切换。用帧滑块或前后帧按钮检查同一姿势，也可以切回实操。 |
| 动效 → 侧栏树与置顶排序、内容块拖放 | 展开抽屉、重排置顶项、拖动或取消拖动正文块。阅读样例还包括链接悬浮卡、分栏插入、打字机、图片查看器。 |
| 文档 → 表格与单元格（`doc-table`）、代码与公式（`doc-code`） | 拖选表格、编辑合并单元格或插入行列。在代码块内点击标题改名，点击源码编辑，悬停时用左上三角折叠。在「显示 → 代码块样式」可选新建 Quiet 笔记库默认的飞书样式或 Craft。八个文档示例覆盖 Quiet 模型的 19 种块、6 种行内对象和一至九级标题。 |
| 文档 → 子页面与嵌入（`doc-embeds`） | 编辑「本周阅读」或「想法与计划」，再前往对应数据库或画板页，可看到刚才的修改。 |
| 数据库、画板 | 在「阅读清单」用 F2 编辑单元格，试筛选、分组、排序或关联字段。在「展开画板」拖动图形、编辑便签或撤销。 |
| 基础控件、浮层与反馈、图标 | 操作按钮、输入框、开关、菜单、弹窗、Toast 和渐隐滚动条。「图标浏览器」（`icons.catalog`）支持中英文搜索、分类、分页和四档尺寸预览。 |

## 在其他 MyGo 界面中使用

`token` 和 `token/preset` 提供标准库实现的设计 token 及 JSON、Go 和 CSS 交换格式。`theme` 将 token 投影到 MyGo 窗口和局部主题。`ui`、`icon`、`folder`、`document`、`database`、`board` 与 `workspace` 可分别导入。

代码块跟随所在视图的主题。`preset.Light()` 和 `preset.Dark()` 提供 Craft 代码块。将 `preset.WithFeishuCodeBlocks(base)` 传给 `theme.Apply` 或 `theme.Scoped` 即可使用 Gallery 默认的飞书代码块样式。

下面是一个可放进已有 MyGo 窗口的视图函数。宿主保存被编辑的文档或画板状态，组件处理绘制、命中、键盘交互与辅助功能。

```go
package notebook

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
)

func View(page *document.Page) {
	theme.ApplyThemes(preset.Light(), preset.Dark())
	rev := mygo.NewSignal(0)
	mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Button("添加待办", ui.ButtonProps{Icon: "plus"}).OnClick(func() {
			page.Blocks = append(page.Blocks, document.Line(&document.Todo{}, "新待办"))
			rev.Set(rev.Peek() + 1)
		})
		mygo.DynamicOn(rev.Get, func(int) {
			page.View()
		})
	})
}
```

图标可以单独导入 `github.com/imuxin/mygo-quietui/icon`。`icon.Names()` 返回 332 个名称，对应 281 个独立图形及 51 个别名。`icon.Glyph("folder-open", 18, ink)` 以传入颜色绘制原生矢量图（传入零值 `s.Color{}` 时零绑定继承父级 `TextColor`）。Quiet 使用的商业 Nucleo 图形在本包采用可再分发的同用途替代。明细和随附许可见[图标来源](icon/PROVENANCE.md)。

## 动效基准与复现

文件夹动效的原始基准提交为 `b359a03896429bf090fc3e7f37ff188db800f3fa`。文件夹实验台尺寸为 200 × 240 pt，四段动作各 121 帧。参考轨迹由该提交的 Rust 弹簧和纸张几何代码生成，覆盖 484 个数值帧。两种外观下另取静止、悬停、持纸经过和落入四个姿势，在真实 GPUI/Metal 截图的材质遮罩内比较纸面、高光、玻璃透光和阴影。落入帧按纸边对齐后比较。标题、图标和系统窗饰在这组遮罩之外。[轨迹生成](folder/testdata/source_reference.py) · [原版截图与遮罩说明](folder/testdata/reference/capture.py) · [材质误差门限](folder/reference_visual_test.go)

文件夹轨迹按 60 Hz 推进，显示设备和原生合成器决定实际呈现频率。整页截图用于检查布局、主题与操作结果。正文拖动的边缘自滚使用 MyGo 行为，跨父级移动可能重建块的局部焦点。打字机居中目前覆盖普通正文，独立代码编辑器和多块选区的段落聚焦仍有差异。图片查看器支持缩放、平移、适应页面和淡入淡出。前后张切换、旋转和下载尚未移植。

从模块根目录运行以下命令。第一条导出首页和所有初始示例的浅深两套 PNG，含设置十页，共 118 张。第二条导出四段 60 Hz APNG 及每段的独立 PNG。`make ci` 校验格式、运行 vet、构建并执行关闭测试缓存的竞态测试。

```sh
GALLERY_SNAPSHOT_DIR=/tmp/quietui-gallery go run ./examples/gallery
GALLERY_SNAPSHOT_DIR=/tmp/quietui-gallery go test -count=1 ./folder -run '^TestFolderSnapshots$'
make ci
```
