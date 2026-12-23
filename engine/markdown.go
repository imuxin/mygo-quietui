package engine

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"

	s "github.com/egoist/mygo/style"
	d "github.com/imuxin/mygo-quietui/document"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	ext "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var markdownParser = goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote),
	goldmark.WithParserOptions(parser.WithInlineParsers(util.Prioritized(quietInlineParser{}, 50)))).Parser()

type quietInlineParser struct{}
type inlineExtension struct {
	marker byte
	ast.BaseInline
	source string
}

var extensionKind = ast.NewNodeKind("QuietInline")

func (*inlineExtension) Kind() ast.NodeKind { return extensionKind }
func (*inlineExtension) Dump([]byte, int)   {}
func (quietInlineParser) Trigger() []byte   { return []byte{'$', '[', '='} }
func (quietInlineParser) Parse(_ ast.Node, r text.Reader, _ parser.Context) ast.Node {
	line, _ := r.PeekLine()
	if len(line) > 4 && (bytes.HasPrefix(line, []byte("[[")) || bytes.HasPrefix(line, []byte("=="))) {
		end := "]]"
		if line[0] == '=' {
			end = "=="
		}
		if i := bytes.Index(line[2:], []byte(end)); i > 0 {
			r.Advance(i + 4)
			return &inlineExtension{marker: line[0], source: string(line[2 : i+2])}
		}
		return nil
	}
	if len(line) < 3 || line[0] != '$' || line[1] == ' ' || line[1] == '$' {
		return nil
	}
	for i := 2; i < len(line); i++ {
		if line[i] == '$' && line[i-1] != '\\' && line[i-1] != ' ' {
			r.Advance(i + 1)
			return &inlineExtension{source: string(line[1:i])}
		}
	}
	return nil
}

type markdownSource struct {
	data []byte
	Options
}

// ParseMarkdown keeps the first heading in the body and in the catalogue.
// A filename title is added only by Decode/Open, as in Quiet.
func ParseMarkdown(source string, options ...Options) *d.Page {
	source = strings.TrimPrefix(strings.ReplaceAll(source, "\r\n", "\n"), "\ufeff")
	props, source := frontMatter(source)
	md := markdownSource{data: []byte(source)}
	if len(options) > 0 {
		md.Options = options[0]
	}
	return &d.Page{Properties: props, Blocks: md.blocks(markdownParser.Parse(text.NewReader(md.data)))}
}

func (m markdownSource) blocks(parent ast.Node) d.Blocks {
	var out d.Blocks
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		switch v := n.(type) {
		case *ast.Heading:
			out = append(out, &d.Block{Content: d.Heading{Level: v.Level}, Text: m.inline(v, d.Marks{})})
		case *ast.Paragraph, *ast.TextBlock:
			raw := strings.TrimSpace(string(n.Lines().Value(m.data)))
			if len(raw) > 4 && strings.HasPrefix(raw, "$$") && strings.HasSuffix(raw, "$$") {
				b := d.Rich(d.Run{Object: d.Equation(strings.TrimSpace(raw[2 : len(raw)-2]))})
				b.Align = s.Center
				out = append(out, b)
				continue
			}
			var runs d.RichText
			flush := func() {
				if len(runs) > 0 {
					out = append(out, d.Rich(runs...))
					runs = nil
				}
			}
			for child := n.FirstChild(); child != nil; child = child.NextSibling() {
				if img, ok := child.(*ast.Image); ok {
					flush()
					alt := m.inline(img, d.Marks{}).String()
					pic := m.picture(string(img.Destination), alt, string(img.Title))
					out = append(out, &d.Block{Content: pic, Align: s.Center})
				} else {
					runs = append(runs, m.run(child, d.Marks{})...)
				}
			}
			flush()
		case *ast.List:
			for li := v.FirstChild(); li != nil; li = li.NextSibling() {
				var kind d.Content = d.Bullet{}
				if v.IsOrdered() {
					start := 0
					if li == v.FirstChild() {
						start = v.Start
					}
					kind = d.Ordered{Start: start}
				}
				if first := li.FirstChild(); first != nil {
					if box, ok := first.FirstChild().(*ext.TaskCheckBox); ok {
						kind = &d.Todo{Done: box.IsChecked}
					}
				}
				children := m.blocks(li)
				b := d.New(kind)
				if len(children) > 0 {
					if _, ok := children[0].Content.(d.Text); ok {
						b.Text = children[0].Text
						children = children[1:]
					}
				}
				b.Children = children
				out = append(out, b)
			}
		case *ast.Blockquote:
			out = append(out, quote(m.blocks(n)))
		case *ast.ThematicBreak:
			out = append(out, d.New(d.Divider{}))
		case *ast.FencedCodeBlock:
			out = append(out, d.New(NewCode(string(v.Language(m.data)), strings.TrimSuffix(string(v.Lines().Value(m.data)), "\n"))))
		case *ast.CodeBlock:
			out = append(out, d.New(NewCode("", strings.TrimSuffix(string(v.Lines().Value(m.data)), "\n"))))
		case *ast.HTMLBlock:
			// Preserve unsupported HTML as inert, inspectable source.
			out = append(out, d.New(&d.Code{Language: "html", Source: strings.TrimSuffix(string(v.Text(m.data)), "\n")}))
		case *ext.Table:
			out = append(out, d.New(m.table(v)))
		case *ext.FootnoteList:
			out = append(out, d.New(d.Divider{}))
			out = append(out, m.blocks(v)...)
		case *ext.Footnote:
			out = append(out, d.Line(d.Ordered{Start: v.Index}, "", m.blocks(v)...))
		default:
			out = append(out, m.blocks(n)...)
		}
	}
	return out
}

var alertPattern = regexp.MustCompile("(?i)^\\[!(note|tip|important|warning|caution|danger|info|success|question|example|quote|bug)\\]([+-]?)[ \\t]*\\n?")

func quote(children d.Blocks) *d.Block {
	b := d.New(d.Quote{}, children...)
	if len(children) == 0 {
		return b
	}
	text := children[0].Text.String()
	if match := alertPattern.FindStringSubmatch(text); match != nil {
		mark := "💡"
		switch strings.ToLower(match[1]) {
		case "warning", "danger", "caution":
			mark = "⚠️"
		case "important":
			mark = "❗"
		case "note", "info":
			mark = "ℹ️"
		}
		b.Content = d.Callout{Emoji: mark}
		b.Folded = match[2] == "-"
		children[0].Text = dropPrefix(children[0].Text, len(match[0]))
	}
	return b
}
func dropPrefix(runs d.RichText, n int) d.RichText {
	for len(runs) > 0 && n > 0 {
		if len(runs[0].Text) > n {
			runs[0].Text = runs[0].Text[n:]
			break
		}
		n -= len(runs[0].Text)
		runs = runs[1:]
	}
	return runs
}
func (m markdownSource) inline(n ast.Node, marks d.Marks) d.RichText {
	var result d.RichText
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		result = append(result, m.run(child, marks)...)
	}
	return result
}
func (m markdownSource) run(n ast.Node, marks d.Marks) d.RichText {
	var value string
	switch v := n.(type) {
	case *ast.Text:
		value = html.UnescapeString(string(util.UnescapePunctuations(v.Value(m.data))))
		if v.SoftLineBreak() || v.HardLineBreak() {
			value += "\n"
		}
	case *ast.String:
		value = string(v.Value)
	case *ast.Emphasis:
		if v.Level == 2 {
			marks.Bold = true
		} else {
			marks.Italic = true
		}
		return m.inline(v, marks)
	case *ext.Strikethrough:
		marks.Strike = true
		return m.inline(v, marks)
	case *ast.CodeSpan:
		marks.Code = true
		var code bytes.Buffer
		for t := v.FirstChild(); t != nil; t = t.NextSibling() {
			code.Write(t.(*ast.Text).Value(m.data))
		}
		value = strings.ReplaceAll(code.String(), "\n", " ")
	case *ast.Link:
		marks.Link = string(v.Destination)
		return m.inline(v, marks)
	case *ast.AutoLink:
		marks.Link = string(v.URL(m.data))
		value = string(v.Label(m.data))
	case *ast.RawHTML:
		value = string(v.Text(m.data))
		switch strings.ToLower(value) {
		case "<br>", "<br/>", "<br />":
			value = "\n"
		}
	case *inlineExtension:
		switch v.marker {
		case '[':
			id, title, _ := strings.Cut(v.source, "|")
			if title == "" {
				title = id
			}
			return d.RichText{{Object: d.DocLink{ID: id, Title: title}, Marks: marks}}
		case '=':
			marks.Background = s.Hex("#fff19b")
			return d.RichText{{Text: v.source, Marks: marks}}
		}
		return d.RichText{{Object: d.Equation(v.source), Marks: marks}}
	case *ext.FootnoteLink:
		value = fmt.Sprintf("[%d]", v.Index)
	case *ext.TaskCheckBox, *ext.FootnoteBacklink:
		return nil
	default:
		return m.inline(n, marks)
	}
	return d.RichText{{Text: value, Marks: marks}}
}

func (m markdownSource) table(node *ext.Table) *d.Table {
	table := d.NewTable(node.ChildCount(), len(node.Alignments))
	table.HeaderRows = 1
	r := 0
	for row := node.FirstChild(); row != nil; row = row.NextSibling() {
		c := 0
		for node := row.FirstChild(); node != nil; node = node.NextSibling() {
			cell := table.At(r, c)
			if cell == nil {
				break
			}
			runs := m.inline(node, d.Marks{Bold: r == 0})
			b := d.Rich(runs...)
			switch node.(*ext.TableCell).Alignment {
			case ext.AlignCenter:
				b.Align = s.Center
			case ext.AlignRight:
				b.Align = s.End
			}
			cell.Blocks = d.Blocks{b}
			// Quiet encodes a cell's task paragraphs as [ ] or [x] lines separated by <br>.
			text := runs.String()
			if strings.HasPrefix(text, "[ ]") || strings.HasPrefix(strings.ToLower(text), "[x]") {
				cell.Blocks = nil
				for _, line := range strings.Split(text, "\n") {
					part := d.P(line)
					if strings.HasPrefix(line, "[ ]") || strings.HasPrefix(strings.ToLower(line), "[x]") {
						part = d.Line(&d.Todo{Done: line[1] != ' '}, strings.TrimSpace(line[3:]))
					}
					cell.Blocks = append(cell.Blocks, part)
				}
			}
			c++
		}
		r++
	}
	return table
}
