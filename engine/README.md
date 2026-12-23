# Quiet 文件阅读器

`github.com/imuxin/mygo-quietui/engine` 把文件解码成原生 MyGo 模型。读取和展示分开，宿主保留模型，窗口挂载视图。Markdown 和 DocxXML 复用 `document.Page`，数据库和画板复用 `database.Table` 和 `board.State`。

## 在 Philo 中显示 Markdown

下例的 `NewArticle` 适合在加载文档时调用。把返回的函数传给已有的 MyGo 容器。父容器需要有确定的宽度和高度，阅读器会管理自己的滚动区域。

```go
package notebook

import (
    "github.com/imuxin/mygo-quietui/document"
    "github.com/imuxin/mygo-quietui/engine"
)

func NewArticle(markdown string, openLink func(string)) func() {
    page := engine.ParseMarkdown(markdown)
    return func() {
        page.Reader(document.ReaderOptions{
            Outline: document.OutlineRight,
            OnLink:  openLink,
        })
    }
}
```

- `engine.ParseMarkdown` 保留正文第一个标题。需要额外的文档名时，可赋值 `page.Title = document.Plain("标题")`。通过 `engine.Decode("示例.md", data)` 读取时会自动采用文件名。
- `page.Headings()` 返回原始标题层级、文字、块和去重的锚点。目录按实际出现的层级缩进，支持分支折叠、滚动高亮、点击跳转、同页锚点和返回顶部。窄窗口从「展开目录」按钮打开浮层。单独一行的 `[TOC]` 和 `[toc]` 在正文中生成可点击的目录。
- `OutlineLeft`、`OutlineRight`、`OutlineOff` 控制页边目录，`StartCollapsed` 指定初始收起。可给每个标签页单独保留一个 `mygo.NewScrollState()` 并传给 `Scroll`。不同视图请分别分配滚动状态。
- `OnLink` 接收未在页面内处理的普通链接。宿主可决定允许的协议和跳转方式。文档引用与双链由 `page.OpenDocument` 处理。
- 默认使用飞书的正文和标题尺寸。用 `document.CraftTypography()`、`document.NotionTypography()` 或 `document.ObsidianTypography()` 覆盖 `ReaderOptions.Typography`。颜色和代码块跟随宿主的主题。在独立窗口中可用 `theme.ApplyThemes(preset.WithFeishuCodeBlocks(preset.Light()), preset.WithFeishuCodeBlocks(preset.Dark()))`。Philo 窗口可直接继承现有主题。
- 在 `workspace/settings` 中创建的 `settings.New()` 可供侧栏与页面共享。用 `state.Navigation()` 和 `state.View(settings.Host{…})` 分别挂载，打开文章时用 `page.Reader(mygo.Untrack(state.Reading))` 获取当前排版设置。

## 打开本地文件

```go
file, err := engine.Open(path)
if err != nil {
    return err
}
// 在 MyGo 的视图回调中挂载
file.View()
```

`Open` 和 `Decode` 是同步操作。应用可在工作线程解码，再用 `c.Post` 把结果交给 UI 线程。模型挂载后由 UI 线程持有。可用 `errors.Is(err, engine.ErrUnsupported)` 判断未知扩展名。原始文件不会被回写。

| 文件 | 读入内容 | 使用边界 |
| --- | --- | --- |
| `.md`、`.markdown`、`.mdown`、`.mdx` | Goldmark GFM、前置属性、标题、引用与提示块、嵌套列表、任务、表格、链接、行内格式、图片、公式、代码和 Mermaid | JSX 和 HTML 代码不执行。公式沿用组件库的 TeX 子集，脚注不提供完整的往返跳转 |
| `.xml` | Quiet DocxXML 的多根结构、混合富文本、九级标题、折叠、分栏、合并单元格、附件、文档属性、评论、内嵌画板和数据库 | 附件和无法解析的块可能以引用或源码展示。评论提供按状态浏览，未实现完整的批注编辑 |
| `.sqlite` | Quiet 表顺序、字段、选项、关联、常见单元格类型、保存的列顺序、列宽、冻结、分组和排序。普通 SQLite 表也可打开 | 读取主文件快照，不合并外部 WAL。先用 SQLite 生成一致的备份。当前渲染为网格，支持数字字段四则运算与 SUM、AVG、MIN、MAX。其他公式使用文件已保存的结果。未覆盖全部日期条件和视图类型 |
| `.excalidraw` | 基本图形、文字、箭头绑定、线条、手绘、便签、画框、内嵌位图 | 支持压感、等宽笔、线型、纹理填充和角度。复杂绑定、嵌入资源和插件元素仍可能有差异 |
| `.html`、`.htm`、`.base` | 补充支持静态 HTML 基本块和 Obsidian Base 的列、排序与分组 | 不执行脚本。Base 需由宿主通过 `Options.BaseNotes` 提供已索引的笔记记录，未实现整库扫描和表达式计算 |

`engine.Open` 默认只从文件所在目录内解析相对资源。传入字节时，`engine.Decode` 和 `engine.ParseMarkdown` 可通过 `Options.ReadAsset` 接入自己的资源库。网络图片由用户点击加载。大文件可使用下文的渐进阅读接口。

Mermaid 使用 `pele-go` 的解析、布局和光栅化，按浅深色分别缓存结果。可单独调用 `engine.Mermaid(source, dark)` 获取可缩放的 `*document.Picture`。代码块支持预览和源码切换，语法错误时保留源码供检查。

## 长文与多光标

`engine.OpenProgressive(path)` 适用于本地阅读器。`engine.ProgressiveMarkdown(name, source, options)` 接收内存中的 Markdown。与 `Open` 一样，打开文件先读取完整字节快照。达到 4 MiB 时在 256 KiB 之后寻找空行分隔的 ATX 标题，避开代码围栏、数学和 HTML 块。存在跨段链接定义、脚注定义或缺少安全边界时，保留整篇解析。

首次调用返回的 `File.Page` 可能只有开头部分。挂载 `file.View()` 启动后台分段解析，已挂载块保留编辑和选择。多个视图共享加载器，最后一个视图卸载时取消，重新打开时接着加载。可调用 `file.Complete()` 检查状态。需要完整导出时，用 `Open`、`Decode` 或在视图外调用 `file.Finish(ctx)`。不要把未加载完整的前缀当作完整笔记写回。

阅读器对至少 512 个顶层块的页面默认虚拟化正文和大纲。`ReaderOptions.Virtualize` 可提前启用。正文目录和页面内部链接在虚拟化时通过块身份定位。

`document.MarkdownEditor(value)` 绑定 Markdown 源码。需要自定义缓冲区、命令或字体时，使用 `document.MultiEditor(state, onChange)`，其中 `state` 是 MyGo 原生 `editor.State`，`onChange` 收到提交后的只读文本快照。应用端将连续的文本块交给同一个编辑器，表格、画板等结构块保留各自的交互。

| 操作 | macOS |
| --- | --- |
| 增减光标、矩形选择 | Option 单击、Option Shift 拖动 |
| 选择下一处、全部匹配 | ⌘D、⌘⇧L |
| 按行拆分选区 | ⌥⇧I |
| 向上、下增加光标 | ⌘⌥↑、⌘⌥↓ |
| 返回 PhiloMD 块编辑 | Esc 或「完成」 |

## 表格、数据库和画板

- `document.Table` 支持区域复制、剪切和粘贴，行列插入、移动与调整宽度，合并、拆分、对齐、底色和行内格式。拖动选区角点可向四个方向填充。数字序列默认延续，按住 Option 只复制。独立表格通过 `FitWidth` 适应容器，手动调整后保留列宽。使用 `Data` 和 `TableFromData` 保存、还原格式与合并区域。
- `database.Table` 支持按显示次序批量粘贴、记录复制和删除、视图新建与复制、字段转换、筛选条件的「同时满足」与「满足任一」、排序、分组和冻结。粘贴先校验可写字段，失败时不写入任何单元格。向下拖动数字或日期序列可延续规律。选中多个数字可看求和、平均值与计数。公式可写成 `[数量] * [单价]`。表格与数据库均支持数据撤销、重做。
- `board.Shape.Pen` 保存线宽、线型、平滑度、粗糙度和填充，`Pressures` 保存压感，空数组启用模拟压力。墨迹几何基于 Quiet 的 `crates/core/src/board/freehand.rs`，署名和许可见 [LICENSE-ink](../board/LICENSE-ink)。

## 样例与验证

用 `go test ./engine/...` 运行解析、渲染、目录跳转和错误路径测试。四个可直接打开的样本在 [sample](sample/) 中，SQLite 样本由同目录的 SQL 构建。运行 `go generate ./engine/sample` 可使用 sqlite3 重新生成。

本轮对照 Quiet 0.2.16 的本地源码 `1809f7a2`。目录布局来自 `src/editor/catalogue.rs` 和 `src/editor/toc.rs`，排版来自 `assets/themes/`，文件契约来自 `crates/core/src/`。两套 gallery 的「文件渲染」分组使用这些真实样本。
