package sample

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	d "github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/engine"
	"github.com/imuxin/mygo-quietui/ui"
)

// Editing exercises the same margin, insert menu, text marks and object
// controls in both gallery hosts. Each mount owns its scratch contents.
func Editing() {
	value := mygo.NewSignal("")
	current := mygo.NewSignal("text")
	blocks := mygo.NewSignalFunc([]*d.Block(nil), slices.Equal)
	after := mygo.NewSignalFunc([]*d.Block(nil), slices.Equal)
	mygo.Column().Style(s.Width(s.Fill), s.Padding(24, 56), s.Gap(12)).Children(func() {
		mygo.Text("正文编辑与插入").Style(s.FontSize(28), s.FontWeight(600), s.MarginStart(58))
		mygo.For(blocks.Get, func(b *d.Block) *d.Block { return b }, func(b *d.Block) { b.View() })
		mygo.DynamicOn(current.Get, func(kind string) {
			add := func(kind string, rows, cols int, below bool) {
				var block *d.Block
				switch kind {
				case "table":
					block = d.New(d.NewTable(max(1, rows), max(1, cols)))
				case "code":
					block = d.New(engine.NewCode("mermaid", "flowchart LR\nA --> B"))
				case "divider":
					block = d.New(d.Divider{})
				case "columns":
					block = d.New(d.Grid{})
					for i := range max(2, cols) {
						block.Children = append(block.Children, d.New(d.Column{Ratio: 1}, d.P(fmt.Sprintf("第 %d 栏", i+1))))
					}
				case "callout":
					block = d.New(d.Callout{Emoji: "💡"}, d.P("提示"))
				case "todo":
					block = d.Line(&d.Todo{}, "任务")
				case "ordered":
					block = d.Line(d.Ordered{}, "有序列表")
				case "bullet":
					block = d.Line(d.Bullet{}, "无序列表")
				case "quote":
					block = d.New(d.Quote{}, d.P("引用"))
				case "text", "h1", "h2", "h3", "h4", "h5":
					if !below {
						current.Set(kind)
						return
					}
					if kind == "text" {
						block = d.P("文本")
					} else {
						block = d.H(int(kind[1]-'0'), "标题")
					}
				default:
					mygo.Current().Toast("请在文件示例中查看该类型")
					return
				}
				if below {
					after.Set(append([]*d.Block{block}, after.Peek()...))
				} else {
					blocks.Set(append(blocks.Peek(), block))
				}
			}
			m := d.NewInsertMenu(d.InsertOptions{Text: value, Insert: add})
			metrics := (d.ReaderOptions{}).Metrics(kind)
			row := d.EditRow{ID: "sample", Kind: kind, Menu: m, Metrics: metrics, Empty: func() bool { return value.Get() == "" }, Actions: func() []ui.MenuItem {
				return []ui.MenuItem{{Label: "在下方添加", Icon: "plus", Children: m.BelowItems()}}
			}}
			row.View(func() {
				a := mygo.TextAreaBase(value).Lines(1, 200).Placeholder("输入 “/” 快速插入内容")
				a.Style(s.Width(s.Fill), s.Background(s.Transparent), s.Padding(0), s.FontSize(metrics.Size), s.FixedLineHeight(metrics.Height), s.FontWeight(metrics.Weight)).Label("正文")
				m.Bind(a)
				a.OnChange(m.Typed).OnTextKey(m.Key)
				a.OnPaste(func(text string) bool {
					bs := engine.ClipboardBlocks(mygo.Current().Clipboard().Data(), text)
					if len(bs) == 0 {
						return false
					}
					blocks.Set(append(blocks.Peek(), bs...))
					return true
				})
			})
		})
		mygo.For(after.Get, func(b *d.Block) *d.Block { return b }, func(b *d.Block) { b.View() })
	})
}
