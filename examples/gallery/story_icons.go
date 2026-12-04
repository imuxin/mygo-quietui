package main

import (
	"fmt"
	"slices"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
)

type iconCaption struct {
	name  icon.Name
	label string
}

type iconShelf struct {
	section, prefix string
	icons           []iconCaption
}

type galleryIcon struct {
	iconCaption
	section, keywords string
}

type iconBrowser struct {
	query, section string
	page           int
	selected       icon.Name
}

const allIconSections = "全部分类"

func iconStories() []story {
	var catalog []galleryIcon
	sections := []string{allIconSections}
	for _, shelf := range iconShelves() {
		sections = append(sections, shelf.section)
		for _, item := range shelf.icons {
			item.name = icon.Name(shelf.prefix) + item.name
			catalog = append(catalog, galleryIcon{item, shelf.section, string(item.name) + " " + item.label + " " + shelf.section})
		}
	}
	return []story{{ID: "icons.catalog", Group: "图标", Title: "图标浏览器", Draw: func(c *mygo.Context) {
		root := mygo.Column(c.Key("icons.catalog")).FillWidth().Gap(14)
		browser := mygo.Local(c.Root(), "icons.browser", func() iconBrowser { return iconBrowser{section: allIconSections} })
		root.Children(func() { browser.draw(c, catalog, sections) })
	}}}
}

func (b *iconBrowser) draw(c *mygo.Context, catalog []galleryIcon, sections []string) {
	const perPage = 18
	colors := theme.Current(c).Colors
	mygo.Row(c).Wrap().Gap(8).AlignItems(mygo.Center).Children(func() {
		search := mygo.SearchField(c.Key("icons.search"), &b.query).Width(224).Label("搜索图标").Placeholder("搜索中文名称或英文标识")
		section := mygo.Select(c.Key("icons.category"), &b.section, sections).Width(152).Label("图标分类")
		if search.Changed() || section.Changed() {
			b.page = 0
		}
	})
	found := b.filter(catalog)
	if len(found) == 0 {
		mygo.Text(c.Key("icons.status"), "没有找到匹配的图标").Role(mygo.RoleStatus).TextColor(theme.Color(colors.MutedForeground))
		return
	}
	pages := (len(found) + perPage - 1) / perPage
	b.page = min(b.page, pages-1)
	mygo.Row(c).Wrap().Gap(8).AlignItems(mygo.Center).Children(func() {
		mygo.Text(c.Key("icons.status"), fmt.Sprintf("共 %d 项 · 第 %d / %d 页", len(found), b.page+1, pages)).
			Role(mygo.RoleStatus).Grow(1).TextColor(theme.Color(colors.MutedForeground))
		mygo.Button(c.Key("icons.prev"), "上一页").Disabled(b.page == 0).OnClick(func() { b.page-- })
		mygo.Button(c.Key("icons.next"), "下一页").Disabled(b.page+1 == pages).OnClick(func() { b.page++ })
	})
	visible := found[b.page*perPage : min((b.page+1)*perPage, len(found))]
	active := visible[0]
	for _, item := range visible {
		if item.name == b.selected {
			active = item
			break
		}
	}
	b.selected = active.name
	drawIconPreview(c, active)
	mygo.RadioGroup(c.Key("icons.grid"), func() {
		for len(visible) > 0 {
			section := visible[0].section
			end := slices.IndexFunc(visible, func(item galleryIcon) bool { return item.section != section })
			if end < 0 {
				end = len(visible)
			}
			mygo.Text(c, section).Role(mygo.RoleHeading).Level(3).FontWeight(600).TextColor(theme.Color(colors.Foreground))
			mygo.Row(c).Wrap().Gap(6).Children(func() {
				for _, item := range visible[:end] {
					b.tile(c, item)
				}
			})
			visible = visible[end:]
		}
	}).Label("图标列表").Gap(8)
}

func (b *iconBrowser) filter(catalog []galleryIcon) []galleryIcon {
	words := strings.Fields(strings.ToLower(b.query))
	if len(words) == 0 && b.section == allIconSections {
		return catalog
	}
	var found []galleryIcon
	for _, item := range catalog {
		if b.section != allIconSections && b.section != item.section {
			continue
		}
		if !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(item.keywords, word) }) {
			found = append(found, item)
		}
	}
	return found
}

func drawIconPreview(c *mygo.Context, item galleryIcon) {
	colors := theme.Current(c).Colors
	ink, muted := theme.Color(colors.Foreground), theme.Color(colors.MutedForeground)
	mygo.Row(c.Key("icons.preview")).Role(mygo.RoleRegion).Label("图标预览").Wrap().Gap(16).AlignItems(mygo.Center).
		Padding(12, 16).Radius(10).Background(theme.Color(colors.Card)).Border(1, theme.Color(colors.Border)).Children(func() {
		mygo.Column(c).Grow(1).MinWidth(130).Gap(3).Children(func() {
			mygo.Text(c, item.label).FontWeight(600).FontSize(16).TextColor(ink)
			mygo.Text(c, string(item.name)).FontSize(12).TextColor(muted)
		})
		for _, size := range []int{12, 16, 18, 32} {
			mygo.Column(c).AlignItems(mygo.Center).Gap(3).Children(func() {
				mygo.Box(c).Size(36, 32).Center().Children(func() {
					icon.Glyph(c, item.name, float32(size), ink).Label(fmt.Sprintf("%s，%d 像素", item.label, size))
				})
				mygo.Text(c, fmt.Sprintf("%d px", size)).FontSize(10).TextColor(muted).AccessHidden(true)
			})
		}
	})
}

func (b *iconBrowser) tile(c *mygo.Context, item galleryIcon) {
	colors := theme.Current(c).Colors
	ink, muted := theme.Color(colors.Foreground), theme.Color(colors.MutedForeground)
	name := string(item.name)
	tile := mygo.RadioBase(c.Key("icons.item."+name), &b.selected, item.name).Label(item.label+" · "+name).
		Column().Center().Size(122, 78).Gap(3).Padding(4).Radius(7).Cursor(mygo.CursorPointer).Tooltip(name)
	switch {
	case tile.FocusVisible():
		tile.Background(theme.Color(colors.Accent)).Border(2, theme.Color(colors.Ring))
		ink = theme.Color(colors.AccentForeground)
	case b.selected == item.name:
		tile.Background(theme.Color(colors.Accent)).Border(1, theme.Color(colors.Ring))
		ink = theme.Color(colors.AccentForeground)
	case tile.Hovered():
		tile.Background(theme.Color(colors.RaisedHover))
	default:
		tile.Background(theme.Color(colors.Card)).Border(1, theme.Color(colors.Border))
	}
	tile.Children(func() {
		icon.Glyph(c, item.name, 22, ink)
		mygo.Text(c, item.label).FontSize(12).TextColor(ink).MaxLines(1).AccessHidden(true)
		mygo.Text(c, strings.TrimPrefix(name, "excalidraw/")).FontSize(10).TextColor(muted).
			AlignSelf(mygo.Stretch).TextAlign(mygo.Center).MaxLines(1).AccessHidden(true)
	})
}

func iconShelves() []iconShelf {
	return []iconShelf{
		{"导航与外观", "", []iconCaption{
			{"sidebar", "侧边栏"}, {"folder", "文件夹"}, {"folder-open", "打开的文件夹"}, {"document", "文档"},
			{"search", "搜索"}, {"plus", "添加"}, {"more", "更多操作"}, {"menu", "菜单"},
			{"chevron-down", "向下展开"}, {"chevron-right", "向右展开"}, {"chevron-left", "向左返回"}, {"chevron-up", "向上收起"},
			{"grid", "网格"}, {"list", "列表"}, {"layout", "布局"}, {"settings", "设置"}, {"moon", "深色模式"}, {"sun", "浅色模式"},
			{"sliders", "调节"}, {"grip", "拖动手柄"}, {"home", "主页"}, {"home-filled", "当前主页"}, {"globe", "语言"},
			{"arrow-left", "后退"}, {"arrow-right", "前进"}, {"caret-down", "下拉"}, {"caret-up", "收起"}, {"disclosure", "展开指示"},
			{"triangle-down", "向下三角"}, {"triangle-right", "向右三角"}, {"tree-triangle", "目录树展开"}, {"ellipsis", "省略号"},
			{"catalogue-list", "文档目录"}, {"catalogue-collapse", "收起目录"}, {"view-card", "卡片视图"}, {"view-grid", "网格视图"},
			{"layout-grid", "平铺布局"}, {"view-list", "列表视图"}, {"view-preview", "预览视图"}, {"view-settings", "视图设置"},
			{"view-text", "文本视图"}, {"settings-gear", "设置齿轮"}, {"keyboard", "键盘快捷键"}, {"user", "用户"},
		}},
		{"操作与菜单", "", []iconCaption{
			{"check", "确认"}, {"close", "关闭"}, {"copy", "复制"}, {"bookmark", "书签"}, {"filter", "筛选"}, {"sort-down", "降序排列"},
			{"batch", "批量选择"}, {"search-clear", "清除搜索"}, {"text-search", "查找文本"}, {"replace", "替换"}, {"minus", "减少"},
			{"square-plus", "新建项目"}, {"bin", "回收站"}, {"trash-2", "删除"}, {"scissors", "剪切"}, {"arrow-undo", "撤销操作"},
			{"arrow-redo", "重做操作"}, {"undo", "撤销"}, {"redo", "重做"}, {"history", "历史记录"}, {"restore", "恢复历史"},
			{"pin", "固定"}, {"pin-filled", "已固定"}, {"pin-off", "取消固定"}, {"star", "收藏"}, {"grip-vertical", "纵向拖动手柄"},
			{"circle-check", "成功"}, {"circle-help", "帮助"}, {"circle-question", "问题"}, {"info", "信息"}, {"info-mark", "信息标记"},
			{"circle-filled", "实心圆点"}, {"spinner", "正在加载"}, {"octagon-x", "停止操作"}, {"x", "叉号"}, {"eye", "查看"}, {"eye-open", "显示"},
		}},
		{"文件与资料", "", []iconCaption{
			{"doc", "文稿"}, {"doc-md", "Markdown 文档"}, {"file-text", "文本文件"}, {"doc-blocks", "块文档"}, {"doc-info", "文档信息"},
			{"doc-blue", "文档底图"}, {"doc-blue-lines", "文档文字图层"}, {"folder-plus", "新建文件夹"}, {"folder-input", "移入文件夹"},
			{"import", "导入"}, {"export", "导出"}, {"upload", "上传"}, {"download", "下载"}, {"printer", "打印"},
			{"file-page", "空白文件"}, {"file-fold", "文件折角"}, {"file-g-audio", "音频文件"}, {"file-g-code", "代码文件"},
			{"file-g-excel", "电子表格文件"}, {"file-g-image", "图片文件"}, {"file-g-pdf", "PDF 文件"}, {"file-g-ppt", "演示文稿"},
			{"file-g-text", "纯文本文件"}, {"file-g-video", "视频文件"}, {"file-g-word", "文字处理文件"}, {"file-g-zip", "压缩文件"},
		}},
		{"新建类型", "kind-", []iconCaption{
			{"doc", "文档"}, {"markdown", "Markdown"}, {"datatable", "数据库"}, {"board", "画板"}, {"folder", "文件夹"},
		}},
		{"文档块", "", []iconCaption{
			{"paragraph", "正文段落"}, {"heading-1", "一级标题"}, {"heading-2", "二级标题"}, {"heading-3", "三级标题"},
			{"heading-4", "四级标题"}, {"heading-5", "五级标题"}, {"heading-6", "六级标题"}, {"list-ordered", "有序列表"},
			{"list-todo", "任务列表"}, {"list-tree", "树状列表"}, {"todo", "待办任务"}, {"todo-check", "完成任务"},
			{"code", "代码"}, {"braces", "代码块"}, {"code-fold-down", "展开代码"}, {"code-fold-right", "折叠代码"},
			{"quote", "引用"}, {"callout", "高亮块"}, {"divider", "分隔线"}, {"link", "链接"}, {"unlink", "取消链接"},
			{"image", "图片"}, {"image-broken", "损坏的图片"}, {"image-reset", "还原图片"}, {"paperclip", "附件"},
			{"columns-2", "分栏"}, {"sigma", "数学公式"}, {"equation-error", "公式错误"}, {"button", "按钮"}, {"button-link", "按钮链接"},
			{"alarm-clock", "闹钟提醒"}, {"timer", "倒计时"}, {"calendar", "日历"}, {"reminder", "日期提醒"}, {"reminder-filled", "已设提醒"},
		}},
		{"文字排版", "", []iconCaption{
			{"type", "文字"}, {"bold", "加粗"}, {"italic", "斜体"}, {"underline", "下划线"}, {"strikethrough", "删除线"},
			{"align-left", "左对齐"}, {"align-center", "居中对齐"}, {"align-right", "右对齐"}, {"indent-align", "缩进和对齐"},
			{"indent-decrease", "减少缩进"}, {"indent-increase", "增加缩进"}, {"paragraph-focus", "段落聚焦"}, {"wrap-text", "自动换行"},
			{"baseline", "文字颜色"}, {"swatch-none", "清除颜色"}, {"caption", "图注"}, {"page-width", "页面宽度"},
		}},
		{"数据表", "", []iconCaption{
			{"database", "数据库"}, {"doc-table", "数据表文档"}, {"table", "表格"}, {"table-import", "导入 CSV 表格"},
			{"ft-text", "文本字段"}, {"ft-number", "数字字段"}, {"ft-date", "日期字段"}, {"ft-select", "单选字段"},
			{"ft-multi", "多选字段"}, {"ft-check", "复选字段"}, {"ft-person", "人员字段"}, {"ft-attach", "附件字段"},
			{"ft-link", "链接字段"}, {"ft-lock", "锁定字段"}, {"row-add", "添加行"}, {"column-add", "添加列"},
			{"merge-cells", "合并单元格"}, {"split-cells", "拆分单元格"}, {"header-row", "标题行"}, {"header-col", "标题列"},
			{"distribute-cols", "平均分布列"}, {"valign-top", "顶端对齐"}, {"valign-middle", "垂直居中"}, {"valign-bottom", "底端对齐"},
		}},
		{"画板工具", "", []iconCaption{
			{"board", "画板文档"}, {"whiteboard", "白板"}, {"pointer", "选择指针"}, {"hand", "平移画布"}, {"lasso", "套索"},
			{"eraser", "橡皮擦"}, {"frame", "画框"}, {"shape-circle", "圆形工具"}, {"shape-square", "矩形工具"}, {"diamond", "菱形工具"},
			{"shape-line", "直线工具"}, {"sticky-note", "便签"}, {"pen-line", "画笔"}, {"palette", "调色板"}, {"layer-front", "置于顶层"},
			{"move", "移动"}, {"lock", "锁定"}, {"lock-open", "解锁"}, {"crop", "裁剪"}, {"one-to-one", "原始比例"},
			{"zoom-in", "放大"}, {"zoom-out", "缩小"}, {"expand", "展开视图"}, {"fit-page", "适合页面"}, {"maximize", "最大化"}, {"rotate-ccw-square", "逆时针旋转"},
		}},
		{"媒体与表情", "", []iconCaption{
			{"play", "播放"}, {"pause", "暂停"}, {"previous", "上一项"}, {"next", "下一项"}, {"circle-play", "播放媒体"},
			{"play-filled", "实心播放"}, {"pause-filled", "实心暂停"}, {"shuffle", "随机播放"}, {"volume-2", "音量"}, {"volume-x", "静音"},
			{"smile", "表情"}, {"smile-plus", "添加表情"}, {"emoji-frequent", "常用表情"}, {"emoji-people", "人物表情"},
			{"emoji-nature", "自然表情"}, {"emoji-foods", "食物表情"}, {"emoji-activity", "活动表情"}, {"emoji-places", "地点表情"},
			{"emoji-objects", "物件表情"}, {"emoji-symbols", "符号表情"},
		}},
		{"画板形状与命令", "excalidraw/", []iconCaption{
			{"selection", "选择对象"}, {"selection-filled", "已选指针"}, {"hand", "抓手"}, {"lasso", "套索选择"}, {"freedraw", "自由绘制"},
			{"rectangle", "矩形轮廓"}, {"rectangle-filled", "实心矩形"}, {"ellipse", "椭圆轮廓"}, {"ellipse-filled", "实心椭圆"},
			{"diamond", "菱形轮廓"}, {"diamond-filled", "实心菱形"}, {"line", "线段"}, {"line-filled", "已选线段"}, {"line-editor", "线段控制点"},
			{"slash", "斜线"}, {"text", "添加文字"}, {"image", "插入图片"}, {"sticky-note", "添加便签"}, {"frame", "创建画框"},
			{"eraser", "擦除"}, {"crop", "裁剪图片"}, {"duplicate", "创建副本"}, {"locked", "对象已锁定"}, {"unlocked", "对象已解锁"},
			{"search", "搜索画板"}, {"close", "关闭面板"}, {"dots", "更多画板操作"}, {"hamburger", "画板菜单"}, {"help", "画板帮助"},
			{"undo", "撤销绘制"}, {"redo", "重做绘制"}, {"trash", "删除对象"}, {"zoom-in", "放大画布"}, {"zoom-out", "缩小画布"},
			{"collapse-up", "收起面板"}, {"collapse-down", "展开面板"},
		}},
		{"画板排列与文字", "excalidraw/", []iconCaption{
			{"align-left", "对象左对齐"}, {"align-right", "对象右对齐"}, {"align-top", "对象顶对齐"}, {"align-bottom", "对象底对齐"},
			{"center-horizontally", "对象水平居中"}, {"center-vertically", "对象垂直居中"}, {"distribute-horizontally", "水平等距分布"}, {"distribute-vertically", "垂直等距分布"},
			{"bring-forward", "上移一层"}, {"bring-to-front", "置于最前"}, {"send-backward", "下移一层"}, {"send-to-back", "置于最后"},
			{"group", "组合对象"}, {"ungroup", "取消组合"}, {"font-family-normal", "常规字体"}, {"font-family-heading", "标题字体"}, {"font-family-code", "代码字体"},
			{"font-size-small", "小字号"}, {"font-size-medium", "中字号"}, {"font-size-large", "大字号"}, {"font-size-extra-large", "特大字号"},
			{"text-align-left", "文本左对齐"}, {"text-align-center", "文本居中"}, {"text-align-right", "文本右对齐"},
			{"text-align-top", "文本顶端对齐"}, {"text-align-middle", "文本垂直居中"}, {"text-align-bottom", "文本底端对齐"},
		}},
		{"画板笔触与填充", "excalidraw/", []iconCaption{
			{"stroke-width-base", "细线"}, {"stroke-width-bold", "粗线"}, {"stroke-width-extra-bold", "特粗线"},
			{"stroke-style-dashed", "虚线"}, {"stroke-style-dotted", "点线"}, {"edge-round", "圆角"}, {"edge-sharp", "直角"},
			{"fill-solid", "纯色填充"}, {"fill-hachure", "单向排线"}, {"fill-cross-hatch", "交叉排线"}, {"fill-zigzag", "折线填充"},
			{"sloppiness-architect", "规整笔迹"}, {"sloppiness-artist", "手绘笔迹"}, {"sloppiness-cartoonist", "粗犷笔迹"},
		}},
		{"画板箭头", "excalidraw/", []iconCaption{
			{"arrow", "直箭头"}, {"arrow-filled", "实心箭头"}, {"arrow-elbow", "正交箭头"}, {"arrow-round", "曲线箭头"}, {"arrow-sharp", "折线箭头"},
			{"arrowhead-none", "无箭头端点"}, {"arrowhead-arrow", "开放箭头"}, {"arrowhead-bar", "短横端点"}, {"arrowhead-circle", "实心圆端点"},
			{"arrowhead-circle_outline", "空心圆端点"}, {"arrowhead-diamond", "实心菱形端点"}, {"arrowhead-diamond_outline", "空心菱形端点"},
			{"arrowhead-triangle", "实心三角端点"}, {"arrowhead-triangle_outline", "空心三角端点"}, {"arrowhead-cardinality_one", "关系端点：一"},
			{"arrowhead-cardinality_exactly_one", "关系端点：恰好一"}, {"arrowhead-cardinality_many", "关系端点：多"},
			{"arrowhead-cardinality_one_or_many", "关系端点：一或多"}, {"arrowhead-cardinality_zero_or_one", "关系端点：零或一"},
			{"arrowhead-cardinality_zero_or_many", "关系端点：零或多"},
		}},
	}
}
