package database

import (
	"maps"
	"slices"
	"strconv"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Props configures an embedding. View names the initial saved grid. An
// inline sheet follows the document width and its records by default.
// Standalone uses the full toolbar. Pages supplies a note picker.
// OpenPage and OpenFile let a document host resolve references in its library.
type Props struct {
	// ReadOnly keeps the existing viewport and search, but locks records and view settings.
	ReadOnly ui.ReadOnly
	// Fullscreen limits an expanded inline grid to the embedding pane.
	Fullscreen *ui.FullscreenHost
	// EditColumns selects fields by header and moves a selected column as a unit.
	// Sorting remains available through the field menu.
	EditColumns bool
	// Width and Height are optional inline dimensions. WidthLimit supplies the
	// maximum span including available margins. OnResize runs on release or
	// reset only. A zero value restores automatic sizing for that dimension.
	Width, Height float32
	WidthLimit    func() float32
	OnResize      func(width, height float32)
	LockSize      bool
	ExportCSV     func(name string, data []byte)
	View          string
	Standalone    bool
	Pages         []Page
	OpenPage      func(Page)
	OpenFile      func(File)
}

type blockState struct {
	active        *mygo.Signal[int]
	cursor        *mygo.Signal[string]
	selection     *mygo.Set[string]
	cells         *mygo.Signal[mygo.ColumnRange]
	sorts         *mygo.Signal[[]mygo.SortOrder]
	layout        *mygo.Signal[mygo.TableLayout]
	picked        *mygo.Set[string]
	pickAnchor    string
	rename        *mygo.Signal[string]
	pendingField  string
	fieldAnchor   map[string]mygo.Element
	toolAnchor    map[string]mygo.Element
	search        *mygo.Signal[string]
	toolOpens     map[string]*mygo.Signal[bool]
	detail        *mygo.Signal[string]
	edit          *mygo.Signal[*cellEdit]
	fieldForm     *mygo.Signal[*fieldForm]
	filterStruct  *mygo.Signal[int]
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
		active:      mygo.NewSignal(index),
		cursor:      mygo.NewSignal("").OwnedWrite(),
		selection:   mygo.NewSet[string](),
		cells:       mygo.NewSignal(mygo.ColumnRange{}).OwnedWrite(),
		sorts:       mygo.NewSignalFunc(slices.Clone(v.Sorts), slices.Equal[[]mygo.SortOrder]).OwnedWrite(),
		layout:      mygo.NewSignalFunc(mygo.TableLayout{Order: slices.Clone(v.Order), Widths: maps.Clone(v.Widths)}, mygo.TableLayout.Equal).OwnedWrite(),
		picked:      mygo.NewSet[string](),
		rename:      mygo.NewSignal(""),
		fieldAnchor: map[string]mygo.Element{}, toolAnchor: map[string]mygo.Element{},
		search:       mygo.NewSignal(""),
		toolOpens:    map[string]*mygo.Signal[bool]{},
		detail:       mygo.NewSignal(""),
		edit:         mygo.NewSignal[*cellEdit](nil).OwnedWrite(),
		fieldForm:    mygo.NewSignal[*fieldForm](nil).OwnedWrite(),
		filterStruct: mygo.NewSignal(0).OwnedWrite(),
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
	full         *mygo.Signal[bool]
	inlineScroll *mygo.ScrollState
	geometry     *mygo.Memo[rowGeometry]
	columns      *mygo.Memo[sheetColumns]
	c            *mygo.Context
	t            *Table
	s            *blockState
	curTheme     func() *token.Theme
	props        Props
	rowsMemo     *mygo.Memo[computedRows]
	rowsSig      *mygo.Signal[computedRows]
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
	return g.t.rows(g.view(), g.s.search.Peek())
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

	g := &gridView{full: mygo.NewSignal(false), c: c, t: t, s: s, curTheme: theme.Bound(), props: p}
	if p.ReadOnly != nil {
		mygo.Watch(p.ReadOnly.Active, func(on, _ bool) {
			if !on {
				return
			}
			s.closeToolsExcept("searchRecords")
			if ed := s.edit.Peek(); ed != nil {
				if ed.draft != nil {
					g.leaveText(ed, true)
				} else {
					g.endEdit(ed, false)
				}
			}
			s.detail.Set("")
			s.rename.Set("")
		})
	}
	rowsMemo := g.newRowsMemo()
	rowsSig := mygo.NewSignalFunc(mygo.Untrack(rowsMemo.Get), sameComputedRows).OwnedWrite()
	mygo.WatchFunc(rowsMemo.Get, func(cr, _ computedRows) {
		rowsSig.Set(cr)
	}, sameComputedRows)
	g.rowsMemo = rowsMemo
	g.rowsSig = rowsSig

	g.columns = mygo.NewMemo(g.measureColumns)
	g.geometry = g.newRowGeometry()
	if p.Standalone {
		height := p.Height
		if height <= 0 {
			height = 490
		}
		root.Style(mygostyle.Height(height))
	}
	root.Style(
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			return mygostyle.Of(
				mygostyle.FontSize(th.Geo.Body),
				mygostyle.TextColor(theme.Color(th.Colors.Foreground)),
			)
		}),
	).Role(mygo.RoleRegion).Label(g.title())

	build := func() {
		mygo.Show(func() bool { return !g.full.Get() }, func() {
			g.draw(!p.Standalone)
		})
		mygo.Show(g.full, func() {
			g.tableTitle()
		})
		p.Fullscreen.Bind(g.full, func(back, panel mygo.Element) {
			back.Style(mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Overlay) }))
			panel.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Label(g.title())
			theme.SurfaceFunc(panel, func() mygostyle.Color { return theme.Color(g.theme().Colors.Background) }, func() float32 { return 0 })
			g.draw(false)
		})
		g.fieldDialog()
	}
	root.Children(func() {
		if p.Standalone {
			build()
		} else {
			g.inlineFrame(root, build)
		}
	})
	return root
}

func (g *gridView) title() string {
	if g.t.Name != "" {
		return g.t.Name
	}
	return locale.UntitledDatabase()
}

func (g *gridView) draw(inline bool) {
	frame := mygo.Column().Group().Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
		mygostyle.MinHeight(0), mygostyle.MinWidth(0),
	)
	if !inline {
		frame.Style(mygostyle.Overflow(mygostyle.Clip))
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
		icon.Glyph("doc-table", 16, mygostyle.Color{}).Style(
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
	b := mygo.ButtonBase().Label(locale.Text(name)).Tooltip(locale.Text(name)).HasPopup(mygo.PopupDialog).Expanded(openSig).FocusRing(false)

	labelText := func() string {
		label := ""
		if !compactFn() && name != "searchRecords" {
			label = locale.Text(name)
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
				mygostyle.FocusVisible(theme.FocusRingAttr(th, false)),
			}
			if labelText() == "" {
				attrs = append(attrs, mygostyle.Width(th.Geo.ToolHeight))
			} else {
				attrs = append(attrs, mygostyle.PaddingX(8), mygostyle.PaddingStart(6))
			}
			return mygostyle.Of(attrs...)
		}),
	)
	b.Style(mygostyle.Radius(func() float32 { return max(0, g.theme().Geo.ControlRadius) }))
	b.MaterialFunc(func() mygo.Material {
		accent := theme.Color(g.theme().Colors.Accent)
		if isSelected() {
			return theme.ContinuousFill(accent)
		}
		return theme.ContinuousHoverFill(mygostyle.Transparent, accent)
	})

	b.Children(func() {
		icon.Glyph(glyph, 16, mygostyle.Color{}).AccessHidden(true)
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
		h = sheetTools
	}
	bar := mygo.Row().Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(h), mygostyle.NoShrink(true),
		mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(4),
		mygostyle.Padding(0, 8, 0, 8),
	).Role(mygo.RoleToolbar).Label(locale.DatabaseTools())
	barSize := bar.Size()
	compactFn := func() bool {
		if inline {
			return true
		}
		w := barSize.Get().Width
		return w > 0 && w < 850
	}
	bar.Children(func() {
		// A narrow document column can be smaller than the toolbar. Keep
		// the pane switch reachable while allowing the other tools to scroll.
		strip := mygo.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX),
			mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Height(mygostyle.Fill)).Scrollbars(false)
		viewport := strip.Size()
		var right mygo.Element
		strip.Children(func() {
			mygo.Row().Style(mygostyle.MinWidth(func() float32 { return viewport.Get().Width }),
				mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(4)).
				Children(func() { right = g.toolbarItems(inline, compactFn) })
		})
		if !inline {
			if g.full.Peek() {
				g.toolButton(locale.ExitFullScreen(), "x", "", false).Style(mygostyle.NoShrink(true)).OnClick(func() { g.full.Set(false) })
			}
			return
		}
		expand := g.toolButton(locale.FullScreen(), "maximize", "", false).Style(mygostyle.NoShrink(true)).OnClick(func() { s.closeToolsExcept(""); g.full.Set(true) })
		open := func() bool {
			for _, sig := range s.toolOpens {
				if sig.Get() {
					return true
				}
			}
			return false
		}
		hover := mygostyle.Of(mygostyle.Opacity(0), mygostyle.GroupHover(mygostyle.Opacity(1)), mygostyle.GroupFocusWithin(mygostyle.Opacity(1)), mygostyle.When(open, mygostyle.Opacity(1)))
		right.Style(hover)
		expand.Style(hover)
		mygo.Show(func() bool {
			g.t.viewVersion()
			view := g.viewTracked()
			return len(view.Filters)+len(view.Sorts) > 0 || view.Group != ""
		}, func() {
			mygo.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Right(12), mygostyle.Top(17), mygostyle.Width(6), mygostyle.Height(6), mygostyle.Radius(3), mygostyle.Background(mygostyle.Palette.Text), mygostyle.GroupHover(mygostyle.Opacity(0)), mygostyle.When(open, mygostyle.Opacity(0))).IgnoreInput(true)
		})
	})
}

func (g *gridView) toolbarItems(inline bool, compactFn func() bool) mygo.Element {
	s := g.s
	if inline {
		g.inlineTitle()
	} else {
		g.props.ReadOnly.Lock(g.toolButton(locale.AddRecord(), "plus", locale.AddRecord(), false).OnClick(g.addRecord))
	}
	mygo.Show(func() bool {
		g.t.viewVersion()
		return len(g.t.Views) > 1 || !inline
	}, func() {
		g.viewPicker()
	})
	mygo.Box().Style(mygostyle.Grow(1))

	right := mygo.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.AlignSelf(mygostyle.Center), mygostyle.Gap(4), mygostyle.NoShrink(true))
	right.Children(func() {
		tools := []struct {
			name  string
			glyph icon.Name
			count func() int
		}{
			{"fields", "sliders", func() int {
				g.t.viewVersion()
				return len(g.viewTracked().Hidden)
			}},
			{"filter", "field-filter", func() int {
				g.t.viewVersion()
				return len(g.viewTracked().Filters)
			}},
			{"group", "field-groups", func() int {
				g.t.viewVersion()
				return len(g.viewTracked().groups())
			}},
			{"sort", "field-sort", func() int {
				g.t.viewVersion()
				return len(g.viewTracked().Sorts)
			}},
			{"rowHeight", "row-height", func() int { return 0 }},
			{"color", "palette", func() int {
				g.t.viewVersion()
				return len(g.viewTracked().Colors) + boolCount(g.viewTracked().ColorField != "")
			}},
			{"searchRecords", "search", func() int {
				return boolCount(s.search.Get() != "")
			}},
		}
		if !inline {
			g.historyButtons()
		}
		for _, tool := range tools {
			tool := tool
			openSig := s.toolOpenSignal(tool.name)
			b := g.toolToggleButton(tool.name, tool.glyph, tool.count, compactFn, openSig)
			if tool.name != "searchRecords" {
				g.props.ReadOnly.Lock(b)
			}
			b.OnClick(func() {
				s.toggleTool(tool.name)
			})
			s.toolAnchor[tool.name] = b
			g.toolPanel(b, tool.name, openSig)
		}
		if inline {
			ui.Separator(ui.SeparatorProps{Vertical: true}).Style(mygostyle.Height(16), mygostyle.AlignSelf(mygostyle.Center))
		} else {
			g.moreButton()
		}
	})
	return right
}

func boolCount(v bool) int {
	if v {
		return 1
	}
	return 0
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
			count := g.rowsMemo.Get().count
			if count != len(g.t.Records) {
				return locale.MatchingRecords(count, len(g.t.Records))
			}
			return locale.RecordCount(count)
		}).Role(mygo.RoleStatus).Style(mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
		}))
		mygo.Text(g.selectionSummary).Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Palette.TextMuted), mygostyle.SingleLine(true))
		mygo.Show(func() bool { return s.cells.Get().All && s.selection.Len() > 0 }, func() {
			mygo.Text(func() string {
				return locale.SelectedRecords(s.selection.Len())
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
				return locale.FrozenColumns(min(v.Frozen, len(v.ordered(g.t, true))))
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

func (g *gridView) addRecord() { g.addInGroup(viewRow{}) }
func (g *gridView) addInGroup(group viewRow) {
	v := g.view()
	values := map[string]any{}
	for _, filter := range v.Filters {
		f := g.t.field(filter.Field)
		if f != nil && !f.readOnly() && filter.Op == Equals && filter.active() {
			if f.Kind == Date && filter.Date != "" && filter.Date != "exact" {
				start, end := filter.dateRange()
				if !start.IsZero() && start.AddDate(0, 0, 1).Equal(end) {
					values[f.key()] = start.Format(time.DateOnly)
				}
				continue
			}
			if val, err := f.parse(filter.Value); err == nil {
				values[f.key()] = val
			}
		}
	}
	if sample := g.t.record(group.sample); sample != nil {
		for _, o := range v.groups()[:min(group.depth+1, len(v.groups()))] {
			if f := g.t.field(o.Column); f != nil && !f.readOnly() {
				values[o.Column] = sample.Values[o.Column]
			}
		}
		delete(v.Folded, group.path)
	}
	g.s.picked.Clear()
	id := g.t.addRecord(values)
	g.s.edit.Set(nil)
	mygo.Flush()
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

// PreferredHeight estimates the initial height for hosts without a measured
// viewport. Block measures the actual width and visible rows when mounted.
func (t *Table) PreferredHeight() float32 {
	if t == nil {
		return sheetTools + 40 + addHeight + 2
	}
	t.structVersion()
	t.viewVersion()
	height := float32(36)
	if len(t.Views) > 0 && t.Views[0].RowHeight > 0 {
		height = t.Views[0].RowHeight
	}
	return sheetTools + 40 + 2 + scrollRoom + min(maxRowsHeight, addHeight+height*float32(len(t.Records)))
}
