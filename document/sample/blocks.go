package sample

import (
	"github.com/egoist/mygo/style"
	doc "github.com/imuxin/mygo-quietui/document"
)

func tables() doc.Blocks {
	t := doc.NewTable(5, 4)
	t.HeaderRows = 1
	for i, w := range []float32{120, 105, 128, 255} {
		t.SetColumnWidth(i, w)
	}
	for i, name := range []string{"阶段", "负责人", "状态", "交付内容"} {
		t.At(0, i).Blocks = doc.Blocks{doc.Rich(doc.Run{Text: name, Marks: doc.Marks{Bold: true}})}
	}
	for i, row := range [][]string{{"设计", "小林", "已完成", ""}, {"", "小周", "进行中", ""}, {"开发", "小陈", "已排期", ""}, {"发布", "等待前序阶段完成", "", "发布说明和截图"}} {
		for j, value := range row {
			t.At(i+1, j).Blocks = doc.Blocks{doc.P(value)}
		}
	}
	t.At(1, 3).Blocks = doc.Blocks{doc.Line(&doc.Todo{Done: true}, "交互设计"), doc.Line(&doc.Todo{Done: true}, "视觉规范")}
	t.At(2, 3).Blocks = doc.Blocks{doc.Line(&doc.Todo{Done: true}, "图标"), doc.Line(&doc.Todo{}, "插画")}
	t.At(3, 3).Blocks = doc.Blocks{doc.Line(doc.Bullet{}, "客户端评审"), doc.Line(doc.Bullet{}, "服务端评审")}
	t.At(1, 2).Background = style.RGBA(65, 182, 125, .16)
	t.At(2, 2).Background = style.RGBA(236, 176, 54, .18)
	t.At(3, 2).Background = style.RGBA(73, 135, 221, .15)
	t.Merge(1, 0, 2, 0)
	t.At(1, 0).Vertical = style.Center
	t.Merge(4, 1, 4, 2)
	t.At(4, 1).Blocks[0].Align = style.Center
	t.ClearSelection()
	mixed := doc.NewTable(3, 2)
	mixed.SetColumnWidth(0, 150)
	mixed.SetColumnWidth(1, 450)
	mixed.HeaderColumn = true
	mixed.At(0, 0).Blocks = doc.Blocks{doc.P("构建脚本")}
	mixed.At(0, 1).Blocks = doc.Blocks{doc.New(&doc.Code{Language: "bash", Source: "go build ./...\ngo test ./...", Caption: "本地验证", Wrap: true})}
	mixed.At(1, 0).Blocks = doc.Blocks{doc.P("计算公式")}
	mixed.At(1, 1).Blocks = doc.Blocks{doc.Rich(doc.Run{Text: "面积 "}, doc.Run{Object: doc.Equation(`S = \pi r^2`)})}
	mixed.At(2, 0).Blocks = doc.Blocks{doc.P("提交材料")}
	mixed.At(2, 1).Blocks = doc.Blocks{doc.P("设计评审记录"), doc.Line(doc.Bullet{}, "工程方案", doc.Line(doc.Bullet{}, "接口定义"))}
	return doc.Blocks{doc.P("拖动或按住 Shift 点选一片单元格。双击或按回车编辑内容，用方向键移动选区。"), doc.H(2, "项目进度一览"), doc.New(t), doc.H(2, "单元格里的文档块"), doc.New(mixed)}
}
func columns() doc.Blocks {
	col := func(ratio float32, children ...*doc.Block) *doc.Block {
		return doc.New(doc.Column{Ratio: ratio}, children...)
	}
	call := func(emoji, title string, fill style.Color, items ...string) *doc.Block {
		children := doc.Blocks{doc.Rich(doc.Run{Text: title, Marks: doc.Marks{Bold: true}})}
		for _, s := range items {
			children = append(children, doc.Line(doc.Bullet{}, s))
		}
		return doc.New(doc.Callout{Emoji: emoji, Fill: fill, Border: fill.Alpha(1.8)}, children...)
	}
	return doc.Blocks{
		doc.H(2, "两栏回顾"), doc.New(doc.Grid{}, col(.5, call("✅", "做得好的地方", style.RGBA(66, 170, 116, .13), "本地文档，离线可用", "材料按章节归档")), col(.5, call("💡", "下次继续改进", style.RGBA(231, 159, 57, .14), "把备份安排到日历", "给发布说明补图"))),
		doc.H(2, "三栏梳理流程"), doc.New(doc.Grid{}, col(1, doc.H(3, "记录"), doc.P("把想法和原始资料记下来。")), col(1, doc.H(3, "整理"), doc.P("将相关页面归在一起。")), col(1, doc.H(3, "回顾"), doc.P("顺着引用，重新翻阅笔记。"))),
		doc.New(doc.Divider{}), doc.H(2, "不同宽度的栏"), doc.New(doc.Grid{}, col(.3, doc.P("项目目标")), col(.7, doc.New(doc.Quote{}, doc.P("让笔记始终掌握在自己手里。"), doc.Line(doc.Bullet{}, "每周五回顾一次")))),
	}
}
func codeAndMath() doc.Blocks {
	code := func(lang, caption, source string, wrap bool) *doc.Block {
		return doc.New(&doc.Code{Language: lang, Caption: caption, Source: source, Wrap: wrap})
	}
	centered := doc.Rich(doc.Run{Object: doc.Equation(`x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}`)})
	centered.Align = style.Center
	return doc.Blocks{
		doc.P("指向代码块，点左上角三角收起或展开。点击名称可以改名，点击源码即可编辑。收起后，指向标题栏仍可查看语言、复制完整源码。"),
		code("python", "word_count.py", "from collections import Counter\n\ndef count_words(text: str):\n    # 统一大小写后再计数\n    return Counter(text.lower().split())", false),
		doc.H(2, "Mermaid 源码"), code("mermaid", "阅读流程", "flowchart LR\n    A[记录想法] --> B{需要行动？}\n    B -->|是| C[创建任务]\n    B -->|否| D[归档]", false), code("mermaid", "评审时序", "sequenceDiagram\n    作者->>编辑: 提交草稿\n    编辑-->>作者: 确认修改", true),
		doc.H(2, "行内公式"), doc.Rich(doc.Run{Text: "直角三角形满足 "}, doc.Run{Object: doc.Equation(`a^2+b^2=c^2`)}, doc.Run{Text: "。半径为 r 的圆，面积为 "}, doc.Run{Object: doc.Equation(`S = \pi r^2`)}, doc.Run{Text: "。"}),
		doc.Rich(doc.Run{Text: "把分数 "}, doc.Run{Object: doc.Equation(`\frac{a}{b}`)}, doc.Run{Text: "、根式 "}, doc.Run{Object: doc.Equation(`\sqrt{x}`)}, doc.Run{Text: " 和下标 "}, doc.Run{Object: doc.Equation(`x_1, x_2, \ldots, x_n`)}, doc.Run{Text: " 放在同一段内。"}), centered,
		doc.H(2, "换行与其他语言"), code("rust", "word_count.rs", "fn words(text: &str) -> usize {\n    text.split_whitespace().count()\n}", false), code("sql", "本周阅读", "SELECT title, finished_at\nFROM books\nWHERE finished = TRUE;", false), code("typescript", "progress.ts", "export const remaining = (total: number, done: number) => Math.max(0, total - done);", true), code("json", "settings.json", "{\n  \"window_size\": [1280, 800],\n  \"sidebar_width\": 284\n}", false), code("plaintext", "保存日志", "09:42:17  资料已经写入磁盘，离线副本将在下一次扫描时加入项目目录。", true),
	}
}
func mediaBlocks(a assets, pdf *doc.File) doc.Blocks {
	full := &doc.Picture{Source: "assets/guides/sample-photo.jpg", Bitmap: a.photo, Alt: "蓝色群山风景", Caption: "Quiet 图库 · 山峦全景", Width: 690}
	crop := *full
	crop.Crop = [4]float32{.25, .1, .75, .9}
	crop.Width = 430
	crop.Caption = "同一张原图的中央区域"
	first, second := doc.New(full), doc.New(&crop)
	first.Align, second.Align = style.Center, style.Center
	return doc.Blocks{
		doc.P("这是 Quiet 指南使用的原图。点击图片可显示角上的缩放手柄，拖动即可等比调整大小。"), first,
		doc.H(2, "裁剪区域"), second, doc.H(2, "附件卡片与预览"), doc.New(pdf),
		doc.New(&doc.File{Name: "周会记录.md", Source: "资料/周会记录.md", MIME: "text/markdown", View: doc.FilePreview, Data: []byte("# 周会记录\n\n- 已完成交互评审\n- 周五前补充界面截图\n- 下一次讨论发布说明")}),
		doc.H(2, "视频"), doc.New(&doc.File{Name: "山峦漫游.mp4", Source: "landscape-pan.mp4", MIME: "video/mp4", Data: a.video, Poster: a.photo, View: doc.FilePreview}),
	}
}
