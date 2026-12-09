package database

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	mygostyle "github.com/egoist/mygo/style"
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
	active        *mygo.Signal[int]
	cursor        *mygo.Signal[string]
	selection     *mygo.Set[string]
	cells         *mygo.Signal[mygo.ColumnRange]
	sorts         *mygo.Signal[[]mygo.SortOrder]
	layout        *mygo.Signal[mygo.TableLayout]
	folded        map[string]bool
	foldedRev     *mygo.Signal[int]
	search        *mygo.Signal[string]
	toolOpens     map[string]*mygo.Signal[bool]
	detail        *mygo.Signal[string]
	full          *mygo.Signal[bool]
	edit          *mygo.Signal[*cellEdit]
	fieldForm     *mygo.Signal[*fieldForm]
	filterStruct  *mygo.Signal[int]
	sortStruct    *mygo.Signal[int]
	table         *mygo.TableElement[sheetRow, string]
	prevSingle    bool
	prevRowKey    string
	prevCol       string
	focusGridNext bool
}

func newBlockState(t *Table, initialView string) *blockState {
	index := max(0, slices.IndexFunc(t.Views, func(v View) bool { return v.Name == initialView }))
	index = min(index, len(t.Views)-1)
	v := &t.Views[index]
	s := &blockState{
		active:       mygo.NewSignal(index),
		cursor:       mygo.NewSignal("").OwnedWrite(),
		selection:    mygo.NewSet[string](),
		cells:        mygo.NewSignal(mygo.ColumnRange{}).OwnedWrite(),
		sorts:        mygo.NewSignalFunc(slices.Clone(v.Sorts), slices.Equal[[]mygo.SortOrder]).OwnedWrite(),
		layout:       mygo.NewSignalFunc(mygo.TableLayout{Order: slices.Clone(v.Order), Widths: maps.Clone(v.Widths)}, mygo.TableLayout.Equal).OwnedWrite(),
		folded:       map[string]bool{},
		foldedRev:    mygo.NewSignal(0).OwnedWrite(),
		search:       mygo.NewSignal(""),
		toolOpens:    map[string]*mygo.Signal[bool]{},
		detail:       mygo.NewSignal(""),
		full:         mygo.NewSignal(false),
		edit:         mygo.NewSignal[*cellEdit](nil).OwnedWrite(),
		fieldForm:    mygo.NewSignal[*fieldForm](nil).OwnedWrite(),
		filterStruct: mygo.NewSignal(0).OwnedWrite(),
		sortStruct:   mygo.NewSignal(0).OwnedWrite(),
	}
	return s
}

func (s *blockState) toolOpenSignal(name string) *mygo.Signal[bool] {
	sig, ok := s.toolOpens[name]
	if !ok {
		sig = mygo.NewSignal(false).OwnedWrite()
		s.toolOpens[name] = sig
	}
	return sig
}

func (s *blockState) closeToolsExcept(keep string) {
	for name, sig := range s.toolOpens {
		if name != keep && sig.Peek() {
			sig.Set(false)
		}
	}
}

func (s *blockState) openTool(name string) {
	s.closeToolsExcept(name)
	s.toolOpenSignal(name).Set(true)
}

func (s *blockState) toggleTool(name string) {
	sig := s.toolOpenSignal(name)
	next := !sig.Peek()
	s.closeToolsExcept(name)
	sig.Set(next)
}

type gridView struct {
	c        *mygo.Context
	t        *Table
	s        *blockState
	curTheme func() *token.Theme
	props    Props
}

func (g *gridView) theme() *token.Theme { return g.curTheme() }

func (g *gridView) activeIndex(track bool) int {
	idx := g.s.active.Peek()
	if track {
		idx = g.s.active.Get()
	}
	if len(g.t.Views) == 0 {
		return 0
	}
	return min(max(0, idx), len(g.t.Views)-1)
}

func (g *gridView) view() *View        { return &g.t.Views[g.activeIndex(false)] }
func (g *gridView) viewTracked() *View { return &g.t.Views[g.activeIndex(true)] }

func (g *gridView) visibleFields() []*Field { return g.view().ordered(g.t, true) }

func (g *gridView) currentRows() ([]viewRow, int) {
	return g.t.rows(g.view(), g.s.folded, g.s.search.Peek())
}

func (g *gridView) syncViewSignals() {
	v := g.view()
	g.s.sorts.Set(slices.Clone(v.Sorts))
	g.s.layout.Set(mygo.TableLayout{Order: slices.Clone(v.Order), Widths: maps.Clone(v.Widths)})
}

func (g *gridView) focusGrid() {
	if tb := g.s.table; tb != nil && tb.Rows.Valid() {
		tb.Rows.Focus()
		g.s.focusGridNext = false
		return
	}
	g.s.focusGridNext = true
}

// Block renders one editable view. Reuse the Table pointer across frames.
// Blocks sharing that pointer edit the same records and saved view settings,
// with independent scroll, selection, open record, and active view.
func Block(t *Table, options ...Props) mygo.Element {
	c := mygo.Current()
	if c == nil {
		return mygo.Element{}
	}
	var p Props
	if len(options) > 0 {
		p = options[0]
	}
	root := mygo.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))
	if !root.Valid() {
		return root
	}
	if t == nil {
		t = &Table{}
	}
	t.prepare()
	s := t.acquireState(c, p.View)
	mygo.OnCleanup(func() { t.releaseState(c, s) })

	g := &gridView{c: c, t: t, s: s, curTheme: theme.Bound(), props: p}
	height := p.Height
	if height <= 0 {
		height = 260
		if p.Standalone {
			height = 490
		}
	}
	root.Style(
		mygostyle.Height(height),
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			return mygostyle.Of(
				mygostyle.FontSize(th.Geo.Body),
				mygostyle.TextColor(theme.Color(th.Colors.Foreground)),
			)
		}),
	).Role(mygo.RoleRegion).Label(g.title())

	root.Children(func() {
		mygo.Show(func() bool { return !s.full.Get() }, func() {
			g.draw(!p.Standalone)
		})
		mygo.Show(s.full, func() {
			g.tableTitle()
		})
		mygo.DialogBase(s.full, func(back, panel mygo.Element) {
			back.Style(mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Overlay) }))
			panel.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Label(g.title())
			theme.SurfaceFunc(panel, func() mygostyle.Color { return theme.Color(g.theme().Colors.Background) }, func() float32 { return 0 })
			g.draw(false)
		})
		g.fieldDialog()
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
	frame := mygo.Column().Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
		mygostyle.MinHeight(0), mygostyle.MinWidth(0),
	)
	if !inline {
		theme.SurfaceFunc(frame, func() mygostyle.Color { return theme.Color(g.theme().Colors.Background) }, func() float32 { return g.theme().Geo.CardRadius })
		frame.Style(mygostyle.Dynamic(func() mygostyle.Attr { return theme.ShadowAttr(g.theme().Shadows.Frame) }))
	}
	frame.Children(func() {
		g.toolbar(inline)
		body := mygo.Row().Style(
			mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1),
			mygostyle.MinHeight(0), mygostyle.MinWidth(0),
			mygostyle.Overflow(mygostyle.Clip),
		)
		if inline {
			theme.SurfaceFunc(body, func() mygostyle.Color { return theme.Color(g.theme().Colors.Background) }, func() float32 { return g.theme().Geo.CardRadius })
			body.Style(mygostyle.Dynamic(func() mygostyle.Attr { return theme.ShadowAttr(g.theme().Shadows.Frame) }))
		}
		bodySize := body.Size()
		body.Children(func() {
			grid := mygo.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0), mygostyle.Height(mygostyle.Fill))
			grid.Children(g.sheet)
			mygo.DynamicOn(g.s.detail.Get, func(id string) {
				if id != "" && g.t.record(id) != nil {
					g.drawer(id, bodySize)
				}
			})
		})
		if !inline {
			g.footer()
		}
	})
}

func (g *gridView) tableTitle() {
	mygo.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(6), mygostyle.MinWidth(0)).Children(func() {
		icon.Glyph("doc-table", 16, mygostyle.Transparent).Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
		)
		mygo.Text(g.title()).Style(mygostyle.SingleLine(true), mygostyle.FontWeight(500))
	})
}

func (g *gridView) toolButton(name string, glyph icon.Name, label string, selected bool) mygo.Element {
	return ui.Button(label, ui.ButtonProps{Icon: glyph, Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: name, Selected: selected}).
		Style(mygostyle.AlignSelf(mygostyle.Center)).Tooltip(name)
}

func (g *gridView) toolToggleButton(name string, glyph icon.Name, countFn func() int, compactFn func() bool, openSig *mygo.Signal[bool]) mygo.Element {
	b := mygo.ButtonBase().Label(name).Tooltip(name).HasPopup(mygo.PopupDialog).Expanded(openSig).FocusRing(false)
	hovered := mygo.NewSignal(false)
	b.OnHover(func(on bool) { hovered.Set(on) })

	labelText := func() string {
		label := ""
		if !compactFn() && name != "搜索记录" {
			label = name
		}
		if n := countFn(); n > 0 {
			if label != "" {
				label += " "
			}
			label += strconv.Itoa(n)
		}
		return label
	}
	isSelected := func() bool { return countFn() > 0 }

	b.Style(
		mygostyle.Direction(mygostyle.Horizontal),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.AlignSelf(mygostyle.Center),
		mygostyle.Gap(4),
		mygostyle.Cursor(mygostyle.CursorPointer),
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			sel := isSelected()
			ink := theme.Color(th.Colors.Foreground)
			if sel {
				ink = theme.Color(th.Colors.AccentForeground)
			}
			attrs := []mygostyle.Attr{
				mygostyle.Height(th.Geo.ToolHeight),
				mygostyle.FontSize(th.Geo.Body),
				mygostyle.TextColor(ink),
			}
			if labelText() == "" {
				attrs = append(attrs, mygostyle.Width(th.Geo.ToolHeight))
			} else {
				attrs = append(attrs, mygostyle.PaddingX(8), mygostyle.PaddingStart(6))
			}
			if b.FocusVisible() {
				attrs = append(attrs, theme.FocusRingAttr(th, false))
			}
			return mygostyle.Of(attrs...)
		}),
	)
	theme.SurfaceFunc(b, func() mygostyle.Color {
		th := g.theme()
		if isSelected() || hovered.Get() {
			return theme.Color(th.Colors.Accent)
		}
		return mygostyle.Transparent
	}, func() float32 { return g.theme().Geo.ControlRadius })

	b.Children(func() {
		icon.Glyph(glyph, 16, mygostyle.Transparent).Style(
			mygostyle.TextColor(func() mygostyle.Color {
				th := g.theme()
				if isSelected() {
					return theme.Color(th.Colors.AccentForeground)
				}
				return theme.Color(th.Colors.Foreground)
			}),
		).AccessHidden(true)
		mygo.Show(func() bool { return labelText() != "" }, func() {
			mygo.Text(labelText).Style(mygostyle.SingleLine(true))
		})
	})
	return b
}

func (g *gridView) toolbar(inline bool) {
	s := g.s
	h := float32(44)
	if inline {
		h = 40
	}
	bar := mygo.Row().Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(h), mygostyle.NoShrink(true),
		mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(4),
		mygostyle.Padding(0, 8, 0, 8),
	).Role(mygo.RoleToolbar).Label("数据库工具")
	barSize := bar.Size()
	compactFn := func() bool {
		if inline {
			return true
		}
		w := barSize.Get().Width
		return w > 0 && w < 850
	}
	bar.Children(func() {
		if inline {
			g.tableTitle()
		} else {
			g.toolButton("添加记录", "plus", "添加记录", false).OnClick(func() {
				g.addRecord()
			})
		}
		mygo.Show(func() bool {
			g.t.viewVersion()
			return len(g.t.Views) > 1
		}, func() {
			g.viewPicker()
		})
		mygo.Box().Style(mygostyle.Grow(1))

		tools := []struct {
			name  string
			glyph icon.Name
			count func() int
		}{
			{"字段配置", "view-settings", func() int {
				g.t.viewVersion()
				return len(g.viewTracked().Hidden)
			}},
			{"筛选", "text-search", func() int {
				g.t.viewVersion()
				v := g.viewTracked()
				n := 0
				for _, f := range v.Filters {
					if f.active() {
						n++
					}
				}
				return n
			}},
			{"分组", "view-list", func() int {
				g.t.viewVersion()
				return boolCount(g.viewTracked().Group != "")
			}},
			{"排序", "sort-down", func() int {
				g.t.viewVersion()
				return len(g.viewTracked().Sorts)
			}},
			{"行高", "list", func() int { return 0 }},
			{"填色", "palette", func() int {
				g.t.viewVersion()
				return boolCount(g.viewTracked().ColorField != "")
			}},
			{"搜索记录", "search", func() int {
				return boolCount(s.search.Get() != "")
			}},
		}
		for _, tool := range tools {
			tool := tool
			openSig := s.toolOpenSignal(tool.name)
			b := g.toolToggleButton(tool.name, tool.glyph, tool.count, compactFn, openSig)
			b.OnClick(func() {
				s.toggleTool(tool.name)
			})
			g.toolPanel(b, tool.name, openSig)
		}
		if inline {
			g.toolButton("全屏", "maximize", "", false).OnClick(func() {
				s.full.Set(true)
			})
		} else {
			mygo.Show(s.full, func() {
				g.toolButton("退出全屏", "x", "", false).OnClick(func() {
					s.full.Set(false)
				})
			})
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
	mygo.DynamicOn(func() string {
		g.t.viewVersion()
		label := g.viewTracked().Name
		if label == "" {
			label = "全部"
		}
		return label
	}, func(label string) {
		b := ui.Button(label, ui.ButtonProps{IconEnd: "chevron-down", Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: "切换视图"}).
			Style(mygostyle.AlignSelf(mygostyle.Center))
		b.PopoverMenuButton(func(m *mygo.Menu) {
			g.styleMenu(m)
			active := g.activeIndex(false)
			for i, v := range g.t.Views {
				idx := i
				m.Item(v.Name).Checked(idx == active).OnClick(func() {
					g.s.active.Set(idx)
					g.s.cursor.Set("")
					g.s.selection.Clear()
					g.s.cells.Set(mygo.ColumnRange{})
					g.s.folded = map[string]bool{}
					g.s.foldedRev.Set(g.s.foldedRev.Peek() + 1)
					g.s.edit.Set(nil)
					g.s.detail.Set("")
					g.s.search.Set("")
					g.s.closeToolsExcept("")
					g.syncViewSignals()
				})
			}
		})
	})
}

func (g *gridView) styleMenu(m *mygo.Menu) {
	th := mygo.Untrack(g.theme)
	m.Style(
		mygostyle.Padding(th.Geo.MenuPadding),
		mygostyle.Background(theme.Color(th.Colors.Popover)),
		mygostyle.Radius(th.Geo.ControlRadius),
		theme.ShadowAttr(th.Shadows.Popover),
	)
	m.ItemStyle(
		mygostyle.Height(th.Geo.MenuRow),
		mygostyle.Radius(th.Geo.RowRadius),
	)
}

func (g *gridView) popoverFace(p mygo.Element) {
	p.Style(
		mygostyle.Padding(func() mygostyle.Edges {
			pad := g.theme().Geo.MenuPadding
			return mygostyle.Edges{Top: pad, Right: pad, Bottom: pad, Left: pad}
		}),
		mygostyle.Dynamic(func() mygostyle.Attr { return theme.ShadowAttr(g.theme().Shadows.Popover) }),
	)
	theme.SurfaceFunc(p, func() mygostyle.Color { return theme.Color(g.theme().Colors.Popover) }, func() float32 { return g.theme().Geo.ControlRadius })
}

func (g *gridView) footer() {
	s := g.s
	mygo.Row().Style(
		mygostyle.Padding(0, 12, 0, 12), mygostyle.Height(32),
		mygostyle.Align(mygostyle.Center), mygostyle.Gap(12), mygostyle.NoShrink(true),
	).Children(func() {
		mygo.Text(func() string {
			g.t.dataVersion()
			g.t.viewVersion()
			v := g.viewTracked()
			s.foldedRev.Get()
			_, count := g.t.rows(v, s.folded, s.search.Get())
			if count != len(g.t.Records) {
				return fmt.Sprintf("%d / %d 条记录", count, len(g.t.Records))
			}
			return fmt.Sprintf("%d 条记录", count)
		}).Role(mygo.RoleStatus).Style(mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
		}))
		mygo.Show(func() bool { return s.cells.Get().All && s.selection.Len() > 0 }, func() {
			mygo.Text(func() string {
				return fmt.Sprintf("已选 %d 条记录", s.selection.Len())
			}).Style(mygostyle.FontSize(func() float32 { return g.theme().Geo.Caption }))
		})
		mygo.Show(func() bool {
			g.t.viewVersion()
			return g.viewTracked().Frozen > 0
		}, func() {
			mygo.Text(func() string {
				g.t.dataVersion()
				g.t.viewVersion()
				v := g.viewTracked()
				return fmt.Sprintf("冻结 %d 列", min(v.Frozen, len(v.ordered(g.t, true))))
			}).Style(mygostyle.Dynamic(func() mygostyle.Attr {
				th := g.theme()
				return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
			}))
		})
		mygo.Show(func() bool {
			ed := s.edit.Get()
			return ed != nil && ed.err.Get() != ""
		}, func() {
			mygo.Text(func() string {
				if ed := s.edit.Get(); ed != nil {
					return ed.err.Get()
				}
				return ""
			}).Role(mygo.RoleAlert).Style(mygostyle.TextColor(func() mygostyle.Color {
				return theme.Color(g.theme().Colors.Destructive)
			}))
		})
	})
}

func (g *gridView) addRecord() {
	v := g.view()
	values := map[string]any{}
	for _, filter := range v.Filters {
		f := g.t.field(filter.Field)
		if f != nil && !f.readOnly() && filter.Op == Equals {
			if val, err := f.parse(filter.Value); err == nil {
				values[f.key()] = val
			}
		}
	}
	id := g.t.addRecord(values)
	g.s.edit.Set(nil)
	rows, _ := g.currentRows()
	fields := g.visibleFields()
	index := slices.IndexFunc(rows, func(row viewRow) bool { return row.record.ID == id })
	if index >= 0 && len(fields) > 0 {
		g.choose(index, fields[0].key())
		g.focusGrid()
	} else if g.t.record(id) != nil {
		g.s.detail.Set(id)
	}
}
