package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/database"
)

func databaseStories(week *database.Table) []story {
	books, guides := readingListTable(), guideIndexTable()
	journal := readingWeekTable()
	// The guide mentions these books by title. This example links the same four
	// entries by record ID and lets the reader switch between two saved grids.
	journal.Fields = append(journal.Fields, database.Field{Name: "书籍", Kind: database.Link, Relation: books}, database.Field{Name: "作者", Kind: database.Lookup, Via: "书籍", Target: "作者"})
	for i := range journal.Records {
		for _, book := range books.Records {
			if book.Values["书名"] == journal.Records[i].Values["书名"] {
				journal.Records[i].Values["书籍"] = []string{book.ID}
				break
			}
		}
	}
	journal.Views = []database.View{{Name: "全部", Hidden: []string{"日期"}, Order: []string{"书名", "书籍", "作者", "分钟", "状态"}, Frozen: 1}, {Name: "专注阅读", Filters: []database.Filter{{Field: "状态", Op: database.Equals, Value: "专注"}}, Order: []string{"书名", "作者", "分钟", "状态", "日期", "书籍"}, Frozen: 1}}
	var pages []database.Page
	for _, r := range guides.Records {
		if p, ok := r.Values["指南"].(database.Page); ok {
			pages = append(pages, p)
		}
	}
	return []story{
		{ID: "database-grid", Group: "数据库", Title: "阅读清单", Draw: func() { database.Block(books, database.Props{EditColumns: true, Standalone: true, Pages: pages}) }},
		{ID: "database-block", Group: "数据库", Title: "本周阅读", Draw: func() {
			mygo.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				mygo.Text("这一页里就有一张：一张跟着页面走的小表，记着一周的阅读。可以直接在这里编辑，也可以全屏打开。")
				database.Block(week, database.Props{EditColumns: true, View: "全部", Height: 260})
			})
		}},
		{ID: "database-notes", Group: "数据库", Title: "指南目录", Draw: func() { database.Block(guides, database.Props{EditColumns: true, Standalone: true, Pages: pages}) }},
		{ID: "database-lookup", Group: "数据库", Title: "阅读记录与关联书籍", Draw: func() { database.Block(journal, database.Props{EditColumns: true, Standalone: true}) }},
	}
}

// Data transcribed from Quiet's bundled Chinese reading list, weekly reading
// block and guide index, in SQLite _order. Notes carry their opening paragraph.
func readingListTable() *database.Table {
	return &database.Table{
		Name: "阅读清单",
		Fields: []database.Field{
			{Name: "书名", Kind: database.Text},
			{Name: "作者", Kind: database.Text},
			{Name: "状态", Kind: database.SingleSelect, Options: []database.Option{{Name: "未开始", Color: 0}, {Name: "在读", Color: 1}, {Name: "已读完", Color: 2}, {Name: "放弃", Color: 3}}},
			{Name: "类别", Kind: database.MultiSelect, Options: []database.Option{{Name: "心理学", Color: 0}, {Name: "决策", Color: 1}, {Name: "设计", Color: 2}, {Name: "软件", Color: 3}, {Name: "写作", Color: 4}, {Name: "效率", Color: 5}, {Name: "历史", Color: 6}, {Name: "小说", Color: 7}, {Name: "科幻", Color: 8}, {Name: "经典", Color: 9}, {Name: "回忆录", Color: 0}, {Name: "数学", Color: 1}, {Name: "哲学", Color: 2}, {Name: "科学", Color: 3}}},
			{Name: "评分", Kind: database.Rating, Stars: 5},
			{Name: "进度", Kind: database.Progress},
			{Name: "笔记", Kind: database.Text},
			{Name: "开始", Kind: database.Date},
			{Name: "读完", Kind: database.Date},
			{Name: "页数", Kind: database.Number, Style: "thousands"},
			{Name: "剩余页数", Kind: database.Formula, Compute: func(r database.Record) any {
				pages := r.Number("页数")
				return math.Max(pages-math.Round(pages*r.Number("进度")), 0)
			}},
			{Name: "价格", Kind: database.Currency, Precision: 2, Currency: "¥"},
			{Name: "折扣", Kind: database.Number, Style: "percent"},
			{Name: "已购买", Kind: database.Checkbox},
			{Name: "ISBN", Kind: database.Barcode},
			{Name: "维基百科", Kind: database.URL},
			{Name: "购于", Kind: database.Location},
			{Name: "借给", Kind: database.Person, Options: []database.Option{{Name: "小林", Color: 0}, {Name: "阿杰", Color: 1}}},
			{Name: "Email", Kind: database.Email},
			{Name: "电话", Kind: database.Phone},
			{Name: "附件", Kind: database.Attachment},
			{Name: "读书笔记", Kind: database.Note},
			{Name: "编号", Kind: database.AutoNumber},
			{Name: "添加时间", Kind: database.CreatedTime},
			{Name: "最后更新时间", Kind: database.ModifiedTime},
		},
		Views: []database.View{{Name: "全部"}},
		Records: []database.Record{
			{ID: "7859157185738584", Values: map[string]any{
				"书名": "思考，快与慢", "作者": "丹尼尔·卡尼曼", "状态": "已读完",
				"类别": []string{"心理学", "决策"}, "评分": 5, "进度": 1,
				"笔记": "熟悉感很容易被误当成理解：事关重大时，先停一停再做决定。", "开始": "2026-01-04", "读完": "2026-02-10",
				"页数": 424, "价格": 69, "已购买": true,
				"ISBN": "9780374533557", "维基百科": "https://en.wikipedia.org/wiki/Thinking,_Fast_and_Slow", "购于": "上海 · 街角书店",
				"借给": []string{"小林"}, "Email": "lin@example.com", "电话": "+86 100 0000 0134",
				"编号": 1, "添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "2525017803388749", Values: map[string]any{
				"书名": "设计心理学", "作者": "唐纳德·诺曼", "状态": "已读完",
				"类别": []string{"设计"}, "评分": 4, "进度": 1,
				"笔记": "需要贴说明的门，是设计出了问题。", "开始": "2026-02-12", "读完": "2026-03-01",
				"页数": 312, "价格": 59, "折扣": 0.2,
				"已购买": true, "ISBN": "9780465050659", "维基百科": "https://en.wikipedia.org/wiki/The_Design_of_Everyday_Things",
				"购于": "上海 · 街角书店", "附件": []database.File{{Name: "设计心理学摘录.md", Path: ".assets/guides/reading/设计心理学摘录.md"}}, "编号": 2,
				"添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "1937672906661795", Values: map[string]any{
				"书名": "人月神话", "作者": "弗雷德里克·布鲁克斯", "状态": "在读",
				"类别": []string{"软件"}, "进度": 0.35, "笔记": "下一步：读完第二章。",
				"开始": "2026-11-02", "页数": 296, "价格": 69,
				"已购买": true, "ISBN": "9780201835953", "维基百科": "https://en.wikipedia.org/wiki/The_Mythical_Man-Month",
				"编号": 3, "添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "2732975675917037", Values: map[string]any{
				"书名": "卡片笔记写作法", "作者": "申克·阿伦斯", "状态": "未开始",
				"类别": []string{"写作", "效率"}, "页数": 232, "价格": 59,
				"已购买": false, "编号": 4, "添加时间": "2026-11-29 05:16:39.062",
				"最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "2199705984162290", Values: map[string]any{
				"书名": "人类简史", "作者": "尤瓦尔·赫拉利", "状态": "已读完",
				"类别": []string{"历史"}, "评分": 4, "进度": 1,
				"笔记": "共同相信的故事，让陌生人也能合作。", "开始": "2026-03-05", "读完": "2026-04-02",
				"页数": 440, "价格": 68, "折扣": 0.3,
				"已购买": true, "ISBN": "9780062316097", "维基百科": "https://en.wikipedia.org/wiki/Sapiens:_A_Brief_History_of_Humankind",
				"购于": "北京 · 胡同书房", "借给": []string{"阿杰"}, "Email": "jie@example.com",
				"电话": "+86 100 0000 0178", "编号": 5, "添加时间": "2026-11-29 05:16:39.062",
				"最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "2005257216003201", Values: map[string]any{
				"书名": "掌控习惯", "作者": "詹姆斯·克利尔", "状态": "已读完",
				"类别": []string{"效率", "心理学"}, "评分": 3, "进度": 1,
				"笔记": "让习惯显而易见、有吸引力、简便易行、令人愉悦。", "开始": "2026-04-06", "读完": "2026-04-20",
				"页数": 264, "价格": 58, "已购买": true,
				"ISBN": "9780735211292", "购于": "北京 · 胡同书房", "编号": 6,
				"添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "5699256517227668", Values: map[string]any{
				"书名": "深度工作", "作者": "卡尔·纽波特", "状态": "在读",
				"类别": []string{"效率"}, "进度": 0.6, "笔记": "每周留两个上午专心做事。",
				"开始": "2026-10-18", "页数": 240, "价格": 49,
				"折扣": 0.15, "已购买": true, "ISBN": "9781455586691",
				"编号": 7, "添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "5173976239040662", Values: map[string]any{
				"书名": "程序员修炼之道", "作者": "戴维·托马斯、安德鲁·亨特", "状态": "在读",
				"类别": []string{"软件"}, "进度": 0.2, "开始": "2026-11-10",
				"页数": 336, "价格": 89, "已购买": true,
				"ISBN": "9780135957059", "编号": 8, "添加时间": "2026-11-29 05:16:39.062",
				"最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "631306424102607", Values: map[string]any{
				"书名": "代码整洁之道", "作者": "罗伯特·C. 马丁", "状态": "放弃",
				"类别": []string{"软件"}, "评分": 2, "进度": 0.4,
				"笔记": "规则有用，只是对我来说太教条。", "开始": "2026-05-03", "页数": 388,
				"价格": 59, "已购买": true, "ISBN": "9780132350884",
				"编号": 9, "添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "7983322218923001", Values: map[string]any{
				"书名": "沙丘", "作者": "弗兰克·赫伯特", "状态": "已读完",
				"类别": []string{"小说", "科幻"}, "评分": 5, "进度": 1,
				"笔记": "附录也值得读。", "开始": "2026-06-01", "读完": "2026-06-28",
				"页数": 680, "价格": 78, "已购买": true,
				"ISBN": "9780441013593", "维基百科": "https://en.wikipedia.org/wiki/Dune_(novel)", "编号": 10,
				"添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "2329037512746643", Values: map[string]any{
				"书名": "一九八四", "作者": "乔治·奥威尔", "状态": "已读完",
				"类别": []string{"小说", "经典"}, "评分": 5, "进度": 1,
				"开始": "2026-07-02", "读完": "2026-07-12", "页数": 304,
				"价格": 39, "已购买": true, "ISBN": "9780451524935",
				"维基百科": "https://en.wikipedia.org/wiki/Nineteen_Eighty-Four", "编号": 11, "添加时间": "2026-11-29 05:16:39.062",
				"最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "7361452021355968", Values: map[string]any{
				"书名": "杀死一只知更鸟", "作者": "哈珀·李", "状态": "未开始",
				"类别": []string{"小说", "经典"}, "页数": 384, "价格": 48,
				"已购买": false, "ISBN": "9780061120084", "维基百科": "https://en.wikipedia.org/wiki/To_Kill_a_Mockingbird",
				"编号": 12, "添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "5189754013430568", Values: map[string]any{
				"书名": "小王子", "作者": "安托万·德·圣-埃克苏佩里", "状态": "已读完",
				"类别": []string{"小说", "经典"}, "评分": 5, "进度": 1,
				"笔记": "真正重要的东西，用眼睛是看不见的。", "开始": "2026-07-20", "读完": "2026-07-21",
				"页数": 112, "价格": 32, "已购买": true,
				"ISBN": "9780156012195", "维基百科": "https://en.wikipedia.org/wiki/The_Little_Prince", "编号": 13,
				"添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "1598516550900884", Values: map[string]any{
				"书名": "你当像鸟飞往你的山", "作者": "塔拉·韦斯特弗", "状态": "未开始",
				"类别": []string{"回忆录"}, "笔记": "读书会推荐。", "页数": 376,
				"价格": 59, "已购买": false, "ISBN": "9780399590504",
				"维基百科": "https://en.wikipedia.org/wiki/Educated_(memoir)", "编号": 14, "添加时间": "2026-11-29 05:16:39.062",
				"最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "4642197164454815", Values: map[string]any{
				"书名": "风格的要素", "作者": "威廉·斯特伦克、E. B. 怀特", "状态": "已读完",
				"类别": []string{"写作"}, "评分": 4, "进度": 1,
				"笔记": "删去不必要的词。", "开始": "2026-08-03", "读完": "2026-08-05",
				"页数": 128, "价格": 36, "已购买": true,
				"维基百科": "https://en.wikipedia.org/wiki/The_Elements_of_Style", "编号": 15, "添加时间": "2026-11-29 05:16:39.062",
				"最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "4063217117662272", Values: map[string]any{
				"书名": "哥德尔、艾舍尔、巴赫", "作者": "侯世达", "状态": "在读",
				"类别": []string{"数学", "哲学"}, "进度": 0.1, "笔记": "读得慢，一周一篇对话。",
				"开始": "2026-09-01", "页数": 1040, "价格": 168,
				"已购买": true, "维基百科": "https://en.wikipedia.org/wiki/G%C3%B6del,_Escher,_Bach", "编号": 16,
				"添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "7291591669070817", Values: map[string]any{
				"书名": "时间简史", "作者": "史蒂芬·霍金", "状态": "未开始",
				"类别": []string{"科学"}, "页数": 256, "价格": 45,
				"折扣": 0.25, "已购买": false, "维基百科": "https://en.wikipedia.org/wiki/A_Brief_History_of_Time",
				"编号": 17, "添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "6319753877279415", Values: map[string]any{
				"书名": "老人与海", "作者": "欧内斯特·海明威", "状态": "已读完",
				"类别": []string{"小说", "经典"}, "评分": 4, "进度": 1,
				"开始": "2026-08-15", "读完": "2026-08-17", "页数": 144,
				"价格": 29, "已购买": true, "维基百科": "https://en.wikipedia.org/wiki/The_Old_Man_and_the_Sea",
				"编号": 18, "添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "5294492548515278", Values: map[string]any{
				"书名": "沉思录", "作者": "马可·奥勒留", "状态": "在读",
				"类别": []string{"哲学"}, "进度": 0.45, "笔记": "睡前读几页。",
				"开始": "2026-10-01", "页数": 232, "价格": 38,
				"已购买": true, "维基百科": "https://en.wikipedia.org/wiki/Meditations", "编号": 19,
				"添加时间": "2026-11-29 05:16:39.062", "最后更新时间": "2026-11-29 05:16:39.062",
			}},
			{ID: "1282109049238213", Values: map[string]any{
				"书名": "学习之道", "作者": "乔希·维茨金", "状态": "未开始",
				"类别": []string{"心理学"}, "页数": 256, "价格": 49,
				"已购买": false, "编号": 20, "添加时间": "2026-11-29 05:16:39.062",
				"最后更新时间": "2026-11-29 05:16:39.062",
			}},
		},
	}
}
func readingWeekTable() *database.Table {
	return &database.Table{
		Name: "本周阅读",
		Fields: []database.Field{
			{Name: "书名", Kind: database.Text},
			{Name: "日期", Kind: database.Date},
			{Name: "分钟", Kind: database.Number},
			{Name: "状态", Kind: database.SingleSelect, Options: []database.Option{{Name: "专注", Color: 0}, {Name: "平静", Color: 1}, {Name: "疲惫", Color: 2}}},
		},
		Views: []database.View{{Name: "全部"}},
		Records: []database.Record{
			{ID: "7497484333863998", Values: map[string]any{
				"书名": "人月神话", "日期": "2026-11-23", "分钟": 40,
				"状态": "专注",
			}},
			{ID: "1136924266911226", Values: map[string]any{
				"书名": "深度工作", "日期": "2026-11-24", "分钟": 25,
				"状态": "疲惫",
			}},
			{ID: "7576573513043867", Values: map[string]any{
				"书名": "沉思录", "日期": "2026-11-25", "分钟": 15,
				"状态": "平静",
			}},
			{ID: "4144876301288786", Values: map[string]any{
				"书名": "哥德尔、艾舍尔、巴赫", "日期": "2026-11-26", "分钟": 50,
				"状态": "专注",
			}},
		},
	}
}
func guideIndexTable() *database.Table {
	return &database.Table{
		Name: "指南目录",
		Fields: []database.Field{
			{Name: "主题", Kind: database.Text},
			{Name: "指南", Kind: database.Note},
			{Name: "文件夹", Kind: database.SingleSelect, Options: []database.Option{{Name: "主页", Color: 0}, {Name: "文档", Color: 1}, {Name: "Markdown 文件", Color: 2}, {Name: "画板", Color: 3}, {Name: "数据库", Color: 4}, {Name: "日常使用", Color: 5}}},
			{Name: "类型", Kind: database.SingleSelect, Options: []database.Option{{Name: "文档", Color: 0}, {Name: "Markdown 文件", Color: 1}}},
			{Name: "顺序", Kind: database.Number},
			{Name: "分钟", Kind: database.Number},
			{Name: "已读", Kind: database.Checkbox},
			{Name: "内容", Kind: database.MultiSelect, Options: []database.Option{{Name: "入门", Color: 0}, {Name: "文字", Color: 1}, {Name: "表格", Color: 2}, {Name: "代码", Color: 3}, {Name: "图片", Color: 4}, {Name: "附件", Color: 5}, {Name: "Markdown", Color: 6}, {Name: "画板", Color: 7}, {Name: "数据库", Color: 8}, {Name: "文件夹", Color: 9}, {Name: "搜索", Color: 0}, {Name: "导入", Color: 1}, {Name: "备份", Color: 2}, {Name: "主题", Color: 3}, {Name: "快捷键", Color: 4}}},
		},
		Views: []database.View{{Name: "全部", Widths: map[string]float32{"主题": 160, "指南": 320, "文件夹": 140, "类型": 130, "顺序": 90, "分钟": 90, "已读": 80, "内容": 200}}},
		Records: []database.Record{
			{ID: "7466990021018455", Values: map[string]any{
				"主题": "从这里开始", "指南": database.Page{Title: "欢迎使用 Quiet", Path: "../欢迎使用 Quiet.xml", Body: "Quiet 是一个安静记笔记的地方。不用注册账号，也没有云端空间：每篇文档都是 Mac 上的一个文件。随手记下一个想法也好，用标题、列表、表格、代码和图片梳理一件复杂的事也好，都可以在这里完成。"}, "文件夹": "主页",
				"类型": "文档", "顺序": 1, "分钟": 4,
				"已读": true, "内容": []string{"入门"},
			}},
			{ID: "5363621403471749", Values: map[string]any{
				"主题": "书写", "指南": database.Page{Title: "书写：文字、列表与高亮块", Path: "../文档/书写：文字、列表与高亮块.xml", Body: "文档由一个个块组成：段落、标题、列表、引用、高亮块……这篇讲怎么写文字、搭结构，以及最常用的几种块，并附上最常用的快捷键。"}, "文件夹": "文档",
				"类型": "文档", "顺序": 2, "分钟": 9,
				"已读": false, "内容": []string{"文字"},
			}},
			{ID: "4949494495442634", Values: map[string]any{
				"主题": "表格与代码", "指南": database.Page{Title: "表格、分栏、代码与公式", Path: "../文档/表格、分栏、代码与公式.xml", Body: "要在同样几个维度上对比多项内容，用表格；想把几块相互独立的内容并排摆放，用分栏。代码块支持语法高亮和行号，LaTeX 公式能和正文自然地排在一起。"}, "文件夹": "文档",
				"类型": "文档", "顺序": 3, "分钟": 8,
				"已读": false, "内容": []string{"表格", "代码"},
			}},
			{ID: "6397290804311780", Values: map[string]any{
				"主题": "图片与附件", "指南": database.Page{Title: "图片、附件与封面", Path: "../文档/图片、附件与封面.xml", Body: "有时候，一张图胜过一大段文字。你可以在笔记里放入截图、文档和其他文件，再给常用页面配上图标和封面，一眼就能认出来。"}, "文件夹": "文档",
				"类型": "文档", "顺序": 4, "分钟": 3,
				"已读": false, "内容": []string{"图片", "附件"},
			}},
			{ID: "4124133614367575", Values: map[string]any{
				"主题": "Markdown", "指南": database.Page{Title: "Quiet 里的 Markdown", Path: "../Markdown 文件/Quiet 里的 Markdown.xml", Body: "Quiet 原样读写 Markdown：.md 文件始终是 .md 文件，不管它在文档文件夹里还是电脑上别的地方，其他 Markdown 编辑器照样能用。想找个真实的文件试试，打开这个文件夹里的 Markdown 示例。"}, "文件夹": "Markdown 文件",
				"类型": "文档", "顺序": 5, "分钟": 4,
				"已读": false, "内容": []string{"Markdown"},
			}},
			{ID: "2525699404095528", Values: map[string]any{
				"主题": "一个 Markdown 文件", "指南": database.Page{Title: "Markdown 示例", Path: "../Markdown 文件/Markdown 示例.md", Body: "---"}, "文件夹": "Markdown 文件",
				"类型": "Markdown 文件", "顺序": 6, "分钟": 1,
				"已读": false, "内容": []string{"Markdown"},
			}},
			{ID: "619463066001627", Values: map[string]any{
				"主题": "画板", "指南": database.Page{Title: "画板：图表与草图", Path: "../画板/画板：图表与草图.xml", Body: "画板就是笔记里的白板：可以用方框和箭头理清计划，随手画张草图，也可以用便签记下零散的想法。它移植自 Excalidraw，所以画板能在 excalidraw.com 中打开，在那边画的内容也能直接粘贴进 Quiet。"}, "文件夹": "画板",
				"类型": "文档", "顺序": 7, "分钟": 8,
				"已读": false, "内容": []string{"画板"},
			}},
			{ID: "5467702727125335", Values: map[string]any{
				"主题": "数据库", "指南": database.Page{Title: "数据库：记录、字段与筛选", Path: "数据库：记录、字段与筛选.xml", Body: "数据库用来存放字段相同的一条条记录：在读的书、收集到的反馈、联系人名单。每个字段都有类型，日期就是日期，评分就是几颗星。想动手试试，打开这个文件夹里的 阅读清单：二十本书，每种类型的字段各有一列。"}, "文件夹": "数据库",
				"类型": "文档", "顺序": 8, "分钟": 3,
				"已读": false, "内容": []string{"数据库"},
			}},
			{ID: "2000586409946220", Values: map[string]any{
				"主题": "整理与查找", "指南": database.Page{Title: "整理与查找笔记", Path: "../日常使用/整理与查找笔记.xml", Body: "文档越写越多，也要能随时找得到。用文件夹给笔记安个家，用置顶把常用页面放在手边，再用链接和搜索把相关内容串起来。"}, "文件夹": "日常使用",
				"类型": "文档", "顺序": 9, "分钟": 7,
				"已读": false, "内容": []string{"文件夹", "搜索"},
			}},
			{ID: "778508347760155", Values: map[string]any{
				"主题": "导入与备份", "指南": database.Page{Title: "导入、导出与备份", Path: "../日常使用/导入、导出与备份.xml", Body: "笔记不该被锁在某个应用里。你可以就地编辑 Markdown 文件，导入 Markdown 或飞书 DocxXML，把页面导出为 PDF 或 Markdown，还能像备份普通文件夹一样备份你的文档。"}, "文件夹": "日常使用",
				"类型": "文档", "顺序": 10, "分钟": 5,
				"已读": false, "内容": []string{"导入", "备份"},
			}},
			{ID: "5894354029020442", Values: map[string]any{
				"主题": "主题与快捷键", "指南": database.Page{Title: "个性化：主题与快捷键", Path: "../日常使用/个性化：主题与快捷键.xml", Body: "挑一个适合自己写作的文档样式，调整最常用的快捷键，再设置一个随时记下灵感的快速笔记。按 ⌘ , 打开设置。"}, "文件夹": "日常使用",
				"类型": "文档", "顺序": 11, "分钟": 4,
				"已读": false, "内容": []string{"主题", "快捷键"},
			}},
		},
	}
}
