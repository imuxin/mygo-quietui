package database

import (
	"fmt"
	"slices"
	"strconv"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
)

// Props configures an embedding. View names the initial saved grid. The default
// block is 260 points high, as in Quiet's reading guide. Standalone uses the
// full toolbar. Height overrides either size. Pages supplies a note picker.
// OpenPage and OpenFile let a document host resolve references in its library.
type Props struct {
	View       string
	Standalone bool
	Height     float32
	Pages      []Page
	OpenPage   func(Page)
	OpenFile   func(File)
}

type blockState struct {
	active                    int
	grid                      mygo.ListState
	selection                 mygo.Selection[string]
	cursor                    int
	folded                    map[string]bool
	search, tool, detail      string
	toolOpen, full, focusGrid bool
	prevSingle                bool
	prevRow                   int
	prevCol                   string
	pendingRecord             string
	edit                      *cellEdit
	fieldForm                 *fieldForm
}

type gridView struct {
	c      *mygo.Context
	t      *Table
	v      *View
	s      *blockState
	style  *token.Theme
	props  Props
	fields []*Field
	rows   []viewRow
	count  int
}

// Block renders one editable view. Reuse the Table pointer across frames.
// Blocks sharing that pointer edit the same records and saved view settings,
// with independent scroll, selection, open record, and active view.
func Block(c *mygo.Context, t *Table, options ...Props) mygo.Element {
	if c == nil {
		return mygo.Element{}
	}
	var p Props
	if len(options) > 0 {
		p = options[0]
	}
	root := mygo.Column(c).FillWidth().MinWidth(0)
	if !root.Valid() {
		return root
	}
	if t == nil {
		t = mygo.Local(root, "empty table", func() Table { return Table{} })
	}
	t.prepare()
	s := mygo.Local(root, t, func() blockState {
		index := slices.IndexFunc(t.Views, func(v View) bool { return v.Name == p.View })
		return blockState{active: max(0, index), cursor: -1, folded: map[string]bool{}}
	})
	s.active = min(max(0, s.active), len(t.Views)-1)
	g := gridView{c: c, t: t, v: &t.Views[s.active], s: s, style: theme.Current(c), props: p}
	height := p.Height
	if height <= 0 {
		height = 260
		if p.Standalone {
			height = 490
		}
	}
	root.Height(height).Role(mygo.RoleRegion).Label(g.title()).FontSize(g.style.Geo.Body).TextColor(theme.Color(g.style.Colors.Foreground))
	root.Children(func() {
		if !s.full {
			g.draw(!p.Standalone)
			return
		}
		g.tableTitle()
		mygo.DialogBase(c, &s.full, func(back, panel mygo.Element) {
			back.Background(theme.Color(g.style.Colors.Overlay))
			panel.Fill().Label(g.title())
			theme.Surface(panel, theme.Color(g.style.Colors.Background), 0)
			g.draw(false)
		})
	})
	return root
}
func (g *gridView) title() string {
	if g.t.Name != "" {
		return g.t.Name
	}
	return "未命名数据库"
}
func (g *gridView) draw(inline bool) {
	g.v = &g.t.Views[g.s.active]
	g.fields = g.v.ordered(g.t, true)
	g.rows, g.count = g.t.rows(g.v, g.s.folded, g.s.search)
	if id := g.s.pendingRecord; id != "" {
		index := slices.IndexFunc(g.rows, func(row viewRow) bool { return row.record.ID == id })
		if index >= 0 && len(g.fields) > 0 {
			g.choose(index, g.fields[0].key())
			g.s.focusGrid = true
		} else if g.t.record(id) != nil {
			g.s.detail = id
		}
		g.s.pendingRecord = ""
	}
	frame := mygo.Column(g.c).Fill().MinHeight(0).MinWidth(0)
	if !inline {
		theme.Surface(frame, theme.Color(g.style.Colors.Background), g.style.Geo.CardRadius)
		theme.ApplyShadow(frame, g.style.Shadows.Frame)
	}
	frame.Children(func() {
		g.toolbar(inline)
		body := mygo.Row(g.c).FillWidth().Grow(1).MinHeight(0).MinWidth(0)
		if inline {
			theme.Surface(body, theme.Color(g.style.Colors.Background), g.style.Geo.CardRadius)
			theme.ApplyShadow(body, g.style.Shadows.Frame)
		}
		body.Clip().Children(func() {
			grid := mygo.Column(g.c).Grow(1).MinWidth(0).MinHeight(0).FillHeight()
			grid.Children(g.sheet)
			if g.t.record(g.s.detail) != nil {
				g.drawer(body.Bounds().W)
			}
		})
		if !inline {
			g.footer()
		}
	})
	g.fieldDialog()
}
func (g *gridView) tableTitle() {
	mygo.Row(g.c).AlignItems(mygo.Center).Gap(6).MinWidth(0).Children(func() {
		icon.Glyph(g.c, "doc-table", 16, theme.Color(g.style.Colors.MutedForeground))
		mygo.Text(g.c, g.title()).SingleLine().FontWeight(500)
	})
}
func (g *gridView) toolButton(name string, glyph icon.Name, label string, selected bool) mygo.Element {
	return ui.Button(g.c, label, ui.ButtonProps{Icon: glyph, Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: name, Selected: selected}).AlignSelf(mygo.Center).Tooltip(name)
}
func (g *gridView) toolbar(inline bool) {
	c, s := g.c, g.s
	h := float32(44)
	if inline {
		h = 40
	}
	bar := mygo.Row(c).FillWidth().Height(h).Shrink(0).MinWidth(0).AlignItems(mygo.Center).Gap(4).PaddingX(8).Role(mygo.RoleToolbar).Label("数据库工具")
	bar.Children(func() {
		if inline {
			g.tableTitle()
		} else if g.toolButton("添加记录", "plus", "添加记录", false).Clicked() {
			g.addRecord()
		}
		if len(g.t.Views) > 1 {
			g.viewPicker()
		}
		mygo.Box(c).Grow(1)
		compact := inline || bar.Bounds().W < 850
		activeFilters := 0
		for _, f := range g.v.Filters {
			if f.active() {
				activeFilters++
			}
		}
		for _, tool := range []struct {
			name  string
			glyph icon.Name
			count int
		}{{"字段配置", "view-settings", len(g.v.Hidden)}, {"筛选", "text-search", activeFilters}, {"分组", "view-list", boolCount(g.v.Group != "")}, {"排序", "sort-down", len(g.v.Sorts)}, {"行高", "list", 0}, {"填色", "palette", boolCount(g.v.ColorField != "")}, {"搜索记录", "search", boolCount(s.search != "")}} {
			label := ""
			if !compact && tool.name != "搜索记录" {
				label = tool.name
			}
			if tool.count > 0 {
				if label != "" {
					label += " "
				}
				label += strconv.Itoa(tool.count)
			}
			b := g.toolButton(tool.name, tool.glyph, label, tool.count > 0).HasPopup(mygo.PopupDialog).Expanded(s.toolOpen && s.tool == tool.name)
			if b.Clicked() {
				s.toolOpen = s.tool != tool.name || !s.toolOpen
				s.tool = tool.name
			}
			if s.tool == tool.name && s.toolOpen {
				g.toolPanel(b, tool.name)
			}
		}
		if inline {
			if g.toolButton("全屏", "maximize", "", false).Clicked() {
				s.full = true
			}
		} else if s.full {
			if g.toolButton("退出全屏", "x", "", false).Clicked() {
				s.full = false
			}
		}
	})
}
func boolCount(v bool) int {
	if v {
		return 1
	}
	return 0
}
func (g *gridView) viewPicker() {
	label := g.v.Name
	if label == "" {
		label = "全部"
	}
	b := ui.Button(g.c, label, ui.ButtonProps{IconEnd: "chevron-down", Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: "切换视图"}).AlignSelf(mygo.Center)
	b.PopoverMenuButton(func(m *mygo.Menu) {
		for i, v := range g.t.Views {
			if m.Item(v.Name).Checked(i == g.s.active).Chosen() {
				g.s.active = i
				g.s.grid = mygo.ListState{}
				g.s.cursor = -1
				g.s.selection.Clear()
				g.s.folded = map[string]bool{}
				g.s.edit = nil
				g.s.detail = ""
				g.s.search = ""
				g.s.toolOpen = false
			}
		}
	}, g.menuOptions())
}
func (g *gridView) menuOptions() mygo.PopoverMenuButtonOptions {
	return mygo.PopoverMenuButtonOptions{Panel: func(p mygo.Element) { g.popoverFace(p) }, Item: func(e mygo.Element) { e.Height(g.style.Geo.MenuRow).Radius(g.style.Geo.RowRadius) }}
}
func (g *gridView) popoverFace(p mygo.Element) {
	p.Padding(g.style.Geo.MenuPadding)
	theme.Surface(p, theme.Color(g.style.Colors.Popover), g.style.Geo.ControlRadius)
	theme.ApplyShadow(p, g.style.Shadows.Popover)
}
func (g *gridView) footer() {
	s := g.s
	mygo.Row(g.c).PaddingX(12).Height(32).AlignItems(mygo.Center).Gap(12).Shrink(0).Children(func() {
		msg := fmt.Sprintf("%d 条记录", g.count)
		if g.count != len(g.t.Records) {
			msg = fmt.Sprintf("%d / %d 条记录", g.count, len(g.t.Records))
		}
		mygo.Text(g.c, msg).Role(mygo.RoleStatus).FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.MutedForeground))
		if s.grid.Cells.All && s.selection.Len() > 0 {
			mygo.Textf(g.c, "已选 %d 条记录", s.selection.Len()).FontSize(g.style.Geo.Caption)
		}
		if g.v.Frozen > 0 {
			mygo.Textf(g.c, "冻结 %d 列", min(g.v.Frozen, len(g.fields))).FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.MutedForeground))
		}
		if s.edit != nil && s.edit.err != "" {
			mygo.Text(g.c, s.edit.err).Role(mygo.RoleAlert).TextColor(theme.Color(g.style.Colors.Destructive))
		}
	})
}
func (g *gridView) addRecord() {
	values := map[string]any{}
	for _, filter := range g.v.Filters {
		f := g.t.field(filter.Field)
		if f != nil && !f.readOnly() && filter.Op == Equals {
			if val, err := f.parse(filter.Value); err == nil {
				values[f.key()] = val
			}
		}
	}
	id := g.t.addRecord(values)
	g.s.edit = nil
	g.s.pendingRecord = id
}
