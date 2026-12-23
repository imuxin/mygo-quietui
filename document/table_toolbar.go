package document

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// The anchor spans the selected tracks. Its geometry follows the grid through
// resizing, wrapping and scrolling. AttachTo flips below when the top is tight.
func (ts *tableSelection) selectionBar(v blockView) {
	t := ts.t
	mygo.DynamicOn(func() tableSelMeta {
		if ts.lift.Get() != nil || ts.resize.Get() != nil {
			return tableSelMeta{}
		}
		return t.selMeta().Get()
	}, func(m tableSelMeta) {
		if !m.hasSel {
			return
		}
		region := t.selectionRegion()
		// Position the grip and toolbar from one range binding. Nothing in an
		// unselected cell needs to subscribe to changes in the opposite corner.
		anchor := mygo.Box().Style(s.ZIndex(5), s.Dynamic(func() s.Attr {
			r := region.Get()
			top := r.Top
			return s.Of(s.ColumnStart(int16(r.Left+2)), s.ColumnSpan(int16(r.Right-r.Left+1)), s.RowStart(int16(top+2)), s.RowSpan(int16(r.Bottom-top+1)), s.AlignSelf(s.Stretch))
		})).PassThrough(true)
		if !m.fullCols && !m.fullRows {
			anchor.Children(func() { t.fillGrip(v, ts) })
		}
		// Keep the first two rows and their handles accessible when an
		// attachment would otherwise flip onto the next row at the window edge.
		if ts.grid.Bounds().Y < 70 && t.Rows() <= 6 {
			anchor = ts.grid
		}
		gap := float32(15)
		if region.Peek().Top == 0 {
			gap = 22
		}
		mygo.AttachTo(anchor, mygo.Placement{Side: mygo.SideTop, Align: s.Center, Offset: gap, EdgeMargin: 12}, func(panel mygo.Element) {
			panel.Hidden(ts.previewActive).Role(mygo.RoleToolbar).Label(locale.TableTools()).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(4), s.Gap(2), s.Radius(12),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Background(theme.Color(v.theme().Colors.Popover)), theme.ShadowAttr(v.theme().Shadows.Popover))
				}),
				mygo.Animate(&mygo.Transition{Animation: mygo.Snappy, Opacity: true}), s.Enter(s.Opacity(0)))
			panel.Children(func() {
				theme.WithScope(v.getTheme, func() {
					f := tableFormat{t: t}
					if m.canSplit && !m.canMerge {
						toolButton("split-cells", locale.Split(), "", nil, false).OnClick(func() { r := region.Peek(); t.Split(r.Top, r.Left) })
					} else {
						toolButton("merge-cells", locale.Merge(), "", nil, !m.canMerge).OnClick(func() { r := region.Peek(); t.Merge(r.Top, r.Left, r.Bottom, r.Right) })
					}
					toolDivider()
					f.cellPalette()
					toolDivider()
					f.toolbar()
					toolDivider()
					if !m.fullRows && !m.fullCols {
						toolButton("row-add", locale.AddRow(), "", nil, false).OnClick(func() { t.InsertRow(region.Peek().Bottom + 1) })
						toolButton("column-add", locale.AddTableColumn(), "", nil, false).OnClick(func() { t.InsertColumn(region.Peek().Right + 1) })
					}
					for _, column := range []bool{false, true} {
						if column && !m.fullCols || !column && !m.fullRows {
							continue
						}
						label := locale.DeleteTableRow()
						if column {
							label = locale.DeleteTableColumn()
						}
						toolButton("bin", label, "", nil, false).Style(s.Hover(s.TextColor(s.Hex("#d83931")))).OnClick(func() {
							r := region.Peek()
							ts.danger.Set(false)
							t.deleteRange(r, column)
						}).OnHover(ts.danger.Set)
					}
					toolMenu("ellipsis", locale.TableOptions(), func() []ui.MenuItem {
						return append(t.layoutMenu(), ui.MenuItem{Kind: ui.MenuSeparator}, ui.MenuItem{Label: locale.ClearContents(), Icon: "eraser", OnSelect: t.clearSelectionCells})
					}, nil)
				})
			})
		})
	})
}

func (t *Table) alignmentMenu() []ui.MenuItem {
	items := append(AlignmentMenu(0, false, nil),
		ui.MenuItem{Label: locale.AlignTop(), Icon: "valign-top", Kind: ui.MenuRadio},
		ui.MenuItem{Label: locale.AlignMiddle(), Icon: "valign-middle", Kind: ui.MenuRadio},
		ui.MenuItem{Label: locale.AlignBottom(), Icon: "valign-bottom", Kind: ui.MenuRadio})
	for i := range items {
		a := []s.Alignment{s.Start, s.Center, s.End}[i%3]
		_, checked := t.Selection()
		if checked {
			r, _ := t.Selection()
			for row := r.Top; row <= r.Bottom && checked; row++ {
				for col := r.Left; col <= r.Right; col++ {
					cell := t.At(row, col)
					if i >= 3 {
						checked = t.vertical(cell, nil) == a
					} else {
						for _, b := range cell.Blocks {
							if b.Align != a && !(i == 0 && b.Align == 0) {
								checked = false
								break
							}
						}
					}
					if !checked {
						break
					}
				}
			}
		}
		items[i].Checked = checked
		items[i].OnSelect = func() {
			if i < 3 {
				t.formatCells(func(b *Block) { b.Align = a })
			} else {
				t.transform(func(c *Cell) { c.Vertical = a })
			}
		}
	}
	return slices.Insert(items, 3, ui.MenuItem{Kind: ui.MenuSeparator})
}

func toolDivider() {
	ui.Separator(ui.SeparatorProps{Vertical: true}).Style(s.Height(18), s.AlignSelf(s.Center), s.MarginX(2))
}
func toolButton(g icon.Name, label, hint string, active func() bool, disabled bool) mygo.Element {
	b := ui.IconButton(g, label, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Disabled: disabled, SelectedWhen: active}).Style(s.Width(28), s.Height(28), s.AlignSelf(s.Center), s.Align(s.Center), s.Justify(s.Center))
	switch g {
	case "merge-cells":
		label = locale.MergeCells()
	case "split-cells":
		label = locale.SplitCells()
	}
	if hint != "" {
		keys, markdown, _ := strings.Cut(hint, "|")
		if markdown != "" {
			markdown = "Markdown: " + markdown
		}
		ui.ShortcutTooltip(b, label, strings.Fields(keys), markdown)
	} else {
		ui.Tooltip(b, label, ui.TooltipProps{Side: ui.TooltipAbove})
	}
	return b
}
func toolMenu(g icon.Name, label string, rows func() []ui.MenuItem, current func() icon.Name) {
	trigger := ui.MenuFunc(nil, label, rows, ui.MenuProps{IconOnly: true, Icon: g, AriaLabel: label}).Style(s.Width(28), s.Height(28), s.AlignSelf(s.Center))
	if current != nil {
		trigger.Style(s.Width(43), s.Gap(3)).Children(func() {
			mygo.DynamicOn(current, func(g icon.Name) { icon.Glyph(g, 16, s.Color{}).AccessHidden(true) })
			icon.Glyph("chevron-down", 13, s.Color{}).AccessHidden(true)
		})
	}
	ui.Tooltip(trigger, label, ui.TooltipProps{Side: ui.TooltipAbove})
}

type toolbarState struct {
	marks       [5]bool
	kind, align icon.Name
}

func (f tableFormat) toolbar() {
	// Moving between cells with the same marks must not invalidate each button.
	state := mygo.NewMemo(func() toolbarState {
		b := f.firstBlock()
		r := f.sample()
		st := toolbarState{marks: [5]bool{r.Bold, r.Strike, r.Italic, r.Underline, r.Code}, kind: commandIcon(blockType(b)), align: "align-left"}
		if b != nil {
			switch b.Align {
			case s.Center:
				st.align = "align-center"
			case s.End:
				st.align = "align-right"
			}
		}
		return st
	})
	toolMenu("", locale.TurnInto(), f.turns, func() icon.Name { return state.Get().kind })
	toolDivider()
	toolMenu("", locale.Alignment(), f.alignments, func() icon.Name { return state.Get().align })
	toolDivider()
	for i, m := range []struct {
		g           icon.Name
		label, hint string
	}{
		{"bold", locale.BoldStyle(), locale.BTextSpace()}, {"strikethrough", locale.Strikethrough(), locale.ShiftXTextSpace()},
		{"italic", locale.Italic(), locale.ITextSpace()}, {"underline", locale.Underline(), locale.UTextSpace()},
	} {
		toolButton(m.g, m.label, m.hint, func() bool { return state.Get().marks[i] }, false).OnClick(func() { f.toggle(m.g) })
	}
	if f.text != nil {
		f.linkEditor()
	}
	toolButton("code", locale.InlineCode(), locale.ControlCCode(), func() bool { return state.Get().marks[4] }, false).OnClick(func() { f.toggle("code") })
	if f.text != nil {
		f.formulaEditor()
	} else {
		toolButton("formula", locale.ConvertToEquation(), locale.FormulaShortcut(), nil, false).OnClick(f.equation)
	}
	f.textPalette()
	if f.text != nil {
		f.painter()
		toolDivider()
		f.more()
		f.comment()
	}
}
