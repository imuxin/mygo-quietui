// Package sample builds editable Chinese document examples from ordinary public document components.
package sample

import (
	"embed"
	"fmt"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	doc "github.com/imuxin/mygo-quietui/document"
)

//go:embed *.jpg *.mp4 *.pdf *.png
var media embed.FS

// Chapter identifies one of the gallery's live documents.
type Chapter struct{ ID, Title string }

func Chapters() []Chapter {
	return []Chapter{
		{"doc-writing", "书写与列表"}, {"doc-outline", "九级标题与折叠"}, {"doc-inline", "行内样式与互动"}, {"doc-table", "表格与单元格"}, {"doc-code", "代码与公式"}, {"doc-columns", "分栏与引用"}, {"doc-media", "封面、图片与附件"}, {"doc-embeds", "子页面与嵌入"},
	}
}

type assets struct {
	cover, photo, pdfPage *mygo.Bitmap
	pdf, video            []byte
}

var loadAssets = sync.OnceValue(func() assets {
	read := func(name string) []byte {
		b, err := media.ReadFile(name)
		if err != nil {
			panic(err)
		}
		return b
	}
	bitmap := func(name string) *mygo.Bitmap {
		b, err := mygo.DecodeBitmap(read(name))
		if err != nil {
			panic(err)
		}
		return b
	}
	return assets{cover: bitmap("aurora-3.jpg"), photo: bitmap("landscape-2.jpg"), pdfPage: bitmap("cheatsheet-page.png"), pdf: read("quiet-md-cheatsheet.pdf"), video: read("landscape-pan.mp4")}
})

// Pages returns a fresh, independently editable library. A template button adds child pages to it.
// open navigates to a page ID and may be nil in a standalone preview.
func Pages(now time.Time, embeds *doc.EmbedViews, open func(string)) map[string]*doc.Page {
	a := loadAssets()
	pdf := &doc.File{Name: "quiet-md-cheatsheet.pdf", Source: "assets/guides/quiet-md-cheatsheet.pdf", MIME: "application/pdf", Data: a.pdf, Poster: a.pdfPage}
	pages := map[string]*doc.Page{}
	for _, chapter := range Chapters() {
		pages[chapter.ID] = &doc.Page{Title: doc.Plain(chapter.Title), OpenDocument: open, Embeds: embeds}
	}
	pages["doc-writing"].Blocks = writing()
	pages["doc-outline"].Blocks = outline()
	pages["doc-table"].Blocks = tables()
	pages["doc-columns"].Blocks = columns()
	pages["doc-code"].Blocks = codeAndMath()
	p := pages["doc-media"]
	p.Title = doc.Plain("图片、附件与封面")
	p.Cover = &doc.Picture{Source: "covers/aurora-3.jpg", Bitmap: a.cover, Alt: "蓝紫色极光封面", Height: 116, OffsetY: .45}
	p.Blocks = mediaBlocks(a, pdf)
	p = pages["doc-inline"]
	p.Icon = "📌"
	rem := &doc.Reminder{At: now.AddDate(0, 0, 3).Truncate(time.Hour), NotifyAt: now.AddDate(0, 0, 3).Truncate(time.Hour).Add(-30 * time.Minute)}
	children := &doc.SubPageList{Title: "会议记录"}
	follow := doc.Button{Label: "关注本页", Action: doc.FollowPage}
	follow.Activate = func() {
		if follow.Label == "关注本页" {
			follow.Label = "已关注"
		} else {
			follow.Label = "关注本页"
		}
	}
	newMemo := doc.Button{Label: "从模板新建会议记录", Action: doc.DuplicatePage, Activate: func() {
		n := len(children.Pages) + 1
		id := fmt.Sprintf("memo-%d", n)
		title := fmt.Sprintf("会议记录 · %d", n)
		pages[id] = &doc.Page{Title: doc.Plain(title), OpenDocument: open, Blocks: doc.Blocks{doc.H(2, "讨论事项"), doc.P("双击这一段，记下讨论的结论。"), doc.H(2, "行动项"), doc.Line(&doc.Todo{}, "整理会议纪要")}}
		children.Pages = append(children.Pages, doc.ChildPage{ID: id, Title: title, Icon: "📝"})
		if open != nil {
			open(id)
		}
	}}
	p.Blocks = doc.Blocks{
		doc.H(2, "文字样式"), doc.Rich(doc.Run{Text: "选择 "}, doc.Run{Text: "要点", Marks: doc.Marks{Bold: true, Underline: true}}, doc.Run{Text: "，把 "}, doc.Run{Text: "旁注", Marks: doc.Marks{Italic: true}}, doc.Run{Text: " 留在行间，再划掉 "}, doc.Run{Text: "旧版本", Marks: doc.Marks{Italic: true, Strike: true}}, doc.Run{Text: "。"}),
		doc.Rich(doc.Run{Text: "写作中可用 "}, doc.Run{Text: "进展顺利", Marks: doc.Marks{Color: s.Hex("#148657"), Background: s.RGBA(60, 179, 111, .16)}}, doc.Run{Text: " 和 "}, doc.Run{Text: "待确认", Marks: doc.Marks{Background: s.RGBA(248, 193, 64, .34)}}, doc.Run{Text: " 标记状态。\n在文件名 "}, doc.Run{Text: "meeting.md", Marks: doc.Marks{Code: true}}, doc.Run{Text: " 上使用行内代码。"}),
		doc.H(2, "引用、附件与提醒"), doc.Rich(doc.Run{Text: "请 "}, doc.Run{Object: doc.OtherInline{Tag: "cite", XML: `<cite type="user" user-id="ou_lin">小林</cite>`, Label: "@小林"}}, doc.Run{Text: " 在 "}, doc.Run{Object: rem}, doc.Run{Text: " 前校对 "}, doc.Run{Object: doc.DocLink{ID: "doc-writing", Title: "书写与列表"}}, doc.Run{Text: "。"}),
		doc.Rich(doc.Run{Text: "全天截止日期 "}, doc.Run{Object: &doc.Reminder{At: now.AddDate(0, 1, 0), WholeDay: true}}, doc.Run{Text: "。附件 "}, doc.Run{Object: pdf}, doc.Run{Text: " 可在段落中展开。"}),
		doc.H(2, "链接与按钮"), doc.Rich(doc.Run{Text: "阅读 "}, doc.Run{Text: "Quiet 的项目说明", Marks: doc.Marks{Link: "https://github.com/s1dashu/quiet-md"}}, doc.Run{Text: "，或直接 "}, doc.Run{Object: doc.Button{Action: doc.OpenLink, Label: "打开 Quiet", Source: "https://quiet.md"}}, doc.Run{Text: "。"}),
		doc.Rich(doc.Run{Object: newMemo}, doc.Run{Text: "　"}, doc.Run{Object: &follow}), doc.New(children),
		doc.H(2, "评审倒计时"), doc.New(&doc.Countdown{End: now.Add(48*time.Hour + 37*time.Minute + 12*time.Second), Duration: 48*time.Hour + 37*time.Minute + 12*time.Second}),
	}
	pages["doc-embeds"].Blocks = doc.Blocks{
		doc.H(2, "想法与计划"), doc.New(doc.Board{Source: "想法与计划.excalidraw", Name: "想法与计划", Height: 300}),
		doc.H(2, "阅读记录"), doc.New(doc.DataTable{Source: "assets/guides/tables/reading-week-zh.sqlite", Name: "本周阅读", View: "全部", Height: 300}),
		doc.H(2, "关联的子页面"), doc.New(doc.SubPageList{Title: "写作指南", Pages: []doc.ChildPage{{ID: "doc-writing", Title: "书写与列表", Icon: "📝"}, {ID: "doc-table", Title: "表格与单元格", Icon: "📊"}, {ID: "doc-media", Title: "图片、附件与封面", Icon: "🏞️"}}}),
		doc.H(2, "扩展块原文"), doc.New(doc.Raw{Tag: "bookmark", XML: `<bookmark href="https://quiet.md" title="Quiet"/>`}), doc.New(doc.Raw{Tag: "sheet", XML: `<sheet token="示例表单"/>`}),
	}
	return pages
}

func writing() doc.Blocks {
	fold := doc.Line(doc.Bullet{}, "参考笔记", doc.Line(doc.Bullet{}, "记录每一段的萃取时间"), doc.Line(doc.Bullet{}, "同一套参数，换一款豆子比较"))
	fold.Folded = true
	return doc.Blocks{
		doc.Rich(doc.Run{Text: "双击正文修改文字。将指针移到块左侧，拖动手柄调整顺序，使用三角形收起章节或子项。"}),
		doc.H(1, "周五的评审会"), doc.Rich(doc.Run{Text: "把 "}, doc.Run{Text: "已达成的共识", Marks: doc.Marks{Bold: true}}, doc.Run{Text: " 写在一起，再把需要跟进的事项拆成任务。"}),
		doc.Line(&doc.Todo{Done: true}, "确定发布日期"), doc.Line(&doc.Todo{}, "准备发布", doc.Line(&doc.Todo{Done: true}, "撰写更新说明"), doc.Line(&doc.Todo{}, "截取界面截图")),
		doc.New(doc.Callout{Emoji: "💡", Fill: s.RGBA(80, 148, 230, .12), Border: s.RGBA(80, 148, 230, .3)}, doc.Rich(doc.Run{Text: "评审约定　", Marks: doc.Marks{Bold: true}}, doc.Run{Text: "每次只讨论一个问题，把行动项交给具体的人。"})),
		doc.H(2, "无序列表"), doc.Line(doc.Bullet{}, "出行打包", doc.Line(doc.Bullet{}, "证件", doc.Line(doc.Bullet{}, "护照"), doc.Line(doc.Bullet{}, "行程预订单")), doc.Line(doc.Bullet{}, "充电器与转换插头")), fold,
		doc.H(2, "有序列表"), doc.Line(doc.Ordered{}, "准备材料", doc.Line(doc.Ordered{}, "15 克中细研磨的咖啡粉"), doc.Line(doc.Ordered{}, "250 毫升热水")), doc.Line(doc.Ordered{}, "先注入少量热水，等待 30 秒"), doc.Line(doc.Ordered{Start: 5}, "移开滤杯，摇匀咖啡"), doc.Line(doc.Ordered{}, "倒入温热的杯子"),
		doc.New(doc.Divider{}), doc.New(doc.Quote{}, doc.P("先保证稳定性，再增加新功能。"), doc.Line(doc.Bullet{}, "每周五回顾本周的改动。")),
	}
}
func outline() doc.Blocks {
	out := doc.Blocks{doc.P("一级至九级标题使用同一套章节结构。折叠任一标题，会收起直到同级或更高标题之前的内容。")}
	levels := []string{"研究计划", "实地观察", "访谈提纲", "访问对象", "筛选条件", "访谈环境", "记录方式", "引用规则", "匿名处理"}
	for i, title := range levels {
		out = append(out, doc.Line(doc.Heading{Level: i + 1, AutoNumber: true}, title))
	}
	folded := doc.H(2, "已归档的访谈")
	folded.Folded = true
	out = append(out, folded, doc.P("旧访谈资料仍在这里。"), doc.H(2, "下一轮"), doc.Line(doc.Text{}, "父段落", doc.Line(doc.Text{}, "缩进的子段落", doc.P("第三层的观察记录"))))
	center := doc.P("三组访谈均已结束")
	center.Align = s.Center
	right := doc.P("记录人　小周")
	right.Align = s.End
	right.Background = s.RGBA(80, 148, 230, .12)
	return append(out, center, right)
}
