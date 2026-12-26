// Commands and search aliases follow Quiet 0.2.16 src/editor/menus.rs.
// MIT, Copyright (c) 2026 s1dashu. See ../LICENSE.
package document

import (
	"strings"

	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type InsertCommand struct {
	Kind, Label string
	Glyph       icon.Name
	color       string
	Group       int
	keywords    string
}

var commands = []InsertCommand{
	{"text", "textBlock", "type", "#336df4", 0, "正文 文字 text zhengwen zw wenben wb wenzi wz"},
	{"h1", "heading1", "heading-1", "#336df4", 0, "yijibiaoti yjbt 大标题 标题1 heading1 header1 h1"},
	{"h2", "heading2", "heading-2", "#336df4", 0, "erjibiaoti ejbt 中标题 标题2 heading2 header2 h2"},
	{"h3", "heading3", "heading-3", "#336df4", 0, "sanjibiaoti sjbt 小标题 标题3 heading3 header3 h3"},
	{"h4", "heading4", "heading-4", "#336df4", 0, "sijibiaoti sjbt 标题4 heading4 header4 h4"},
	{"h5", "heading5", "heading-5", "#336df4", 0, "wujibiaoti wjbt 标题5 heading5 header5 h5"},
	{"ordered", "numberedList", "list-ordered", "#5b65f5", 0, "youxuliebiao yxlb numbered ordered list"},
	{"bullet", "bulletedList", "list", "#5b65f5", 0, "wuxuliebiao wxlb bullet unordered list"},
	{"todo", "taskBlock", "todo", "#5b65f5", 0, "todo renwu rw"},
	{"code", "codeBlockType", "braces", "#35bd4b", 0, "code daimakuai dmk"},
	{"quote", "quote", "quote", "#336df4", 0, "quote yinyong yy cite"},
	{"callout", "callout", "callout", "#ff811a", 0, "callout gaoliangkuai glk highlight"},
	{"divider", "divider", "divider", "#ff811a", 0, "分割线 divider fengexian fgx line"},
	{"link", "linkType", "link", "#336df4", 0, "lianjie lj link url hyperlink"},
	{"todo", "taskBlock", "todo", "#5b65f5", 1, "todo renwu rw"},
	{"image", "image", "image", "#ffc60a", 1, "image tupian tp"},
	{"file", "videoOrFile", "paperclip", "#1295ca", 1, "视频 文件 附件 shipinhuowenjian sphwj shipin wenjian fujian file video attachment"},
	{"embed", "embedDocument", "view-preview", "#1295ca", 1, "嵌入 同步块 qianru qr qianruwendang qrwd embed transclude synced page"},
	{"table", "table", "table", "#2dbeab", 1, "table biaoge bg"},
	{"columns", "columns", "columns-2", "#5b65f5", 1, "column fenlan fl grid buju"},
	{"callout", "callout", "callout", "#ff811a", 1, "callout gaoliangkuai glk highlight"},
	{"formula", "formula", "formula", "#2b2f36", 1, "gongshi gs latex formula equation math"},
	{"database", "database", "doc-table", "#2dbeab", 1, "数据库 数据表 多维表格 shujuku sjk shujubiao sjb duoweibiaoge database bitable datatable base"},
	{"board", "board", "board", "#35bd4b", 1, "画板 huaban hb board whiteboard excalidraw draw"},
	{"button", "button", "button", "#336df4", 1, "按钮 anniu an button"},
	{"reminder", "reminder", "alarm-clock", "#ff811a", 2, "日期提醒 riqitixing rqtx reminder tixing date"},
	{"html", "hTMLBlock", "code", "#35bd4b", 3, "html html 块 网页 wangye embed"},
	{"countdown", "countdown", "timer", "#ff811a", 3, "倒计时 djs timer daojishi countdown"},
}

var sections = []string{"basic", "common", "collaboration", "widgets"}
var tileGroups = []struct {
	title string
	kinds []string
}{
	{"textBlock", []string{"text", "h1", "h2", "h3", "h4", "h5"}},
	{"listsAndBlocks", []string{"bullet", "ordered", "todo", "quote", "callout", "code", "divider"}},
	{"media", []string{"image", "file", "embed", "link", "formula"}},
	{"tablesAndBoards", []string{"table", "columns", "database", "board"}},
	{"widgets", []string{"button", "reminder", "countdown", "html"}},
}

func MarkdownAllowed(k string) bool {
	switch k {
	case "html", "file", "columns", "callout", "button", "reminder", "countdown", "board", "database", "embed":
		return false
	}
	return true
}
func choices(query string, markdown, withText, tiles bool) []InsertCommand {
	query = strings.ToLower(strings.TrimSpace(query))
	var out []InsertCommand
	for _, cmd := range commands {
		if markdown && !MarkdownAllowed(cmd.Kind) {
			continue
		}
		if cmd.Group == 0 {
			if cmd.Kind == "text" && query == "" && !withText {
				continue
			}
			if cmd.Kind == "todo" && (query != "" || withText) {
				continue
			}
			if cmd.Kind == "callout" && query != "" {
				continue
			}
		}
		if query != "" && !matchesCommand(cmd, query) {
			continue
		}
		cmd.Label = locale.Text(cmd.Label)
		out = append(out, cmd)
	}
	if tiles && query == "" {
		var sorted []InsertCommand
		for i, g := range tileGroups {
			for _, kind := range g.kinds {
				for _, cmd := range out {
					if cmd.Kind == kind {
						cmd.Group = i
						sorted = append(sorted, cmd)
						break
					}
				}
			}
		}
		return sorted
	}
	return out
}

// InsertChoices returns a fresh slice so a host can specialize the menu without mutating the catalogue.
func InsertChoices(markdown bool) []InsertCommand { return choices("", markdown, true, false) }
func commandIcon(kind string) icon.Name {
	for _, c := range commands {
		if c.Kind == kind {
			return c.Glyph
		}
	}
	return "type"
}

// Menu labels follow the window. Both dictionaries and the phonetic aliases
// remain searchable regardless of the current language.
func matchesCommand(cmd InsertCommand, query string) bool {
	return strings.Contains(cmd.keywords+" "+cmd.Kind, query) || locale.Matches(cmd.Label, query) || locale.Matches(sections[cmd.Group], query)
}
