package engine

import (
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	db "github.com/imuxin/mygo-quietui/database"
	d "github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/ui/locale"
	"golang.org/x/net/html"
)

// DocxXML is a sequence of sibling elements. Retain the order of mixed text,
// inline objects and child blocks. XML requires strict parsing (not HTML's
// automatic closing of a paragraph at the next block).
func readXML(raw []byte, opt Options) (*d.Page, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	root := &html.Node{Type: html.DocumentNode}
	at := root
	depth := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth > 256 {
				return nil, errors.New("DocxXML nesting exceeds 256 levels")
			}
			node := &html.Node{Type: html.ElementNode, Data: t.Name.Local}
			for _, a := range t.Attr {
				node.Attr = append(node.Attr, html.Attribute{Key: a.Name.Local, Val: a.Value})
			}
			at.AppendChild(node)
			at = node
		case xml.EndElement:
			at = at.Parent
			depth--
		case xml.CharData:
			if at == root && strings.TrimSpace(string(t)) != "" {
				return nil, errors.New("unexpected text outside DocxXML block")
			}
			at.AppendChild(&html.Node{Type: html.TextNode, Data: string(t)})
		}
	}
	return convert(root, opt, false)
}
func readHTML(raw []byte, opt Options) (*d.Page, error) {
	root, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return convert(root, opt, true)
}

type markup struct {
	Options
	page   *d.Page
	html   bool
	boards map[string]*File
	tables map[string][]*db.Table
}

func convert(root *html.Node, opt Options, isHTML bool) (*d.Page, error) {
	m := markup{Options: opt, html: isHTML, page: &d.Page{}, boards: map[string]*File{}, tables: map[string][]*db.Table{}}
	m.page.Blocks = m.blocks(root)
	views := &d.EmbedViews{}
	if len(m.boards) > 0 {
		views.Board = func(ref d.Embed) {
			if f := m.boards[ref.Source]; f != nil {
				board.Block(f.Board, board.Props{Label: locale.Board(), Height: ref.Height, Image: func(key string) *mygo.Bitmap { return f.images[key] }})
			}
		}
	}
	if len(m.tables) > 0 {
		views.Database = func(ref d.Embed) {
			tables := m.tables[ref.Source]
			if len(tables) == 0 {
				mygo.Text(locale.DatabaseNotFound() + ref.Source)
				return
			}
			table := tables[0]
			for _, candidate := range tables {
				if candidate.Name == ref.Name {
					table = candidate
					break
				}
			}
			db.Block(table, db.Props{View: ref.View, Width: ref.Width, Height: ref.Height})
		}
	}
	m.page.Embeds = views
	return m.page, nil
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
func source(n *html.Node) string { return cmp.Or(attr(n, "path"), attr(n, "src"), attr(n, "href")) }
func dimension(n *html.Node, key string) float32 {
	v, _ := strconv.ParseFloat(attr(n, key), 32)
	if v > 0 && v < 100000 {
		return float32(v)
	}
	return 0
}
func stamp(n *html.Node, key string) time.Time {
	ms, _ := strconv.ParseInt(attr(n, key), 10, 64)
	return time.UnixMilli(ms)
}
func textOf(node *html.Node) string {
	var text strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
			return
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(node)
	return text.String()
}
func tint(raw string) s.Color {
	switch raw {
	case "red":
		raw = "#d83931"
	case "blue":
		raw = "#245bdb"
	case "orange":
		raw = "#de7802"
	case "yellow":
		raw = "#dc9b04"
	case "green":
		raw = "#2ea121"
	case "gray":
		raw = "#8f959e"
	case "purple":
		raw = "#6425d0"
	case "light-blue":
		raw = "#f0f4ff"
	case "light-red":
		raw = "#fef1f1"
	case "light-yellow":
		raw = "#fefff0"
	case "light-orange":
		raw = "#fff5eb"
	case "light-gray":
		raw = "#f5f6f7"
	case "light-green":
		raw = "#f0fbef"
	case "light-purple":
		raw = "#f6f1fe"
	}
	c, _ := s.ParseHex(raw)
	return c
}
func fileObject(n *html.Node) *d.File { return &d.File{Source: source(n), Name: attr(n, "name")} }

func inlineNode(n *html.Node, marks d.Marks) d.RichText {
	if n.Type == html.TextNode {
		return d.RichText{{Text: n.Data, Marks: marks}}
	}
	var object d.InlineObject
	switch n.Data {
	case "b", "strong":
		marks.Bold = true
	case "i", "em":
		marks.Italic = true
	case "u":
		marks.Underline = true
	case "del", "strike", "s":
		marks.Strike = true
	case "code", "kbd":
		marks.Code = true
	case "a":
		marks.Link = attr(n, "href")
	case "br":
		return d.RichText{{Text: "\n", Marks: marks}}
	case "span":
		if ids := attr(n, "comment-ids"); ids != "" {
			marks.Threads = strings.TrimSpace(marks.Threads + " " + ids)
		}
		if c := tint(attr(n, "text-color")); c.IsSet() {
			marks.Color = c
		}
		if c := tint(attr(n, "background-color")); c.IsSet() {
			marks.Background = c
		}
	case "latex":
		object = d.Equation(textOf(n))
	case "cite":
		if attr(n, "type") == "doc" {
			object = d.DocLink{ID: source(n), Title: textOf(n)}
		} else {
			object = d.OtherInline{Tag: "cite", Label: cmp.Or(textOf(n), attr(n, "user-id"))}
		}
	case "footnote-ref":
		return d.RichText{{Text: "[" + attr(n, "id") + "]", Marks: marks}}
	case "source":
		object = fileObject(n)
	case "button":
		object = d.Button{Label: textOf(n), Action: d.ButtonAction(attr(n, "action")), Source: source(n), Fill: tint(attr(n, "background-color")), Ink: tint(attr(n, "text-color"))}
	case "time":
		reminder := &d.Reminder{At: stamp(n, "expire-time"), WholeDay: attr(n, "is-whole-day") == "true"}
		if attr(n, "should-notify") != "false" && attr(n, "notify-time") != "" {
			reminder.NotifyAt = stamp(n, "notify-time")
		}
		object = reminder
	case "script", "style":
		return nil
	}
	if object != nil {
		return d.RichText{{Object: object, Marks: marks}}
	}
	var runs d.RichText
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		runs = append(runs, inlineNode(ch, marks)...)
	}
	return runs
}
func blockTag(tag string) bool {
	switch tag {
	case "p", "ul", "ol", "li", "blockquote", "pre", "grid", "column", "checkbox", "callout", "table", "hr", "img", "figure", "whiteboard", "datatable", "sub-page-list", "countdown", "div", "section", "article", "main", "h1", "h2", "h3", "h4", "h5", "h6", "h7", "h8", "h9":
		return true
	}
	return false
}
func (m *markup) blocks(parent *html.Node) d.Blocks {
	var out d.Blocks
	var pending d.RichText
	flush := func() {
		if len(pending) > 0 && strings.TrimSpace(pending.String()) != "" {
			out = append(out, d.Rich(pending...))
		}
		pending = nil
	}
	for n := parent.FirstChild; n != nil; n = n.NextSibling {
		if n.Type == html.CommentNode || n.Type == html.DoctypeNode {
			continue
		}
		if n.Type == html.TextNode || m.html && !blockTag(n.Data) && n.Data != "html" && n.Data != "body" && n.Data != "head" && n.Data != "title" {
			pending = append(pending, inlineNode(n, d.Marks{})...)
			continue
		}
		flush()
		a := func(key string) string { return attr(n, key) }
		var kind d.Content
		var nested bool
		switch n.Data {
		case "properties":
			m.properties(n)
			continue
		case "comments":
			m.comments(n)
			continue
		case "script", "style", "meta", "link":
			continue
		case "title":
			m.page.Title = inlineNode(n, d.Marks{})
			m.page.Icon = a("icon")
			if a("cover") != "" {
				m.page.Cover = m.picture(a("cover"), locale.Cover(), "")
				offset := func(key string) float32 {
					v, _ := strconv.ParseFloat(a(key), 32)
					if v >= -1 && v <= 1 {
						return float32(v)
					}
					return 0
				}
				m.page.Cover.OffsetX, m.page.Cover.OffsetY = offset("cover-x"), offset("cover-y")
			}
			continue
		case "head", "body", "article", "section", "main", "div", "ol", "ul", "figure", "document", "doc":
			out = append(out, m.blocks(n)...)
			continue
		case "html":
			if m.html {
				out = append(out, m.blocks(n)...)
				continue
			}
			kind = &d.Code{HTML: true, Language: "html", Caption: a("name"), Source: textOf(n)}
		case "p":
			kind = d.Text{}
			nested = true
		case "li":
			kind = d.Bullet{}
			if input := n.FirstChild; m.html && input != nil && input.Data == "input" && attr(input, "type") == "checkbox" {
				done := false
				for _, a := range input.Attr {
					if a.Key == "checked" {
						done = true
					}
				}
				kind = &d.Todo{Done: done}
				if next := input.NextSibling; next != nil && next.Type == html.TextNode {
					next.Data = strings.TrimPrefix(next.Data, " ")
				}
			}
			if parent.Data == "ol" {
				seq, _ := strconv.Atoi(a("seq"))
				kind = d.Ordered{Start: seq}
			}
			nested = true
		case "h1", "h2", "h3", "h4", "h5", "h6", "h7", "h8", "h9":
			kind = d.Heading{Level: int(n.Data[1] - '0'), AutoNumber: a("seq") == "auto"}
			nested = true
		case "checkbox":
			kind = &d.Todo{Done: a("done") == "true"}
			nested = true
		case "hr":
			kind = d.Divider{}
		case "blockquote":
			kind = d.Quote{}
		case "callout":
			kind = d.Callout{Emoji: a("emoji"), Fill: tint(a("background-color")), Border: tint(a("border-color")), Ink: tint(a("text-color"))}
		case "grid":
			kind = d.Grid{ReadOnly: true}
		case "column":
			kind = d.Column{Ratio: dimension(n, "width-ratio")}
		case "table":
			kind = m.table(n)
		case "sub-page-list":
			kind = d.SubPageList{Title: locale.Subpages()}
		case "countdown":
			duration, _ := strconv.ParseFloat(a("duration"), 64)
			dur := time.Duration(duration * float64(time.Second))
			timer := &d.Countdown{End: stamp(n, "start-time").Add(dur), Duration: dur, Color: tint(a("color")), ByDate: a("timing") == "date", Notify: a("notify") != "false"}
			if timer.ByDate {
				if date, err := time.ParseInLocation("2006-01-02 15:04", a("date")+" "+a("time"), time.Local); err == nil {
					timer.End = date
				}
			}
			kind = timer
		case "img":
			pic := m.picture(source(n), a("alt"), a("caption"))
			pic.Width, pic.Height = dimension(n, "width"), dimension(n, "height")
			pic.Share = dimension(n, "width-ratio")
			if pic.Share < 0 || pic.Share > 1 {
				pic.Share = 0
			}
			if edges := strings.Split(a("crop"), ","); len(edges) == 4 {
				var c [4]float32
				valid := true
				for i, edge := range edges {
					v, err := strconv.ParseFloat(strings.TrimSpace(edge), 32)
					valid = valid && err == nil && v >= 0 && v <= 1
					c[i] = float32(v)
				}
				if valid && c[2] > c[0] && c[3] > c[1] {
					pic.Crop = c
				}
			}
			kind = pic
		case "source":
			kind = fileObject(n)
		case "pre":
			lang := a("lang")
			if n.FirstChild != nil && lang == "" {
				lang = strings.TrimPrefix(attr(n.FirstChild, "class"), "language-")
			}
			code := NewCode(lang, textOf(n))
			code.ShowSource = a("view") == "code"
			code.Caption, code.Wrap, code.HideLineNumbers = a("caption"), a("wrap") == "true", a("line-numbers") == "false"
			kind = code
		case "datatable":
			path := source(n)
			if _, loaded := m.tables[path]; !loaded {
				m.tables[path], _ = readDatabase(m.asset(path))
			}
			var snapshot []byte
			for _, table := range m.tables[path] {
				if table.Name == a("table") || a("table") == "" {
					snapshot, _ = json.Marshal(table)
					break
				}
			}
			kind = d.DataTable{Snapshot: string(snapshot), Source: path, Name: a("table"), View: a("view"), Width: dimension(n, "width"), Height: dimension(n, "height")}
		case "whiteboard":
			state, images, err := readBoard([]byte(textOf(n)))
			if err != nil && a("type") != "blank" {
				kind = d.Raw{Tag: n.Data, XML: textOf(n)}
				break
			}
			key := fmt.Sprintf("board-%d", len(m.boards))
			m.boards[key] = &File{Board: state, images: images}
			var snapshot []byte
			if state != nil {
				snapshot, _ = json.Marshal(state.Snapshot())
			}
			kind = d.Board{Snapshot: string(snapshot), Source: key, Name: locale.Board(), Height: dimension(n, "height")}
		case "cite", "button", "time", "latex":
			out = append(out, d.Rich(inlineNode(n, d.Marks{})...))
			continue
		default:
			var raw bytes.Buffer
			_ = html.Render(&raw, n)
			kind = d.Raw{Tag: n.Data, XML: raw.String()}
		}
		b := d.New(kind)
		if !m.html {
			b.ThreadIDs = a("comment-ids")
		}
		b.Folded = a("folded") == "true"
		b.Background = tint(a("background-color"))
		if n.Data == "img" && a("align") == "" {
			b.Align = s.Center
		}
		switch a("align") {
		case "center":
			b.Align = s.Center
		case "right":
			b.Align = s.End
		case "justify":
			b.Align = d.Justified
		}
		if nested {
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				if child.Type == html.ElementNode && blockTag(child.Data) {
					holder := &html.Node{Type: html.DocumentNode}
					clone := *child
					clone.NextSibling = nil
					clone.PrevSibling = nil
					holder.FirstChild = &clone
					b.Children = append(b.Children, m.blocks(holder)...)
					continue
				}
				if child.Type == html.TextNode && strings.Contains(child.Data, "\n") && strings.TrimSpace(child.Data) == "" {
					continue
				}
				b.Text = append(b.Text, inlineNode(child, d.Marks{})...)
			}
			if len(b.Children) > 0 && len(b.Text) > 0 {
				last := &b.Text[len(b.Text)-1]
				last.Text = strings.TrimRight(last.Text, "\n\t ")
			}
		} else {
			switch kind.(type) {
			case d.Callout, d.Grid, d.Column, d.Quote:
				b.Children = m.blocks(n)
			}
		}
		out = append(out, b)
	}
	flush()
	return out
}

func (m *markup) table(n *html.Node) d.Content {
	var rows []*html.Node
	var widths []float32
	var collect func(*html.Node)
	collect = func(parent *html.Node) {
		for child := parent.FirstChild; child != nil; child = child.NextSibling {
			switch child.Data {
			case "thead", "tbody", "tfoot", "colgroup":
				collect(child)
			case "tr":
				rows = append(rows, child)
			case "col":
				widths = append(widths, dimension(child, "width"))
			}
		}
	}
	collect(n)
	type span struct {
		row, col, h, w int
		node           *html.Node
	}
	var spans []span
	until := map[int]int{}
	cols := len(widths)
	for i, row := range rows {
		j := 0
		for cell := row.FirstChild; cell != nil; cell = cell.NextSibling {
			if cell.Data != "th" && cell.Data != "td" {
				continue
			}
			for until[j] > i {
				j++
			}
			w := max(1, int(dimension(cell, "colspan")))
			h := min(len(rows)-i, max(1, int(dimension(cell, "rowspan"))))
			if (j+w)*len(rows) > 1_000_000 {
				return d.Raw{Tag: "table", XML: locale.TableTooLarge()}
			}
			spans = append(spans, span{i, j, h, w, cell})
			for k := range w {
				until[j+k] = i + h
			}
			j += w
			cols = max(cols, j)
		}
	}
	if cols*len(rows) > 1_000_000 {
		return d.Raw{Tag: "table", XML: locale.TableTooLarge()}
	}
	t := d.NewTable(len(rows), cols)
	t.Caption = attr(n, "caption")
	for i, w := range widths {
		t.SetColumnWidth(i, w)
	}
	for _, a := range spans {
		if a.w > 1 || a.h > 1 {
			t.Merge(a.row, a.col, a.row+a.h-1, a.col+a.w-1)
		}
		cell := t.At(a.row, a.col)
		cell.Blocks = m.blocks(a.node)
		cell.Background = tint(attr(a.node, "background-color"))
		if a.node.Data == "th" {
			t.HeaderRows = max(t.HeaderRows, a.row+1)
		}
		if attr(a.node, "vertical-align") == "middle" {
			cell.Vertical = s.Center
		}
	}
	t.ClearSelection()
	return t
}
